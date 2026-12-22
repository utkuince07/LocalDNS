//! İstatistik geçmişi: gün gün DNS sorgusu, engellenen reklam ve zararlı site, tünelden açılan bağlantı sayısı ve
//! en çok engellenen / tünelden açılan siteler. Sayaçlardan toplanır ve klasöre (istatistik.json, eski sürümle aynı
//! biçim) yazılır; bilgisayar dışına hiçbir yere gönderilmez.
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::sync::atomic::Ordering;
use std::sync::{LazyLock, Mutex};

const DAYS: usize = 30;
const TOP: usize = 300;

#[derive(Serialize, Deserialize, Clone, Default, Debug, PartialEq)]
pub struct Day {
    pub date: String,
    #[serde(default)]
    pub queries: i64,
    #[serde(default)]
    pub ads: i64,
    #[serde(default)]
    pub threats: i64,
    #[serde(default)]
    pub tunnels: i64,
}

#[derive(Serialize, Deserialize, Default)]
#[serde(rename_all = "camelCase")]
struct Data {
    #[serde(default, skip_serializing_if = "String::is_empty")]
    since: String,
    #[serde(default)]
    days: Vec<Day>,
    #[serde(default)]
    top_ads: HashMap<String, i64>,
    #[serde(default)]
    top_threats: HashMap<String, i64>,
    #[serde(default)]
    top_tunnels: HashMap<String, i64>,
}

struct State {
    d: Data,
    dirty: bool,
    last: [i64; 4], // son toplamadaki sayaçlar: sorgu, reklam, zararlı, tünel
}

static H: LazyLock<Mutex<State>> = LazyLock::new(|| {
    Mutex::new(State {
        d: Data::default(),
        dirty: false,
        last: [0; 4],
    })
});

fn path() -> std::path::PathBuf {
    crate::config::data_dir().join("istatistik.json")
}

fn today_str() -> String {
    let t = crate::util::now_local();
    format!("{:04}-{:02}-{:02}", t.y, t.mo, t.d)
}

fn bump(m: &mut HashMap<String, i64>, name: &str) {
    *m.entry(name.to_string()).or_default() += 1;
    if m.len() > TOP * 2 {
        // en az görülenleri at
        let mut all: Vec<(String, i64)> = m.drain().collect();
        all.sort_by(|a, b| b.1.cmp(&a.1));
        all.truncate(TOP);
        m.extend(all);
    }
}

/// son engellenen adlar (arayüzdeki "Son engellenenler"): en yenisi başta, her ad bir kez
#[derive(Clone)]
pub struct Blocked {
    pub name: String,
    pub threat: bool,
    pub count: i64,
    pub t: i64,
}
static RECENT: std::sync::Mutex<Vec<Blocked>> = std::sync::Mutex::new(Vec::new());

pub fn recent_blocked() -> Vec<Blocked> {
    RECENT.lock().unwrap().clone()
}

/// izin verilen ad (ve alt adları) listeden çıkar
pub fn forget_blocked(host: &str) {
    RECENT
        .lock()
        .unwrap()
        .retain(|b| b.name != host && !b.name.ends_with(&format!(".{host}")));
}

/// engellenen adın sitesi (ör. ads.ornek.com -> ornek.com)
pub fn note_blocked(threat: bool, name: &str) {
    {
        let mut r = RECENT.lock().unwrap();
        let mut item = Blocked {
            name: name.to_string(),
            threat,
            count: 0,
            t: crate::util::unix(),
        };
        if let Some(i) = r.iter().position(|b| b.name == name) {
            item.count = r.remove(i).count;
        }
        item.count += 1;
        r.insert(0, item);
        r.truncate(30);
    }
    let fam = crate::util::family(name);
    let mut h = H.lock().unwrap();
    let m = if threat {
        &mut h.d.top_threats
    } else {
        &mut h.d.top_ads
    };
    bump(m, &fam);
    h.dirty = true;
}

pub fn note_tunnel(name: &str) {
    let fam = crate::util::family(name);
    let mut h = H.lock().unwrap();
    bump(&mut h.d.top_tunnels, &fam);
    h.dirty = true;
}

fn counters() -> [i64; 4] {
    let s = &crate::dns::STATS;
    [
        s.total.load(Ordering::Relaxed) as i64,
        crate::adblock::AD.blocks.load(Ordering::Relaxed),
        crate::adblock::THREAT.blocks.load(Ordering::Relaxed),
        s.tunnels.load(Ordering::Relaxed) as i64,
    ]
}

