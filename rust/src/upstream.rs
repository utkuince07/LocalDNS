//! Güvenli DNS sunucuları: DoH (HTTP/2), DoT ve yedek yollar (katlar). Go sürümündeki dns.go + dnsfallback.go.
//!
//! Sağlayıcılara IP adresiyle bağlanılır ve TLS'te ad (SNI) gönderilmez: filtre hangi DNS'in kullanıldığını addan
//! anlayamaz. Sertifika yine de sağlayıcının adına (olmazsa IP'sine) göre doğrulanır.
use bytes::Bytes;
use rustls::client::danger::{HandshakeSignatureValid, ServerCertVerified, ServerCertVerifier};
use rustls::pki_types::{CertificateDer, ServerName, UnixTime};
use rustls::{ClientConfig, DigitallySignedStruct, RootCertStore, SignatureScheme};
use std::net::{IpAddr, SocketAddr};
use std::sync::atomic::{AtomicI32, AtomicI64, Ordering};
use std::sync::{Arc, LazyLock, Mutex, RwLock};
use std::time::{Duration, Instant};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpStream;
use tokio::time::timeout;
use tokio_rustls::client::TlsStream;
use tokio_rustls::TlsConnector;

use crate::config::tr;

pub struct Provider {
    pub id: &'static str,
    pub name: &'static str,
    pub tls_name: &'static str,
    pub ips: &'static [&'static str],
    pub ip6: &'static [&'static str],
}

pub const PROVIDERS: &[Provider] = &[
    Provider {
        id: "cloudflare",
        name: "Cloudflare",
        tls_name: "cloudflare-dns.com",
        ips: &["1.1.1.1", "1.0.0.1"],
        ip6: &["2606:4700:4700::1111"],
    },
    Provider {
        id: "google",
        name: "Google",
        tls_name: "dns.google",
        ips: &["8.8.8.8", "8.8.4.4"],
        ip6: &["2001:4860:4860::8888"],
    },
    Provider {
        id: "quad9",
        name: "Quad9",
        tls_name: "dns.quad9.net",
        ips: &["9.9.9.9", "149.112.112.112"],
        ip6: &["2620:fe::fe"],
    },
    Provider {
        id: "adguard",
        name: "AdGuard",
        tls_name: "dns.adguard-dns.com",
        ips: &["94.140.14.14", "94.140.15.15"],
        ip6: &["2a10:50c0::ad1:ff"],
    },
];

pub const DEFAULT_DNS: &str = "cloudflare";

pub fn provider(id: &str) -> Option<&'static Provider> {
    PROVIDERS.iter().find(|p| p.id == id)
}

pub const TIERS: usize = 4;
pub const ISP_TIER: i32 = 3;
pub const TIER_NAMES: [&str; TIERS] = [
    "DoH",
    "DoT / IPv6",
    "yedek sunucular",
    "sağlayıcının DNS'i (şifresiz)",
];

// ---------- TLS ----------
static ROOTS: LazyLock<Arc<RootCertStore>> = LazyLock::new(|| {
    Arc::new(RootCertStore {
        roots: webpki_roots::TLS_SERVER_ROOTS.to_vec(),
    })
});

/// ring: küçük ve her yerde derlenir (kuantum sonrası anahtar değişimi aws-lc gerektirir; DNS için gerekmez)
#[allow(deprecated)]
pub fn provider_crypto() -> Arc<rustls::crypto::CryptoProvider> {
    static P: LazyLock<Arc<rustls::crypto::CryptoProvider>> =
        LazyLock::new(|| Arc::new(rustls::crypto::ring::default_provider()));
    P.clone()
}

/// Sertifikayı önce sağlayıcının adına, olmazsa IP'sine göre doğrular (SNI gönderilmediği için)
#[derive(Debug)]
struct NameOrIp {
    inner: Arc<rustls::client::WebPkiServerVerifier>,
    name: ServerName<'static>,
    ip: Option<ServerName<'static>>,
}

