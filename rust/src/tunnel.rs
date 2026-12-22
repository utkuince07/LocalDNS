//! Tüneller (Go sürümündeki tunnel.go): TLS çözülmez, yalnızca ilk mesaj bölünerek gönderilir.
//!   - Yerel 443 dinleyicisi: DNS Discord'a ve engelli sitelere 127.0.0.1 döndürür; dinleyici gerçek adı SNI'dan okur.
//!   - CONNECT proxy (127.0.0.1:8153): tarayıcılar proxy betiği (PAC) sayesinde kullanır.
//!   - Yerel 80 dinleyicisi: engelli sitelerin http:// adresleri.
use crate::block;
use crate::desync::{self, is_tls, sni_info, strat_tr};
use crate::dns::{self, log_query, STATS};
use crate::util::{family, has_suffix_domain, is_local_name, proxy_target, public_target};
use std::net::{IpAddr, SocketAddr};
use std::sync::atomic::{AtomicBool, AtomicI64, Ordering};
use std::sync::{Arc, Mutex};
use std::time::{Duration, Instant};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, TcpStream};
use tokio::sync::mpsc;

pub const DISCORD_DOMAINS: &[&str] = &[
    "discord.com",
    "discord.gg",
    "discord.media",
    "discordapp.com",
    "discordapp.net",
    "discordcdn.com",
    "discord.gift",
    "discord.new",
    "discordstatus.com",
    "discordsays.com",
    "dis.gd",
];

/// Ses sunucuları: gerçek adresleri döndürülür, tünele alınmaz (Discord'un ses motoru UDP'yi bu adlara gönderir)
const DIRECT_DOMAINS: &[&str] = &["discord.media"];

pub fn is_direct(n: &str) -> bool {
    DIRECT_DOMAINS.iter().any(|d| has_suffix_domain(n, d))
}

fn is_discord(n: &str) -> bool {
    DISCORD_DOMAINS.iter().any(|d| has_suffix_domain(n, d))
}

/// Bu ada bağlantı DPI'ı aşma yöntemleriyle açılmalı mı? Discord ve engelli bulunan siteler evet.
pub fn must_split(n: &str) -> bool {
    is_discord(n)
        || block::sni_blocked(n)
        || (block::WEB_ON.load(Ordering::Relaxed) && block::web_blocked(n))
}

pub fn is_overridden(n: &str) -> bool {
    if is_direct(n) {
        return false;
    }
    is_discord(n)
        || (block::WEB_ON.load(Ordering::Relaxed)
            && (block::web_blocked(n) || block::sni_blocked(n)))
}

/// Tarayıcının proxy betiği: yerel ağ dışındaki bütün siteler LocalDNS proxy'sinden geçer; proxy kapanırsa DIRECT.
pub fn pac() -> String {
    format!(
        r#"function FindProxyForURL(url, host) {{
  host = host.toLowerCase();
  if (isPlainHostName(host) || host === "localhost" || dnsDomainIs(host, ".local") || dnsDomainIs(host, ".lan") ||
      dnsDomainIs(host, ".home.arpa") || host.indexOf(":") >= 0 || /^(127|10)\./.test(host) || /^192\.168\./.test(host) ||
      /^172\.(1[6-9]|2[0-9]|3[01])\./.test(host) || /^169\.254\./.test(host) || /^100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\./.test(host))
    return "DIRECT";
  return "PROXY 127.0.0.1:{}; DIRECT";
}}"#,
        crate::PORTS.proxy.load(Ordering::Relaxed)
    )
}

/// Yalnızca testler: sahte sunucular 127.0.0.1'de çalışır
pub static ALLOW_LOOPBACK: AtomicBool = AtomicBool::new(false);

fn proxy_targets(ips: Vec<IpAddr>) -> Vec<IpAddr> {
    let lo = ALLOW_LOOPBACK.load(Ordering::Relaxed);
    ips.into_iter()
        .filter(|ip| (lo && ip.is_loopback()) || proxy_target(ip))
        .collect()
}

fn public_targets(ips: Vec<IpAddr>) -> Vec<IpAddr> {
    if ALLOW_LOOPBACK.load(Ordering::Relaxed) {
        return ips;
    }
    ips.into_iter().filter(public_target).collect()
}

