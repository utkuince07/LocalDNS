// LocalDNS penceresi (Tauri). Motor (LocalDNS.exe, Go) bu programı başlatır; burada yalnızca pencere ve
// sistem tepsisi vardır. Arayüz motorun 127.0.0.1 adresinden yüklenir, tepsi menüsü motorun yerel API'sini
// kullanır. Motor kapanırsa bu program da kapanır.
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::io::{Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::sync::atomic::{AtomicBool, AtomicU16, Ordering};
use std::sync::OnceLock;
use std::thread;
use std::time::Duration;

use tauri::image::Image;
use tauri::menu::{Menu, MenuItem, PredefinedMenuItem};
use tauri::tray::{MouseButton, MouseButtonState, TrayIcon, TrayIconBuilder, TrayIconEvent};
use tauri::{AppHandle, Manager, Url, WebviewUrl, WebviewWindowBuilder, WindowEvent};

static PORT: AtomicU16 = AtomicU16::new(8053);
/// Windows açılışında görevden başlatıldı: pencere gösterilmez, yalnızca tepsi simgesi
static HIDDEN: AtomicBool = AtomicBool::new(false);
/// Motorun bu oturum için ürettiği API anahtarı (ortam değişkeniyle gelir; komut satırında görünmez)
static KEY: OnceLock<String> = OnceLock::new();

fn key() -> &'static str {
    KEY.get().map(String::as_str).unwrap_or("")
}

