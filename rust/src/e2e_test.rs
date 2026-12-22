//! Uçtan uca deneme (yerel sahte sunucularla): DNS sunucusu + son çare katı, önbellek, CONNECT proxy + DPI aşma
//! yöntemleri, düz HTTP iletimi (Host başlığı gizlenir).
use crate::*;
use std::net::SocketAddr;
use std::sync::atomic::Ordering;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, TcpStream, UdpSocket};

fn free_port() -> u16 {
    std::net::TcpListener::bind("127.0.0.1:0")
        .unwrap()
        .local_addr()
        .unwrap()
        .port()
}

/// Sahte "sağlayıcı DNS'i": her A sorusuna 127.0.0.1 döner
async fn fake_isp() -> SocketAddr {
    let s = UdpSocket::bind("127.0.0.1:0").await.unwrap();
    let a = s.local_addr().unwrap();
    tokio::spawn(async move {
        let mut b = [0u8; 1500];
        loop {
            let (n, from) = s.recv_from(&mut b).await.unwrap();
            let q = dnswire::parse_question(&b[..n]).unwrap();
            let out = dnswire::ip_answer(&b[..n], &q, &["127.0.0.1".parse().unwrap()], 300);
            s.send_to(&out, from).await.unwrap();
        }
    });
    a
}

/// Sahte TLS sunucusu: ClientHello'nun tamamı gelince (kayıtlar birleştirilerek) SNI'ı okur, ServerHello benzeri
/// bir cevap ve ardından gelen her şeyi geri yollar. "plain" gönderilen (bölünmemiş) hello'yu reddeder: DPI gibi.
async fn fake_tls(block_plain: bool) -> u16 {
    let ln = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let port = ln.local_addr().unwrap().port();
    tokio::spawn(async move {
        loop {
            let (mut c, _) = ln.accept().await.unwrap();
            tokio::spawn(async move {
                let mut got = Vec::new();
                let mut reads = 0;
                let mut b = [0u8; 4096];
                // tek kayıt ve tek okumada gelirse "bölünmemiş" sayılır
                loop {
                    let n = c.read(&mut b).await.unwrap_or(0);
                    if n == 0 {
                        return;
                    }
                    reads += 1;
                    got.extend_from_slice(&b[..n]);
                    // kayıtları birleştir
                    let mut body = Vec::new();
                    let mut o = 0;
                    let mut records = 0;
                    while o + 5 <= got.len() {
                        let l = u16::from_be_bytes([got[o + 3], got[o + 4]]) as usize;
                        if o + 5 + l > got.len() {
                            break;
                        }
                        body.extend_from_slice(&got[o + 5..o + 5 + l]);
                        o += 5 + l;
                        records += 1;
                    }
                    let mut whole = vec![0x16, 3, 1];
                    whole.extend_from_slice(&(body.len() as u16).to_be_bytes());
                    whole.extend_from_slice(&body);
                    if o == got.len() && desync::sni_info(&whole).is_some() {
                        if block_plain && reads == 1 && records == 1 {
                            return; // DPI: adı gördü, bağlantıyı düşürdü
                        }
                        break;
                    }
                }
                let _ = c.write_all(&[0x16, 3, 3, 0, 2, 2, 0]).await;
                let mut b = [0u8; 1024];
                while let Ok(n) = c.read(&mut b).await {
                    if n == 0 || c.write_all(&b[..n]).await.is_err() {
                        break;
                    }
                }
            });
        }
    });
    port
}

/// Sahte http sunucusu: isteği olduğu gibi cevabın gövdesinde geri yollar
async fn fake_http() -> u16 {
    let ln = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let port = ln.local_addr().unwrap().port();
    tokio::spawn(async move {
        loop {
            let (mut c, _) = ln.accept().await.unwrap();
            tokio::spawn(async move {
                let mut got = Vec::new();
                let mut b = [0u8; 4096];
                while !got.windows(4).any(|w| w == b"\r\n\r\n") {
                    let n = c.read(&mut b).await.unwrap_or(0);
                    if n == 0 {
                        return;
                    }
                    got.extend_from_slice(&b[..n]);
                }
                let resp = format!(
                    "HTTP/1.1 200 OK\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                    got.len()
                );
                let _ = c.write_all(resp.as_bytes()).await;
                let _ = c.write_all(&got).await;
            });
        }
    });
    port
}

async fn dns_ask(port: u16, name: &str) -> Vec<u8> {
    let s = UdpSocket::bind("127.0.0.1:0").await.unwrap();
    s.send_to(&dnswire::build_query(name, 1), ("127.0.0.1", port))
        .await
        .unwrap();
    let mut b = [0u8; 1500];
    let (n, _) = tokio::time::timeout(std::time::Duration::from_secs(10), s.recv_from(&mut b))
        .await
        .unwrap()
        .unwrap();
    b[..n].to_vec()
}