// ---------- Hız ve ses ----------
/// Tünelden geçen veri: in = sunucudan gelen, out = giden
pub static TUN_IN: AtomicI64 = AtomicI64::new(0);
pub static TUN_OUT: AtomicI64 = AtomicI64::new(0);
pub static PAC_FETCHES: AtomicI64 = AtomicI64::new(0);
pub static BROWSER_CONNS: AtomicI64 = AtomicI64::new(0);

#[derive(Clone, Default)]
pub struct VoiceInfo {
    pub ok: Option<bool>,
    pub host: String,
    pub strat: String,
    pub err: String,
}

pub static VOICE: Mutex<(VoiceInfo, bool)> = Mutex::new((
    VoiceInfo {
        ok: None,
        host: String::new(),
        strat: String::new(),
        err: String::new(),
    },
    false,
));

pub fn reset_voice() {
    *VOICE.lock().unwrap() = Default::default();
}

fn note_voice(name: &str, ok: bool, strat: &str, err: &str) {
    if !name.ends_with("discord.media") {
        return;
    }
    let first = {
        let mut v = VOICE.lock().unwrap();
        v.0 = VoiceInfo {
            ok: Some(ok),
            host: name.into(),
            strat: strat.into(),
            err: err.into(),
        };
        let f = ok && !v.1;
        v.1 |= f;
        f
    };
    if first {
        crate::applog!(
            "[OK] Ses sunucusuna bağlanıldı ({name}, {}).",
            strat_tr(strat)
        );
    } else if !ok {
        crate::applog!("[!] Ses sunucusuna bağlanılamadı ({name}): {err}");
    }
}

// ---------- Bağlanma ----------
pub(crate) struct Dialer {
    pub(crate) ips: Vec<IpAddr>,
    pub(crate) port: u16,
    pub(crate) good: Mutex<Option<IpAddr>>,
}

impl Dialer {
    pub(crate) fn new(ips: Vec<IpAddr>, port: u16) -> Self {
        Dialer {
            ips,
            port,
            good: Mutex::new(None),
        }
    }

    /// Ulaşılabilen adres hatırlanır, sonraki denemeler önce ona gider
    pub(crate) async fn dial(&self) -> Result<TcpStream, String> {
        let good = *self.good.lock().unwrap();
        let mut list: Vec<IpAddr> = good.into_iter().collect();
        list.extend(self.ips.iter().filter(|ip| Some(**ip) != good));
        let mut last = "TCP bağlantısı kurulamadı".to_string();
        for ip in list {
            match tokio::time::timeout(
                Duration::from_secs(4),
                TcpStream::connect(SocketAddr::new(ip, self.port)),
            )
            .await
            {
                Ok(Ok(c)) => {
                    let _ = c.set_nodelay(true);
                    *self.good.lock().unwrap() = Some(ip);
                    return Ok(c);
                }
                Ok(Err(e)) => {
                    last = match e.kind() {
                        std::io::ErrorKind::ConnectionRefused => "TCP bağlantısı reddedildi".into(),
                        std::io::ErrorKind::TimedOut => {
                            "TCP bağlantısı zaman aşımına uğradı".into()
                        }
                        _ if e.to_string().contains("unreachable") => "adrese ağ yolu yok".into(),
                        _ => "TCP bağlantısı kurulamadı".into(),
                    }
                }
                Err(_) => last = "TCP bağlantısı zaman aşımına uğradı".into(),
            }
        }
        Err(last)
    }

    fn reachable(&self) -> bool {
        self.good.lock().unwrap().is_some()
    }
}

async fn connect_any(ips: Vec<IpAddr>, port: u16) -> Result<TcpStream, String> {
    Dialer {
        ips,
        port,
        good: Mutex::new(None),
    }
    .dial()
    .await
}

struct Attempt {
    mode: &'static str,
    up: Option<TcpStream>,
    first: Vec<u8>,
    err: String,
    dial: bool, // TCP bağlantısı hiç kurulamadı
}

