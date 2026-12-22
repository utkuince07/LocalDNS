//! DNS hız ölçümü: her sağlayıcıya (DoH ve DoT, bütün adresleri) birkaç soru sorulur, en kısa cevap süresi alınır.
//! "En hızlıları seç" en hızlı iki sağlayıcıyı kullanır (biri engellenirse diğeri cevap verir).
use std::sync::Mutex;
use std::time::{Duration, Instant};

#[derive(Clone, Debug)]
pub struct Result {
    pub id: &'static str,
    pub name: &'static str,
    pub ms: Option<u64>, // None: ulaşılamadı
}

static LAST: Mutex<Vec<Result>> = Mutex::new(Vec::new());
pub static RUNNING: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(false);

pub fn last() -> Vec<Result> {
    LAST.lock().unwrap().clone()
}

/// önce bağlantı kurulur (ilk soru), sonra üç sorunun en kısası alınır
async fn measure(u: std::sync::Arc<crate::upstream::Upstream>) -> Option<u64> {
    let q = crate::dnswire::build_query("example.com", 1);
    let run = async {
        u.ask(&q).await.ok()?;
        let mut best: Option<u64> = None;
        for _ in 0..3 {
            let t0 = Instant::now();
            if u.ask(&q).await.is_ok() {
                let ms = (t0.elapsed().as_millis() as u64).max(1);
                best = Some(best.map_or(ms, |b| b.min(ms)));
            }
        }
        best
    };
    tokio::time::timeout(Duration::from_secs(6), run)
        .await
        .ok()
        .flatten()
}

pub async fn run() -> Vec<Result> {
    if RUNNING.swap(true, std::sync::atomic::Ordering::SeqCst) {
        return last();
    }
    let mut set = tokio::task::JoinSet::new();
    for (i, p) in crate::upstream::PROVIDERS.iter().enumerate() {
        for u in crate::upstream::build_tiers(&[p.id.to_string()], "")
            .into_iter()
            .filter(|u| u.tier <= 1)
        {
            set.spawn(async move { (i, measure(u).await) });
        }
    }
    let mut best: Vec<Option<u64>> = vec![None; crate::upstream::PROVIDERS.len()];
    while let Some(Ok((i, ms))) = set.join_next().await {
        if let Some(ms) = ms {
            best[i] = Some(best[i].map_or(ms, |b| b.min(ms)));
        }
    }
    let mut out: Vec<Result> = crate::upstream::PROVIDERS
        .iter()
        .zip(best)
        .map(|(p, ms)| Result {
            id: p.id,
            name: p.name,
            ms,
        })
        .collect();
    out.sort_by_key(|r| r.ms.unwrap_or(u64::MAX));
    crate::applog!(
        "[i] DNS hız ölçümü: {}",
        out.iter()
            .map(|r| format!(
                "{} {}",
                r.name,
                r.ms.map(|m| format!("{m} ms"))
                    .unwrap_or_else(|| "ulaşılamadı".into())
            ))
            .collect::<Vec<_>>()
            .join(", ")
    );
    *LAST.lock().unwrap() = out.clone();
    RUNNING.store(false, std::sync::atomic::Ordering::SeqCst);
    out
}

/// en hızlı iki sağlayıcı (özel adres korunur). Hiçbirine ulaşılamadıysa seçim değişmez.
pub fn fastest_ids(res: &[Result]) -> Vec<String> {
    res.iter()
        .filter(|r| r.ms.is_some())
        .take(2)
        .map(|r| r.id.to_string())
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn pick() {
        let r = vec![
            Result {
                id: "google",
                name: "Google",
                ms: Some(9),
            },
            Result {
                id: "quad9",
                name: "Quad9",
                ms: Some(20),
            },
            Result {
                id: "adguard",
                name: "AdGuard",
                ms: Some(30),
            },
            Result {
                id: "cloudflare",
                name: "Cloudflare",
                ms: None,
            },
        ];
        assert_eq!(fastest_ids(&r), vec!["google", "quad9"]);
        assert!(fastest_ids(&r[3..]).is_empty());
    }
}
