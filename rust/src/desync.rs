//! DPI aşma yöntemleri (Go sürümündeki desync.go): TLS ClientHello sitenin adı (SNI) filtre tarafından
//! okunamayacak biçimde gönderilir. TLS çözülmez; sunucu mesajın tamamını alır.
use std::io;
use std::sync::atomic::Ordering;
use std::time::Duration;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpStream;

pub struct Segment {
    pub b: Vec<u8>,
    pub lazy: bool, // TTL=1 ile gönder (sıra bozma)
    pub oob: bool,  // acil veri olarak gönder; son bayt fazladandır, sunucuya ulaşmaz
}

fn seg(b: &[u8]) -> Segment {
    Segment {
        b: b.to_vec(),
        lazy: false,
        oob: false,
    }
}

const OOB_BYTE: u8 = b'a';

pub struct Strategy {
    pub id: &'static str,
    pub tr: &'static str,
    plan: fn(&[u8]) -> Vec<Segment>,
}

pub const STRATEGIES: &[Strategy] = &[
    Strategy {
        id: "record",
        tr: "TLS kaydı bölündü",
        plan: plan_record,
    },
    Strategy {
        id: "tcp",
        tr: "TCP bölündü",
        plan: plan_tcp,
    },
    Strategy {
        id: "disorder",
        tr: "sıra bozuldu",
        plan: plan_disorder,
    },
    Strategy {
        id: "sni",
        tr: "SNI bayt bayt bölündü",
        plan: plan_sni,
    },
    Strategy {
        id: "recsni",
        tr: "TLS kaydı + SNI bayt bayt",
        plan: plan_record_sni,
    },
    Strategy {
        id: "oob",
        tr: "acil veri (ilk bayt)",
        plan: plan_oob,
    },
    Strategy {
        id: "oobsni",
        tr: "acil veri (ad içinde)",
        plan: plan_oob_sni,
    },
    Strategy {
        id: "plain",
        tr: "bölünmeden",
        plan: |b| vec![seg(b)],
    },
];

pub fn strat_tr(id: &str) -> &'static str {
    STRATEGIES
        .iter()
        .find(|s| s.id == id)
        .map(|s| s.tr)
        .unwrap_or("")
}

/// Denenecek yöntem sırası: bu sitede çalışan yöntem önce, sonra en çok işe yarayanlar
pub fn strats(known: Option<&str>) -> Vec<&'static str> {
    let mut base: Vec<&'static str> = STRATEGIES.iter().map(|s| s.id).collect();
    let wins = crate::block::STRAT_WINS.lock().unwrap().clone();
    base.sort_by_key(|s| std::cmp::Reverse(wins.get(*s).copied().unwrap_or(0)));
    if let Some(k) = known.and_then(|k| STRATEGIES.iter().find(|s| s.id == k)) {
        base.retain(|s| *s != k.id);
        base.insert(0, k.id);
    }
    base
}

// ---------- ClientHello ----------
/// ClientHello içinde adın başladığı yer ve uzunluğu
pub fn sni_pos(b: &[u8]) -> Option<(usize, usize)> {
    let g16 = |o: usize| -> Option<usize> {
        Some(u16::from_be_bytes([*b.get(o)?, *b.get(o + 1)?]) as usize)
    };
    let mut o = 5 + 4 + 2 + 32;
    o += 1 + *b.get(o)? as usize; // oturum kimliği
    o += 2 + g16(o)?; // şifre takımları
    o += 1 + *b.get(o)? as usize; // sıkıştırma
    let end = o + 2 + g16(o)?; // uzantılar
    o += 2;
    while o + 4 <= end {
        let (typ, l) = (g16(o)?, g16(o + 2)?);
        if typ == 0 {
            let n = g16(o + 7)?;
            if n == 0 || o + 9 + n > b.len() {
                return None;
            }
            return Some((o + 9, n));
        }
        o += 4 + l;
    }
    None
}

/// SNI adı ve adın ortasının konumu
pub fn sni_info(b: &[u8]) -> Option<(String, usize)> {
    let (s, n) = sni_pos(b)?;
    Some((
        String::from_utf8_lossy(&b[s..s + n]).to_lowercase(),
        s + n / 2,
    ))
}

pub fn is_tls(b: &[u8]) -> bool {
    b.len() >= 5 && b[0] == 0x16 && b[1] == 3
}

fn record_len(b: &[u8]) -> usize {
    if b.len() < 5 {
        0
    } else {
        u16::from_be_bytes([b[3], b[4]]) as usize
    }
}

