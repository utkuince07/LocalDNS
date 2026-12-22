//! DNS: yalnızca 127.0.0.1'de dinleyen, önbellekli, güvenli DNS'e soran sunucu (Go sürümündeki dns.go).
use crate::dnswire::*;
use crate::upstream::{self, Upstream};
use std::collections::{HashMap, HashSet};
use std::net::{IpAddr, SocketAddr};
use std::sync::atomic::{AtomicBool, AtomicI64, Ordering};
use std::sync::{Arc, LazyLock, Mutex};
use std::time::{Duration, Instant};
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, UdpSocket};
use tokio::sync::OnceCell;

// ---------- İstatistik ----------
#[derive(Clone)]
pub struct RecentItem {
    pub t: i64,
    pub name: String,
    pub typ: String,
    pub src: String,
    pub ms: i64,
}

pub struct Stats {
    pub total: AtomicI64,
    pub hits: AtomicI64,
    pub stale: AtomicI64,
    pub errors: AtomicI64,
    pub tunnels: AtomicI64,
    pub failures: AtomicI64,
    pub sum_ms: AtomicI64,
}

pub static STATS: Stats = Stats {
    total: AtomicI64::new(0),
    hits: AtomicI64::new(0),
    stale: AtomicI64::new(0),
    errors: AtomicI64::new(0),
    tunnels: AtomicI64::new(0),
    failures: AtomicI64::new(0),
    sum_ms: AtomicI64::new(0),
};

struct Seen {
    recent: Vec<RecentItem>,
    dns: HashSet<String>,
    tun: HashMap<String, String>,
}

static SEEN: LazyLock<Mutex<Seen>> = LazyLock::new(|| {
    Mutex::new(Seen {
        recent: Vec::new(),
        dns: HashSet::new(),
        tun: HashMap::new(),
    })
});

pub fn log_query(name: &str, typ: &str, src: &str, ms: i64) {
    let mut s = SEEN.lock().unwrap();
    s.recent.insert(
        0,
        RecentItem {
            t: crate::util::unix_ms(),
            name: name.into(),
            typ: typ.into(),
            src: src.into(),
            ms,
        },
    );
    s.recent.truncate(40);
    if typ == "TÜNEL" {
        if let Some((h, _)) = name.rsplit_once(':') {
            if s.tun.len() > 4000 {
                s.tun.clear();
            }
            s.tun.insert(h.to_string(), src.to_string());
        }
    } else if typ != "HTTP" {
        if s.dns.len() > 4000 {
            s.dns.clear();
        }
        s.dns.insert(name.to_string());
    }
}

pub fn recent() -> Vec<RecentItem> {
    SEEN.lock().unwrap().recent.clone()
}

/// Bu ad (ya da www. hali) için DNS sorusu geldi mi, son tünel sonucu ne?
pub fn seen_host(host: &str) -> (bool, String) {
    let s = SEEN.lock().unwrap();
    let mut dns = false;
    let mut tun = String::new();
    for n in [host.to_string(), format!("www.{host}")] {
        dns |= s.dns.contains(&n);
        if tun.is_empty() {
            if let Some(t) = s.tun.get(&n) {
                tun = t.clone();
            }
        }
    }
    (dns, tun)
}

// ---------- Önbellek ----------
struct Entry {
    buf: Vec<u8>,
    offs: Vec<usize>,
    ttls: Vec<u32>,
    t: Instant,
    exp: Instant,
}

type Flight = Arc<OnceCell<Result<(Vec<u8>, Option<Arc<Upstream>>), String>>>;

static CACHE: LazyLock<Mutex<HashMap<String, Arc<Entry>>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));
static INFLIGHT: LazyLock<Mutex<HashMap<String, Flight>>> =
    LazyLock::new(|| Mutex::new(HashMap::new()));

pub fn cache_store(key: &str, buf: &[u8]) {
    let rcode = buf[3] & 15;
    if rcode != 0 && rcode != 3 {
        return; // yalnızca NOERROR ve NXDOMAIN
    }
    let offs = ttl_offsets(buf);
    let ttls: Vec<u32> = offs
        .iter()
        .map(|&o| u32::from_be_bytes([buf[o], buf[o + 1], buf[o + 2], buf[o + 3]]))
        .collect();
    let min_t = ttls.iter().copied().min().unwrap_or(60);
    let ttl = min_t.clamp(30, 3600);
    let now = Instant::now();
    let mut c = CACHE.lock().unwrap();
    if c.len() > 20000 {
        let drop: Vec<String> = c.keys().take(5000).cloned().collect();
        for k in drop {
            c.remove(&k);
        }
    }
    c.insert(
        key.to_string(),
        Arc::new(Entry {
            buf: buf.to_vec(),
            offs,
            ttls,
            t: now,
            exp: now + Duration::from_secs(ttl as u64),
        }),
    );
}

