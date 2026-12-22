//! Reklam engelleyici ve zararlı site koruması: listedeki adların DNS sorgularına "adres yok" (0.0.0.0) cevabı
//! verilir. Listeler Hagezi DNS engel listelerinden (github.com/hagezi/dns-blocklists) indirilir, klasörde saklanır
//! ve açıkken haftada bir yenilenir. ~200 bin ad bellekte tek bir sıralı bayt dizisi olarak tutulur (birkaç MB).
//!
//! DNS ile engelleme reklamı sunan adresi keser: sitelerin ve uygulamaların çoğundaki reklam ve izleyiciler gider.
//! Reklamı içeriğin kendi adresinden gelen yerlerde (YouTube video reklamları, Instagram akışı) etkisizdir.
use std::net::IpAddr;
use std::sync::atomic::{AtomicBool, AtomicI64, Ordering};
use std::sync::{Arc, LazyLock, Mutex, RwLock};
use std::time::{Duration, SystemTime};

pub struct Level {
    pub id: &'static str,
    pub name: &'static str,
    urls: [&'static str; 2],
}

/// Normal: reklam, izleme ve kötü amaçlı adresler (yanlış engel çok az). Güçlü: daha geniş.
pub const AD_LEVELS: [Level; 2] = [
    Level {
        id: "normal",
        name: "Normal",
        urls: [
            "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/multi-onlydomains.txt",
            "https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/multi-onlydomains.txt",
        ],
    },
    Level {
        id: "pro",
        name: "Güçlü",
        urls: [
            "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/pro-onlydomains.txt",
            "https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/pro-onlydomains.txt",
        ],
    },
];

/// Hagezi "Threat Intelligence Feeds" (orta boy): dolandırıcılık, oltalama, kötü amaçlı yazılım adresleri
const THREAT_LEVELS: [Level; 1] = [Level {
    id: "tif",
    name: "Zararlı siteler",
    urls: [
        "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/tif.medium-onlydomains.txt",
        "https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/tif.medium-onlydomains.txt",
    ],
}];

const MAX_AGE: Duration = Duration::from_secs(7 * 24 * 3600);
const MAX_SIZE: usize = 40 << 20;

/// sıralı adlar tek bayt dizisinde; offs[i] i. adın başı
#[derive(Default)]
pub struct List {
    blob: Vec<u8>,
    offs: Vec<u32>,
}

impl List {
    pub fn len(&self) -> usize {
        self.offs.len()
    }
    fn at(&self, i: usize) -> &[u8] {
        let end = self
            .offs
            .get(i + 1)
            .map(|&o| o as usize)
            .unwrap_or(self.blob.len());
        &self.blob[self.offs[i] as usize..end]
    }
    pub fn has(&self, name: &[u8]) -> bool {
        let (mut lo, mut hi) = (0, self.offs.len());
        while lo < hi {
            let mid = (lo + hi) / 2;
            match self.at(mid).cmp(name) {
                std::cmp::Ordering::Less => lo = mid + 1,
                std::cmp::Ordering::Greater => hi = mid,
                std::cmp::Ordering::Equal => return true,
            }
        }
        false
    }
}

fn valid_domain(n: &[u8]) -> bool {
    if n.len() < 3 || n.len() > 253 || !n.contains(&b'.') {
        return false;
    }
    if !n
        .iter()
        .all(|&c| c.is_ascii_lowercase() || c.is_ascii_digit() || matches!(c, b'.' | b'-' | b'_'))
    {
        return false;
    }
    std::str::from_utf8(n)
        .ok()
        .and_then(|s| s.parse::<IpAddr>().ok())
        .is_none()
}

/// satır başına bir ad ("#" yorum; hosts biçimi de olur: "0.0.0.0 ad"). Geçersiz satırlar atlanır.
pub fn parse(data: &[u8]) -> List {
    let mut raw: Vec<u8> = Vec::with_capacity(data.len());
    let mut spans: Vec<(u32, u8)> = Vec::new();
    for line in data.split(|&c| c == b'\n') {
        let mut l = line.trim_ascii();
        if l.is_empty() || l[0] == b'#' || l[0] == b'!' {
            continue;
        }
        if l.iter().any(|c| c.is_ascii_whitespace()) {
            let f: Vec<&[u8]> = l
                .split(|c| c.is_ascii_whitespace())
                .filter(|p| !p.is_empty())
                .collect();
            if f.len() == 2
                && std::str::from_utf8(f[0])
                    .ok()
                    .and_then(|s| s.parse::<IpAddr>().ok())
                    .is_some()
            {
                l = f[1];
            }
        }
        while let [b'.', rest @ ..] = l {
            l = rest;
        }
        while let [rest @ .., b'.'] = l {
            l = rest;
        }
        let start = raw.len();
        raw.extend(l.iter().map(u8::to_ascii_lowercase));
        if !valid_domain(&raw[start..]) {
            raw.truncate(start);
            continue;
        }
        spans.push((start as u32, (raw.len() - start) as u8));
    }
    let name = |s: &(u32, u8)| &raw[s.0 as usize..s.0 as usize + s.1 as usize];
    spans.sort_unstable_by(|a, b| name(a).cmp(name(b)));
    spans.dedup_by(|a, b| name(a) == name(b));
    let mut l = List {
        blob: Vec::with_capacity(spans.iter().map(|s| s.1 as usize).sum()),
        offs: Vec::with_capacity(spans.len()),
    };
    for s in &spans {
        l.offs.push(l.blob.len() as u32);
        l.blob.extend_from_slice(name(s));
    }
    l
}

#[derive(Clone, Default)]
pub struct Status {
    pub on: bool,
    pub level: String,
    pub state: String, // "" | indiriliyor | hazır | hata
    pub err: String,
    pub count: usize,
    pub blocked: i64,
    pub updated: String,
}

pub struct Filter {
    key: &'static str,
    pub label: &'static str,
    src: &'static str,
    levels: &'static [Level],
    list: RwLock<Option<Arc<List>>>,
    on: AtomicBool,
    pub blocks: AtomicI64,
    st: Mutex<(String, String, String, String, bool)>, // seviye, durum, hata, güncelleme tarihi, yükleniyor
}

pub static AD: LazyLock<Filter> = LazyLock::new(|| {
    Filter::new(
        "reklam",
        "Reklam engelleyici",
        "reklam engellendi",
        &AD_LEVELS,
    )
});
pub static THREAT: LazyLock<Filter> = LazyLock::new(|| {
    Filter::new(
        "tehdit",
        "Zararlı site koruması",
        "zararlı site engellendi",
        &THREAT_LEVELS,
    )
});
static ALLOW: RwLock<Vec<String>> = RwLock::new(Vec::new());

/// LocalDNS'in kendi işi ve listeyi indirdiği yerler hiç engellenmez
const NEVER: [&str; 6] = [
    "raw.githubusercontent.com",
    "gitlab.com",
    "github.com",
    "api.github.com",
    "objects.githubusercontent.com",
    "release-assets.githubusercontent.com",
];

impl Filter {
    fn new(
        key: &'static str,
        label: &'static str,
        src: &'static str,
        levels: &'static [Level],
    ) -> Self {
        Filter {
            key,
            label,
            src,
            levels,
            list: RwLock::new(None),
            on: AtomicBool::new(false),
            blocks: AtomicI64::new(0),
            st: Mutex::new((
                levels[0].id.into(),
                String::new(),
                String::new(),
                String::new(),
                false,
            )),
        }
    }