/// Yöntemler kademeli yarışır: biri hemen reddedilirse sıradaki başlar; kısa sürede cevap gelmezse sıradaki ona
/// paralel başlar. İlk ServerHello alan kazanır. Sitenin adresine hiç bağlanılamıyorsa yöntem denemek boşunadır.
async fn race_hello(
    d: Arc<Dialer>,
    hello: Arc<Vec<u8>>,
    order: Vec<&'static str>,
    stagger: Duration,
) -> (Option<Attempt>, Vec<Attempt>) {
    let (tx, mut rx) = mpsc::unbounded_channel::<Attempt>();
    let hello_wait = Duration::from_millis(crate::HELLO_TIMEOUT_MS.load(Ordering::Relaxed));
    let mut next = 0usize;
    let mut pending = 0usize;
    let launch = |next: &mut usize, pending: &mut usize| {
        let mode = order[*next];
        let wait = if *next > 0 {
            hello_wait.min(Duration::from_secs(3))
        } else {
            hello_wait
        };
        *next += 1;
        *pending += 1;
        let (d, hello, tx) = (d.clone(), hello.clone(), tx.clone());
        tokio::spawn(async move {
            let a = match d.dial().await {
                Err(e) => Attempt {
                    mode,
                    up: None,
                    first: vec![],
                    err: e,
                    dial: true,
                },
                Ok(mut up) => match desync::try_hello(&mut up, &hello, mode, wait).await {
                    Ok(first) => Attempt {
                        mode,
                        up: Some(up),
                        first,
                        err: String::new(),
                        dial: false,
                    },
                    Err(e) => Attempt {
                        mode,
                        up: None,
                        first: vec![],
                        err: e,
                        dial: false,
                    },
                },
            };
            let _ = tx.send(a); // kazanan belli olduysa alıcı yoktur: bağlantı burada kapanır
        });
    };
    launch(&mut next, &mut pending);
    let mut tick = tokio::time::interval_at(tokio::time::Instant::now() + stagger, stagger);
    let mut failed = Vec::new();
    let mut stop = false;
    while pending > 0 {
        tokio::select! {
            Some(a) = rx.recv() => {
                pending -= 1;
                if a.up.is_some() {
                    return (Some(a), failed);
                }
                stop |= a.dial;
                failed.push(a);
                if !stop && next < order.len() {
                    launch(&mut next, &mut pending);
                }
            }
            _ = tick.tick() => {
                if !stop && next < order.len() && d.reachable() {
                    launch(&mut next, &mut pending);
                }
            }
        }
    }
    (None, failed)
}

fn fail_summary(failed: &[Attempt]) -> String {
    if let Some(a) = failed.iter().find(|a| a.dial) {
        return format!(
            "siteye bağlanılamadı ({}); site IP adresiyle engellenmiş olabilir",
            a.err
        );
    }
    let mut keys: Vec<(String, usize)> = Vec::new();
    for a in failed {
        match keys.iter_mut().find(|k| k.0 == a.err) {
            Some(k) => k.1 += 1,
            None => keys.push((a.err.clone(), 1)),
        }
    }
    let parts: Vec<String> = keys.iter().map(|(k, n)| format!("{k} ×{n}")).collect();
    format!("{} yöntem denendi: {}", failed.len(), parts.join(", "))
}

