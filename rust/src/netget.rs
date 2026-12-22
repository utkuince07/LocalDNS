//! Küçük HTTPS istemcisi (listeler ve güncellemeler için): adlar LocalDNS'in güvenli DNS'inden çözülür, sistem
//! proxy'si kullanılmaz. HTTP/1.1, Content-Length ya da chunked gövde, en çok 5 yönlendirme.
use std::time::Duration;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpStream;

pub struct Resp {
    pub status: u16,
    pub body: Vec<u8>,
}

fn split_url(url: &str) -> Result<(String, u16, String), String> {
    let rest = url
        .strip_prefix("https://")
        .ok_or("yalnızca https adresleri")?;
    let (hp, path) = match rest.find('/') {
        Some(i) => (&rest[..i], rest[i..].to_string()),
        None => (rest, "/".to_string()),
    };
    let (host, port) = match hp.rsplit_once(':') {
        Some((h, p)) if !h.contains(']') || h.ends_with(']') => {
            (h.to_string(), p.parse().map_err(|_| "port hatalı")?)
        }
        _ => (hp.to_string(), 443),
    };
    Ok((host.trim_matches(['[', ']']).to_lowercase(), port, path))
}

/// chunked gövdeyi çöz
fn dechunk(mut b: &[u8]) -> Result<Vec<u8>, String> {
    let mut out = Vec::with_capacity(b.len());
    loop {
        let i = b
            .windows(2)
            .position(|w| w == b"\r\n")
            .ok_or("chunk bozuk")?;
        let line = std::str::from_utf8(&b[..i]).map_err(|_| "chunk bozuk")?;
        let n = usize::from_str_radix(line.split(';').next().unwrap_or("").trim(), 16)
            .map_err(|_| "chunk bozuk")?;
        b = &b[i + 2..];
        if n == 0 {
            return Ok(out);
        }
        if b.len() < n + 2 {
            return Err("chunk eksik".into());
        }
        out.extend_from_slice(&b[..n]);
        b = &b[n + 2..];
    }
}

async fn once(url: &str, max: usize, ua: &str) -> Result<(u16, Option<String>, Vec<u8>), String> {
    let (host, port, path) = split_url(url)?;
    let ips = crate::dns::lookup_ips(&host).await;
    let ips: Vec<_> = ips.into_iter().filter(crate::util::public_target).collect();
    if ips.is_empty() {
        return Err(format!("{host} çözülemedi"));
    }
    let mut tcp = None;
    let mut last = String::new();
    for ip in ips.iter().take(4) {
        match tokio::time::timeout(Duration::from_secs(8), TcpStream::connect((*ip, port))).await {
            Ok(Ok(c)) => {
                tcp = Some(c);
                break;
            }
            Ok(Err(e)) => last = e.to_string(),
            Err(_) => last = "zaman aşımı".into(),
        }
    }
    let tcp = tcp.ok_or(last)?;
    let tls = tokio_rustls::TlsConnector::from(crate::upstream::std_tls(&[b"http/1.1"]));
    let name = rustls::pki_types::ServerName::try_from(host.clone()).map_err(|e| e.to_string())?;
    let mut s = tokio::time::timeout(Duration::from_secs(15), tls.connect(name, tcp))
        .await
        .map_err(|_| "TLS zaman aşımı")?
        .map_err(|e| e.to_string())?;
    let req = format!("GET {path} HTTP/1.1\r\nHost: {host}\r\nUser-Agent: {ua}\r\nAccept: */*\r\nAccept-Encoding: identity\r\nConnection: close\r\n\r\n");
    s.write_all(req.as_bytes())
        .await
        .map_err(|e| e.to_string())?;
    let mut buf = Vec::with_capacity(64 * 1024);
    let mut tmp = vec![0u8; 64 * 1024];
    let mut head_end = None;
    let mut want: Option<usize> = None;
    loop {
        let n = match s.read(&mut tmp).await {
            Ok(n) => n,
            // bazı sunucular TLS close_notify göndermeden kapatır
            Err(e) if e.kind() == std::io::ErrorKind::UnexpectedEof => 0,
            Err(e) => return Err(e.to_string()),
        };
        if n == 0 {
            break;
        }
        buf.extend_from_slice(&tmp[..n]);
        if head_end.is_none() {
            if let Some(i) = buf.windows(4).position(|w| w == b"\r\n\r\n") {
                head_end = Some(i + 4);
                let head = String::from_utf8_lossy(&buf[..i]).to_lowercase();
                if let Some(l) = head.lines().find_map(|l| l.strip_prefix("content-length:")) {
                    let l: usize = l.trim().parse().unwrap_or(0);
                    if l > max {
                        return Err("dosya çok büyük".into());
                    }
                    want = Some(l);
                    buf.reserve(l);
                }
            }
        }
        if let (Some(h), Some(w)) = (head_end, want) {
            if buf.len() >= h + w {
                break;
            }
        }
        if buf.len() > max + 64 * 1024 {
            return Err("dosya çok büyük".into());
        }
    }
    let h = head_end.ok_or("cevap eksik")?;
    let head = String::from_utf8_lossy(&buf[..h]).into_owned();
    let status: u16 = head
        .split_whitespace()
        .nth(1)
        .and_then(|s| s.parse().ok())
        .ok_or("cevap bozuk")?;
    let low = head.to_lowercase();
    let location = head
        .lines()
        .find(|l| l.to_lowercase().starts_with("location:"))
        .map(|l| l[9..].trim().to_string());
    let mut body = buf.split_off(h);
    if low.contains("transfer-encoding: chunked") {
        body = dechunk(&body)?;
    } else if let Some(w) = want {
        if body.len() < w {
            return Err("indirme yarıda kaldı".into());
        }
        body.truncate(w);
    }
    Ok((status, location, body))
}

pub async fn get(url: &str, max: usize) -> Result<Resp, String> {
    let mut url = url.to_string();
    for _ in 0..5 {
        let (status, loc, body) =
            tokio::time::timeout(Duration::from_secs(120), once(&url, max, "LocalDNS"))
                .await
                .map_err(|_| "zaman aşımı".to_string())??;
        if (300..400).contains(&status) {
            if let Some(l) = loc {
                url = if l.starts_with("https://") {
                    l
                } else if l.starts_with('/') {
                    let (h, p, _) = split_url(&url)?;
                    format!("https://{h}:{p}{l}")
                } else {
                    return Err("yönlendirme desteklenmiyor".into());
                };
                continue;
            }
        }
        return Ok(Resp { status, body });
    }
    Err("çok fazla yönlendirme".into())
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn url_and_chunks() {
        assert_eq!(
            split_url("https://Raw.Example.com/a/b.txt").unwrap(),
            ("raw.example.com".into(), 443, "/a/b.txt".into())
        );
        assert_eq!(
            split_url("https://x.com:8443").unwrap(),
            ("x.com".into(), 8443, "/".into())
        );
        assert!(split_url("http://x.com/").is_err());
        assert_eq!(
            dechunk(b"4\r\nabcd\r\n3;x=1\r\nefg\r\n0\r\n\r\n").unwrap(),
            b"abcdefg"
        );
    }
}
