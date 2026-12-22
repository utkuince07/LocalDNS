//! Kayıt: son 200 satır bellekte (arayüz için), hepsi dosyaya (log.txt, 1 MB'ı geçerse açılışta silinir).
use std::io::Write;
use std::sync::Mutex;

static LINES: Mutex<Vec<String>> = Mutex::new(Vec::new());
static VERSION: std::sync::atomic::AtomicU64 = std::sync::atomic::AtomicU64::new(0);

pub fn applog(msg: String) {
    let now = crate::util::now_local();
    let line = format!("{}  {}", now.hms(), msg);
    {
        let mut l = LINES.lock().unwrap();
        l.push(line.clone());
        if l.len() > 200 {
            let n = l.len() - 200;
            l.drain(..n);
        }
    }
    VERSION.fetch_add(1, std::sync::atomic::Ordering::Relaxed);
    if let Ok(mut f) = std::fs::OpenOptions::new()
        .create(true)
        .append(true)
        .open(crate::config::log_file())
    {
        let _ = write!(f, "{} {}\r\n", now.ymd(), line);
    }
    if crate::CONSOLE.load(std::sync::atomic::Ordering::Relaxed) {
        println!("{line}");
    }
}

#[macro_export]
macro_rules! applog {
    ($($t:tt)*) => { $crate::log::applog(format!($($t)*)) };
}

pub fn recent(n: usize) -> Vec<String> {
    let l = LINES.lock().unwrap();
    l[l.len().saturating_sub(n)..].to_vec()
}

/// Kayıt değişti mi? (arayüz yalnızca değişince yeniden çizer)
pub fn version() -> u64 {
    VERSION.load(std::sync::atomic::Ordering::Relaxed)
}