async fn open_tunnel(
    mut client: TcpStream,
    name: String,
    port: u16,
    hello: Vec<u8>,
    ips: Vec<IpAddr>,
) {
    let t0 = Instant::now();
    let fam = family(&name);
    let known = block::learned(&fam);
    let split = must_split(&name);
    let mut order = desync::strats(known.as_deref());
    let mut stagger = Duration::from_millis(if known.is_some() { 1500 } else { 700 });
    if !split {
        // DNS'i temiz site: önce TLS kaydı bölünerek, olmazsa olduğu gibi. "Olduğu gibi" önce denenmez: adına
        // bakılarak kesilen sitelerde DPI o adrese bir süre bütün bağlantıları keser.
        let first = match known.as_deref() {
            None | Some("plain") => "record",
            Some(k) => desync::STRATEGIES
                .iter()
                .find(|s| s.id == k)
                .map(|s| s.id)
                .unwrap_or("record"),
        };
        order.retain(|s| *s != first && *s != "plain");
        order.splice(0..0, [first, "plain"]);
        stagger = Duration::from_millis(600);
    }
    let hello = Arc::new(hello);
    let v4 = ips.first().is_some_and(|i| i.is_ipv4());
    let d = Arc::new(Dialer {
        ips,
        port,
        good: Mutex::new(None),
    });
    let (mut win, mut failed) = race_hello(d.clone(), hello.clone(), order.clone(), stagger).await;
    if win.is_none() && !d.reachable() && v4 {
        // IPv4 adresine hiç ulaşılamadı: IPv6 adresi varsa onu dene (engeller çoğu zaman yalnızca IPv4'te)
        let v6 = dns::lookup_ip6(&name).await;
        if !v6.is_empty() {
            let (w, f2) = race_hello(
                Arc::new(Dialer {
                    ips: v6,
                    port,
                    good: Mutex::new(None),
                }),
                hello.clone(),
                order,
                stagger,
            )
            .await;
            win = w;
            failed.extend(f2);
        }
    }
    if !split && failed.iter().any(|a| a.mode == "plain" && !a.dial) {
        block::mark_sni_blocked(&name); // DNS'i temiz ama adına bakılarak kesiliyor
    }
    let Some(mut a) = win else {
        block::forget(&fam);
        STATS.failures.fetch_add(1, Ordering::Relaxed);
        let why = fail_summary(&failed);
        log_query(
            &format!("{name}:{port}"),
            "TÜNEL",
            &format!("BAŞARISIZ: {why}"),
            t0.elapsed().as_millis() as i64,
        );
        note_voice(&name, false, "", &why);
        return;
    };
    if split || block::sni_blocked(&name) || (a.mode != "plain" && a.mode != "record") {
        block::note_learned(&fam, a.mode); // engelsiz sitelerin başarıları yöntem sırasını bozmasın
        block::touch_sni(&name);
    }
    STATS.tunnels.fetch_add(1, Ordering::Relaxed);
    crate::history::note_tunnel(&name);
    log_query(
        &format!("{name}:{port}"),
        "TÜNEL",
        strat_tr(a.mode),
        t0.elapsed().as_millis() as i64,
    );
    note_voice(&name, true, a.mode, "");
    let up = a.up.take().unwrap();
    if client.write_all(&a.first).await.is_err() {
        return;
    }
    pipe(client, up).await;
}

/// İki yönlü aktarım; bir yön bitince ikisi de kapanır. Geçen veri canlı hız göstergesi için sayılır.
async fn pipe(a: TcpStream, b: TcpStream) {
    let (ar, aw) = a.into_split();
    let (br, bw) = b.into_split();
    tokio::select! {
        _ = copy(br, aw, &TUN_IN) => {}
        _ = copy(ar, bw, &TUN_OUT) => {}
    }
}

async fn copy(
    mut r: tokio::net::tcp::OwnedReadHalf,
    mut w: tokio::net::tcp::OwnedWriteHalf,
    n: &AtomicI64,
) {
    let mut buf = vec![0u8; 16384];
    loop {
        match r.read(&mut buf).await {
            Ok(0) | Err(_) => return,
            Ok(k) => {
                n.fetch_add(k as i64, Ordering::Relaxed);
                if w.write_all(&buf[..k]).await.is_err() {
                    return;
                }
            }
        }
    }
}

/// İstemciden TLS kaydının tamamını oku (en fazla ~17 KB)
async fn read_hello(c: &mut TcpStream, mut buf: Vec<u8>) -> Option<Vec<u8>> {
    let mut tmp = vec![0u8; 17000];
    loop {
        if buf.len() >= 5 {
            if buf[0] != 0x16 {
                return Some(buf); // TLS değil
            }
            let need = 5 + u16::from_be_bytes([buf[3], buf[4]]) as usize;
            if buf.len() >= need || need >= 17000 {
                return Some(buf);
            }
        }
        match c.read(&mut tmp).await {
            Ok(0) | Err(_) => return if buf.is_empty() { None } else { Some(buf) },
            Ok(n) => buf.extend_from_slice(&tmp[..n]),
        }
    }
}

// ---------- HTTP başlığı okuma ----------
/// Başlık bitene kadar okur (en fazla 16 KB): (başlık + arkasından gelen baytlar, başlık uzunluğu)
async fn read_head(c: &mut TcpStream) -> Option<(Vec<u8>, usize)> {
    let mut buf = Vec::with_capacity(1024);
    let mut tmp = [0u8; 4096];
    loop {
        let n = c.read(&mut tmp).await.ok()?;
        if n == 0 {
            return None;
        }
        buf.extend_from_slice(&tmp[..n]);
        if let Some(i) = buf.windows(4).position(|w| w == b"\r\n\r\n") {
            return Some((buf, i + 4));
        }
        if buf.len() > 16384 {
            return None;
        }
    }
}