    fn level(&self, id: &str) -> &'static Level {
        self.levels
            .iter()
            .find(|l| l.id == id)
            .unwrap_or(&self.levels[0])
    }

    fn file(&self, level: &str) -> std::path::PathBuf {
        crate::config::data_dir().join(format!("{}-{level}.txt", self.key))
    }

    /// ad (ya da üst adlarından biri) listede mi?
    fn has(&self, mut n: &str) -> bool {
        if !self.on.load(Ordering::Relaxed) {
            return false;
        }
        let Some(l) = self.list.read().unwrap().clone() else {
            return false;
        };
        loop {
            if l.has(n.as_bytes()) {
                return true;
            }
            match n.find('.') {
                Some(i) if n[i + 1..].contains('.') => n = &n[i + 1..],
                _ => return false,
            }
        }
    }

    pub fn set(&'static self, on: bool, level: &str) {
        let lv = self.level(level).id;
        let changed = {
            let mut s = self.st.lock().unwrap();
            let c = s.0 != lv;
            s.0 = lv.into();
            c
        };
        if changed {
            *self.list.write().unwrap() = None;
        }
        self.on.store(on, Ordering::Relaxed);
        if on {
            crate::rt().spawn(self.load(false));
        }
    }

    /// diskteki listeyi yükler; yoksa, eskiyse ya da force ile indirir
    pub async fn load(&'static self, force: bool) {
        let level = {
            let mut s = self.st.lock().unwrap();
            if s.4 {
                return;
            }
            s.4 = true;
            s.0.clone()
        };
        self.load_inner(force, &level).await;
        self.st.lock().unwrap().4 = false;
    }