impl ServerCertVerifier for NameOrIp {
    fn verify_server_cert(
        &self,
        end: &CertificateDer<'_>,
        inter: &[CertificateDer<'_>],
        _sn: &ServerName<'_>,
        ocsp: &[u8],
        now: UnixTime,
    ) -> Result<ServerCertVerified, rustls::Error> {
        match self
            .inner
            .verify_server_cert(end, inter, &self.name, ocsp, now)
        {
            Ok(v) => Ok(v),
            Err(e) => match &self.ip {
                Some(ip) => self
                    .inner
                    .verify_server_cert(end, inter, ip, ocsp, now)
                    .map_err(|_| e),
                None => Err(e),
            },
        }
    }
    fn verify_tls12_signature(
        &self,
        m: &[u8],
        c: &CertificateDer<'_>,
        d: &DigitallySignedStruct,
    ) -> Result<HandshakeSignatureValid, rustls::Error> {
        self.inner.verify_tls12_signature(m, c, d)
    }
    fn verify_tls13_signature(
        &self,
        m: &[u8],
        c: &CertificateDer<'_>,
        d: &DigitallySignedStruct,
    ) -> Result<HandshakeSignatureValid, rustls::Error> {
        self.inner.verify_tls13_signature(m, c, d)
    }
    fn supported_verify_schemes(&self) -> Vec<SignatureScheme> {
        self.inner.supported_verify_schemes()
    }
}

fn webpki() -> Arc<rustls::client::WebPkiServerVerifier> {
    rustls::client::WebPkiServerVerifier::builder_with_provider(ROOTS.clone(), provider_crypto())
        .build()
        .expect("doğrulayıcı")
}

/// IP'ye bağlanırken kullanılan TLS ayarı: SNI yok, sertifika ada ya da IP'ye göre doğrulanır
fn ip_tls(name: &str, ip: &str, alpn: &[&[u8]]) -> Arc<ClientConfig> {
    let v = NameOrIp {
        inner: webpki(),
        name: ServerName::try_from(name.to_string())
            .unwrap_or_else(|_| ServerName::try_from("invalid.invalid").unwrap()),
        ip: ip
            .parse::<IpAddr>()
            .ok()
            .map(|i| ServerName::IpAddress(i.into())),
    };
    let mut c = ClientConfig::builder_with_provider(provider_crypto())
        .with_safe_default_protocol_versions()
        .unwrap()
        .dangerous()
        .with_custom_certificate_verifier(Arc::new(v))
        .with_no_client_auth();
    c.enable_sni = false;
    c.alpn_protocols = alpn.iter().map(|a| a.to_vec()).collect();
    Arc::new(c)
}

/// Normal TLS (adla bağlanılan özel DoH sunucusu ve engel denetimi)
pub fn std_tls(alpn: &[&[u8]]) -> Arc<ClientConfig> {
    let mut c = ClientConfig::builder_with_provider(provider_crypto())
        .with_safe_default_protocol_versions()
        .unwrap()
        .with_root_certificates(ROOTS.clone())
        .with_no_client_auth();
    c.alpn_protocols = alpn.iter().map(|a| a.to_vec()).collect();
    Arc::new(c)
}

// ---------- Sunucu ----------
enum Target {
    /// addr: bağlanılacak adres (IP:port) ya da ad:port (özel sunucu); url: istek adresi
    Doh {
        addr: String,
        url: String,
        sni: ServerName<'static>,
        tls: Arc<ClientConfig>,
    },
    Dot {
        addr: SocketAddr,
        sni: ServerName<'static>,
        tls: Arc<ClientConfig>,
    },
}

pub struct Upstream {
    pub name: String,
    pub group: String,
    pub kind: &'static str,
    pub tier: i32,
    target: Target,
    h2: tokio::sync::Mutex<Option<h2::client::SendRequest<Bytes>>>,
    dot_idle: Mutex<Vec<TlsStream<TcpStream>>>,
    pub wins: AtomicI64,
    pub fails: AtomicI64,
    ms: Mutex<f64>,
}

type BoxErr = Box<dyn std::error::Error + Send + Sync>;

impl Upstream {
    fn new(
        name: String,
        group: String,
        kind: &'static str,
        tier: i32,
        target: Target,
    ) -> Arc<Self> {
        Arc::new(Upstream {
            name,
            group,
            kind,
            tier,
            target,
            h2: tokio::sync::Mutex::new(None),
            dot_idle: Mutex::new(Vec::new()),
            wins: AtomicI64::new(0),
            fails: AtomicI64::new(0),
            ms: Mutex::new(0.0),
        })
    }

