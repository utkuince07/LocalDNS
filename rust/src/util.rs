//! Küçük yardımcılar: yerel saat, rastgele sayı, IP sınıfları, alan adı ailesi.
use std::net::IpAddr;
use std::time::{SystemTime, UNIX_EPOCH};

pub struct LocalTime {
    pub y: i64,
    pub mo: u32,
    pub d: u32,
    pub h: u32,
    pub mi: u32,
    pub s: u32,
}

impl LocalTime {
    pub fn hms(&self) -> String {
        format!("{:02}:{:02}:{:02}", self.h, self.mi, self.s)
    }
    pub fn ymd(&self) -> String {
        format!("{:04}-{:02}-{:02}", self.y, self.mo, self.d)
    }
}

pub fn unix() -> i64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs() as i64)
        .unwrap_or(0)
}

pub fn unix_ms() -> i64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_millis() as i64)
        .unwrap_or(0)
}

/// Yerel saat dilimi farkı (saniye). Windows'ta GetTimeZoneInformation, Unix'te localtime_r.
fn tz_offset(t: i64) -> i64 {
    #[cfg(unix)]
    unsafe {
        let tt = t as libc::time_t;
        let mut tm: libc::tm = std::mem::zeroed();
        if !libc::localtime_r(&tt, &mut tm).is_null() {
            return tm.tm_gmtoff as i64;
        }
        0
    }
    #[cfg(windows)]
    {
        let _ = t;
        crate::sys::windows::tz_offset()
    }
}

pub fn now_local() -> LocalTime {
    let t = unix();
    civil(t + tz_offset(t))
}

/// Unix zamanını takvime çevirir (Howard Hinnant'ın algoritması)
pub fn civil(t: i64) -> LocalTime {
    let days = t.div_euclid(86400);
    let secs = t.rem_euclid(86400);
    let z = days + 719468;
    let era = z.div_euclid(146097);
    let doe = z - era * 146097;
    let yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = (doy - (153 * mp + 2) / 5 + 1) as u32;
    let mo = if mp < 10 { mp + 3 } else { mp - 9 } as u32;
    LocalTime {
        y: if mo <= 2 { y + 1 } else { y },
        mo,
        d,
        h: (secs / 3600) as u32,
        mi: (secs % 3600 / 60) as u32,
        s: (secs % 60) as u32,
    }
}

/// Basit, hızlı rastgele sayı (xorshift; güvenlik için değil, karıştırma için)
pub fn rand_u64() -> u64 {
    use std::cell::Cell;
    thread_local! {
        static S: Cell<u64> = Cell::new({
            let mut b = [0u8; 8];
            fill_random(&mut b);
            u64::from_le_bytes(b) | 1
        });
    }
    S.with(|s| {
        let mut x = s.get();
        x ^= x << 13;
        x ^= x >> 7;
        x ^= x << 17;
        s.set(x);
        x
    })
}

pub fn shuffle<T>(v: &mut [T]) {
    for i in (1..v.len()).rev() {
        let j = (rand_u64() % (i as u64 + 1)) as usize;
        v.swap(i, j);
    }
}

/// İşletim sisteminin güvenli rastgele kaynağı (rustls'un kullandığı ring üzerinden)
pub fn fill_random(b: &mut [u8]) {
    use rustls::crypto::ring::default_provider;
    let _ = default_provider().secure_random.fill(b);
}

pub fn hex(b: &[u8]) -> String {
    b.iter().map(|x| format!("{x:02x}")).collect()
}

/// Proxy'nin bağlanabileceği adres mi? (bu bilgisayarın kendisi, bağlantı yerel ve çok noktaya yayın adresleri hariç)
pub fn proxy_target(ip: &IpAddr) -> bool {
    if ip.is_loopback() || ip.is_unspecified() || ip.is_multicast() {
        return false;
    }
    match ip {
        IpAddr::V4(v) => !v.is_link_local(),
        IpAddr::V6(v) => (v.segments()[0] & 0xffc0) != 0xfe80,
    }
}

/// Genel internet adresi mi? (ev ağı: 10/8, 172.16/12, 192.168/16, 100.64/10, fc00::/7 hariç)
pub fn public_target(ip: &IpAddr) -> bool {
    match ip {
        IpAddr::V4(v) => {
            let o = v.octets();
            !(v.is_private() || (o[0] == 100 && (o[1] & 0xc0) == 64))
        }
        IpAddr::V6(v) => (v.segments()[0] & 0xfe00) != 0xfc00,
    }
}

const SECOND_LEVEL: &[&str] = &[
    "com", "co", "net", "org", "gov", "edu", "ac", "gen", "bel", "k12", "av", "web", "biz", "info",
    "tv", "pol", "tsk", "dr", "bbs", "name", "tel", "ne", "or", "go", "gob",
];

/// Alan adı ailesi: www.site.com.tr -> site.com.tr, cdn.x.discord.com -> discord.com
pub fn family(h: &str) -> String {
    let p: Vec<&str> = h.trim_end_matches('.').split('.').collect();
    if p.len() <= 2 {
        return p.join(".");
    }
    let mut n = 2;
    if p[p.len() - 1].len() == 2 && SECOND_LEVEL.contains(&p[p.len() - 2]) {
        n = 3;
    }
    p[p.len() - n..].join(".")
}

pub fn has_suffix_domain(n: &str, d: &str) -> bool {
    n == d || (n.len() > d.len() && n.ends_with(d) && n.as_bytes()[n.len() - d.len() - 1] == b'.')
}

pub fn is_local_name(n: &str) -> bool {
    const S: &[&str] = &[
        ".local",
        ".lan",
        ".home",
        ".home.arpa",
        ".internal",
        ".localdomain",
        ".in-addr.arpa",
        ".ip6.arpa",
    ];
    n == "localhost" || S.iter().any(|s| n.ends_with(s))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn fam() {
        assert_eq!(family("www.site.com.tr"), "site.com.tr");
        assert_eq!(family("cdn.x.discord.com"), "discord.com");
        assert_eq!(family("a.b"), "a.b");
    }
    #[test]
    fn targets() {
        assert!(!proxy_target(&"127.0.0.1".parse().unwrap()));
        assert!(!proxy_target(&"169.254.1.1".parse().unwrap()));
        assert!(proxy_target(&"192.168.1.1".parse().unwrap()));
        assert!(!public_target(&"192.168.1.1".parse().unwrap()));
        assert!(!public_target(&"100.100.1.1".parse().unwrap()));
        assert!(public_target(&"1.1.1.1".parse().unwrap()));
    }
    #[test]
    fn civ() {
        let t = civil(1_766_404_800); // 2025-12-22 12:00:00 UTC
        assert_eq!((t.y, t.mo, t.d, t.h), (2025, 12, 22, 12));
    }
    #[test]
    fn suffix() {
        assert!(has_suffix_domain("a.discord.com", "discord.com"));
        assert!(!has_suffix_domain("xdiscord.com", "discord.com"));
    }
}