/// TLS kaydını p. bayttan iki kayda böler
fn split_record(b: &[u8], p: usize) -> Option<Vec<Vec<u8>>> {
    let l = record_len(b);
    if p == 0 || p >= l || b.len() < 5 + l {
        return None;
    }
    let rec = |a: usize, z: usize| {
        let mut h = b[..5].to_vec();
        h[3..5].copy_from_slice(&((z - a) as u16).to_be_bytes());
        h.extend_from_slice(&b[5 + a..5 + z]);
        h
    };
    let mut out = vec![rec(0, p), rec(p, l)];
    if b.len() > 5 + l {
        out.push(b[5 + l..].to_vec());
    }
    Some(out)
}

fn mid_cut(b: &[u8]) -> usize {
    match sni_info(b) {
        Some((_, mid)) if mid > 5 && mid < b.len() => mid,
        _ => 1,
    }
}

fn plan_record(b: &[u8]) -> Vec<Segment> {
    let mid = sni_info(b).map(|x| x.1).unwrap_or(0);
    match mid.checked_sub(5).and_then(|p| split_record(b, p)) {
        Some(parts) => parts.iter().map(|p| seg(p)).collect(),
        None => plan_tcp(b),
    }
}

fn plan_tcp(b: &[u8]) -> Vec<Segment> {
    let c = mid_cut(b).min(b.len());
    vec![seg(&b[..c]), seg(&b[c..])]
}

fn plan_disorder(b: &[u8]) -> Vec<Segment> {
    let c = mid_cut(b);
    let first = Segment {
        b: b[..1].to_vec(),
        lazy: true,
        oob: false,
    };
    if c <= 1 {
        return vec![first, seg(&b[1..])];
    }
    vec![first, seg(&b[1..c]), seg(&b[c..])]
}

fn plan_sni(b: &[u8]) -> Vec<Segment> {
    let Some((s, n)) = sni_pos(b) else {
        return plan_tcp(b);
    };
    let mut v = vec![seg(&b[..s])];
    v.extend((s..s + n).map(|i| seg(&b[i..i + 1])));
    v.push(seg(&b[s + n..]));
    v
}

fn plan_record_sni(b: &[u8]) -> Vec<Segment> {
    let Some((s, n)) = sni_pos(b) else {
        return plan_record(b);
    };
    let Some(parts) = s.checked_sub(5).and_then(|p| split_record(b, p)) else {
        return plan_sni(b);
    };
    let second = &parts[1];
    let mut v = vec![seg(&parts[0]), seg(&second[..5])];
    let mut i = 0;
    while i < n && 5 + i < second.len() {
        v.push(seg(&second[5 + i..6 + i]));
        i += 1;
    }
    if 5 + n < second.len() {
        v.push(seg(&second[5 + n..]));
    }
    v.extend(parts[2..].iter().map(|p| seg(p)));
    v
}

fn oob_at(b: &[u8], mut p: usize) -> Vec<Segment> {
    if p == 0 || p >= b.len() {
        p = 1;
    }
    let mut first = b[..p].to_vec();
    first.push(OOB_BYTE);
    vec![
        Segment {
            b: first,
            lazy: false,
            oob: true,
        },
        seg(&b[p..]),
    ]
}

fn plan_oob(b: &[u8]) -> Vec<Segment> {
    oob_at(b, 1)
}

fn plan_oob_sni(b: &[u8]) -> Vec<Segment> {
    match sni_pos(b) {
        Some((s, _)) => oob_at(b, s + 1),
        None => oob_at(b, 1),
    }
}

pub fn plan(mode: &str, b: &[u8]) -> Vec<Segment> {
    (STRATEGIES
        .iter()
        .find(|s| s.id == mode)
        .map(|s| s.plan)
        .unwrap_or(plan_record))(b)
}

// ---------- Gönderme ----------
fn get_ttl(s: &TcpStream) -> u32 {
    let v6 = s.peer_addr().map(|a| a.is_ipv6()).unwrap_or(false);
    let r = socket2::SockRef::from(s);
    if v6 {
        r.unicast_hops_v6().unwrap_or(0)
    } else {
        s.ttl().unwrap_or(0)
    }
}

fn set_ttl(s: &TcpStream, ttl: u32) {
    let v6 = s.peer_addr().map(|a| a.is_ipv6()).unwrap_or(false);
    if v6 {
        let _ = socket2::SockRef::from(s).set_unicast_hops_v6(ttl);
    } else {
        let _ = s.set_ttl(ttl);
    }
}

async fn send_oob(s: &TcpStream, b: &[u8]) -> io::Result<()> {
    loop {
        s.writable().await?;
        match s.try_io(tokio::io::Interest::WRITABLE, || {
            socket2::SockRef::from(s).send_out_of_band(b)
        }) {
            Ok(n) if n == b.len() => return Ok(()),
            Ok(_) => return Err(io::Error::other("acil veri gönderilemedi")), // yarım kaldıysa acil bayt yanlış yere düşer
            Err(e) if e.kind() == io::ErrorKind::WouldBlock => continue,
            Err(e) => return Err(e),
        }
    }
}

