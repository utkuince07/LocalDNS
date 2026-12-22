//! Site testi: bir sitenin neden açılmadığını adım adım bulur. Sağlayıcının DNS'i ile güvenli DNS karşılaştırılır,
//! sitenin adresine TCP ile bağlanılır, ClientHello her yöntemle ayrı ayrı gönderilir ve son olarak hiçbir yöntem
//! kullanmadan doğrudan TLS bağlantısı denenir. Sonuç kayda da yazılır (kullanıcı kopyalayıp paylaşabilir).
use crate::config::tr;
use std::net::IpAddr;
use std::sync::atomic::{AtomicU16, Ordering};
use std::sync::Arc;
use std::time::{Duration, Instant};

/// testlerde değiştirilir
pub static PORT: AtomicU16 = AtomicU16::new(443);

#[derive(Clone, Debug, Default)]
pub struct Strat {
    pub id: &'static str,
    pub name: String,
    pub ok: bool,
    pub res: String,
    pub ms: u64,
}

#[derive(Clone, Debug, Default)]
pub struct Report {
    pub host: String,
    pub isp: String,
    pub doh: String,
    pub tcp: String,
    pub direct: String,
    pub strats: Vec<Strat>,
    pub kind: &'static str, // ok | dns | sni | dpi | ip | nodns
    pub verdict: String,
    // arayüzün (ui.html) beklediği ayrıntılar
    pub isp_servers: Vec<String>,
    pub isp_list: Vec<String>,
    pub isp_answered: bool,
    pub doh_list: Vec<String>,
    pub dns_blocked: bool,
    pub ip: String,
    pub tcp_ok: bool,
    pub direct_ok: bool,
}

impl Report {
    pub fn json(&self) -> serde_json::Value {
        serde_json::json!({
            "host": self.host, "ispServers": self.isp_servers, "isp": self.isp_list, "ispAnswered": self.isp_answered,
            "doh": self.doh_list, "dnsBlocked": self.dns_blocked, "ip": self.ip, "tcp": self.tcp, "tcpOk": self.tcp_ok,
            "direct": self.direct, "directOk": self.direct_ok, "kind": self.kind, "verdict": self.verdict,
            "strats": self.strats.iter().map(|s| serde_json::json!({"id": s.id, "name": s.name, "ok": s.ok, "res": s.res, "ms": s.ms})).collect::<Vec<_>>(),
        })
    }
}

/// "https://www.ornek.com/yol" gibi yazılanlardan ad çıkarır
pub fn normalize_host(s: &str) -> Result<String, String> {
    let mut s = s.trim().to_lowercase();
    if let Some(i) = s.find("://") {
        s = s[i + 3..].to_string();
    }
    if let Some(i) = s.find(['/', '?', '#']) {
        s.truncate(i);
    }
    if let Some(i) = s.rfind('@') {
        s = s[i + 1..].to_string();
    }
    if let Some((h, p)) = s.rsplit_once(':') {
        if p.bytes().all(|c| c.is_ascii_digit()) {
            s = h.to_string();
        }
    }
    let s = s.trim_matches('.').to_string();
    let bad = s.is_empty()
        || s.len() > 253
        || !s.contains('.')
        || s.parse::<IpAddr>().is_ok()
        || !s
            .bytes()
            .all(|c| c.is_ascii_lowercase() || c.is_ascii_digit() || c == b'.' || c == b'-');
    if bad {
        return Err(tr(
            "geçerli bir site adresi yaz (ör. ornek.com)",
            "type a valid site address (e.g. example.com)",
        )
        .into());
    }
    Ok(s)
}

/// ad için gerçek bir TLS ClientHello (rustls ile, tarayıcıdaki gibi h2 isteyerek)
pub fn make_hello(host: &str) -> Result<Vec<u8>, String> {
    let name =
        rustls::pki_types::ServerName::try_from(host.to_string()).map_err(|e| e.to_string())?;
    let mut c =
        rustls::ClientConnection::new(crate::upstream::std_tls(&[b"h2", b"http/1.1"]), name)
            .map_err(|e| e.to_string())?;
    let mut out = Vec::new();
    while c.wants_write() {
        c.write_tls(&mut out).map_err(|e| e.to_string())?;
    }
    Ok(out)
}

fn list(ips: &[IpAddr]) -> String {
    if ips.is_empty() {
        return tr("adres yok", "no address").into();
    }
    ips.iter()
        .map(|i| i.to_string())
        .collect::<Vec<_>>()
        .join(", ")
}

