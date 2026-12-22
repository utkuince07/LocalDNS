//! 127.0.0.1:8053: tarayıcının proxy betiği (/proxy.pac) ve ikinci kez açılan LocalDNS'in "pencereyi göster"
//! isteği (/show). Başka bir şey sunulmaz; Host başlığı yalnızca 127.0.0.1 / localhost olabilir (DNS rebinding).
use std::sync::atomic::{AtomicBool, Ordering};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, TcpStream};

pub static SHOW_REQ: AtomicBool = AtomicBool::new(false);
/// pencere yok (açılışta başlatılan arka plan kopyası): pencere açılınca bu kopya ona yerini bırakır
pub static HEADLESS: AtomicBool = AtomicBool::new(false);
pub static QUIT: tokio::sync::Notify = tokio::sync::Notify::const_new();

/// Dinlemeye başlar. Port doluysa (LocalDNS zaten açık) false.
pub async fn start(port: u16) -> bool {
    let Ok(ln) = TcpListener::bind(("127.0.0.1", port)).await else {
        return false;
    };
    tokio::spawn(async move {
        loop {
            if let Ok((c, _)) = ln.accept().await {
                tokio::spawn(serve(c));
            }
        }
    });
    true
}

async fn serve(mut c: TcpStream) {
    let mut buf = [0u8; 2048];
    let Ok(Ok(n)) = tokio::time::timeout(std::time::Duration::from_secs(5), c.read(&mut buf)).await
    else {
        return;
    };
    let mut hs = [httparse::EMPTY_HEADER; 32];
    let mut r = httparse::Request::new(&mut hs);
    if r.parse(&buf[..n]).is_err() {
        return;
    }
    let host = r
        .headers
        .iter()
        .find(|h| h.name.eq_ignore_ascii_case("host"))
        .map(|h| String::from_utf8_lossy(h.value).to_lowercase())
        .unwrap_or_default();
    let host_ok = host.starts_with("127.0.0.1:")
        || host.starts_with("localhost:")
        || host == "127.0.0.1"
        || host == "localhost";
    let path = r.path.unwrap_or("");
    let (status, ctype, body) = if !host_ok {
        ("403 Forbidden", "text/plain", String::new())
    } else if r.method == Some("GET") && (path == "/proxy.pac" || path.starts_with("/proxy.pac?")) {
        crate::tunnel::PAC_FETCHES.fetch_add(1, Ordering::Relaxed);
        (
            "200 OK",
            "application/x-ns-proxy-autoconfig",
            crate::tunnel::pac(),
        )
    } else if r.method == Some("POST") && path == "/show" && HEADLESS.load(Ordering::Relaxed) {
        let on = crate::engine::snapshot().state == crate::engine::State::On;
        (
            "409 Conflict",
            "text/plain",
            if on { "on" } else { "off" }.into(),
        )
    } else if r.method == Some("POST") && path == "/show" {
        SHOW_REQ.store(true, Ordering::Relaxed);
        ("200 OK", "text/plain", "ok".into())
    } else if r.method == Some("POST") && path == "/handover" && HEADLESS.load(Ordering::Relaxed) {
        crate::applog!("[i] Pencere açıldı: arka plandaki LocalDNS ona yerini bırakıyor.");
        QUIT.notify_one();
        ("200 OK", "text/plain", "ok".into())
    } else {
        ("404 Not Found", "text/plain", String::new())
    };
    let head = format!("HTTP/1.1 {status}\r\nContent-Type: {ctype}\r\nContent-Length: {}\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n", body.len());
    let _ = c.write_all(head.as_bytes()).await;
    let _ = c.write_all(body.as_bytes()).await;
}

#[derive(Debug, PartialEq)]
pub enum Other {
    /// başka bir program ya da cevap yok
    None,
    /// açık olan LocalDNS penceresini öne getirdi
    Shown,
    /// açık olan LocalDNS penceresiz çalışıyor (bağlı mı)
    Headless(bool),
}

fn post(port: u16, path: &str) -> Option<String> {
    use std::io::{Read, Write};
    let mut s = std::net::TcpStream::connect_timeout(
        &([127, 0, 0, 1], port).into(),
        std::time::Duration::from_secs(2),
    )
    .ok()?;
    let _ = s.set_read_timeout(Some(std::time::Duration::from_secs(2)));
    write!(s, "POST {path} HTTP/1.1\r\nHost: 127.0.0.1:{port}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n").ok()?;
    let mut b = Vec::new();
    let _ = s.read_to_end(&mut b);
    Some(String::from_utf8_lossy(&b).into_owned())
}

/// Açık olan LocalDNS'e pencereyi öne getirmesini söyler
pub fn ask_show(port: u16) -> Other {
    match post(port, "/show") {
        Some(r) if r.starts_with("HTTP/1.1 200") => Other::Shown,
        Some(r) if r.starts_with("HTTP/1.1 409") => Other::Headless(r.ends_with("on")),
        _ => Other::None,
    }
}

/// penceresiz kopyadan kapanmasını ister
pub fn ask_handover(port: u16) -> bool {
    post(port, "/handover").is_some_and(|r| r.starts_with("HTTP/1.1 200"))
}
