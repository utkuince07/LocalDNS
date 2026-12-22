//! LocalDNS (Rust): Discord'u ve erişim engelli siteleri VPN'siz açar. Tek program: motor ve arayüz (ui.html).
//! Windows'ta arayüz kendi penceresinde (WebView2) ve tepside; Linux / macOS'ta tarayıcıda açılır.
#![cfg_attr(all(windows, not(debug_assertions)), windows_subsystem = "windows")]

mod adblock;
mod api;
mod autostart;
mod block;
mod browserdoh;
mod config;
mod desync;
mod dns;
mod dnswire;
mod doctor;
mod engine;
mod health;
mod history;
mod hotkey;
mod i18n;
mod install;
mod learnstore;
#[macro_use]
mod log;
#[cfg(test)]
mod e2e_test;
mod netget;
mod notify;
mod sitetest;
mod speed;
mod sys;
mod tunnel;
mod update;
mod upstream;
mod util;
#[cfg(windows)]
mod window;

use std::sync::atomic::{AtomicBool, AtomicU16, AtomicU64, Ordering};
use std::sync::OnceLock;

pub static CONSOLE: AtomicBool = AtomicBool::new(false);
/// Bilgisayar açılınca (otomatik başlatma) pencere gösterilmez, yalnızca tepsi simgesi
pub static START_HIDDEN: AtomicBool = AtomicBool::new(false);
/// Parçalar arası bekleme (ms) ve ilk ServerHello bekleme süresi
pub static DELAY_MS: AtomicU64 = AtomicU64::new(5);
pub static HELLO_TIMEOUT_MS: AtomicU64 = AtomicU64::new(5000);

pub struct Ports {
    pub dns: AtomicU16,
    pub tls: AtomicU16,
    pub http: AtomicU16,
    pub proxy: AtomicU16,
    pub ui: AtomicU16,
}

pub static PORTS: Ports = Ports {
    dns: AtomicU16::new(53),
    tls: AtomicU16::new(443),
    http: AtomicU16::new(80),
    proxy: AtomicU16::new(8153),
    ui: AtomicU16::new(8053),
};

static RT: OnceLock<tokio::runtime::Runtime> = OnceLock::new();

/// Motorun iş parçacıkları: iki çalışan yeter (bellek ve işlemci az)
pub fn rt() -> &'static tokio::runtime::Runtime {
    RT.get_or_init(|| {
        tokio::runtime::Builder::new_multi_thread()
            .worker_threads(2)
            .max_blocking_threads(4)
            .thread_stack_size(512 * 1024)
            .thread_name("localdns")
            .enable_all()
            .build()
            .expect("çalışma ortamı")
    })
}

pub fn port_err(what: &str, port: u16, e: &std::io::Error) -> String {
    let s = match e.kind() {
        std::io::ErrorKind::AddrInUse => "portu başka bir program kullanıyor".to_string(),
        std::io::ErrorKind::PermissionDenied => "izin yok".to_string(),
        _ => e.to_string(),
    };
    format!("{what} ({port}. port) açılamadı: {s}")
}

pub fn open_path(p: &std::path::Path) {
    #[cfg(windows)]
    let _ = std::process::Command::new("explorer.exe").arg(p).spawn();
    #[cfg(target_os = "macos")]
    let _ = std::process::Command::new("open").arg(p).spawn();
    #[cfg(all(unix, not(target_os = "macos")))]
    let _ = std::process::Command::new("xdg-open").arg(p).spawn();
}

struct Args {
    after_update: bool,
    start: bool,
    headless: bool,
    #[cfg_attr(not(windows), allow(dead_code))]
    install: bool,
    #[cfg_attr(not(windows), allow(dead_code))]
    uninstall: bool,
    #[cfg_attr(not(windows), allow(dead_code))]
    quiet: bool,
}

fn args() -> Args {
    let mut a = Args {
        after_update: false,
        start: false,
        headless: false,
        install: false,
        uninstall: false,
        quiet: false,
    };
    let mut it = std::env::args().skip(1);
    while let Some(x) = it.next() {
        let mut num = |p: &AtomicU16| {
            if let Some(v) = it.next().and_then(|v| v.parse().ok()) {
                p.store(v, Ordering::Relaxed);
            }
        };
        match x.trim_start_matches('-') {
            "port" => num(&PORTS.dns),
            "tls" => num(&PORTS.tls),
            "http" => num(&PORTS.http),
            "proxy" => num(&PORTS.proxy),
            "ui" => num(&PORTS.ui),
            "start" => {
                a.start = true;
                let _ = it.next(); // eski sürümlerin "-start web" biçimi
            }
            "headless" => a.headless = true,
            "install" => a.install = true,
            "uninstall" => a.uninstall = true,
            "quiet" => a.quiet = true,
            "after-update" => a.after_update = true,
            "autostart" | "hidden" | "tray" | "minimized" => {
                START_HIDDEN.store(true, Ordering::Relaxed)
            }
            "console" => CONSOLE.store(true, Ordering::Relaxed),
            "test" => {
                // deneme: sistem ayarlarına dokunmaz, yönetici izni istemez, ayrı portlar
                sys::DRY.store(true, Ordering::Relaxed);
                CONSOLE.store(true, Ordering::Relaxed);
                for (p, v) in [
                    (&PORTS.dns, 5353),
                    (&PORTS.tls, 8443),
                    (&PORTS.http, 8080),
                    (&PORTS.proxy, 8154),
                    (&PORTS.ui, 8054),
                ] {
                    p.store(v, Ordering::Relaxed);
                }
            }
            _ => {}
        }
    }
    a
}

