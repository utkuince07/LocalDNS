//! DNS paket yardımcıları (Go sürümündeki dns.go / tunnel.go ile aynı davranış).
use std::net::IpAddr;

fn u16at(b: &[u8], o: usize) -> u16 {
    u16::from_be_bytes([b[o], b[o + 1]])
}

pub fn skip_name(b: &[u8], mut o: usize) -> Option<usize> {
    loop {
        let l = *b.get(o)? as usize;
        if l == 0 {
            return Some(o + 1);
        }
        if l & 0xc0 == 0xc0 {
            return Some(o + 2);
        }
        o += l + 1;
    }
}

pub struct Question {
    pub name: String,
    pub qtype: u16,
    pub end: usize,
    pub key: String,
}

pub fn parse_question(b: &[u8]) -> Option<Question> {
    if b.len() < 17 || u16at(b, 4) != 1 {
        return None;
    }
    let mut o = 12;
    let mut name = String::new();
    while o < b.len() && b[o] != 0 {
        let l = b[o] as usize;
        if l & 0xc0 != 0 || o + 1 + l > b.len() {
            return None;
        }
        if !name.is_empty() {
            name.push('.');
        }
        name.push_str(&String::from_utf8_lossy(&b[o + 1..o + 1 + l]).to_lowercase());
        o += l + 1;
    }
    if o + 5 > b.len() {
        return None;
    }
    let (t, c) = (u16at(b, o + 1), u16at(b, o + 3));
    if name.is_empty() {
        name = ".".into();
    }
    let key = format!("{name}|{t}|{c}");
    Some(Question {
        name,
        qtype: t,
        end: o + 5,
        key,
    })
}

pub fn ttl_offsets(b: &[u8]) -> Vec<usize> {
    let mut offs = Vec::new();
    if b.len() < 12 {
        return offs;
    }
    let mut o = 12;
    for _ in 0..u16at(b, 4) {
        match skip_name(b, o) {
            Some(x) => o = x + 4,
            None => return offs,
        }
    }
    let n = u16at(b, 6) as usize + u16at(b, 8) as usize + u16at(b, 10) as usize;
    for _ in 0..n {
        match skip_name(b, o) {
            Some(x) if x + 10 <= b.len() => o = x,
            _ => break,
        }
        if u16at(b, o) != 41 {
            offs.push(o + 4); // OPT hariç
        }
        o += 10 + u16at(b, o + 8) as usize;
    }
    offs
}

pub fn servfail(query: &[u8], q: Option<&Question>) -> Vec<u8> {
    let mut b = vec![0u8; 12];
    if let Some(q) = q {
        b.extend_from_slice(&query[12..q.end]);
        b[4..6].copy_from_slice(&1u16.to_be_bytes());
    }
    b[0..2].copy_from_slice(&query[0..2]);
    b[2] = 0x80 | (query[2] & 1);
    b[3] = 0x82;
    b
}

pub fn truncate_resp(b: &[u8]) -> Vec<u8> {
    let mut t = b[..12].to_vec();
    t[2] |= 0x02;
    for x in &mut t[4..12] {
        *x = 0;
    }
    t
}

pub fn build_query(host: &str, qtype: u16) -> Vec<u8> {
    let mut b = vec![0x12, 0x34, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0];
    for l in host.trim_end_matches('.').split('.') {
        let l = &l.as_bytes()[..l.len().min(63)];
        b.push(l.len() as u8);
        b.extend_from_slice(l);
    }
    b.extend_from_slice(&[0, (qtype >> 8) as u8, qtype as u8, 0, 1]);
    b
}

/// Cevaptaki A (1/4 bayt) ya da AAAA (28/16 bayt) adresleri, karışık sırada; 0.0.0.0 (engellenmiş ad) atlanır.
pub fn parse_addrs(b: &[u8], typ: u16) -> Vec<IpAddr> {
    let size = if typ == 28 { 16 } else { 4 };
    let mut ips = Vec::new();
    if b.len() < 12 {
        return ips;
    }
    let mut o = 12;
    for _ in 0..u16at(b, 4) {
        match skip_name(b, o) {
            Some(x) => o = x + 4,
            None => return ips,
        }
    }
    for _ in 0..u16at(b, 6) {
        match skip_name(b, o) {
            Some(x) if x + 10 <= b.len() => o = x,
            _ => break,
        }
        let l = u16at(b, o + 8) as usize;
        if u16at(b, o) == typ && l == size && o + 10 + size <= b.len() {
            let d = &b[o + 10..o + 10 + size];
            let ip: IpAddr = if size == 4 {
                IpAddr::from([d[0], d[1], d[2], d[3]])
            } else {
                let mut a = [0u8; 16];
                a.copy_from_slice(d);
                IpAddr::from(a)
            };
            if !ip.is_unspecified() {
                ips.push(ip);
            }
        }
        o += 10 + l;
    }
    crate::util::shuffle(&mut ips);
    ips
}

