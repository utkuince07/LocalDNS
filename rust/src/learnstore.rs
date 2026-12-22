//! Öğrenilenleri hatırla: hangi sitede hangi bölme yönteminin çalıştığı, hangi sitelerin adına (SNI) bakılarak
//! engellendiği ve yöntemlerin genel başarı sayıları klasöre (ogrenilen.json, eski sürümle aynı biçim) yazılır.
//! Program yeniden açılınca ilk bağlantılar yöntem aramadan, doğrudan çalışan yöntemle açılır. Dosyada yalnızca
//! alan adı aileleri (ör. discord.com) ve yöntem adları vardır; bilgisayar dışına gönderilmez.
//!
//! Ağa göre: sağlayıcılar farklı filtreler kullanır. Bilgiler ağın DNS sunucularından türetilen kısa bir kimlikle
//! (ağ profili) ayrı tutulur; ağ değişince o ağda öğrenilenler kullanılır. Kimlik yalnızca özettir.
use crate::block::{LEARNED, LEARN_DIRTY, SNI_BLOCK, STRAT_WINS};
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::net::IpAddr;
use std::sync::atomic::Ordering;
use std::sync::Mutex;

const KEEP: i64 = 7 * 24 * 3600; // bu kadar süre kullanılmayan bilgi unutulur (engel kalkmış olabilir)
const MAX_NETS: usize = 8;

#[derive(Serialize, Deserialize, Clone)]
struct Entry {
    m: String,
    t: i64,
}

#[derive(Serialize, Deserialize, Default, Clone)]
struct Profile {
    #[serde(default)]
    learned: HashMap<String, Entry>,
    #[serde(default)]
    sni: HashMap<String, i64>,
    #[serde(default)]
    wins: HashMap<String, i64>,
    #[serde(default)]
    t: i64,
}

#[derive(Serialize, Deserialize, Default)]
struct File {
    v: u32,
    #[serde(default)]
    learned: HashMap<String, Entry>,
    #[serde(default)]
    sni: HashMap<String, i64>,
    #[serde(default)]
    wins: HashMap<String, i64>,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    net: String,
    #[serde(default, skip_serializing_if = "HashMap::is_empty")]
    nets: HashMap<String, Profile>,
}

/// şu anki ağın kimliği ve diğer ağların profilleri
static NETS: std::sync::LazyLock<Mutex<(String, HashMap<String, Profile>)>> =
    std::sync::LazyLock::new(Default::default);

fn path() -> std::path::PathBuf {
    crate::config::data_dir().join("ogrenilen.json")
}

/// ağın kimliği: DNS sunucularının sıralı listesinin özeti
fn net_id(servers: &[IpAddr]) -> String {
    if servers.is_empty() {
        return String::new();
    }
    let mut l: Vec<String> = servers.iter().map(|i| i.to_string()).collect();
    l.sort();
    let h = ring::digest::digest(&ring::digest::SHA256, l.join(",").as_bytes());
    crate::util::hex(&h.as_ref()[..6])
}

fn known(m: &str) -> bool {
    crate::desync::STRATEGIES.iter().any(|s| s.id == m)
}

fn prune(nets: &mut HashMap<String, Profile>) {
    let cut = crate::util::unix() - KEEP;
    nets.retain(|_, p| p.t >= cut);
    while nets.len() > MAX_NETS - 1 {
        let Some(oldest) = nets.iter().min_by_key(|(_, p)| p.t).map(|(k, _)| k.clone()) else {
            break;
        };
        nets.remove(&oldest);
    }
}

/// bellekteki bilgiler (şu anki ağ)
fn current() -> Profile {
    let cut = crate::util::unix() - KEEP;
    Profile {
        learned: LEARNED
            .lock()
            .unwrap()
            .iter()
            .filter(|(_, e)| e.1 >= cut)
            .map(|(f, e)| {
                (
                    f.clone(),
                    Entry {
                        m: e.0.clone(),
                        t: e.1,
                    },
                )
            })
            .collect(),
        sni: SNI_BLOCK.lock().unwrap().clone(),
        wins: STRAT_WINS.lock().unwrap().clone(),
        t: crate::util::unix(),
    }
}