struct Head {
    method: String,
    target: String,
    headers: Vec<(String, String)>,
}

fn parse_head(b: &[u8]) -> Option<Head> {
    let mut hs = [httparse::EMPTY_HEADER; 64];
    let mut r = httparse::Request::new(&mut hs);
    r.parse(b).ok()?;
    Some(Head {
        method: r.method?.to_string(),
        target: r.path?.to_string(),
        headers: r
            .headers
            .iter()
            .map(|h| {
                (
                    h.name.to_string(),
                    String::from_utf8_lossy(h.value).into_owned(),
                )
            })
            .collect(),
    })
}

fn split_host_port(s: &str, def: u16) -> (String, u16) {
    if let Some(rest) = s.strip_prefix('[') {
        if let Some((h, p)) = rest.split_once(']') {
            return (
                h.to_string(),
                p.trim_start_matches(':').parse().unwrap_or(def),
            );
        }
    }
    match s.rsplit_once(':') {
        Some((h, p)) if !h.contains(':') => (h.to_string(), p.parse().unwrap_or(def)),
        _ => (s.to_string(), def),
    }
}

// ---------- Düz HTTP ----------
/// http:// isteğini iletir. Host başlığı DPI'dan gizlenir: başlık adı "hoSt" yazılır ve istek adın ortasından iki
/// TCP parçasına bölünür. Sunucu cevabı verince bağlantıyı kapatır (Connection: close).
async fn forward_http(mut c: TcpStream, buf: Vec<u8>, n: usize, h: Head) {
    BROWSER_CONNS.fetch_add(1, Ordering::Relaxed);
    let t0 = Instant::now();
    let (host, port, path) = if let Some(rest) = h.target.strip_prefix("http://") {
        let (auth, path) = match rest.find('/') {
            Some(i) => (&rest[..i], &rest[i..]),
            None => (rest, "/"),
        };
        let (host, port) = split_host_port(auth, 80);
        (host, port, path.to_string())
    } else if h.target.starts_with('/') {
        let hh = h
            .headers
            .iter()
            .find(|(k, _)| k.eq_ignore_ascii_case("host"))
            .map(|x| x.1.clone())
            .unwrap_or_default();
        let (host, port) = split_host_port(&hh, 80);
        (host, port, h.target.clone())
    } else {
        let _ = c
            .write_all(
                b"HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\nConnection: close\r\n\r\n",
            )
            .await;
        return;
    };
    let host = host.to_lowercase();
    let all = proxy_targets(dns::lookup_ips(&host).await);
    let ips = public_targets(all.clone());
    if host.is_empty() || ips.is_empty() {
        let _ = c
            .write_all(
                b"HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n",
            )
            .await;
        return;
    }
    let Ok(mut up) = connect_any(ips, port).await else {
        let _ = c
            .write_all(
                b"HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n",
            )
            .await;
        return;
    };
    let host_value = if port == 80 {
        host.clone()
    } else {
        format!("{host}:{port}")
    };
    let mut head = format!("{} {} HTTP/1.1\r\nhoSt: {}\r\n", h.method, path, host_value);
    let split_at = head.len() - 2 - host_value.len() / 2 - (host_value.len() % 2);
    for (k, v) in &h.headers {
        let lk = k.to_ascii_lowercase();
        if matches!(
            lk.as_str(),
            "host" | "proxy-connection" | "proxy-authorization" | "connection" | "keep-alive"
        ) {
            continue;
        }
        head.push_str(&format!("{k}: {v}\r\n"));
    }
    head.push_str("Connection: close\r\n\r\n");
    let mut out = head.into_bytes();
    out.extend_from_slice(&buf[n..]);
    let delay = crate::DELAY_MS.load(Ordering::Relaxed);
    let split_at = split_at.clamp(1, out.len() - 1);
    if up.write_all(&out[..split_at]).await.is_err() {
        return;
    }
    tokio::time::sleep(Duration::from_millis(delay)).await;
    if up.write_all(&out[split_at..]).await.is_err() {
        return;
    }
    log_query(&host, "HTTP", "geçti", t0.elapsed().as_millis() as i64);
    pipe(c, up).await;
}