    async fn load_inner(&self, force: bool, level: &str) {
        let lv = self.level(level);
        let path = self.file(level);
        let mtime = std::fs::metadata(&path).and_then(|m| m.modified()).ok();
        let date = |t: SystemTime| {
            let s = t
                .duration_since(SystemTime::UNIX_EPOCH)
                .map(|d| d.as_secs() as i64)
                .unwrap_or(0);
            let c = crate::util::civil(s);
            format!("{:04}-{:02}-{:02}", c.y, c.mo, c.d)
        };
        if self.list.read().unwrap().is_none() {
            if let (Some(t), Ok(data)) = (mtime, tokio::fs::read(&path).await) {
                let l = tokio::task::spawn_blocking(move || parse(&data))
                    .await
                    .unwrap_or_default();
                if l.len() > 1000 {
                    crate::applog!("[OK] {}: {} adres ({}).", self.label, l.len(), lv.name);
                    *self.list.write().unwrap() = Some(Arc::new(l));
                    let mut s = self.st.lock().unwrap();
                    (s.1, s.2, s.3) = ("hazır".into(), String::new(), date(t));
                }
            }
        }
        let fresh = mtime
            .and_then(|t| t.elapsed().ok())
            .is_some_and(|a| a < MAX_AGE);
        if !force && fresh && self.list.read().unwrap().is_some() {
            return;
        }
        if self.list.read().unwrap().is_none() {
            self.st.lock().unwrap().1 = "indiriliyor".into();
        }
        let mut err = String::from("adres yok");
        for u in lv.urls {
            match crate::netget::get(u, MAX_SIZE).await {
                Ok(r) if r.status == 200 => {
                    let data = r.body;
                    let (l, data) = tokio::task::spawn_blocking(move || (parse(&data), data))
                        .await
                        .unwrap_or_default();
                    if l.len() < 1000 {
                        err = "liste bozuk ya da boş geldi".into();
                        continue;
                    }
                    let tmp = path.with_extension("tmp");
                    if tokio::fs::write(&tmp, &data).await.is_ok() {
                        let _ = tokio::fs::rename(&tmp, &path).await;
                    }
                    let mut s = self.st.lock().unwrap();
                    if s.0 == level {
                        crate::applog!(
                            "[OK] {} listesi indirildi: {} adres ({}).",
                            self.label,
                            l.len(),
                            lv.name
                        );
                        (s.1, s.2, s.3) = ("hazır".into(), String::new(), date(SystemTime::now()));
                        *self.list.write().unwrap() = Some(Arc::new(l));
                    }
                    return;
                }
                Ok(r) => err = format!("HTTP {}", r.status),
                Err(e) => err = e,
            }
        }
        crate::applog!("[!] {} listesi indirilemedi: {err}", self.label);
        let mut s = self.st.lock().unwrap();
        if self.list.read().unwrap().is_none() {
            s.1 = "hata".into();
        }
        s.2 = format!("Liste indirilemedi: {err}");
    }

    pub fn status(&self) -> Status {
        let s = self.st.lock().unwrap();
        Status {
            on: self.on.load(Ordering::Relaxed),
            level: s.0.clone(),
            state: s.1.clone(),
            err: s.2.clone(),
            updated: s.3.clone(),
            count: self
                .list
                .read()
                .unwrap()
                .as_ref()
                .map(|l| l.len())
                .unwrap_or(0),
            blocked: self.blocks.load(Ordering::Relaxed),
        }
    }
}

