//! 127.0.0.1:8053: tarayıcının proxy betiği (/proxy.pac) ve ikinci kez açılan LocalDNS'in "pencereyi göster"
//! isteği (/show). Başka bir şey sunulmaz; Host başlığı yalnızca 127.0.0.1 / localhost olabilir (DNS rebinding).
use std::sync::atomic::{AtomicBool, Ordering};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, TcpStream};

pub static SHOW_REQ: AtomicBool = AtomicBool::new(false);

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
    } else if r.method == Some("POST") && path == "/show" {
        SHOW_REQ.store(true, Ordering::Relaxed);
        ("200 OK", "text/plain", "ok".into())
    } else {
        ("404 Not Found", "text/plain", String::new())
    };
    let head = format!("HTTP/1.1 {status}\r\nContent-Type: {ctype}\r\nContent-Length: {}\r\nCache-Control: no-store\r\nConnection: close\r\n\r\n", body.len());
    let _ = c.write_all(head.as_bytes()).await;
    let _ = c.write_all(body.as_bytes()).await;
}

/// Açık olan LocalDNS'e pencereyi öne getirmesini söyler
pub fn ask_show(port: u16) -> bool {
    use std::io::{Read, Write};
    let Ok(mut s) = std::net::TcpStream::connect_timeout(
        &([127, 0, 0, 1], port).into(),
        std::time::Duration::from_secs(2),
    ) else {
        return false;
    };
    let _ = s.set_read_timeout(Some(std::time::Duration::from_secs(2)));
    let _ = write!(s, "POST /show HTTP/1.1\r\nHost: 127.0.0.1:{port}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n");
    let mut b = [0u8; 64];
    matches!(s.read(&mut b), Ok(n) if n > 12 && b.starts_with(b"HTTP/1.1 200"))
}