    pub fn ms(&self) -> f64 {
        *self.ms.lock().unwrap()
    }

    fn note(&self, ms: f64) {
        let mut m = self.ms.lock().unwrap();
        *m = if *m == 0.0 { ms } else { *m * 0.8 + ms * 0.2 };
    }

    pub async fn ask(&self, query: &[u8]) -> Result<Vec<u8>, BoxErr> {
        let t0 = Instant::now();
        let r = match &self.target {
            Target::Doh { .. } => self.doh(query).await,
            Target::Dot { .. } => self.dot(query).await,
        };
        match &r {
            Ok(_) => self.note(t0.elapsed().as_millis() as f64),
            Err(_) => {
                self.fails.fetch_add(1, Ordering::Relaxed);
            }
        }
        r
    }

    async fn connect_tls(
        addr: &str,
        sni: &ServerName<'static>,
        tls: &Arc<ClientConfig>,
    ) -> Result<TlsStream<TcpStream>, BoxErr> {
        let tcp = timeout(Duration::from_secs(5), TcpStream::connect(addr)).await??;
        let _ = tcp.set_nodelay(true);
        Ok(timeout(
            Duration::from_secs(5),
            TlsConnector::from(tls.clone()).connect(sni.clone(), tcp),
        )
        .await??)
    }

    async fn doh(&self, query: &[u8]) -> Result<Vec<u8>, BoxErr> {
        let Target::Doh {
            addr,
            url,
            sni,
            tls,
        } = &self.target
        else {
            unreachable!()
        };
        let send = {
            let mut g = self.h2.lock().await;
            match g.as_ref() {
                Some(s) => s.clone(),
                None => {
                    let s = Self::connect_tls(addr, sni, tls).await?;
                    if s.get_ref().1.alpn_protocol() != Some(b"h2") {
                        drop(g);
                        return doh_h1(s, url, query).await; // HTTP/2 bilmeyen özel sunucu: tek seferlik HTTP/1.1
                    }
                    let (send, conn) = h2::client::handshake(s).await?;
                    tokio::spawn(async move {
                        let _ = conn.await;
                    });
                    *g = Some(send.clone());
                    send
                }
            }
        };
        let r = doh_h2(send, url, query).await;
        if r.is_err() {
            *self.h2.lock().await = None; // bağlantı bozuldu: sonraki soru yenisini açar
        }
        r
    }