// ---------- CONNECT proxy ----------
/// Proxy'den gelen sitenin adresleri: engelsiz sitelerde sağlayıcının verdiği yakın (CDN) sunucu, engellilerde
/// güvenli DNS'in adresi.
async fn connect_ips(host: &str) -> Vec<IpAddr> {
    if let Ok(ip) = host.parse::<IpAddr>() {
        return vec![ip];
    }
    if block::WEB_ON.load(Ordering::Relaxed) && !is_local_name(host) {
        block::classify(host).await;
        if let Some(ips) = block::isp_ips(host) {
            return ips;
        }
    }
    dns::lookup_ips(host).await
}

async fn handle_connect(mut c: TcpStream) {
    let t0 = Instant::now();
    let Ok(Some((buf, n))) = tokio::time::timeout(Duration::from_secs(15), read_head(&mut c)).await
    else {
        return;
    };
    let Some(h) = parse_head(&buf[..n]) else {
        return;
    };
    if h.method != "CONNECT" {
        forward_http(c, buf, n, h).await;
        return;
    }
    let (host, port) = split_host_port(&h.target, 443);
    let port = if port == 0 { 443 } else { port };
    let host = host.to_lowercase();
    let mut ips = connect_ips(&host).await;
    if ips.is_empty() {
        ips = dns::lookup_ip6(&host).await;
    }
    if !ips.is_empty() {
        ips = proxy_targets(ips);
        if ips.is_empty() {
            log_query(
                &format!("{host}:{port}"),
                "TÜNEL",
                "REDDEDİLDİ: bu bilgisayarın kendi adresine yönlendiriyor",
                t0.elapsed().as_millis() as i64,
            );
            let _ = c.write_all(b"HTTP/1.1 403 Forbidden\r\n\r\n").await;
            return;
        }
    }
    BROWSER_CONNS.fetch_add(1, Ordering::Relaxed);
    if ips.is_empty() {
        log_query(
            &format!("{host}:{port}"),
            "TÜNEL",
            "BAŞARISIZ: ad çözülemedi (güvenli DNS)",
            t0.elapsed().as_millis() as i64,
        );
        let _ = c.write_all(b"HTTP/1.1 502 Bad Gateway\r\n\r\n").await;
        return;
    }
    if c.write_all(b"HTTP/1.1 200 Connection Established\r\n\r\n")
        .await
        .is_err()
    {
        return;
    }
    let Ok(Some(first)) = tokio::time::timeout(
        Duration::from_secs(15),
        read_hello(&mut c, buf[n..].to_vec()),
    )
    .await
    else {
        return;
    };
    if is_tls(&first) {
        let name = sni_info(&first).map(|x| x.0).unwrap_or(host);
        open_tunnel(c, name, port, first, ips).await;
        return;
    }
    let ips = public_targets(ips); // şifresiz trafik (ör. ws://) ev ağına gitmez
    if ips.is_empty() {
        log_query(
            &format!("{host}:{port}"),
            "TÜNEL",
            "REDDEDİLDİ: şifresiz bağlantı ev ağındaki bir adrese yönlendiriyor",
            t0.elapsed().as_millis() as i64,
        );
        return;
    }
    let Ok(mut up) = connect_any(ips, port).await else {
        return;
    };
    if up.write_all(&first).await.is_err() {
        return;
    }
    STATS.tunnels.fetch_add(1, Ordering::Relaxed);
    crate::history::note_tunnel(&host);
    log_query(
        &format!("{host}:{port}"),
        "TÜNEL",
        "geçti",
        t0.elapsed().as_millis() as i64,
    );
    pipe(c, up).await;
}

// ---------- Dinleyiciler ----------
type Slot = Mutex<Option<tokio::task::JoinHandle<()>>>;
static PROXY: Slot = Mutex::new(None);
static SNI: Slot = Mutex::new(None);
static HTTP80: Slot = Mutex::new(None);

async fn listen<F, Fut>(
    slot: &'static Slot,
    port: u16,
    what: &str,
    handler: F,
) -> Result<(), String>
where
    F: Fn(TcpStream) -> Fut + Send + 'static,
    Fut: std::future::Future<Output = ()> + Send + 'static,
{
    if slot.lock().unwrap().is_some() {
        return Ok(());
    }
    let ln = TcpListener::bind(SocketAddr::from(([127, 0, 0, 1], port)))
        .await
        .map_err(|e| crate::port_err(what, port, &e))?;
    let h = tokio::spawn(async move {
        loop {
            if let Ok((c, _)) = ln.accept().await {
                tokio::spawn(handler(c));
            }
        }
    });
    *slot.lock().unwrap() = Some(h);
    Ok(())
}

