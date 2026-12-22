//! Motor: bağlanır, keser, ayarları geri alır (Go sürümündeki engine.go).
//!
//! Tek mod (Discord + Web): bütün DNS soruları güvenli DNS'ten çözülür (Windows'ta NRPT "." kuralı). Discord ve
//! engelli algılanan siteler yerel 443/80 dinleyicisiyle tünelden geçer; tarayıcıya proxy betiği (PAC) verilir.
use crate::config::tr;
use crate::{applog, block, dns, sys, tunnel, upstream};
use std::sync::atomic::Ordering;
use std::sync::{LazyLock, Mutex};
use std::time::Duration;

#[derive(Clone, Copy, PartialEq, Eq, Debug)]
pub enum State {
    Off,
    Starting,
    On,
    Stopping,
    Error,
}

#[derive(Clone)]
pub struct Snapshot {
    pub state: State,
    pub msg: String,
    pub since: i64,
    pub admin: bool,
}

struct Inner {
    snap: Snapshot,
    applied: bool,
    tasks: Vec<tokio::task::JoinHandle<()>>,
}

static ENG: LazyLock<Mutex<Inner>> = LazyLock::new(|| {
    Mutex::new(Inner {
        snap: Snapshot {
            state: State::Off,
            msg: String::new(),
            since: 0,
            admin: false,
        },
        applied: false,
        tasks: vec![],
    })
});

/// Açılış temizliği bitmeden kurallara dokunulmaz
pub static BOOT: LazyLock<tokio::sync::Notify> = LazyLock::new(tokio::sync::Notify::new);
pub static BOOTED: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(false);

pub async fn wait_boot() {
    while !BOOTED.load(Ordering::Acquire) {
        let n = BOOT.notified();
        if BOOTED.load(Ordering::Acquire) {
            break;
        }
        n.await;
    }
}

pub fn snapshot() -> Snapshot {
    ENG.lock().unwrap().snap.clone()
}

pub fn set_admin(a: bool) {
    ENG.lock().unwrap().snap.admin = a;
}

fn set(state: State, msg: &str) {
    let mut e = ENG.lock().unwrap();
    e.snap.state = state;
    e.snap.msg = msg.to_string();
}

/// Arka planda bağlanır; ilerleme snapshot()'tan izlenir.
pub fn start() {
    {
        let mut e = ENG.lock().unwrap();
        if !matches!(e.snap.state, State::Off | State::Error) {
            return;
        }
        if !e.snap.admin {
            e.snap.state = State::Error;
            e.snap.msg = if cfg!(windows) {
                tr("Yönetici izni gerekli. LocalDNS'i sağ tıklayıp \"Yönetici olarak çalıştır\" ile aç.", "Administrator permission is required. Right-click LocalDNS and choose \"Run as administrator\".")
            } else {
                tr("Root izni gerekli. LocalDNS'i \"sudo ./localdns\" ile başlat.", "Root permission is required. Start LocalDNS with \"sudo ./localdns\".")
            }
            .into();
            return;
        }
        e.snap.state = State::Starting;
        e.snap.msg.clear();
    }
    crate::config::update(|c| c.mode = "web".into());
    crate::rt().spawn(async {
        wait_boot().await;
        tunnel::reset_voice();
        applog!("--- Discord + Web modu başlatılıyor ---");
        match apply().await {
            Err(err) => {
                applog!("[HATA] {err}");
                teardown().await;
                set(State::Error, &err);
            }
            Ok(msg) => {
                let tasks = vec![tokio::spawn(crate::health::health_loop())];
                {
                    let mut e = ENG.lock().unwrap();
                    e.snap.state = State::On;
                    e.snap.msg = msg;
                    e.snap.since = crate::util::unix();
                    e.tasks = tasks;
                }
                applog!(
                    "[OK] Bağlı: Discord ve engelli siteler (kendiliğinden algılanır) güvenli DNS'ten ({}) çözülüp tünelden açılıyor; engelsiz siteler sağlayıcının yakındaki sunucusundan, olduğu gibi açılıyor.",
                    upstream::label()
                );
                tokio::spawn(async {
                    let h = crate::browserdoh::hits();
                    if !h.is_empty() {
                        applog!("[!] {} tarayıcısında \"güvenli DNS\" açık: bu tarayıcı engelli siteleri açamaz. Tarayıcının ayarlarından kapat (ana sayfada nasıl yapılacağı yazıyor).", crate::browserdoh::names(&h));
                    }
                    if !dns::probe().await {
                        applog!("[!] DNS sunucularına ({}) ulaşılamadı. İnternet bağlantını ya da güvenlik duvarını kontrol et; Ayarlar'dan başka bir DNS sunucusu da seçebilirsin.", upstream::label());
                    }
                });
            }
        }
    });
}