fn from_cache(e: &Entry, id: &[u8], stale: bool) -> Vec<u8> {
    let mut out = e.buf.clone();
    let age = e.t.elapsed().as_secs() as u32;
    for (i, &o) in e.offs.iter().enumerate() {
        let v = if stale {
            30
        } else if e.ttls[i] > age + 1 {
            e.ttls[i] - age
        } else {
            1
        };
        out[o..o + 4].copy_from_slice(&v.to_be_bytes());
    }
    out[0..2].copy_from_slice(id);
    out
}

pub fn flush_cache() {
    CACHE.lock().unwrap().clear();
}

pub fn cache_size() -> usize {
    CACHE.lock().unwrap().len()
}

// ---------- Çözümleme ----------
pub async fn resolve(query: &[u8]) -> Vec<u8> {
    let t0 = Instant::now();
    let Some(q) = parse_question(query) else {
        return servfail(query, None);
    };
    if let Some(src) = crate::adblock::listed_by(&q.name) {
        STATS.total.fetch_add(1, Ordering::Relaxed);
        log_query(&q.name, &type_name(q.qtype), src, 0);
        return null_answer(query, &q);
    }
    let id = [query[0], query[1]];
    let e = CACHE.lock().unwrap().get(&q.key).cloned();
    let (out, src) = if let Some(e) = e.as_ref().filter(|e| e.exp > t0) {
        STATS.hits.fetch_add(1, Ordering::Relaxed);
        (from_cache(e, &id, false), "cache".to_string())
    } else {
        let cell = INFLIGHT
            .lock()
            .unwrap()
            .entry(q.key.clone())
            .or_default()
            .clone();
        let r = cell
            .get_or_init(|| upstream::race(query, &q.key))
            .await
            .clone();
        {
            let mut m = INFLIGHT.lock().unwrap();
            if m.get(&q.key).is_some_and(|c| Arc::ptr_eq(c, &cell)) {
                m.remove(&q.key);
            }
        }
        match (r, e) {
            (Ok((_, None)), Some(e)) => {
                // son çare (sağlayıcının DNS'i) yerine eski ama şifreli yoldan gelmiş kayıt
                STATS.stale.fetch_add(1, Ordering::Relaxed);
                (from_cache(&e, &id, true), "stale".into())
            }
            (Ok((b, u)), _) => {
                let mut out = b;
                out[0..2].copy_from_slice(&id);
                (
                    out,
                    u.map(|u| u.name.clone())
                        .unwrap_or_else(|| "sağlayıcı DNS'i".into()),
                )
            }
            (Err(_), Some(e)) => {
                STATS.stale.fetch_add(1, Ordering::Relaxed);
                (from_cache(&e, &id, true), "stale".into())
            }
            (Err(_), None) => {
                STATS.errors.fetch_add(1, Ordering::Relaxed);
                (servfail(query, Some(&q)), "error".into())
            }
        }
    };
    let ms = t0.elapsed().as_millis() as i64;
    STATS.total.fetch_add(1, Ordering::Relaxed);
    STATS.sum_ms.fetch_add(ms, Ordering::Relaxed);
    log_query(&q.name, &type_name(q.qtype), &src, ms);
    out
}

pub async fn lookup_ips(host: &str) -> Vec<IpAddr> {
    if let Ok(ip) = host.parse::<IpAddr>() {
        return vec![ip];
    }
    parse_addrs(&resolve(&build_query(host, 1)).await, 1)
}

pub async fn lookup_ip6(host: &str) -> Vec<IpAddr> {
    if host.parse::<IpAddr>().is_ok() {
        return vec![];
    }
    parse_addrs(&resolve(&build_query(host, 28)).await, 28)
}

/// 443 dinleyicisi açıkken DNS yönlendirmesi yapılır
pub static OVERRIDE_ON: AtomicBool = AtomicBool::new(false);
/// DNS yönlendirmesinin öz-denetimi: bu ada 127.0.0.2 döner
pub static CHECK_NAME: Mutex<String> = Mutex::new(String::new());
pub static CHECK_HITS: AtomicI64 = AtomicI64::new(0);