fn main() {
    let mut a = args();
    config::init();
    let rt = rt();
    // Windows kurulumu: "--uninstall" (Ayarlar > Uygulamalar'dan kaldır), "--install" ya da "LocalDNS-Setup….exe"
    #[cfg(windows)]
    {
        if a.uninstall {
            install::run_uninstall(rt, a.quiet);
            return;
        }
        if install::run_setup(a.install) {
            return;
        }
        std::thread::spawn(install::sync);
    }
    let ui_port = PORTS.ui.load(Ordering::Relaxed);
    // Güncellemeden sonra: eski sürümün kapanmasını bekle (en çok 30 sn)
    let mut bound = rt.block_on(api::start(ui_port));
    if a.after_update {
        for _ in 0..60 {
            if bound {
                break;
            }
            std::thread::sleep(std::time::Duration::from_millis(500));
            bound = rt.block_on(api::start(ui_port));
        }
        update::cleanup_old();
    }
    // Tek kopya: LocalDNS zaten açıksa onun penceresi öne gelir. Açılışta başlatılan penceresiz kopya çalışıyorsa
    // (Linux / macOS servisi) o kapanır, bu kopya (bağlıysa bağlanarak) yerini alır.
    if !bound {
        match api::ask_show(ui_port) {
            api::Other::Shown => return,
            api::Other::Headless(_) if a.headless => return,
            api::Other::Headless(on) => {
                if api::ask_handover(ui_port) {
                    for _ in 0..30 {
                        std::thread::sleep(std::time::Duration::from_millis(500));
                        bound = rt.block_on(api::start(ui_port));
                        if bound {
                            break;
                        }
                    }
                    a.start |= on;
                }
            }
            api::Other::None => {}
        }
    }
    if !bound {
        applog!("[!] {ui_port}. port başka bir program tarafından kullanılıyor; tarayıcı proxy betiği sunulamayacak.");
    }
    applog!("LocalDNS {} (Rust) açıldı.", env!("CARGO_PKG_VERSION"));
    if let Err(e) = rt.block_on(tunnel::start_proxy()) {
        applog!("[!] {e}");
    }
    let c = config::get();
    if let Err(e) = upstream::set_servers(&c.dns, &c.dns_custom) {
        applog!("[!] {e}");
    }
    adblock::init();
    learnstore::init();
    history::init();
    if !a.headless {
        hotkey::init();
    }
    let admin = sys::is_admin();
    engine::set_admin(admin);
    rt.spawn(async move {
        sys::boot(admin).await;
        if admin {
            let _ = tokio::task::spawn_blocking(autostart::sync).await;
        }
        engine::BOOTED.store(true, Ordering::Release);
        engine::BOOT.notify_waiters();
    });
    if !sys::DRY.load(Ordering::Relaxed) {
        rt.spawn(update::background_check());
    }
    if a.start || c.auto_connect {
        engine::start();
    }
    if a.headless {
        api::HEADLESS.store(true, Ordering::Relaxed);
        wait_quit(rt);
    } else {
        run_ui(rt);
    }
    engine::shutdown();
    notify::cleanup();
    learnstore::save();
    history::save();
    update::relaunch_pending();
}

/// Ctrl+C, sistemin kapatma isteği ya da arayüzden Çıkış gelene kadar bekler
fn wait_quit(rt: &tokio::runtime::Runtime) {
    rt.block_on(async {
        #[cfg(unix)]
        let term = async {
            match tokio::signal::unix::signal(tokio::signal::unix::SignalKind::terminate()) {
                Ok(mut s) => {
                    s.recv().await;
                }
                Err(_) => std::future::pending().await,
            }
        };
        #[cfg(not(unix))]
        let term = std::future::pending::<()>();
        tokio::select! {
            _ = tokio::signal::ctrl_c() => {}
            _ = api::QUIT.notified() => {}
            _ = term => {}
        }
    });
}

/// Arayüz: Windows'ta pencere ve tepsi; Linux / macOS'ta tarayıcıda açılır, program Ctrl+C ya da arayüzdeki
/// Çıkış ile kapanır.
fn run_ui(rt: &tokio::runtime::Runtime) {
    #[cfg(windows)]
    {
        let _ = rt;
        if let Err(e) = window::run() {
            applog!("[HATA] Pencere açılamadı: {e}");
        }
    }
    #[cfg(not(windows))]
    {
        let url = api::ui_url();
        // anahtar yalnızca deneme kipinde ekrana yazılır (gerçek kullanımda tarayıcıya doğrudan verilir)
        let shown = if sys::DRY.load(Ordering::Relaxed) {
            url.as_str()
        } else {
            url.split('#').next().unwrap_or(&url)
        };
        println!("LocalDNS arayüzü: {shown}");
        if !START_HIDDEN.load(Ordering::Relaxed) {
            api::open_ui();
        }
        wait_quit(rt);
    }
}