#[tokio::test(flavor = "multi_thread", worker_threads = 2)]
async fn end_to_end() {
    config::init();
    tunnel::ALLOW_LOOPBACK.store(true, Ordering::Relaxed);
    upstream::TIER_TIMEOUT_MS.store(200, Ordering::Relaxed); // şifreli katlara ulaşılamaz: hızlıca son çareye geç
    HELLO_TIMEOUT_MS.store(800, Ordering::Relaxed);

    // DNS: şifreli sunuculara ulaşılamıyor, son çare (sağlayıcının DNS'i) cevap veriyor
    let isp = fake_isp().await;
    // sahte sağlayıcı 53 dışında bir portta: son çare katı doğrudan çağrılır
    let q = dnswire::build_query("example.com", 1);
    let b = upstream::udp_exchange(isp, &q, std::time::Duration::from_secs(2))
        .await
        .unwrap();
    assert_eq!(
        dnswire::parse_addrs(&b, 1),
        vec!["127.0.0.1".parse::<std::net::IpAddr>().unwrap()]
    );

    let dport = free_port();
    dns::start(dport).await.unwrap();
    let before = dns::STATS.total.load(Ordering::Relaxed);
    let a = dns_ask(dport, "localdns-test.invalid").await;
    assert_eq!(a[0..2], [0x12, 0x34]);
    assert!(dns::STATS.total.load(Ordering::Relaxed) > before);

    // DNS yönlendirmesi: Discord adı 127.0.0.1'e, öz-denetim adı 127.0.0.2'ye
    dns::OVERRIDE_ON.store(true, Ordering::Relaxed);
    let a = dns_ask(dport, "cdn.discordapp.com").await;
    assert_eq!(
        dnswire::parse_addrs(&a, 1),
        vec!["127.0.0.1".parse::<std::net::IpAddr>().unwrap()]
    );
    let n = sys::new_check_name();
    let a = dns_ask(dport, &n).await;
    assert_eq!(
        dnswire::parse_addrs(&a, 1),
        vec!["127.0.0.2".parse::<std::net::IpAddr>().unwrap()]
    );
    dns::OVERRIDE_ON.store(false, Ordering::Relaxed);

    // CONNECT proxy + DPI aşma: sunucu bölünmemiş hello'yu reddediyor; bölünmüş olan geçiyor
    let pport = free_port();
    PORTS.proxy.store(pport, Ordering::Relaxed);
    tunnel::start_proxy().await.unwrap();
    for (block_plain, name) in [
        (true, "discord.com"),
        (true, "ornek-engelli.com"),
        (false, "example.org"),
    ] {
        let tport = fake_tls(block_plain).await;
        let mut c = TcpStream::connect(("127.0.0.1", pport)).await.unwrap();
        c.write_all(
            format!("CONNECT 127.0.0.1:{tport} HTTP/1.1\r\nHost: 127.0.0.1:{tport}\r\n\r\n")
                .as_bytes(),
        )
        .await
        .unwrap();
        let mut b = [0u8; 256];
        let n = c.read(&mut b).await.unwrap();
        assert!(
            b[..n].starts_with(b"HTTP/1.1 200"),
            "{}",
            String::from_utf8_lossy(&b[..n])
        );
        c.write_all(&desync::tests::hello(name)).await.unwrap();
        let n = tokio::time::timeout(std::time::Duration::from_secs(10), c.read(&mut b))
            .await
            .unwrap()
            .unwrap();
        assert_eq!(b[0], 0x16, "{name}: ServerHello gelmedi");
        assert!(n >= 1);
        // tünel kuruldu: veri iki yönde akıyor
        c.write_all(b"merhaba").await.unwrap();
        let mut got = Vec::new();
        while got.len() < 7 {
            let n = c.read(&mut b).await.unwrap();
            if n == 0 {
                break;
            }
            got.extend_from_slice(&b[..n]);
        }
        assert!(got.ends_with(b"merhaba"), "{name}");
    }
    // engelsiz sitenin "TLS kaydı bölündü" başarısı öğrenilmez (Discord'un ve engelli sitelerin sırasını bozmasın)
    assert!(block::learned("example.org").is_none());
    assert!(block::learned("discord.com").is_some());
    assert!(tunnel::TUN_IN.load(Ordering::Relaxed) > 0);

    // Düz HTTP: Host başlığı "hoSt" yazılır, istek iletilir
    let hport = fake_http().await;
    let mut c = TcpStream::connect(("127.0.0.1", pport)).await.unwrap();
    c.write_all(format!("GET http://127.0.0.1:{hport}/yol?x=1 HTTP/1.1\r\nHost: 127.0.0.1:{hport}\r\nProxy-Connection: keep-alive\r\nUser-Agent: deneme\r\n\r\n").as_bytes())
        .await
        .unwrap();
    let mut resp = Vec::new();
    let _ = tokio::time::timeout(std::time::Duration::from_secs(5), c.read_to_end(&mut resp)).await;
    let s = String::from_utf8_lossy(&resp);
    assert!(s.starts_with("HTTP/1.1 200"), "{s}");
    assert!(
        s.contains("GET /yol?x=1 HTTP/1.1\r\nhoSt: 127.0.0.1:"),
        "{s}"
    );
    assert!(!s.contains("Proxy-Connection"), "{s}");
    assert!(s.contains("User-Agent: deneme"), "{s}");

    // proxy betiği
    assert!(tunnel::pac().contains(&format!("PROXY 127.0.0.1:{pport}; DIRECT")));
    dns::stop();
}