pub async fn answer(query: &[u8]) -> Vec<u8> {
    let q = parse_question(query);
    if let Some(q) = &q {
        let cn = CHECK_NAME.lock().unwrap().clone();
        if !cn.is_empty() && q.name == cn {
            CHECK_HITS.fetch_add(1, Ordering::Relaxed);
            return local_answer(query, q, 2);
        }
    }
    if !OVERRIDE_ON.load(Ordering::Relaxed) {
        return resolve(query).await;
    }
    let Some(q) = q else {
        return resolve(query).await;
    };
    if crate::adblock::listed_by(&q.name).is_some() {
        return resolve(query).await; // reklam ya da zararlı site: engel cevabı (tünele de alınmaz)
    }
    let web = crate::block::WEB_ON.load(Ordering::Relaxed);
    if web && matches!(q.qtype, 1 | 28 | 65) {
        crate::block::classify(&q.name).await; // engelli mi? (sağlayıcı DNS'i ile karşılaştırılır)
    }
    if !crate::tunnel::is_overridden(&q.name) {
        if web {
            if let Some(out) = isp_answer(query, &q) {
                return out;
            }
        }
        return resolve(query).await;
    }
    STATS.total.fetch_add(1, Ordering::Relaxed);
    log_query(&q.name, &type_name(q.qtype), "yerel → tünel", 0);
    local_answer(query, &q, 1)
}

/// Engelsiz bulunan ad için sağlayıcının verdiği (doğrulanmış) yakın sunucu adresleri; AAAA boş cevaplanır
fn isp_answer(query: &[u8], q: &Question) -> Option<Vec<u8>> {
    if q.qtype != 1 && q.qtype != 28 {
        return None;
    }
    let ips = crate::block::isp_ips(&q.name)?;
    STATS.total.fetch_add(1, Ordering::Relaxed);
    log_query(
        &q.name,
        &type_name(q.qtype),
        crate::config::tr("sağlayıcı (yakın sunucu)", "ISP (nearby server)"),
        0,
    );
    Some(ip_answer(query, q, &ips, 60))
}

// ---------- Sunucu (UDP + TCP, yalnızca 127.0.0.1) ----------
static SERVER: Mutex<Option<tokio::task::JoinHandle<()>>> = Mutex::new(None);

pub async fn start(port: u16) -> Result<(), String> {
    if SERVER.lock().unwrap().is_some() {
        return Ok(());
    }
    let addr: SocketAddr = ([127, 0, 0, 1], port).into();
    let u = UdpSocket::bind(addr)
        .await
        .map_err(|e| crate::port_err("DNS", port, &e))?;
    let t = TcpListener::bind(addr)
        .await
        .map_err(|e| crate::port_err("DNS", port, &e))?;
    let u = Arc::new(u);
    let h = tokio::spawn(async move {
        let udp = async {
            let mut buf = vec![0u8; 4096];
            loop {
                let Ok((n, from)) = u.recv_from(&mut buf).await else {
                    // Windows: karşı taraf kapanınca (ICMP) recv hata verebilir; dinlemeyi sürdür
                    tokio::time::sleep(Duration::from_millis(5)).await;
                    continue;
                };
                if n < 12 {
                    continue;
                }
                let (msg, u) = (buf[..n].to_vec(), u.clone());
                tokio::spawn(async move {
                    let mut out = answer(&msg).await;
                    if out.len() > 1232 {
                        out = truncate_resp(&out);
                    }
                    let _ = u.send_to(&out, from).await;
                });
            }
        };
        let tcp = async {
            loop {
                if let Ok((c, _)) = t.accept().await {
                    tokio::spawn(tcp_conn(c));
                }
            }
        };
        tokio::join!(udp, tcp);
    });
    *SERVER.lock().unwrap() = Some(h);
    crate::applog!("[OK] DNS sunucusu {addr} (UDP+TCP)");
    Ok(())
}

async fn tcp_conn(mut c: tokio::net::TcpStream) {
    loop {
        let r = tokio::time::timeout(Duration::from_secs(10), async {
            let mut l = [0u8; 2];
            c.read_exact(&mut l).await?;
            let mut msg = vec![0u8; u16::from_be_bytes(l) as usize];
            c.read_exact(&mut msg).await?;
            Ok::<_, std::io::Error>(msg)
        })
        .await;
        let Ok(Ok(msg)) = r else { return };
        if msg.len() < 12 {
            continue;
        }
        let out = answer(&msg).await;
        let mut w = (out.len() as u16).to_be_bytes().to_vec();
        w.extend_from_slice(&out);
        if c.write_all(&w).await.is_err() {
            return;
        }
    }
}

pub fn stop() {
    if let Some(h) = SERVER.lock().unwrap().take() {
        h.abort(); // görev düşünce soketler kapanır
    }
}

/// DoH sunucularına ulaşılabiliyor mu?
pub async fn probe() -> bool {
    let r = resolve(&build_query("example.com", 1)).await;
    r[3] & 15 == 0
}