    async fn dot(&self, query: &[u8]) -> Result<Vec<u8>, BoxErr> {
        let Target::Dot { addr, sni, tls } = &self.target else {
            unreachable!()
        };
        for _ in 0..2 {
            let idle = self.dot_idle.lock().unwrap().pop();
            let reused = idle.is_some();
            let mut c = match idle {
                Some(c) => c,
                None => {
                    let tcp = timeout(Duration::from_secs(3), TcpStream::connect(addr)).await??;
                    timeout(
                        Duration::from_secs(3),
                        TlsConnector::from(tls.clone()).connect(sni.clone(), tcp),
                    )
                    .await??
                }
            };
            match dot_round_trip(&mut c, query).await {
                Ok(b) => {
                    let mut g = self.dot_idle.lock().unwrap();
                    if g.len() < 4 {
                        g.push(c);
                    }
                    return Ok(b);
                }
                Err(e) if !reused => return Err(e),
                Err(_) => continue, // eski bağlantıyı sunucu kapatmış olabilir: bir kez yenisiyle dene
            }
        }
        Err("DoT bağlantısı kurulamadı".into())
    }
}

async fn doh_h2(
    send: h2::client::SendRequest<Bytes>,
    url: &str,
    query: &[u8],
) -> Result<Vec<u8>, BoxErr> {
    let req = http::Request::builder()
        .method("POST")
        .uri(url)
        .header("content-type", "application/dns-message")
        .header("accept", "application/dns-message")
        .body(())?;
    let mut s = send.ready().await?;
    let (resp, mut stream) = s.send_request(req, false)?;
    stream.send_data(Bytes::copy_from_slice(query), true)?;
    let resp = resp.await?;
    if resp.status() != 200 {
        return Err(format!("HTTP {}", resp.status().as_u16()).into());
    }
    let mut body = resp.into_body();
    let mut out = Vec::new();
    while let Some(c) = body.data().await {
        let c = c?;
        let _ = body.flow_control().release_capacity(c.len());
        out.extend_from_slice(&c);
        if out.len() > 65535 {
            return Err("çok uzun cevap".into());
        }
    }
    if out.len() < 12 {
        return Err("kısa cevap".into());
    }
    Ok(out)
}

async fn doh_h1(mut s: TlsStream<TcpStream>, url: &str, query: &[u8]) -> Result<Vec<u8>, BoxErr> {
    let u: http::Uri = url.parse()?;
    let head = format!(
        "POST {} HTTP/1.1\r\nHost: {}\r\nContent-Type: application/dns-message\r\nAccept: application/dns-message\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
        u.path_and_query().map(|p| p.as_str()).unwrap_or("/dns-query"),
        u.authority().map(|a| a.as_str()).unwrap_or(""),
        query.len()
    );
    s.write_all(head.as_bytes()).await?;
    s.write_all(query).await?;
    let mut buf = Vec::new();
    let _ = (&mut s).take(70000).read_to_end(&mut buf).await;
    let mut hs = [httparse::EMPTY_HEADER; 32];
    let mut r = httparse::Response::new(&mut hs);
    let n = match r.parse(&buf)? {
        httparse::Status::Complete(n) => n,
        _ => return Err("eksik cevap".into()),
    };
    if r.code != Some(200) {
        return Err(format!("HTTP {:?}", r.code).into());
    }
    let body = buf[n..].to_vec();
    if body.len() < 12 {
        return Err("kısa cevap".into());
    }
    Ok(body)
}

async fn dot_round_trip(c: &mut TlsStream<TcpStream>, query: &[u8]) -> Result<Vec<u8>, BoxErr> {
    timeout(Duration::from_secs(3), async {
        let mut msg = (query.len() as u16).to_be_bytes().to_vec();
        msg.extend_from_slice(query);
        c.write_all(&msg).await?;
        loop {
            let mut l = [0u8; 2];
            c.read_exact(&mut l).await?;
            let mut b = vec![0u8; u16::from_be_bytes(l) as usize];
            c.read_exact(&mut b).await?;
            if b.len() < 12 {
                return Err::<Vec<u8>, BoxErr>("kısa DoT cevabı".into());
            }
            if b[0] == query[0] && b[1] == query[1] {
                return Ok(b);
            }
        }
    })
    .await?
}

// ---------- Seçim ve katlar ----------
struct Selection {
    list: Arc<Vec<Arc<Upstream>>>,
    ids: Vec<String>,
    custom: String,
}

static SEL: LazyLock<RwLock<Selection>> = LazyLock::new(|| {
    RwLock::new(Selection {
        list: Arc::new(build_tiers(&[DEFAULT_DNS.into()], "")),
        ids: vec![DEFAULT_DNS.into()],
        custom: String::new(),
    })
});

pub static CUR_TIER: AtomicI32 = AtomicI32::new(0);
static TIER_PROBE: AtomicI64 = AtomicI64::new(0);
pub static LAST_UP_OK: AtomicI64 = AtomicI64::new(0);
pub static LAST_UP_FAIL: AtomicI64 = AtomicI64::new(0);

pub fn clean_doh_url(s: &str) -> Result<String, String> {
    let s = s.trim();
    if s.is_empty() {
        return Ok(String::new());
    }
    let bad = || {
        "Özel DNS adresi https:// ile başlamalı (ör. https://dns.ornek.com/dns-query)".to_string()
    };
    let u: http::Uri = s.parse().map_err(|_| bad())?;
    if u.scheme_str() != Some("https")
        || u.host().unwrap_or("").is_empty()
        || s.len() > 300
        || u.authority()
            .map(|a| a.as_str().contains('@'))
            .unwrap_or(true)
    {
        return Err(bad());
    }
    let path = match u.path() {
        "" | "/" => "/dns-query",
        p => p,
    };
    Ok(format!("https://{}{}", u.authority().unwrap(), path))
}

fn custom_upstream(cu: &str) -> Option<Arc<Upstream>> {
    let u: http::Uri = cu.parse().ok()?;
    let host = u.host()?.to_string();
    let port = u.port_u16().unwrap_or(443);
    let sni = ServerName::try_from(host.clone()).ok()?;
    Some(Upstream::new(
        format!("Özel ({host})"),
        host.clone(),
        "DoH",
        0,
        Target::Doh {
            addr: format!("{host}:{port}"),
            url: cu.to_string(),
            sni,
            tls: std_tls(&[b"h2", b"http/1.1"]),
        },
    ))
}

pub fn build_tiers(ids: &[String], cu: &str) -> Vec<Arc<Upstream>> {
    let mut list = Vec::new();
    let add = |list: &mut Vec<Arc<Upstream>>, p: &Provider, tier: i32, dot: bool, ips: &[&str]| {
        for ip in ips {
            let sni = ServerName::try_from(p.tls_name.to_string()).unwrap();
            let host = if ip.contains(':') {
                format!("[{ip}]")
            } else {
                ip.to_string()
            };
            let u = if dot {
                Upstream::new(
                    format!("{} {ip} (DoT)", p.name),
                    p.name.into(),
                    "DoT",
                    tier,
                    Target::Dot {
                        addr: format!("{host}:853").parse().unwrap(),
                        sni,
                        tls: ip_tls(p.tls_name, ip, &[]),
                    },
                )
            } else {
                Upstream::new(
                    format!("{} {ip}", p.name),
                    p.name.into(),
                    "DoH",
                    tier,
                    Target::Doh {
                        addr: format!("{host}:443"),
                        url: format!("https://{host}/dns-query"),
                        sni,
                        tls: ip_tls(p.tls_name, ip, &[b"h2"]),
                    },
                )
            };
            list.push(u);
        }
    };
    let sel: Vec<&Provider> = ids.iter().filter_map(|i| provider(i)).collect();
    for p in &sel {
        add(&mut list, p, 0, false, p.ips);
    }
    if !cu.is_empty() {
        if let Some(u) = custom_upstream(cu) {
            list.push(u);
        }
    }
    for p in &sel {
        add(&mut list, p, 1, true, p.ips);
        add(&mut list, p, 1, false, p.ip6);
    }
    for p in PROVIDERS {
        if sel.iter().any(|s| s.id == p.id) {
            continue;
        }
        add(&mut list, p, 2, false, p.ips);
        add(&mut list, p, 2, true, p.ips);
        add(&mut list, p, 2, false, p.ip6);
    }
    list
}

/// Seçili sağlayıcılar ve isteğe bağlı özel adres. Hiçbiri seçilmezse Cloudflare kullanılır.
pub fn set_servers(ids: &[String], custom: &str) -> Result<(Vec<String>, String), String> {
    let cu = clean_doh_url(custom)?;
    let mut got: Vec<String> = Vec::new();
    for id in ids {
        if provider(id).is_some() && !got.contains(id) {
            got.push(id.clone());
        }
    }
    if got.is_empty() && cu.is_empty() {
        return set_servers(&[DEFAULT_DNS.into()], "");
    }
    let list = build_tiers(&got, &cu);
    CUR_TIER.store(0, Ordering::Relaxed);
    *SEL.write().unwrap() = Selection {
        list: Arc::new(list),
        ids: got.clone(),
        custom: cu.clone(),
    };
    crate::dns::flush_cache();
    Ok((got, cu))
}

pub fn upstreams() -> Arc<Vec<Arc<Upstream>>> {
    SEL.read().unwrap().list.clone()
}

pub fn selection() -> (Vec<String>, String) {
    let s = SEL.read().unwrap();
    (s.ids.clone(), s.custom.clone())
}

/// Kayıtlarda görünen kısa ad, ör. "Cloudflare + Google"
pub fn label() -> String {
    let s = SEL.read().unwrap();
    let mut n: Vec<String> = s
        .ids
        .iter()
        .filter_map(|i| provider(i))
        .map(|p| p.name.to_string())
        .collect();
    if !s.custom.is_empty() {
        if let Ok(u) = s.custom.parse::<http::Uri>() {
            n.push(u.host().unwrap_or("").to_string());
        }
    }
    n.join(" + ")
}

async fn race_tier(
    ups: &[Arc<Upstream>],
    tier: i32,
    query: &[u8],
    limit: Duration,
) -> Option<(Vec<u8>, Arc<Upstream>)> {
    let mut set = tokio::task::JoinSet::new();
    for u in ups.iter().filter(|u| u.tier == tier) {
        let (u, q) = (u.clone(), query.to_vec());
        set.spawn(async move {
            let r = u.ask(&q).await.ok();
            (r, u)
        });
    }
    if set.is_empty() {
        return None;
    }
    let deadline = tokio::time::Instant::now() + limit;
    while let Ok(Some(r)) = tokio::time::timeout_at(deadline, set.join_next()).await {
        if let Ok((Some(b), u)) = r {
            return Some((b, u)); // set düşünce kalan sorular iptal edilir
        }
    }
    None
}

fn set_tier(t: i32) {
    let old = CUR_TIER.swap(t, Ordering::Relaxed);
    if old == t {
        return;
    }
    if t > 0 {
        TIER_PROBE.store(crate::util::unix_ms(), Ordering::Relaxed); // ilk kat iki dakika sonra yeniden denenir
    }
    if t == 0 {
        crate::dns::log_query("DNS", "YOL", "şifreli DNS (DoH) yeniden açıldı", 0);
    } else {
        crate::dns::log_query(
            "DNS",
            "YOL",
            &format!("DoH'a ulaşılamadı, yedek yol: {}", TIER_NAMES[t as usize]),
            0,
        );
    }
    if t == ISP_TIER {
        crate::notify::alert(
            tr("Şifreli DNS'e ulaşılamıyor.", "Encrypted DNS can't be reached."),
            tr("İnternetin kesilmesin diye geçici olarak sağlayıcının DNS'i kullanılıyor; bu sırada engelli siteler açılmaz. Şifreli DNS açılınca LocalDNS kendiliğinden geri döner.",
                "To keep your internet working, your provider's DNS is used for now; blocked sites won't open meanwhile. LocalDNS switches back by itself when encrypted DNS is reachable."),
            true,
        );
    } else if old == ISP_TIER {
        crate::dns::flush_cache(); // sağlayıcının verdiği (engel sayfası olabilecek) adresler kalmasın
        crate::notify::alert(
            tr("Şifreli DNS geri geldi.", "Encrypted DNS is back."),
            tr(
                "LocalDNS yeniden şifreli DNS kullanıyor; engelli siteler açılıyor.",
                "LocalDNS uses encrypted DNS again; blocked sites open.",
            ),
            false,
        );
    }
}

/// Son çare: sağlayıcının (şifresiz) DNS'i
pub async fn isp_exchange(query: &[u8]) -> Option<Vec<u8>> {
    for s in crate::block::isp_dns() {
        if s.is_loopback() || s.is_unspecified() {
            continue;
        }
        if let Some(b) = udp_exchange(SocketAddr::new(s, 53), query, Duration::from_secs(2)).await {
            let rc = b[3] & 0x0f;
            if rc == 0 || rc == 3 {
                return Some(b);
            }
        }
    }
    None
}

pub async fn udp_exchange(addr: SocketAddr, query: &[u8], limit: Duration) -> Option<Vec<u8>> {
    let bind: SocketAddr = if addr.is_ipv4() {
        "0.0.0.0:0".parse().unwrap()
    } else {
        "[::]:0".parse().unwrap()
    };
    let sock = tokio::net::UdpSocket::bind(bind).await.ok()?;
    sock.connect(addr).await.ok()?;
    sock.send(query).await.ok()?;
    let mut b = vec![0u8; 4096];
    let n = timeout(limit, sock.recv(&mut b)).await.ok()?.ok()?;
    if n < 12 || b[0] != query[0] || b[1] != query[1] {
        return None;
    }
    b.truncate(n);
    Some(b)
}

pub static TIER_TIMEOUT_MS: AtomicI64 = AtomicI64::new(2500);

async fn try_tier(
    ups: &[Arc<Upstream>],
    t: i32,
    query: &[u8],
    key: &str,
) -> Option<(Vec<u8>, Option<Arc<Upstream>>)> {
    if t == ISP_TIER {
        return isp_exchange(query).await.map(|b| (b, None));
    }
    let (b, u) = race_tier(
        ups,
        t,
        query,
        Duration::from_millis(TIER_TIMEOUT_MS.load(Ordering::Relaxed) as u64),
    )
    .await?;
    crate::dns::cache_store(key, &b);
    Some((b, Some(u)))
}

/// Soru en son çalışan kattan başlayarak sorulur; o kat cevap vermezse sıradakine geçilir.
pub async fn race(query: &[u8], key: &str) -> Result<(Vec<u8>, Option<Arc<Upstream>>), String> {
    let ups = upstreams();
    let start = CUR_TIER.load(Ordering::Relaxed);
    if start > 0 {
        maybe_probe_tier0(ups.clone());
    }
    let order: Vec<i32> = (start..TIERS as i32).chain(0..start).collect();
    for t in order {
        if let Some((b, u)) = try_tier(&ups, t, query, key).await {
            if let Some(u) = &u {
                u.wins.fetch_add(1, Ordering::Relaxed);
            }
            set_tier(t);
            LAST_UP_OK.store(crate::util::unix_ms(), Ordering::Relaxed);
            return Ok((b, u));
        }
    }
    LAST_UP_FAIL.store(crate::util::unix_ms(), Ordering::Relaxed);
    Err("seçili DNS sunucularına ulaşılamadı".into())
}

fn maybe_probe_tier0(ups: Arc<Vec<Arc<Upstream>>>) {
    let now = crate::util::unix_ms();
    let last = TIER_PROBE.load(Ordering::Relaxed);
    if now - last < 120_000
        || TIER_PROBE
            .compare_exchange(last, now, Ordering::Relaxed, Ordering::Relaxed)
            .is_err()
    {
        return;
    }
    tokio::spawn(async move {
        let q = crate::dnswire::build_query("example.com", 1);
        if race_tier(&ups, 0, &q, Duration::from_secs(4))
            .await
            .is_some()
        {
            set_tier(0);
            return;
        }
        if CUR_TIER.load(Ordering::Relaxed) == ISP_TIER {
            for t in 1..3 {
                if race_tier(&ups, t, &q, Duration::from_secs(4))
                    .await
                    .is_some()
                {
                    set_tier(t);
                    return;
                }
            }
        }
    });
}

/// Arayüz için: sağlayıcı başına en hızlı adresin süresi ve sayılar
pub struct GroupStat {
    pub name: String,
    pub ms: i64,
    pub wins: i64,
    pub fails: i64,
}

pub fn group_stats() -> Vec<GroupStat> {
    let mut out: Vec<GroupStat> = Vec::new();
    for u in upstreams().iter() {
        if u.tier > 0 && u.wins.load(Ordering::Relaxed) == 0 {
            continue; // yedek yollar yalnızca kullanıldıysa listelenir
        }
        let ms = u.ms() as i64;
        let g = match out.iter_mut().position(|g| g.name == u.group) {
            Some(i) => &mut out[i],
            None => {
                out.push(GroupStat {
                    name: u.group.clone(),
                    ms: 0,
                    wins: 0,
                    fails: 0,
                });
                out.last_mut().unwrap()
            }
        };
        if ms > 0 && (g.ms == 0 || ms < g.ms) {
            g.ms = ms;
        }
        g.wins += u.wins.load(Ordering::Relaxed);
        g.fails += u.fails.load(Ordering::Relaxed);
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn url() {
        assert_eq!(
            clean_doh_url("https://dns.x.com").unwrap(),
            "https://dns.x.com/dns-query"
        );
        assert!(clean_doh_url("http://dns.x.com").is_err());
        assert!(clean_doh_url("https://u@dns.x.com/q").is_err());
    }
    #[test]
    fn tiers() {
        let l = build_tiers(&["cloudflare".into()], "");
        assert_eq!(l.iter().filter(|u| u.tier == 0).count(), 2);
        assert!(l.iter().any(|u| u.tier == 2 && u.group == "Google"));
    }
}