/// Motorun yerel API'sine istek. HTTP/1.0: cevap parçalı (chunked) gelmez, bağlantı sonunda biter.
fn api(method: &str, path: &str, body: &str) -> Option<String> {
    let port = PORT.load(Ordering::Relaxed);
    let addr = SocketAddr::from(([127, 0, 0, 1], port));
    let mut s = TcpStream::connect_timeout(&addr, Duration::from_secs(1)).ok()?;
    s.set_read_timeout(Some(Duration::from_secs(5))).ok()?;
    s.set_write_timeout(Some(Duration::from_secs(5))).ok()?;
    let req = format!(
        "{method} {path} HTTP/1.0\r\nHost: 127.0.0.1:{port}\r\nx-localdns: {}\r\n\
         Content-Type: application/json\r\nContent-Length: {}\r\n\r\n{body}",
        key(),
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

/// Windows 11 (derleme 22000 ve sonrası): pencere arka planı Mica olabilir. Windows 10'da pencere opak kalır.
#[cfg(windows)]
fn windows11() -> bool {
    #[repr(C)]
    struct OsVersion {
        size: u32,
        major: u32,
        minor: u32,
        build: u32,
        platform: u32,
        csd: [u16; 128],
    }
    #[link(name = "ntdll")]
    extern "system" {
        fn RtlGetVersion(v: *mut OsVersion) -> i32;
    }
    let mut v = OsVersion { size: std::mem::size_of::<OsVersion>() as u32, major: 0, minor: 0, build: 0, platform: 0, csd: [0; 128] };
    // SAFETY: v, RtlGetVersion'ın beklediği OSVERSIONINFOW düzeninde ve boyutu doğru verildi
    unsafe { RtlGetVersion(&mut v) == 0 && v.major >= 10 && v.build >= 22000 }
}
#[cfg(not(windows))]
fn windows11() -> bool {
    false
}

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

/// Tepsi menüsü: bağlıysa kes, değilse bağlan (tek mod: Discord + engelli siteler)
fn toggle_connection() {
    thread::spawn(|| {
        let Some(s) = stats() else { return };
        if s["state"].as_str() == Some("açık") {
            api("POST", "/api/stop", "{}");
        } else {
            api("POST", "/api/start", r#"{"mode":"web"}"#);
        }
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


/// Görev çubuğu ve tepsi simgesinin rengi (Ayarlar › Görünüm). Asıl simge mavi-çivit bir geçiş; seçilen renge
/// tonu kaydırılarak boyanır. Beyaz çizim ve saydamlık olduğu gibi kalır.
/// Renk adına göre (ton kayması derece, parlaklık çarpanı, doygunluk çarpanı).
/// "#rrggbb" ise asıl simgenin mavisinden (ton ~225°, doygunluk ~.97, parlaklık ~.65) o renge götüren değerler.
fn icon_shift(name: &str) -> Option<(f32, f32, f32)> {
    match name {
        "teal" => Some((-46.0, 0.78, 1.0)),
        "violet" => Some((40.0, 1.0, 1.0)),
        "orange" => Some((160.0, 0.97, 1.0)),
        "pink" => Some((105.0, 0.98, 1.0)),
        _ => {
            let (r, g, b) = parse_hex(name)?;
            let (h, s, l) = rgb_to_hsl(r, g, b);
            Some((h * 360.0 - 225.0, (l / 0.65).clamp(0.35, 1.1), (s / 0.97).clamp(0.0, 1.03)))
        }
    }
}

fn parse_hex(c: &str) -> Option<(f32, f32, f32)> {
    let h = c.strip_prefix('#')?;
    if h.len() != 6 || !h.bytes().all(|b| b.is_ascii_hexdigit()) {
        return None;
    }
    let v = |i: usize| u8::from_str_radix(&h[i..i + 2], 16).ok().map(|x| x as f32 / 255.0);
    Some((v(0)?, v(2)?, v(4)?))
}

fn rgb_to_hsl(r: f32, g: f32, b: f32) -> (f32, f32, f32) {
    let (mx, mn) = (r.max(g).max(b), r.min(g).min(b));
    let l = (mx + mn) / 2.0;
    if mx - mn < 1e-6 {
        return (0.0, 0.0, l);
    }
    let d = mx - mn;
    let s = if l > 0.5 { d / (2.0 - mx - mn) } else { d / (mx + mn) };
    let h = if mx == r {
        (g - b) / d + if g < b { 6.0 } else { 0.0 }
    } else if mx == g {
        (b - r) / d + 2.0
    } else {
        (r - g) / d + 4.0
    };
    (h / 6.0, s, l)
}

fn hsl_to_rgb(h: f32, s: f32, l: f32) -> (f32, f32, f32) {
    if s <= 0.0 {
        return (l, l, l);
    }
    let q = if l < 0.5 { l * (1.0 + s) } else { l + s - l * s };
    let p = 2.0 * l - q;
    let f = |mut t: f32| {
        t = t.rem_euclid(1.0);
        if t < 1.0 / 6.0 {
            p + (q - p) * 6.0 * t
        } else if t < 0.5 {
            q
        } else if t < 2.0 / 3.0 {
            p + (q - p) * (2.0 / 3.0 - t) * 6.0
        } else {
            p
        }
    };
    (f(h + 1.0 / 3.0), f(h), f(h - 1.0 / 3.0))
}

/// Asıl simgenin seçilen renkte kopyası (mavi için asıl simge)
fn tinted_icon(base: &Image<'static>, name: &str) -> Image<'static> {
    let Some((shift, lf, sf)) = icon_shift(name) else {
        return base.clone();
    };
    let mut px = base.rgba().to_vec();
    let (pixels, _) = px.as_chunks_mut::<4>();
    for c in pixels {
        if c[3] == 0 {
            continue;
        }
        let (h, s, l) = rgb_to_hsl(c[0] as f32 / 255.0, c[1] as f32 / 255.0, c[2] as f32 / 255.0);
        if s < 0.08 {
            continue; // beyaz çizim ve gri gölge
        }
        let (r, g, b) = hsl_to_rgb(h + shift / 360.0, (s * sf).min(1.0), (l * lf).min(1.0));
        c[0] = (r * 255.0).round() as u8;
        c[1] = (g * 255.0).round() as u8;
        c[2] = (b * 255.0).round() as u8;
    }
    Image::new_owned(px, base.width(), base.height())
}

/// Motorun durumunu izler: tepsi menüsünü ve ipucunu günceller, "öne gel" isteğinde pencereyi gösterir,
/// motor kapanınca programı kapatır.
fn watch(
    app: AppHandle,
    open: MenuItem<tauri::Wry>,
    toggle: MenuItem<tauri::Wry>,
    quit_item: MenuItem<tauri::Wry>,
    tray: TrayIcon<tauri::Wry>,
    base_icon: Option<Image<'static>>,
) {
    let mut last_icon = String::from("blue");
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
        let busy = matches!(state, "başlıyor" | "duruyor");
        // Tepsi menüsü Türkçe ya da İngilizce: Türkçe dışındaki bütün dillerde İngilizce
        let en = !matches!(s["prefs"]["lang"].as_str().unwrap_or(""), "" | "tr");
        let (label, tip) = match (state, en) {
            ("açık", false) => ("Bağlantıyı kes", "LocalDNS – Bağlı"),
            ("açık", true) => ("Disconnect", "LocalDNS – Connected"),
            (_, false) if busy => ("Bekleyin…", "LocalDNS – Bekleyin…"),
            (_, true) if busy => ("Please wait…", "LocalDNS – Please wait…"),
            (_, false) => ("Bağlan", "LocalDNS – Kapalı"),
            (_, true) => ("Connect", "LocalDNS – Off"),
        };
        let (label, tip) = (label.to_string(), tip.to_string());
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
        // Simge rengi değiştiyse görev çubuğundaki (pencere) ve tepsideki simgeyi yeniden boya
        let icon = s["prefs"]["iconColor"].as_str().unwrap_or("blue").to_string();
        if icon != last_icon {
            if let Some(base) = &base_icon {
                let img = tinted_icon(base, &icon);
                let _ = tray.set_icon(Some(img.clone()));
                if let Some(w) = app.get_webview_window("main") {
                    let _ = w.set_icon(img);
                }
            }
            last_icon = icon;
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
    // Anahtarı al ve ortamdan sil (bu programın başlatacağı başka süreçlere geçmesin). Yalnızca onaltılık.
    let k = std::env::var("LOCALDNS_KEY").unwrap_or_default();
    std::env::remove_var("LOCALDNS_KEY");
    if k.len() == 64 && k.bytes().all(|c| c.is_ascii_hexdigit()) {
        let _ = KEY.set(k);
    }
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
            let origin = format!("http://127.0.0.1:{}", PORT.load(Ordering::Relaxed));
            let url: Url = format!("{origin}/").parse()?;
            let mica = windows11();
            // Anahtar yalnızca motorun kendi sayfasına verilir
            let mut init = format!("if(location.origin===\"{origin}\")window.__ldKey=\"{}\";", key());
            if HIDDEN.load(Ordering::Relaxed) {
                // Tepside başlarsa sayfa gizli olduğunu bilsin (motoru boşuna sorgulamasın)
                init.push_str("window.__ldHidden=true;");
            }
            if mica {
                init.push_str("window.__ldMica=true;");
            }
            #[allow(unused_mut)]
            let mut b = WebviewWindowBuilder::new(app, "main", WebviewUrl::External(url))
                .title("LocalDNS")
                .inner_size(380.0, 720.0)
                .resizable(false)
                .maximizable(false)
                .center()
                .visible(!HIDDEN.load(Ordering::Relaxed))
                .initialization_script(init)
                // Pencere motorun sayfasından başka bir adrese gidemez (dış bağlantıları motor tarayıcıda açar)
                .on_navigation(move |u| u.scheme() == "http" && u.host_str() == Some("127.0.0.1") && u.port() == Some(PORT.load(Ordering::Relaxed)));
            // Windows 11: Mica arka plan (masaüstü rengi pencereden hafifçe görünür; çizimi sistem yapar, ek bellek yok)
            #[cfg(windows)]
            if mica {
                use tauri::window::{Effect, EffectsBuilder};
                b = b.transparent(true).effects(EffectsBuilder::new().effect(Effect::Mica).build());
            }
            let win = b.build()?;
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
            let sep = PredefinedMenuItem::separator(app)?;
            let menu = Menu::with_items(app, &[&open, &toggle, &sep, &quit_item])?;
            let mut tb = TrayIconBuilder::with_id("tray")
                .tooltip("LocalDNS")
                .menu(&menu)
                .show_menu_on_left_click(false)
                .on_menu_event(|app, ev| match ev.id().as_ref() {
                    "open" => show(app),
                    "toggle" => toggle_connection(),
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
            let base_icon = app.default_window_icon().map(|i| i.clone().to_owned());
            thread::spawn(move || watch(handle, o, toggle, q, tray, base_icon));
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("LocalDNS penceresi açılamadı");
}
