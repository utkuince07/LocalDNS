// LocalDNS penceresi (Tauri). Motor (LocalDNS.exe, Go) bu programı başlatır; burada yalnızca pencere ve
// sistem tepsisi vardır. Arayüz motorun 127.0.0.1 adresinden yüklenir, tepsi menüsü motorun yerel API'sini
// kullanır. Motor kapanırsa bu program da kapanır.
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::io::{Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::sync::atomic::{AtomicBool, AtomicU16, Ordering};
use std::thread;
use std::time::Duration;

use tauri::menu::{CheckMenuItem, Menu, MenuItem, PredefinedMenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIcon, TrayIconBuilder, TrayIconEvent};
use tauri::{AppHandle, Manager, Url, WebviewUrl, WebviewWindowBuilder, WindowEvent};

static PORT: AtomicU16 = AtomicU16::new(8053);
/// Windows açılışında görevden başlatıldı: pencere gösterilmez, yalnızca tepsi simgesi
static HIDDEN: AtomicBool = AtomicBool::new(false);

/// Motorun yerel API'sine istek. HTTP/1.0: cevap parçalı (chunked) gelmez, bağlantı sonunda biter.
fn api(method: &str, path: &str, body: &str) -> Option<String> {
    let port = PORT.load(Ordering::Relaxed);
    let addr = SocketAddr::from(([127, 0, 0, 1], port));
    let mut s = TcpStream::connect_timeout(&addr, Duration::from_secs(1)).ok()?;
    s.set_read_timeout(Some(Duration::from_secs(5))).ok()?;
    s.set_write_timeout(Some(Duration::from_secs(5))).ok()?;
    let req = format!(
        "{method} {path} HTTP/1.0\r\nHost: 127.0.0.1:{port}\r\nx-localdns: 1\r\n\
         Content-Type: application/json\r\nContent-Length: {}\r\n\r\n{body}",
        body.len()
    );
    s.write_all(req.as_bytes()).ok()?;
    let mut out = Vec::new();
    s.read_to_end(&mut out).ok()?;
    let text = String::from_utf8_lossy(&out).into_owned();
    let (head, rest) = text.split_once("\r\n\r\n")?;
    if head.split(' ').nth(1) != Some("200") {
        return None;
    }
    Some(rest.to_string())
}

fn stats() -> Option<serde_json::Value> {
    serde_json::from_str(&api("GET", "/api/stats", "")?).ok()
}

fn mode_name(mode: &str) -> &'static str {
    if mode == "web" {
        "Web"
    } else {
        "Discord"
    }
}

/// Pencere gizliyken WebView2'den belleği azaltmasını ister (görünür olunca normale döner).
/// Microsoft'un önerisi: uygulama görünmezken "Low" hedefi; sayfa ve davranış değişmez.
#[cfg(windows)]
fn webview_memory_low(w: &tauri::WebviewWindow, low: bool) {
    let _ = w.with_webview(move |wv| unsafe {
        use webview2_com::Microsoft::Web::WebView2::Win32::{
            ICoreWebView2_19, COREWEBVIEW2_MEMORY_USAGE_TARGET_LEVEL_LOW, COREWEBVIEW2_MEMORY_USAGE_TARGET_LEVEL_NORMAL,
        };
        use windows_core::Interface;
        if let Ok(core) = wv.controller().CoreWebView2() {
            if let Ok(c) = core.cast::<ICoreWebView2_19>() {
                let level = if low { COREWEBVIEW2_MEMORY_USAGE_TARGET_LEVEL_LOW } else { COREWEBVIEW2_MEMORY_USAGE_TARGET_LEVEL_NORMAL };
                let _ = c.SetMemoryUsageTargetLevel(level);
            }
        }
    });
}
#[cfg(not(windows))]
fn webview_memory_low(_: &tauri::WebviewWindow, _: bool) {}

fn show(app: &AppHandle) {
    if let Some(w) = app.get_webview_window("main") {
        webview_memory_low(&w, false);
        let _ = w.show();
        let _ = w.unminimize();
        let _ = w.set_focus();
        // Sayfa yeniden görünür: hemen yenilesin
        let _ = w.eval("window.ldVis&&ldVis(true)");
    }
}