fn answer_header(query: &[u8], q: &Question, n: u16) -> Vec<u8> {
    let mut out = Vec::with_capacity(q.end + 16 * n as usize + 16);
    out.extend_from_slice(&[0u8; 12]);
    out.extend_from_slice(&query[12..q.end]);
    out[0..2].copy_from_slice(&query[0..2]);
    out[2] = 0x80 | (query[2] & 0x79);
    out[3] = 0x80;
    out[4..6].copy_from_slice(&1u16.to_be_bytes());
    out[6..8].copy_from_slice(&n.to_be_bytes());
    out
}

/// A sorusuna verilen IPv4 adresleriyle, diğer türlere boş cevap
pub fn ip_answer(query: &[u8], q: &Question, ips: &[IpAddr], ttl: u32) -> Vec<u8> {
    let v4: Vec<[u8; 4]> = if q.qtype == 1 {
        ips.iter()
            .filter_map(|i| {
                if let IpAddr::V4(v) = i {
                    Some(v.octets())
                } else {
                    None
                }
            })
            .collect()
    } else {
        vec![]
    };
    let mut out = answer_header(query, q, v4.len() as u16);
    for a in v4 {
        out.extend_from_slice(&[0xc0, 0x0c, 0, 1, 0, 1]);
        out.extend_from_slice(&ttl.to_be_bytes());
        out.extend_from_slice(&[0, 4]);
        out.extend_from_slice(&a);
    }
    out
}

/// A sorusuna 127.0.0.<last> ile, diğer türlere boş cevap
pub fn local_answer(query: &[u8], q: &Question, last: u8) -> Vec<u8> {
    let is_a = q.qtype == 1;
    let mut out = answer_header(query, q, is_a as u16);
    if is_a {
        out.extend_from_slice(&[0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 30, 0, 4, 127, 0, 0, last]);
    }
    out
}

/// Engellenen (reklam / zararlı) ad: A -> 0.0.0.0, AAAA -> ::, diğerleri boş
pub fn null_answer(query: &[u8], q: &Question) -> Vec<u8> {
    let n = matches!(q.qtype, 1 | 28) as u16;
    let mut out = answer_header(query, q, n);
    if q.qtype == 1 {
        out.extend_from_slice(&[0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 0, 0, 0, 0]);
    } else if q.qtype == 28 {
        out.extend_from_slice(&[0xc0, 0x0c, 0, 28, 0, 1, 0, 0, 0, 60, 0, 16]);
        out.extend_from_slice(&[0u8; 16]);
    }
    out
}

pub fn type_name(t: u16) -> String {
    match t {
        1 => "A",
        2 => "NS",
        5 => "CNAME",
        6 => "SOA",
        12 => "PTR",
        15 => "MX",
        16 => "TXT",
        28 => "AAAA",
        33 => "SRV",
        65 => "HTTPS",
        _ => return t.to_string(),
    }
    .into()
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn roundtrip() {
        let q = build_query("Discord.com", 1);
        let p = parse_question(&q).unwrap();
        assert_eq!(p.name, "discord.com");
        assert_eq!(p.qtype, 1);
        let a = ip_answer(
            &q,
            &p,
            &["1.2.3.4".parse().unwrap(), "::1".parse().unwrap()],
            60,
        );
        assert_eq!(
            parse_addrs(&a, 1),
            vec!["1.2.3.4".parse::<IpAddr>().unwrap()]
        );
        assert_eq!(ttl_offsets(&a).len(), 1);
        let l = local_answer(&q, &p, 2);
        assert_eq!(
            parse_addrs(&l, 1),
            vec!["127.0.0.2".parse::<IpAddr>().unwrap()]
        );
        let s = servfail(&q, Some(&p));
        assert_eq!(s[3] & 15, 2);
    }
}