/// hiçbir yöntem kullanmadan tam TLS bağlantısı (sertifika denetimiyle)
async fn direct_tls(ip: IpAddr, host: &str) -> (bool, String) {
    let Ok(name) = rustls::pki_types::ServerName::try_from(host.to_string()) else {
        return (false, "ad hatalı".into());
    };
    let run = async {
        let tcp = tokio::time::timeout(
            Duration::from_secs(4),
            tokio::net::TcpStream::connect((ip, PORT.load(Ordering::Relaxed))),
        )
        .await
        .map_err(|_| std::io::Error::from(std::io::ErrorKind::TimedOut))??;
        tokio_rustls::TlsConnector::from(crate::upstream::std_tls(&[b"h2", b"http/1.1"]))
            .connect(name, tcp)
            .await
    };
    match tokio::time::timeout(Duration::from_secs(6), run).await {
        Ok(Ok(_)) => (true, "açıldı".into()),
        Err(_) => (false, "zaman aşımı (bağlantı yolda düşürülüyor)".into()),
        Ok(Err(e)) => {
            let s = e.to_string();
            if s.contains("certificate")
                || s.contains("Certificate")
                || s.contains("UnknownIssuer")
                || s.contains("NotValidForName")
            {
                (true, format!("sunucuya ulaşıldı (sertifika: {s})"))
            } else if e.kind() == std::io::ErrorKind::TimedOut {
                (false, "zaman aşımı (bağlantı yolda düşürülüyor)".into())
            } else if s.contains("reset")
                || s.contains("eof")
                || s.contains("EOF")
                || s.contains("forcibly closed")
                || e.kind() == std::io::ErrorKind::UnexpectedEof
            {
                (false, "bağlantı kesildi (engel)".into())
            } else {
                (false, s)
            }
        }
    }
}