fn unlisten(slot: &'static Slot) {
    if let Some(h) = slot.lock().unwrap().take() {
        h.abort();
    }
}

pub async fn start_proxy() -> Result<(), String> {
    listen(
        &PROXY,
        crate::PORTS.proxy.load(Ordering::Relaxed),
        "DPI proxy",
        handle_connect,
    )
    .await
}

pub async fn start_sni() -> bool {
    let port = crate::PORTS.tls.load(Ordering::Relaxed);
    match listen(&SNI, port, "Yönlendirme", handle_sni).await {
        Ok(()) => {
            dns::OVERRIDE_ON.store(true, Ordering::Relaxed);
            crate::applog!("[OK] Uygulama yönlendirmesi açık: 127.0.0.1:{port}");
            true
        }
        Err(e) => {
            crate::applog!("[!] {e}. Uygulama yönlendirmesi kapalı.");
            false
        }
    }
}

pub fn stop_sni() {
    dns::OVERRIDE_ON.store(false, Ordering::Relaxed);
    unlisten(&SNI);
}

pub async fn start_http80() -> bool {
    let port = crate::PORTS.http.load(Ordering::Relaxed);
    match listen(&HTTP80, port, "HTTP", handle_http80).await {
        Ok(()) => true,
        Err(e) => {
            crate::applog!(
                "[!] {e}. Engelli sitelerin http:// adresleri açılmayabilir (https:// çalışır)."
            );
            false
        }
    }
}

pub fn stop_http80() {
    unlisten(&HTTP80);
}

async fn handle_sni(mut c: TcpStream) {
    let t0 = Instant::now();
    let Ok(Some(buf)) =
        tokio::time::timeout(Duration::from_secs(15), read_hello(&mut c, Vec::new())).await
    else {
        return;
    };
    if !is_tls(&buf) {
        return;
    }
    let Some((name, _)) = sni_info(&buf) else {
        return;
    };
    if !is_overridden(&name) {
        return; // listede olmayan ad: kapat
    }
    let mut ips = dns::lookup_ips(&name).await;
    if ips.is_empty() {
        ips = dns::lookup_ip6(&name).await;
    }
    let ips = proxy_targets(ips); // kendine dönen (127.x) adres: döngü olmasın
    if ips.is_empty() {
        STATS.failures.fetch_add(1, Ordering::Relaxed);
        log_query(
            &format!("{name}:443"),
            "TÜNEL",
            "BAŞARISIZ: ad çözülemedi",
            t0.elapsed().as_millis() as i64,
        );
        note_voice(&name, false, "", "ad çözülemedi");
        return;
    }
    open_tunnel(c, name, 443, buf, ips).await;
}

async fn handle_http80(mut c: TcpStream) {
    let Ok(Some((buf, n))) = tokio::time::timeout(Duration::from_secs(15), read_head(&mut c)).await
    else {
        return;
    };
    let Some(h) = parse_head(&buf[..n]) else {
        return;
    };
    let host = h
        .headers
        .iter()
        .find(|(k, _)| k.eq_ignore_ascii_case("host"))
        .map(|x| split_host_port(&x.1, 80).0.to_lowercase())
        .unwrap_or_default();
    if !is_overridden(&host) {
        return; // yalnızca yönlendirilen adlar
    }
    forward_http(c, buf, n, h).await;
}

/// Öğrenilen yöntemlerin sayısı (arayüz için)
pub fn learned_count() -> usize {
    block::LEARNED.lock().unwrap().len()
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn hostport() {
        assert_eq!(split_host_port("a.com:8443", 443), ("a.com".into(), 8443));
        assert_eq!(split_host_port("a.com", 443), ("a.com".into(), 443));
        assert_eq!(split_host_port("[::1]:80", 443), ("::1".into(), 80));
    }
    #[test]
    fn overrides() {
        assert!(is_overridden("cdn.discordapp.com"));
        assert!(!is_overridden("x.discord.media"));
        assert!(must_split("discord.com"));
        assert!(!must_split("example.com"));
    }
}