pub async fn send_hello(up: &mut TcpStream, hello: &[u8], mode: &str) -> io::Result<()> {
    let segs = plan(mode, hello);
    let delay = crate::DELAY_MS.load(Ordering::Relaxed);
    let mut def_ttl: Option<u32> = None;
    let last = segs.len().saturating_sub(1);
    for (i, sg) in segs.iter().enumerate() {
        if sg.b.is_empty() {
            continue;
        }
        if sg.lazy {
            let d = *def_ttl.get_or_insert_with(|| get_ttl(up));
            if d > 0 {
                set_ttl(up, 1);
            }
        }
        let r = if sg.oob {
            send_oob(up, &sg.b).await
        } else {
            up.write_all(&sg.b).await
        };
        if sg.lazy {
            if let Some(d) = def_ttl.filter(|d| *d > 0) {
                set_ttl(up, d);
            }
        }
        r?;
        if i < last {
            tokio::time::sleep(Duration::from_millis(delay)).await;
        }
    }
    Ok(())
}

/// Hello'yu gönderir, sunucunun ServerHello (0x16) ile cevap verip vermediğine bakar
pub async fn try_hello(
    up: &mut TcpStream,
    hello: &[u8],
    mode: &str,
    wait: Duration,
) -> Result<Vec<u8>, String> {
    send_hello(up, hello, mode)
        .await
        .map_err(|_| "gönderilemedi".to_string())?;
    let mut buf = vec![0u8; 16384];
    match tokio::time::timeout(wait, up.read(&mut buf)).await {
        Err(_) => Err("zaman aşımı".into()),
        Ok(Ok(n)) if n > 0 => match buf[0] {
            0x16 => {
                buf.truncate(n);
                Ok(buf)
            }
            0x15 => Err("TLS uyarısı (alert)".into()),
            _ => Err("beklenmeyen yanıt".into()),
        },
        Ok(_) => Err("sunucu bağlantıyı kapattı".into()),
    }
}

#[cfg(test)]
pub mod tests {
    use super::*;

    /// Testler için gerçekçi bir ClientHello (SNI = name)
    pub fn hello(name: &str) -> Vec<u8> {
        let n = name.as_bytes();
        let mut ext = vec![0u8, 0];
        let sni_list_len = (n.len() + 3) as u16;
        ext.extend_from_slice(&(sni_list_len + 2).to_be_bytes());
        ext.extend_from_slice(&sni_list_len.to_be_bytes());
        ext.push(0);
        ext.extend_from_slice(&(n.len() as u16).to_be_bytes());
        ext.extend_from_slice(n);
        ext.extend_from_slice(&[0x00, 0x2b, 0, 3, 2, 3, 4]); // supported_versions
        let mut body = vec![3, 3];
        body.extend_from_slice(&[7u8; 32]);
        body.push(0);
        body.extend_from_slice(&[0, 2, 0x13, 0x01]);
        body.extend_from_slice(&[1, 0]);
        body.extend_from_slice(&(ext.len() as u16).to_be_bytes());
        body.extend_from_slice(&ext);
        let mut hs = vec![1, 0];
        hs.extend_from_slice(&(body.len() as u16).to_be_bytes());
        hs.extend_from_slice(&body);
        let mut rec = vec![0x16, 3, 1];
        rec.extend_from_slice(&(hs.len() as u16).to_be_bytes());
        rec.extend_from_slice(&hs);
        rec
    }

    fn joined(segs: &[Segment]) -> Vec<u8> {
        segs.iter().flat_map(|s| s.b.clone()).collect()
    }

    #[test]
    fn sni() {
        let h = hello("discord.com");
        assert_eq!(sni_info(&h).unwrap().0, "discord.com");
        assert!(sni_info(&h[..20]).is_none());
    }

    #[test]
    fn plans_keep_bytes() {
        let h = hello("discord.com");
        for m in ["tcp", "disorder", "sni", "plain"] {
            assert_eq!(joined(&plan(m, &h)), h, "{m}");
        }
        // TLS kaydı bölünenler: her parçanın kayıt başlığı çıkarılınca aynı içerik
        for m in ["record", "recsni"] {
            let segs = plan(m, &h);
            assert!(segs.len() >= 2, "{m}");
            let mut buf = joined(&segs);
            let mut body = Vec::new();
            while buf.len() >= 5 {
                let l = record_len(&buf);
                body.extend_from_slice(&buf[5..5 + l]);
                buf.drain(..5 + l);
            }
            assert_eq!(body, h[5..].to_vec(), "{m}");
        }
        let o = plan("oob", &h);
        assert!(o[0].oob && o[0].b.len() == 2);
    }

    #[test]
    fn order() {
        let s = strats(Some("oob"));
        assert_eq!(s[0], "oob");
        assert_eq!(s.len(), STRATEGIES.len());
    }
}