fn install(p: Profile) -> usize {
    let cut = crate::util::unix() - KEEP;
    let mut l = LEARNED.lock().unwrap();
    l.clear();
    for (f, e) in p.learned {
        if e.t >= cut && known(&e.m) && !f.is_empty() {
            l.insert(f, (e.m, e.t));
        }
    }
    let n = l.len();
    drop(l);
    let mut w = STRAT_WINS.lock().unwrap();
    w.clear();
    for (m, c) in p.wins {
        if known(&m) && c > 0 {
            w.insert(m, c.min(1000)); // eski başarılar yeni öğrenmeyi bastırmasın
        }
    }
    drop(w);
    let mut s = SNI_BLOCK.lock().unwrap();
    s.clear();
    s.extend(
        p.sni
            .into_iter()
            .filter(|(f, t)| *t >= cut && !f.is_empty()),
    );
    n
}

pub fn load() {
    let Ok(b) = std::fs::read(path()) else { return };
    let Ok(f) = serde_json::from_slice::<File>(&b) else {
        return;
    };
    if f.v != 1 && f.v != 2 {
        return;
    }
    {
        let mut nets = NETS.lock().unwrap();
        nets.0 = f.net.clone();
        nets.1 = f
            .nets
            .into_iter()
            .filter(|(id, _)| !id.is_empty() && *id != f.net)
            .collect();
        prune(&mut nets.1);
    }
    let n = install(Profile {
        learned: f.learned,
        sni: f.sni,
        wins: f.wins,
        t: 0,
    });
    if n > 0 {
        crate::applog!("[i] {n} sitede çalışan yöntem hatırlandı.");
    }
}

pub fn save() {
    if !LEARN_DIRTY.swap(false, Ordering::Relaxed) {
        return;
    }
    let cur = current();
    let (net, nets) = {
        let n = NETS.lock().unwrap();
        (n.0.clone(), n.1.clone())
    };
    let f = File {
        v: 2,
        learned: cur.learned,
        sni: cur.sni,
        wins: cur.wins,
        net,
        nets,
    };
    let p = path();
    let tmp = p.with_extension("tmp");
    if std::fs::write(&tmp, serde_json::to_vec(&f).unwrap_or_default()).is_ok() {
        let _ = std::fs::rename(&tmp, &p);
    }
}

/// ağ değişti: şu anki bilgiler eski ağın profiline kaldırılır, yeni ağınkiler yüklenir. İlk kez tanınan ağ,
/// önceden (ağsız) öğrenilenleri devralır.
pub fn switch_net(servers: &[IpAddr]) {
    let id = net_id(servers);
    if id.is_empty() {
        return;
    }
    let mut nets = NETS.lock().unwrap();
    if nets.0 == id {
        return;
    }
    let prev = std::mem::replace(&mut nets.0, id.clone());
    LEARN_DIRTY.store(true, Ordering::Relaxed);
    if prev.is_empty() {
        return; // ilk tanınan ağ: bellektekiler bu ağındır
    }
    let old = current();
    let next = nets.1.remove(&id).unwrap_or_default();
    nets.1.insert(prev, old);
    prune(&mut nets.1);
    drop(nets);
    let n = install(next);
    if n > 0 {
        crate::applog!("{}", crate::config::tr(&format!("[i] Ağ değişti: bu ağda {n} sitede çalışan yöntem hatırlandı."), &format!("[i] Network changed: working methods remembered for {n} sites on this network.")));
    } else {
        crate::applog!(
            "{}",
            crate::config::tr(
                "[i] Ağ değişti: bu ağda yöntemler yeniden öğrenilecek.",
                "[i] Network changed: methods will be learned again on this network."
            )
        );
    }
}

/// Onarım için: her şey unutulur
pub fn forget() {
    NETS.lock().unwrap().1.clear();
    LEARN_DIRTY.store(false, Ordering::Relaxed);
    let _ = std::fs::remove_file(path());
}

/// açılışta yükle, dakikada bir (değiştiyse) kaydet
pub fn init() {
    load();
    crate::rt().spawn(async {
        let mut t = tokio::time::interval(std::time::Duration::from_secs(60));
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
    fn ids_and_format() {
        let a = net_id(&["1.1.1.1".parse().unwrap(), "8.8.8.8".parse().unwrap()]);
        let b = net_id(&["8.8.8.8".parse().unwrap(), "1.1.1.1".parse().unwrap()]);
        assert_eq!(a, b);
        assert_eq!(a.len(), 12);
        assert_eq!(net_id(&[]), "");
        // eski sürümün dosyası okunur
        let f: File = serde_json::from_str(r#"{"v":2,"learned":{"discord.com":{"m":"tcp","t":1}},"sni":{},"wins":{"tcp":3},"net":"abc","nets":{"def":{"learned":{},"sni":{},"wins":{},"t":5}}}"#).unwrap();
        assert_eq!(f.learned["discord.com"].m, "tcp");
        assert_eq!(f.nets["def"].t, 5);
    }
}