/// Tepsi menüsü: bağlıysa kes, değilse son seçilen modla bağlan
fn toggle_connection() {
    thread::spawn(|| {
        let Some(s) = stats() else { return };
        if s["state"].as_str() == Some("açık") {
            api("POST", "/api/stop", "{}");
        } else {
            let mode = s["mode"].as_str().unwrap_or("discord");
            api("POST", "/api/start", &serde_json::json!({ "mode": mode }).to_string());
        }
    });
}

/// Tepsiden mod seçimi: bağlıysa motor yeni modla yeniden bağlanır
fn switch_mode(mode: &'static str) {
    thread::spawn(move || {
        api("POST", "/api/mode/switch", &serde_json::json!({ "mode": mode }).to_string());
    });
}

/// Çıkış: motor bağlantıyı keser, ayarları geri alır ve kapanır; pencere de kapanır
fn quit(app: &AppHandle) {
    let app = app.clone();
    thread::spawn(move || {
        api("POST", "/api/quit", "{}");
        thread::sleep(Duration::from_millis(200));
        app.exit(0);
    });
}

/// Motorun durumunu izler: tepsi menüsünü ve ipucunu günceller, "öne gel" isteğinde pencereyi gösterir,
/// motor kapanınca programı kapatır.
fn watch(
    app: AppHandle,
    open: MenuItem<tauri::Wry>,
    toggle: MenuItem<tauri::Wry>,
    quit_item: MenuItem<tauri::Wry>,
    modes: [CheckMenuItem<tauri::Wry>; 2],
    tray: TrayIcon<tauri::Wry>,
) {
    let mut last_mode = (String::new(), true, false);
    let mut fails = 0;
    let mut last_en = false;
    let mut last_show: Option<u64> = None;
    let mut last = (String::new(), String::new(), true);
    loop {
        thread::sleep(Duration::from_millis(1000));
        let Some(s) = stats() else {
            fails += 1;
            if fails >= 6 {
                app.exit(0);
                return;
            }
            continue;
        };
        fails = 0;
        let state = s["state"].as_str().unwrap_or("");
        let name = mode_name(s["mode"].as_str().unwrap_or("discord"));
        let busy = matches!(state, "başlıyor" | "duruyor");
        let en = s["prefs"]["lang"].as_str() == Some("en");
        let (label, tip) = match (state, en) {
            ("açık", false) => ("Bağlantıyı kes".to_string(), format!("LocalDNS – Bağlı ({name} modu)")),
            ("açık", true) => ("Disconnect".to_string(), format!("LocalDNS – Connected ({name} mode)")),
            (_, false) if busy => ("Bekleyin…".to_string(), "LocalDNS – Bekleyin…".to_string()),
            (_, true) if busy => ("Please wait…".to_string(), "LocalDNS – Please wait…".to_string()),
            (_, false) => (format!("Bağlan ({name} modu)"), "LocalDNS – Kapalı".to_string()),
            (_, true) => (format!("Connect ({name} mode)"), "LocalDNS – Off".to_string()),
        };
        let mode_now = (s["mode"].as_str().unwrap_or("discord").to_string(), !busy, en);
        if mode_now != last_mode {
            for (item, (id, name)) in modes.iter().zip([("discord", "Discord"), ("web", "Web")]) {
                let _ = item.set_checked(mode_now.0 == id);
                let _ = item.set_enabled(mode_now.1);
                let _ = item.set_text(if en { format!("{name} mode") } else { format!("{name} modu") });
            }
            last_mode = mode_now;
        }
        if en != last_en {
            let _ = open.set_text(if en { "Open LocalDNS" } else { "LocalDNS'i aç" });
            let _ = quit_item.set_text(if en { "Quit" } else { "Çıkış" });
            last_en = en;
        }
        let now = (label, tip, !busy);
        if now != last {
            let _ = toggle.set_text(&now.0);
            let _ = toggle.set_enabled(now.2);
            let _ = tray.set_tooltip(Some(&now.1));
            last = now;
        }
        let req = s["showReq"].as_u64().unwrap_or(0);
        if last_show.is_some_and(|l| l != req) {
            let h = app.clone();
            let _ = app.run_on_main_thread(move || show(&h));
        }
        last_show = Some(req);
    }
}