async fn apply() -> Result<String, String> {
    ENG.lock().unwrap().applied = true;
    tunnel::PAC_FETCHES.store(0, Ordering::Relaxed);
    tunnel::BROWSER_CONNS.store(0, Ordering::Relaxed);
    dns::start(crate::PORTS.dns.load(Ordering::Relaxed)).await?;
    block::reset();
    let isp = sys::system_dns_servers();
    if isp.is_empty() {
        applog!(
            "[!] Sağlayıcının DNS sunucusu bulunamadı; engelli siteler kendiliğinden algılanamaz."
        );
    } else {
        applog!(
            "[i] Engel algılama için sağlayıcı DNS'i: {}",
            isp.iter()
                .map(|i| i.to_string())
                .collect::<Vec<_>>()
                .join(", ")
        );
    }
    block::set_isp_dns(isp);
    let sni = tunnel::start_sni().await; // 443 doluysa tarayıcılar yine proxy'den (PAC) geçer
    tunnel::start_http80().await;
    block::WEB_ON.store(true, Ordering::Relaxed);
    let dns_ok = sys::route_on().await;
    let pac_ok = sys::pac_on().await;
    if !dns_ok && !pac_ok {
        return Err(tr(
            "DNS yönlendirmesi ve tarayıcı proxy ayarı kurulamadı",
            "Couldn't set up the DNS redirect or the browser proxy",
        )
        .into());
    }
    let mut msg = tr(
        "Tarayıcın açıksa tamamen kapatıp yeniden aç. Tarayıcıda \"güvenli DNS / DNS-over-HTTPS\" ve tarayıcı VPN'i kapalı olmalı.",
        "If your browser is open, close it completely and reopen it. The browser's \"secure DNS / DNS-over-HTTPS\" and browser VPN must be off.",
    )
    .to_string();
    if !dns_ok {
        msg = tr("Bütün DNS yönlendirmesi kurulamadı; yalnızca proxy ayarını kullanan tarayıcılar çalışır. ", "The full DNS redirect couldn't be set up; only browsers using the proxy will work. ").to_string() + &msg;
    }
    if !pac_ok {
        msg = tr(
            "Tarayıcı proxy ayarı yapılamadı; adresler yine güvenli DNS'ten çözülür. ",
            "The browser proxy couldn't be set; addresses are still resolved via secure DNS. ",
        )
        .to_string()
            + &msg;
    }
    if !sni {
        if !pac_ok {
            return Err(tr("443 portu başka bir program tarafından kullanılıyor ve tarayıcı proxy ayarı yapılamadı", "Port 443 is used by another program and the browser proxy couldn't be set").into());
        }
        msg = tr("443 portu başka bir program tarafından kullanılıyor: Discord uygulaması bağlanamayabilir, tarayıcılar proxy'den çalışır. ", "Port 443 is used by another program: the Discord app may not connect; browsers work through the proxy. ").to_string() + &msg;
    }
    Ok(msg)
}

async fn teardown() {
    let (tasks, applied) = {
        let mut e = ENG.lock().unwrap();
        e.snap.since = 0;
        (
            std::mem::take(&mut e.tasks),
            std::mem::replace(&mut e.applied, false),
        )
    };
    for t in tasks {
        t.abort();
    }
    block::WEB_ON.store(false, Ordering::Relaxed);
    tunnel::stop_http80();
    tunnel::stop_sni();
    dns::stop();
    if applied {
        sys::restore().await;
    }
}

pub fn stop() {
    {
        let mut e = ENG.lock().unwrap();
        if e.snap.state != State::On {
            return;
        }
        e.snap.state = State::Stopping;
        e.snap.msg.clear();
    }
    crate::rt().spawn(async {
        teardown().await;
        dns::flush_cache();
        applog!("[OK] Bağlantı kesildi, ayarlar geri alındı.");
        set(State::Off, "");
    });
}

pub fn toggle() {
    match snapshot().state {
        State::On => stop(),
        State::Off | State::Error => start(),
        _ => {}
    }
}

/// Kapanışta eşzamanlı temizlik (bir kez)
pub fn shutdown() {
    static ONCE: std::sync::Once = std::sync::Once::new();
    ONCE.call_once(|| {
        applog!("[i] Kapatılıyor…");
        let st = snapshot().state;
        if !matches!(st, State::Off | State::Error) {
            crate::rt().block_on(async {
                tokio::time::timeout(Duration::from_secs(10), teardown())
                    .await
                    .ok()
            });
        }
    });
}

/// Onarım: bağlıysa keser, DNS ve proxy ayarlarını geri alır, öğrenilen yöntemleri unutur
pub fn repair() {
    crate::rt().spawn(async {
        wait_boot().await;
        if snapshot().state == State::On {
            stop();
            for _ in 0..100 {
                if snapshot().state == State::Off {
                    break;
                }
                tokio::time::sleep(Duration::from_millis(100)).await;
            }
        }
        applog!("[i] DNS ve proxy ayarları geri alınıyor…");
        sys::restore().await;
        sys::restore_legacy().await;
        block::forget_all();
        applog!("[OK] Onarım tamamlandı.");
    });
}

/// Bağlantıyı kesip yeniden kurar (DNS sunucusu değişince)
pub fn restart() {
    if snapshot().state != State::On {
        return;
    }
    crate::rt().spawn(async {
        stop();
        for _ in 0..100 {
            if snapshot().state == State::Off {
                break;
            }
            tokio::time::sleep(Duration::from_millis(100)).await;
        }
        start();
    });
}
