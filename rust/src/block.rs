//! Engel algılama (Go sürümündeki webblock.go + sniblock.go): bir ad hem sağlayıcının DNS'ine hem güvenli DNS'e
//! sorulur; cevaplar farklıysa ve sağlayıcının adresi sitenin sertifikasını sunmuyorsa site engellidir.
use crate::util::{family, is_local_name, unix};
use std::collections::HashMap;
use std::net::{IpAddr, SocketAddr};
use std::sync::atomic::{AtomicBool, AtomicI64, Ordering};
use std::sync::{Arc, LazyLock, Mutex, RwLock};
use std::time::{Duration, Instant};
use tokio::sync::OnceCell;

pub static WEB_ON: AtomicBool = AtomicBool::new(false);
/// Sağlayıcı DNS'i cevap vermiyorsa bu zamana (unix) kadar sorma; her ad beklemesin
static ISP_BAD: AtomicI64 = AtomicI64::new(0);
static ISP_DNS: RwLock<Vec<IpAddr>> = RwLock::new(Vec::new());

#[derive(Clone)]
struct Verdict {
    blocked: bool,
    isp: Vec<IpAddr>, // engelsiz adlar: sağlayıcının verdiği (doğrulanmış) adresler; CDN'lerde yakın sunucu
    exp: Instant,
}

type Cell = Arc<OnceCell<Verdict>>;
static BLOCKS: LazyLock<Mutex<HashMap<String, Cell>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));

pub fn set_isp_dns(list: Vec<IpAddr>) {
    crate::learnstore::switch_net(&list);
    *ISP_DNS.write().unwrap() = list;
}

pub fn isp_dns() -> Vec<IpAddr> {
    ISP_DNS.read().unwrap().clone()
}

pub fn reset() {
    ISP_BAD.store(0, Ordering::Relaxed);
    BLOCKS.lock().unwrap().clear();
}

fn done(n: &str) -> Option<Verdict> {
    BLOCKS.lock().unwrap().get(n).and_then(|c| c.get().cloned())
}

pub fn web_blocked(n: &str) -> bool {
    done(n).is_some_and(|v| v.blocked)
}

/// Ad engelli mi? İlk soruda sağlayıcı ile güvenli DNS karşılaştırılır; sonuç 10 dakika (CDN: 3 dakika) saklanır.
pub async fn classify(n: &str) -> bool {
    if n.is_empty() || n == "." || !n.contains('.') || is_local_name(n) {
        return false;
    }
    let cell = {
        let mut m = BLOCKS.lock().unwrap();
        let fresh = m
            .get(n)
            .map(|c| c.get().is_none_or(|v| v.exp > Instant::now()))
            .unwrap_or(false);
        if !fresh {
            if m.len() > 20000 {
                m.clear();
            }
            m.insert(n.to_string(), Arc::new(OnceCell::new()));
        }
        m.get(n).unwrap().clone()
    };
    let v = cell
        .get_or_init(|| async {
            let (blocked, isp) = detect(n).await;
            let ttl = if !blocked && !isp.is_empty() {
                180
            } else {
                600
            };
            if blocked {
                crate::applog!("[i] Engelli site algılandı: {n} → tünelden açılacak");
            }
            Verdict {
                blocked,
                isp,
                exp: Instant::now() + Duration::from_secs(ttl),
            }
        })
        .await;
    v.blocked
}

pub fn isp_ips(n: &str) -> Option<Vec<IpAddr>> {
    let v = done(n)?;
    if v.blocked || v.exp < Instant::now() || v.isp.is_empty() {
        return None;
    }
    Some(v.isp)
}

async fn detect(n: &str) -> (bool, Vec<IpAddr>) {
    let servers = isp_dns();
    if servers.is_empty() || unix() < ISP_BAD.load(Ordering::Relaxed) {
        return (false, vec![]);
    }
    let (isp, safe) = tokio::join!(plain_lookup(&servers, n), crate::dns::lookup_ips(n));
    let Some(isp) = isp else {
        ISP_BAD.store(unix() + 60, Ordering::Relaxed);
        return (false, vec![]);
    };
    if safe.is_empty() {
        return (false, vec![]);
    }
    if !blocked_by(&safe, &isp) {
        return (false, isp);
    }
    // adresler farklı ama sağlayıcının adresi sitenin sertifikasını sunuyorsa engel değil (CDN)
    if let Some(ip) = isp.first() {
        if tls_check(*ip, n).await {
            return (false, isp);
        }
    }
    (true, vec![])
}

async fn tls_check(ip: IpAddr, name: &str) -> bool {
    let Ok(sn) = rustls::pki_types::ServerName::try_from(name.to_string()) else {
        return false;
    };
    let r = tokio::time::timeout(Duration::from_millis(1500), async {
        let tcp = tokio::net::TcpStream::connect(SocketAddr::new(ip, 443))
            .await
            .ok()?;
        tokio_rustls::TlsConnector::from(crate::upstream::std_tls(&[]))
            .connect(sn, tcp)
            .await
            .ok()
    })
    .await;
    matches!(r, Ok(Some(_)))
}