fn main() {
    let mut args = std::env::args().skip(1);
    while let Some(a) = args.next() {
        if a == "--hidden" {
            HIDDEN.store(true, Ordering::Relaxed);
        } else if a == "--port" {
            if let Some(p) = args.next().and_then(|v| v.parse().ok()) {
                PORT.store(p, Ordering::Relaxed);
            }
        }
    }
    // Motor yoksa gösterilecek bir şey yok (bu program tek başına açılmaz)
    if (0..20).all(|_| stats().is_none() && { thread::sleep(Duration::from_millis(250)); true }) {
        return;
    }

    tauri::Builder::default()
        .setup(|app| {
            let url: Url = format!("http://127.0.0.1:{}/", PORT.load(Ordering::Relaxed)).parse()?;
            let win = WebviewWindowBuilder::new(app, "main", WebviewUrl::External(url))
                .title("LocalDNS")
                .inner_size(380.0, 720.0)
                .resizable(false)
                .maximizable(false)
                .center()
                .visible(!HIDDEN.load(Ordering::Relaxed))
                // Tepside başlarsa sayfa gizli olduğunu bilsin (motoru boşuna sorgulamasın)
                .initialization_script(if HIDDEN.load(Ordering::Relaxed) { "window.__ldHidden=true" } else { "" })
                .build()?;
            if HIDDEN.load(Ordering::Relaxed) {
                webview_memory_low(&win, true);
            }
            // Pencereyi kapatmak programı kapatmaz: tepsiye iner, bağlantı sürer
            let w = win.clone();
            win.on_window_event(move |e| {
                if let WindowEvent::CloseRequested { api, .. } = e {
                    api.prevent_close();
                    let _ = w.hide();
                    // Tepsideyken arayüz motoru sorgulamaz ve WebView2 belleğini azaltır
                    let _ = w.eval("window.ldVis&&ldVis(false)");
                    webview_memory_low(&w, true);
                }
            });

            let open = MenuItem::with_id(app, "open", "LocalDNS'i aç", true, None::<&str>)?;
            let toggle = MenuItem::with_id(app, "toggle", "Bağlan", true, None::<&str>)?;
            let quit_item = MenuItem::with_id(app, "quit", "Çıkış", true, None::<&str>)?;
            let m_discord = CheckMenuItem::with_id(app, "mode_discord", "Discord modu", true, true, None::<&str>)?;
            let m_web = CheckMenuItem::with_id(app, "mode_web", "Web modu", true, false, None::<&str>)?;
            let sep = PredefinedMenuItem::separator(app)?;
            let sep2 = PredefinedMenuItem::separator(app)?;
            let menu = Menu::with_items(app, &[&open, &toggle, &sep, &m_discord, &m_web, &sep2, &quit_item])?;
            let mut tb = TrayIconBuilder::with_id("tray")
                .tooltip("LocalDNS")
                .menu(&menu)
                .show_menu_on_left_click(false)
                .on_menu_event(|app, ev| match ev.id().as_ref() {
                    "open" => show(app),
                    "toggle" => toggle_connection(),
                    "mode_discord" => switch_mode("discord"),
                    "mode_web" => switch_mode("web"),
                    "quit" => quit(app),
                    _ => {}
                })
                .on_tray_icon_event(|tray, ev| {
                    if let TrayIconEvent::Click {
                        button: MouseButton::Left,
                        button_state: MouseButtonState::Up,
                        ..
                    } = ev
                    {
                        show(tray.app_handle());
                    }
                });
            if let Some(icon) = app.default_window_icon() {
                tb = tb.icon(icon.clone());
            }
            let tray = tb.build(app)?;

            let handle = app.handle().clone();
            let (o, q) = (open.clone(), quit_item.clone());
            let modes = [m_discord.clone(), m_web.clone()];
            thread::spawn(move || watch(handle, o, toggle, q, modes, tray));
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("LocalDNS penceresi açılamadı");
}