fn suffix_match(n: &str, list: &[impl AsRef<str>]) -> bool {
    list.iter()
        .any(|d| crate::util::has_suffix_domain(n, d.as_ref()))
}

/// reklam engelleyici ya da zararlı site koruması açık mı (bütün DNS sorguları LocalDNS'e gelmeli)
pub fn filters_on() -> bool {
    AD.on.load(Ordering::Relaxed) || THREAT.on.load(Ordering::Relaxed)
}

/// adı engelleyen listenin kayıttaki adı (önce zararlı siteler), yoksa None
pub fn listed_by(name: &str) -> Option<&'static str> {
    if !filters_on() {
        return None;
    }
    let n = name.trim_end_matches('.').to_ascii_lowercase();
    if suffix_match(&n, crate::tunnel::DISCORD_DOMAINS)
        || suffix_match(&n, &NEVER)
        || suffix_match(&n, &ALLOW.read().unwrap())
    {
        return None;
    }
    for f in [&*THREAT, &*AD] {
        if f.has(&n) {
            f.blocks.fetch_add(1, Ordering::Relaxed);
            crate::history::note_blocked(std::ptr::eq(f, &*THREAT), &n);
            return Some(f.src);
        }
    }
    None
}

/// "https://www.ornek.com/x, ornek2.com" -> ["www.ornek.com", "ornek2.com"]
pub fn normalize_allow(list: &[String]) -> Vec<String> {
    let mut out: Vec<String> = Vec::new();
    for s in list {
        for p in s.split([',', ' ', '\n', ';']).filter(|p| !p.is_empty()) {
            let p = p.trim().to_ascii_lowercase();
            let p = p.split("://").last().unwrap_or("");
            let h = p
                .split(['/', '?', '#'])
                .next()
                .unwrap_or("")
                .split(':')
                .next()
                .unwrap_or("")
                .trim_matches('.');
            if valid_domain(h.as_bytes()) && !out.iter().any(|o| o == h) {
                out.push(h.to_string());
            }
        }
    }
    out.truncate(200);
    out
}

pub fn set_allow(list: &[String]) {
    *ALLOW.write().unwrap() = normalize_allow(list);
}

/// açılışta ayarlardan
pub fn init() {
    let c = crate::config::get();
    set_allow(&c.ad_allow);
    if c.ad_block {
        AD.set(true, &c.ad_level);
    }
    if c.threat {
        THREAT.set(true, "tif");
    }
    // açıkken günde bir listelerin yaşına bak, bir haftadan eskiyse yenile
    crate::rt().spawn(async {
        let mut t = tokio::time::interval(Duration::from_secs(24 * 3600));
        t.tick().await;
        loop {
            t.tick().await;
            for f in [&*AD, &*THREAT] {
                if f.on.load(Ordering::Relaxed) {
                    f.load(false).await;
                }
            }
        }
    });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn list_parse_and_lookup() {
        let l = parse(b"# yorum\nAds.Example.com\n0.0.0.0 track.example.net\n.x.org.\nbad name\n1.2.3.4\nads.example.com\nzz\n");
        assert_eq!(l.len(), 3);
        assert!(l.has(b"ads.example.com"));
        assert!(l.has(b"track.example.net"));
        assert!(l.has(b"x.org"));
        assert!(!l.has(b"example.com"));
        assert_eq!(
            normalize_allow(&["https://www.Ornek.com/x?y, ornek2.com;ornek2.com".into()]),
            vec!["www.ornek.com", "ornek2.com"]
        );
    }

    #[test]
    fn filter_lookup() {
        let f: &'static Filter = Box::leak(Box::new(Filter::new("t", "t", "t", &AD_LEVELS)));
        *f.list.write().unwrap() = Some(Arc::new(parse(b"ads.example.com\n")));
        assert!(!f.has("x.ads.example.com")); // kapalı
        f.on.store(true, Ordering::Relaxed);
        assert!(f.has("x.ads.example.com"));
        assert!(f.has("ads.example.com"));
        assert!(!f.has("example.com"));
    }
}