/// sayaçlardaki artışı bugüne ekler
fn collect(h: &mut State, now: [i64; 4], date: &str) {
    let mut d = [0i64; 4];
    for i in 0..4 {
        d[i] = now[i] - h.last[i];
        if d[i] < 0 {
            d[i] = now[i]; // sayaç sıfırlandı
        }
    }
    h.last = now;
    if d == [0; 4] {
        return;
    }
    if h.d.days.last().map(|x| x.date.as_str()) != Some(date) {
        h.d.days.push(Day {
            date: date.into(),
            ..Default::default()
        });
        let n = h.d.days.len();
        if n > DAYS {
            h.d.days.drain(..n - DAYS);
        }
    }
    let t = h.d.days.last_mut().unwrap();
    t.queries += d[0];
    t.ads += d[1];
    t.threats += d[2];
    t.tunnels += d[3];
    h.dirty = true;
}

pub fn load() {
    let mut h = H.lock().unwrap();
    if let Ok(b) = std::fs::read(path()) {
        if let Ok(d) = serde_json::from_slice::<Data>(&b) {
            h.d = d;
        }
    }
    if h.d.since.is_empty() {
        h.d.since = today_str();
    }
}

pub fn save() {
    let date = today_str();
    let now = counters();
    let mut h = H.lock().unwrap();
    collect(&mut h, now, &date);
    if !h.dirty {
        return;
    }
    h.dirty = false;
    let b = serde_json::to_vec(&h.d).unwrap_or_default();
    drop(h);
    let p = path();
    let tmp = p.with_extension("tmp");
    if std::fs::write(&tmp, b).is_ok() {
        let _ = std::fs::rename(&tmp, &p);
    }
}

pub fn reset() {
    {
        let mut h = H.lock().unwrap();
        h.d = Data {
            since: today_str(),
            ..Default::default()
        };
        h.last = counters();
        h.dirty = true;
    }
    save();
}

pub struct View {
    pub since: String,
    pub days: Vec<Day>,
    pub top_ads: Vec<(String, i64)>,
    pub top_threats: Vec<(String, i64)>,
    pub top_tunnels: Vec<(String, i64)>,
}

fn top(m: &HashMap<String, i64>) -> Vec<(String, i64)> {
    let mut all: Vec<(String, i64)> = m.iter().map(|(k, v)| (k.clone(), *v)).collect();
    all.sort_by(|a, b| b.1.cmp(&a.1).then(a.0.cmp(&b.0)));
    all.truncate(10);
    all
}

/// arayüz için: son 30 gün ve her listenin en çok görülen 10 adı
pub fn view() -> View {
    let date = today_str();
    let now = counters();
    let mut h = H.lock().unwrap();
    collect(&mut h, now, &date);
    View {
        since: h.d.since.clone(),
        days: h.d.days.clone(),
        top_ads: top(&h.d.top_ads),
        top_threats: top(&h.d.top_threats),
        top_tunnels: top(&h.d.top_tunnels),
    }
}

/// açılışta yükle; 5 dakikada bir (değiştiyse) kaydet
pub fn init() {
    load();
    crate::rt().spawn(async {
        let mut t = tokio::time::interval(std::time::Duration::from_secs(300));
        t.tick().await;
        loop {
            t.tick().await;
            let _ = tokio::task::spawn_blocking(save).await;
        }
    });
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn collect_days() {
        let mut h = State {
            d: Data::default(),
            dirty: false,
            last: [0; 4],
        };
        collect(&mut h, [10, 2, 1, 3], "2026-12-01");
        collect(&mut h, [15, 2, 1, 4], "2026-12-01");
        collect(&mut h, [15, 2, 1, 4], "2026-12-02"); // değişiklik yok: gün eklenmez
        collect(&mut h, [5, 0, 0, 0], "2026-12-02"); // sayaç sıfırlandı
        assert_eq!(h.d.days.len(), 2);
        assert_eq!(
            h.d.days[0],
            Day {
                date: "2026-12-01".into(),
                queries: 15,
                ads: 2,
                threats: 1,
                tunnels: 4
            }
        );
        assert_eq!(h.d.days[1].queries, 5);
        let mut m = HashMap::new();
        for i in 0..700 {
            bump(&mut m, &format!("s{i}.com"));
        }
        assert!(m.len() <= TOP * 2);
        // eski sürümün dosyası okunur
        let d: Data = serde_json::from_str(r#"{"since":"2026-01-01","days":[{"date":"2026-01-01","queries":3,"ads":1,"threats":0,"tunnels":2}],"topAds":{"x.com":4},"topThreats":{},"topTunnels":{}}"#).unwrap();
        assert_eq!(d.top_ads["x.com"], 4);
    }
}