/// Güvenli DNS ile sağlayıcının cevabı farklı mı? Aynı /24 ağındaki adresler aynı sayılır.
pub fn blocked_by(safe: &[IpAddr], isp: &[IpAddr]) -> bool {
    if safe.is_empty() {
        return false;
    }
    if isp.is_empty() {
        return true;
    }
    for i in isp {
        for s in safe {
            if i == s {
                return false;
            }
            if let (IpAddr::V4(a), IpAddr::V4(b)) = (i, s) {
                if a.octets()[..3] == b.octets()[..3] {
                    return false;
                }
            }
        }
    }
    true
}

/// Sağlayıcının DNS'ine şifresiz soru. Cevap gelmezse None; NXDOMAIN boş liste.
pub(crate) async fn plain_lookup(servers: &[IpAddr], n: &str) -> Option<Vec<IpAddr>> {
    let q = crate::dnswire::build_query(n, 1);
    for s in servers {
        if let Some(b) =
            crate::upstream::udp_exchange(SocketAddr::new(*s, 53), &q, Duration::from_millis(1500))
                .await
        {
            let rc = b[3] & 0x0f;
            if rc != 0 && rc != 3 {
                continue;
            }
            return Some(crate::dnswire::parse_addrs(&b, 1));
        }
    }
    None
}

pub fn blocked_names() -> Vec<String> {
    let m = BLOCKS.lock().unwrap();
    let mut out: Vec<String> = m
        .iter()
        .filter(|(_, c)| c.get().is_some_and(|v| v.blocked))
        .map(|(n, _)| n.clone())
        .take(50)
        .collect();
    out.sort();
    out
}

// ---------- Adına (SNI) bakılarak engellenen aileler ----------
const SNI_TTL: i64 = 3 * 24 * 3600;
pub(crate) static SNI_BLOCK: LazyLock<Mutex<HashMap<String, i64>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));

pub fn mark_sni_blocked(name: &str) {
    let fam = family(name);
    if fam.is_empty() || is_local_name(name) {
        return;
    }
    let had = {
        let mut m = SNI_BLOCK.lock().unwrap();
        if m.len() > 2000 && !m.contains_key(&fam) {
            m.clear();
        }
        m.insert(fam.clone(), unix()).is_some()
    };
    LEARN_DIRTY.store(true, std::sync::atomic::Ordering::Relaxed);
    if !had {
        crate::applog!("[i] {fam} adına (SNI) bakılarak engelleniyor: bundan sonra bütün adresleri tünelden açılacak");
    }
}

pub fn sni_blocked(name: &str) -> bool {
    let fam = family(name);
    let mut m = SNI_BLOCK.lock().unwrap();
    match m.get(&fam) {
        Some(&t) if unix() - t <= SNI_TTL => true,
        Some(_) => {
            m.remove(&fam);
            false
        }
        None => false,
    }
}

pub fn touch_sni(name: &str) {
    let fam = family(name);
    if let Some(t) = SNI_BLOCK.lock().unwrap().get_mut(&fam) {
        if unix() - *t > 3600 {
            *t = unix();
            LEARN_DIRTY.store(true, std::sync::atomic::Ordering::Relaxed);
        }
    }
}

// ---------- Öğrenilen yöntemler (aile -> çalışan yöntem, son başarı zamanı) ----------
pub static LEARNED: LazyLock<Mutex<HashMap<String, (String, i64)>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));
pub static STRAT_WINS: LazyLock<Mutex<HashMap<String, i64>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));
/// diske yazılmamış değişiklik var (learnstore)
pub static LEARN_DIRTY: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(false);

pub fn learned(fam: &str) -> Option<String> {
    LEARNED.lock().unwrap().get(fam).map(|e| e.0.clone())
}

pub fn note_learned(fam: &str, mode: &str) {
    let now = unix();
    let mut m = LEARNED.lock().unwrap();
    let e = m
        .entry(fam.to_string())
        .or_insert_with(|| (String::new(), 0));
    // saatte bir güncellemek yeter; her bağlantıda diske yazılmasın
    if e.0 != mode || now - e.1 > 3600 {
        LEARN_DIRTY.store(true, std::sync::atomic::Ordering::Relaxed);
    }
    *e = (mode.to_string(), now);
    drop(m);
    *STRAT_WINS
        .lock()
        .unwrap()
        .entry(mode.to_string())
        .or_default() += 1;
}

pub fn forget(fam: &str) {
    if LEARNED.lock().unwrap().remove(fam).is_some() {
        LEARN_DIRTY.store(true, std::sync::atomic::Ordering::Relaxed);
    }
}

pub fn forget_all() {
    LEARNED.lock().unwrap().clear();
    STRAT_WINS.lock().unwrap().clear();
    SNI_BLOCK.lock().unwrap().clear();
    crate::learnstore::forget();
}

#[cfg(test)]
mod tests {
    use super::*;
    fn ips(v: &[&str]) -> Vec<IpAddr> {
        v.iter().map(|s| s.parse().unwrap()).collect()
    }
    #[test]
    fn verdict() {
        assert!(blocked_by(
            &ips(&["162.159.137.232"]),
            &ips(&["195.175.254.2"])
        ));
        assert!(!blocked_by(&ips(&["1.2.3.4"]), &ips(&["1.2.3.9"])));
        assert!(blocked_by(&ips(&["1.2.3.4"]), &[]));
        assert!(!blocked_by(&[], &ips(&["1.2.3.4"])));
    }
}