pub async fn run(host: String) -> Report {
    let mut r = Report {
        host: host.clone(),
        ..Default::default()
    };
    crate::applog!("--- Site testi: {host} ---");

    // 1) DNS: sağlayıcı ile güvenli DNS aynı adresi mi veriyor?
    let servers = crate::sys::system_dns_servers();
    let (isp, doh) = tokio::join!(
        crate::block::plain_lookup(&servers, &host),
        crate::dns::lookup_ips(&host)
    );
    let mut isp_sorted = isp.clone().unwrap_or_default();
    isp_sorted.sort();
    let dns_blocked = isp.is_some() && crate::block::blocked_by(&doh, &isp_sorted);
    let srv = list(&servers);
    r.isp_servers = servers.iter().map(|x| x.to_string()).collect();
    r.isp_answered = isp.is_some();
    r.isp_list = isp_sorted.iter().map(|x| x.to_string()).collect();
    r.doh_list = doh.iter().map(|x| x.to_string()).collect();
    r.dns_blocked = dns_blocked;
    r.isp = match &isp {
        _ if servers.is_empty() => tr("bulunamadı", "not found").into(),
        None => format!("{srv}: {}", tr("cevap vermedi", "no answer")),
        Some(v) if v.is_empty() => format!(
            "{srv}: {}",
            tr(
                "adres yok (ad engellenmiş olabilir)",
                "no address (the name may be blocked)"
            )
        ),
        Some(v) => format!("{srv}: {}", list(v)),
    };
    r.doh = format!("{}: {}", crate::upstream::label(), list(&doh));
    crate::applog!("    Sağlayıcı DNS'i: {}", r.isp);
    crate::applog!("    Güvenli DNS: {}", r.doh);
    let mut ips = doh.clone();
    if ips.is_empty() {
        ips = crate::dns::lookup_ip6(&host).await;
    }
    if ips.is_empty() {
        r.kind = "nodns";
        r.verdict = tr(
            "Güvenli DNS bu adı çözemedi. Adresi doğru yazdığından emin ol; Ayarlar'dan başka bir DNS sunucusu seçip yeniden dene.",
            "Secure DNS couldn't resolve this name. Check the address; pick another DNS server in Settings and try again.",
        )
        .into();
        crate::applog!("    Sonuç: {}", r.verdict);
        return r;
    }

    // 2) Sitenin adresine TCP bağlantısı (IP engeli var mı?)
    let port = PORT.load(Ordering::Relaxed);
    let mut d = Arc::new(crate::tunnel::Dialer::new(ips.clone(), port));
    let t0 = Instant::now();
    let mut c = d.dial().await;
    if c.is_err() && ips[0].is_ipv4() {
        let v6 = crate::dns::lookup_ip6(&host).await;
        if !v6.is_empty() {
            let d6 = Arc::new(crate::tunnel::Dialer::new(v6, port));
            if let Ok(c6) = d6.dial().await {
                c = Ok(c6);
                d = d6;
                crate::applog!("    IPv4 adresine bağlanılamadı, IPv6 çalışıyor");
            }
        }
    }
    let ip = match c {
        Err(e) => {
            r.tcp = e;
            r.kind = "ip";
            r.verdict = tr(
                "Sitenin adresine hiç bağlanılamıyor: sağlayıcın sitenin IP adresini engelliyor ya da site şu an kapalı. Bu engel ad gizleme yöntemleriyle aşılamaz; LocalDNS bu siteyi bu bağlantıda açamaz.",
                "The site's address can't be reached at all: your ISP blocks the site's IP address or the site is down. Name-hiding methods can't get around this; LocalDNS can't open this site on this connection.",
            )
            .into();
            crate::applog!("    TCP bağlantısı ({}:{port}): {}", list(&ips), r.tcp);
            crate::applog!("    Sonuç: {}", r.verdict);
            return r;
        }
        Ok(c) => {
            let ip = c.peer_addr().map(|a| a.ip()).unwrap_or(ips[0]);
            drop(c);
            ip
        }
    };
    r.tcp_ok = true;
    r.ip = ip.to_string();
    r.tcp = format!(
        "{ip}: {} ({} ms)",
        tr("bağlandı", "connected"),
        t0.elapsed().as_millis()
    );
    crate::applog!("    TCP bağlantısı: {}", r.tcp);

    // 3) Her yöntem ayrı bağlantıda (aynı anda): sunucu ServerHello ile cevap veriyor mu?
    let hello = match make_hello(&host) {
        Ok(h) => Arc::new(h),
        Err(e) => {
            r.verdict = format!("ClientHello üretilemedi: {e}");
            return r;
        }
    };
    let mut set = tokio::task::JoinSet::new();
    for (i, st) in crate::desync::STRATEGIES
        .iter()
        .filter(|s| s.id != "plain")
        .enumerate()
    {
        r.strats.push(Strat {
            id: st.id,
            name: crate::desync::strat_tr(st.id).to_string(),
            ..Default::default()
        });
        let (d, hello) = (d.clone(), hello.clone());
        set.spawn(async move {
            let t0 = Instant::now();
            let res = match d.dial().await {
                Ok(mut up) => {
                    crate::desync::try_hello(&mut up, &hello, st.id, Duration::from_secs(4))
                        .await
                        .map(|_| ())
                }
                Err(e) => Err(e),
            };
            (i, res, t0.elapsed().as_millis() as u64)
        });
        tokio::time::sleep(Duration::from_millis(40)).await; // aynı anda onlarca bağlantı açılmasın
    }
    while let Some(Ok((i, res, ms))) = set.join_next().await {
        let s = &mut r.strats[i];
        s.ms = ms;
        match res {
            Ok(()) => (s.ok, s.res) = (true, "açıldı".into()),
            Err(e) => s.res = e,
        }
    }
    for s in &r.strats {
        crate::applog!(
            "    Yöntem {:<8} {:<28} {} ({} ms)",
            s.id,
            s.name,
            s.res,
            s.ms
        );
    }
    let works: Vec<String> = r
        .strats
        .iter()
        .filter(|s| s.ok)
        .map(|s| s.name.clone())
        .collect();

    // 4) Hiçbir yöntem kullanmadan doğrudan TLS (en son: bazı DPI'lar engelledikten sonra adresi bir süre keser)
    let t0 = Instant::now();
    let (direct_ok, direct) = direct_tls(ip, &host).await;
    r.direct = direct;
    r.direct_ok = direct_ok;
    crate::applog!(
        "    Doğrudan bağlantı (yöntemsiz): {} ({} ms)",
        r.direct,
        t0.elapsed().as_millis()
    );

    (r.kind, r.verdict) = if direct_ok && dns_blocked {
        ("dns", tr("Site yalnızca DNS ile engellenmiş. LocalDNS bağlıyken bu siteyi açar; açılmıyorsa tarayıcıyı tamamen kapatıp yeniden aç, tarayıcının VPN'i ve \"güvenli DNS\" ayarı kapalı olsun.",
            "The site is blocked only by DNS. LocalDNS opens it while connected; if it doesn't, close the browser completely and reopen it, with the browser's VPN and \"secure DNS\" off.").into())
    } else if direct_ok {
        ("ok", tr("Bu bilgisayardan siteye engelsiz bağlanılıyor. Tarayıcıda açılmıyorsa tarayıcının VPN'ini ve \"güvenli DNS\" ayarını kapatıp tarayıcıyı yeniden aç.",
            "This computer reaches the site without a block. If the browser doesn't open it, turn off the browser's VPN and \"secure DNS\" and reopen the browser.").into())
    } else if !works.is_empty() {
        crate::block::mark_sni_blocked(&host);
        ("sni", format!("{}{}{}", tr("Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: ", "The site is blocked by its name (SNI). LocalDNS can open it with: "), works.join(", "),
            tr(". Bağlıyken tarayıcı bu siteye tünelden bağlanır.", ". While connected the browser reaches it through the tunnel.")))
    } else {
        ("dpi", tr("Site engelli ve LocalDNS'in yöntemlerinin hiçbiri bu bağlantıda işe yaramadı (sağlayıcının DPI'ı bu yöntemleri tanıyor).",
            "The site is blocked and none of LocalDNS's methods worked on this connection (your ISP's DPI recognizes them).").into())
    };
    crate::applog!("    Sonuç: {}", r.verdict);
    r
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn hosts_and_hello() {
        assert_eq!(
            normalize_host(" https://Www.Ornek.com:8443/yol?x#y ").unwrap(),
            "www.ornek.com"
        );
        assert_eq!(normalize_host("kullanici@ornek.org").unwrap(), "ornek.org");
        assert!(normalize_host("1.2.3.4").is_err());
        assert!(normalize_host("ornek").is_err());
        assert!(normalize_host("örnek.com").is_err());
        let h = make_hello("discord.com").unwrap();
        assert_eq!(h[0], 0x16);
        assert_eq!(
            crate::desync::sni_info(&h).map(|x| x.0),
            Some("discord.com".to_string())
        );
    }
}
