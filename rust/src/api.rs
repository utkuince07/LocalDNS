//! Arayüz ve yerel API (yalnızca 127.0.0.1; Go sürümündeki api.go ile aynı adresler ve aynı JSON). Pencere
//! (Windows) ya da tarayıcı (Linux / macOS) arayüzü (ui.html) buradan yükler; Web modunda tarayıcının proxy
//! betiği (/proxy.pac) de buradan verilir.
//!
//! Ayar okuyan ve değiştiren her istek bu oturumun anahtarını ister (x-localdns başlığı): anahtar yalnızca
//! pencereye (ve Linux / macOS'ta root'a özel dosyaya) verilir; başka bir web sitesi ya da yerel program ayarları
//! değiştiremez. Host başlığı yalnızca 127.0.0.1 / localhost olabilir (DNS rebinding).
use crate::config::{self, tr};
use crate::engine::{self, State};
use serde_json::{json, Value};
use std::sync::atomic::{AtomicBool, AtomicU64, Ordering};
use std::sync::LazyLock;
use std::time::Duration;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::{TcpListener, TcpStream};

const UI_HTML: &str = include_str!("../../ui.html");

/// "öne gel" istekleri (ikinci kez açılan LocalDNS); pencere bu sayacı izler
pub static SHOW_REQ: AtomicU64 = AtomicU64::new(0);
/// pencere yok (açılışta başlatılan arka plan kopyası): pencere açılınca bu kopya ona yerini bırakır
pub static HEADLESS: AtomicBool = AtomicBool::new(false);
/// kapanma isteği (arayüzden Çıkış ya da güncelleme)
pub static QUIT: tokio::sync::Notify = tokio::sync::Notify::const_new();
/// aynı anda tek site testi (sorun giderme sihirbazı da bunu kullanır)
pub static SITE_TEST: tokio::sync::Mutex<()> = tokio::sync::Mutex::const_new(());

/// bu oturumun anahtarı (64 onaltılık)
pub static KEY: LazyLock<String> = LazyLock::new(|| {
    let mut b = [0u8; 32];
    crate::util::fill_random(&mut b);
    crate::util::hex(&b)
});

/// güncellemeden sonraki ilk açılışta bu sürümün notları gösterilir
static WHATS_NEW: std::sync::Mutex<String> = std::sync::Mutex::new(String::new());

pub fn quit_app() {
    QUIT.notify_one();
}

/// Dinlemeye başlar. Port doluysa (LocalDNS zaten açık) false.
pub async fn start(port: u16) -> bool {
    let Ok(ln) = TcpListener::bind(("127.0.0.1", port)).await else {
        return false;
    };
    {
        let c = config::get();
        let v = crate::autostart::VERSION;
        let mut w = WHATS_NEW.lock().unwrap();
        if c.seen_version.is_empty() {
            config::update(|c| c.seen_version = v.into()); // ilk kurulum: yenilik gösterilmez
        } else if c.seen_version != v {
            *w = v.into();
        }
    }
    tokio::spawn(async move {
        loop {
            if let Ok((c, _)) = ln.accept().await {
                tokio::spawn(async move {
                    let _ = tokio::time::timeout(Duration::from_secs(120), serve(c)).await;
                });
            }
        }
    });
    true
}

struct Req {
    method: String,
    path: String,
    query: String,
    host: String,
    key: String,
    body: Vec<u8>,
}

async fn read_req(c: &mut TcpStream) -> Option<Req> {
    let mut buf = Vec::with_capacity(2048);
    let mut tmp = [0u8; 4096];
    let head_end = loop {
        let n = tokio::time::timeout(Duration::from_secs(10), c.read(&mut tmp))
            .await
            .ok()?
            .ok()?;
        if n == 0 {
            return None;
        }
        buf.extend_from_slice(&tmp[..n]);
        if let Some(i) = buf.windows(4).position(|w| w == b"\r\n\r\n") {
            break i + 4;
        }
        if buf.len() > 16 << 10 {
            return None;
        }
    };
    let mut hs = [httparse::EMPTY_HEADER; 32];
    let mut r = httparse::Request::new(&mut hs);
    r.parse(&buf[..head_end]).ok()?;
    let h = |name: &str| {
        r.headers
            .iter()
            .find(|h| h.name.eq_ignore_ascii_case(name))
            .map(|h| String::from_utf8_lossy(h.value).trim().to_string())
            .unwrap_or_default()
    };
    let len: usize = h("content-length").parse().unwrap_or(0);
    if len > 64 << 10 {
        return None;
    }
    let (host, key) = (h("host").to_lowercase(), h("x-localdns"));
    let full = r.path.unwrap_or("/").to_string();
    let (path, query) = match full.split_once('?') {
        Some((p, q)) => (p.to_string(), q.to_string()),
        None => (full, String::new()),
    };
    let method = r.method.unwrap_or("").to_string();
    let mut body = buf[head_end..].to_vec();
    while body.len() < len {
        let n = tokio::time::timeout(Duration::from_secs(10), c.read(&mut tmp))
            .await
            .ok()?
            .ok()?;
        if n == 0 {
            break;
        }
        body.extend_from_slice(&tmp[..n]);
    }
    body.truncate(len);
    Some(Req {
        method,
        path,
        query,
        host,
        key,
        body,
    })
}

async fn send(c: &mut TcpStream, code: &str, ctype: &str, body: &[u8]) {
    let head = format!(
        "HTTP/1.1 {code}\r\nContent-Type: {ctype}\r\nContent-Length: {}\r\nCache-Control: no-store\r\n\
         X-Content-Type-Options: nosniff\r\nX-Frame-Options: DENY\r\nContent-Security-Policy: frame-ancestors 'none'\r\n\
         Referrer-Policy: no-referrer\r\nConnection: close\r\n\r\n",
        body.len()
    );
    let _ = c.write_all(head.as_bytes()).await;
    let _ = c.write_all(body).await;
}

fn host_ok(h: &str) -> bool {
    let name = h
        .rsplit_once(':')
        .filter(|(_, p)| p.bytes().all(|b| b.is_ascii_digit()))
        .map_or(h, |(n, _)| n);
    name == "127.0.0.1" || name == "localhost"
}

fn key_ok(k: &str) -> bool {
    // sabit süreli karşılaştırma
    let a = KEY.as_bytes();
    let b = k.as_bytes();
    a.len() == b.len() && a.iter().zip(b).fold(0u8, |x, (p, q)| x | (p ^ q)) == 0
}

async fn serve(mut c: TcpStream) {
    let Some(r) = read_req(&mut c).await else {
        return;
    };
    if !host_ok(&r.host) {
        return send(&mut c, "403 Forbidden", "text/plain", b"yasak").await;
    }
    let open = r.path == "/api/ping" || r.path == "/api/show" || r.path == "/api/handover";
    if r.path.starts_with("/api/") && !open && !key_ok(&r.key) {
        return send(
            &mut c,
            "401 Unauthorized",
            "text/plain",
            "anahtar gerekli".as_bytes(),
        )
        .await;
    }
    let js = |v: Value| v.to_string().into_bytes();
    match r.path.as_str() {
        "/" => {
            return send(
                &mut c,
                "200 OK",
                "text/html; charset=utf-8",
                UI_HTML.as_bytes(),
            )
            .await
        }
        p if p.starts_with("/i18n/") && p.ends_with(".js") => {
            let code = &p[6..p.len() - 3];
            return match crate::i18n::base(code) {
                Some(b) => {
                    let s = format!("LDL({},{b});", Value::from(code));
                    send(
                        &mut c,
                        "200 OK",
                        "text/javascript; charset=utf-8",
                        s.as_bytes(),
                    )
                    .await
                }
                None => send(&mut c, "404 Not Found", "text/plain", "yok".as_bytes()).await,
            };
        }
        "/proxy.pac" => {
            if crate::tunnel::PAC_FETCHES.fetch_add(1, Ordering::Relaxed) == 0 {
                crate::applog!("[OK] Tarayıcı proxy betiğini aldı");
            }
            return send(
                &mut c,
                "200 OK",
                "application/x-ns-proxy-autoconfig",
                crate::tunnel::pac().as_bytes(),
            )
            .await;
        }
        // ikinci kez açılan LocalDNS: pencere öne gelsin. Tarayıcıdaki bir site bu başlığı CORS izni olmadan
        // gönderemez. Penceresiz arka plan kopyası 409 ile bağlı olup olmadığını söyler.
        "/api/show" | "/api/handover" if r.method == "POST" && r.key == "1" => {
            if HEADLESS.load(Ordering::Relaxed) {
                if r.path == "/api/handover" {
                    crate::applog!(
                        "[i] Pencere açıldı: arka plandaki LocalDNS ona yerini bırakıyor."
                    );
                    quit_app();
                    return send(&mut c, "200 OK", "application/json", b"{\"ok\":true}").await;
                }
                let on = engine::snapshot().state == State::On;
                return send(
                    &mut c,
                    "409 Conflict",
                    "text/plain",
                    if on { b"on" } else { b"off" },
                )
                .await;
            }
            if r.path == "/api/show" {
                SHOW_REQ.fetch_add(1, Ordering::Relaxed);
                if !cfg!(windows) {
                    open_ui(); // Linux / macOS: arayüz tarayıcıda açılır
                }
                return send(&mut c, "200 OK", "application/json", b"{\"ok\":true}").await;
            }
            return send(&mut c, "404 Not Found", "text/plain", "yok".as_bytes()).await;
        }
        "/api/ping" => {
            return send(
                &mut c,
                "200 OK",
                "application/json",
                b"{\"app\":\"localdns\"}",
            )
            .await
        }
        "/api/tray" => {
            // Tepsi simgesi: yalnızca simgenin ve menünün ihtiyacı olan küçük durum. "h" son alınan durumun özeti:
            // durum değişene kadar (en çok 25 sn) cevap bekletilir; tepsi her saniye sormaz.
            let prev = r
                .query
                .split('&')
                .find_map(|kv| kv.strip_prefix("h="))
                .unwrap_or("")
                .to_string();
            let limit = std::time::Instant::now() + Duration::from_secs(25);
            loop {
                let (body, h) = tray_snap();
                if h != prev || std::time::Instant::now() > limit {
                    return send(&mut c, "200 OK", "application/json", body.as_bytes()).await;
                }
                tokio::time::sleep(Duration::from_millis(150)).await;
            }
        }
        "/api/stats" => return send(&mut c, "200 OK", "application/json", &js(stats())).await,
        "/api/history" => return send(&mut c, "200 OK", "application/json", &js(history())).await,
        "/api/report" => {
            return send(
                &mut c,
                "200 OK",
                "application/json",
                &js(json!({"text": report_text()})),
            )
            .await
        }
        _ => {}
    }
    if r.method != "POST" {
        return send(&mut c, "404 Not Found", "text/plain", "yok".as_bytes()).await;
    }
    let out = post(&r.path, &r.body).await;
    match out {
        Some(v) => send(&mut c, "200 OK", "application/json", &js(v)).await,
        None => send(&mut c, "404 Not Found", "text/plain", "yok".as_bytes()).await,
    }
}

fn ok() -> Value {
    json!({"ok": true})
}
fn err(e: impl std::fmt::Display) -> Value {
    json!({"error": e.to_string()})
}

fn save_dns(ids: Vec<String>, cu: String) {
    config::update(|c| {
        c.dns = ids;
        c.dns_custom = cu;
    });
    crate::applog!(
        "{} {}",
        tr("[i] DNS sunucusu:", "[i] DNS server:"),
        crate::upstream::label()
    );
}

fn on_off(b: bool) -> &'static str {
    if b {
        tr("açık", "on")
    } else {
        tr("kapalı", "off")
    }
}

/// durum değiştiren istekler (yalnızca POST; anahtar denetlendi)
async fn post(path: &str, raw: &[u8]) -> Option<Value> {
    let b: Value = serde_json::from_slice(raw).unwrap_or(Value::Null);
    let s = |k: &str| b[k].as_str().unwrap_or("").to_string();
    let en = b["enabled"].as_bool().unwrap_or(false);
    let strs = |k: &str| -> Vec<String> {
        b[k].as_array()
            .into_iter()
            .flatten()
            .filter_map(|x| x.as_str().map(String::from))
            .collect()
    };
    Some(match path {
        "/api/start" => {
            engine::start();
            ok()
        }
        "/api/stop" => {
            engine::stop();
            ok()
        }
        "/api/repair" => {
            tokio::task::spawn_blocking(engine::repair).await.ok();
            ok()
        }
        "/api/quit" => {
            tokio::spawn(async {
                tokio::time::sleep(Duration::from_millis(100)).await;
                quit_app();
            });
            ok()
        }
        "/api/dns" => match crate::upstream::set_servers(&strs("servers"), &s("custom")) {
            Ok((ids, cu)) => {
                save_dns(ids, cu);
                ok()
            }
            Err(e) => err(e),
        },
        "/api/dns/auto" => {
            config::update(|c| c.dns_auto = en);
            if en {
                crate::applog!(
                    "{}",
                    tr(
                        "[i] DNS sunucusu otomatik seçilecek (en hızlı iki sunucu).",
                        "[i] DNS server will be picked automatically (fastest two)."
                    )
                );
                let res = crate::speed::run().await;
                let ids = crate::speed::fastest_ids(&res);
                if ids.is_empty() {
                    crate::applog!("{}", tr("[!] DNS hız ölçümü: hiçbir sunucuya ulaşılamadı; seçim değiştirilmedi.", "[!] DNS speed test: no server answered; selection unchanged."));
                } else if let Ok((ids, cu)) = crate::upstream::set_servers(&ids, "") {
                    save_dns(ids, cu);
                }
                speed_json(&res)
            } else {
                let c = config::get();
                let _ = crate::upstream::set_servers(&c.dns, &c.dns_custom);
                ok()
            }
        }
        "/api/dns/speed" => speed_json(&crate::speed::run().await),
        "/api/update" => crate::update::view(b["force"].as_bool().unwrap_or(false)).await,
        "/api/update/apply" => {
            let info = crate::update::info();
            let v = s("version");
            if !info.releases.iter().any(|r| r.version == v) {
                err(tr(
                    "Önce Güncellemeleri denetle'ye basın",
                    "Check for updates first",
                ))
            } else if !info.manager.is_empty() {
                err(info.manager)
            } else {
                tokio::spawn(crate::update::install(v, quit_app));
                ok()
            }
        }
        "/api/adblock" => {
            let mut lv = s("level");
            if lv != "pro" {
                lv = "normal".into();
            }
            let allow = crate::adblock::normalize_allow(&strs("allow"));
            config::update(|c| {
                c.ad_block = en;
                c.ad_level = lv.clone();
                c.ad_allow = allow.clone();
            });
            crate::adblock::set_allow(&allow);
            crate::adblock::AD.set(en, &lv);
            filter_json(&crate::adblock::AD)
        }
        "/api/adblock/update" => {
            for f in [&*crate::adblock::AD, &*crate::adblock::THREAT] {
                if f.status().on {
                    tokio::spawn(f.load(true));
                }
            }
            ok()
        }
        "/api/threat" => {
            config::update(|c| c.threat = en);
            crate::adblock::THREAT.set(en, "tif");
            filter_json(&crate::adblock::THREAT)
        }
        "/api/allow" => {
            let n = crate::adblock::normalize_allow(&[s("host")]);
            let Some(h) = n.into_iter().next() else {
                return Some(err(tr(
                    "Geçerli bir site adı değil.",
                    "Not a valid site name.",
                )));
            };
            let mut list = config::get().ad_allow;
            if !list.contains(&h) {
                list.push(h.clone());
            }
            crate::adblock::set_allow(&list);
            config::update(|c| c.ad_allow = list);
            crate::history::forget_blocked(&h);
            crate::applog!("{} {h}", tr("[i] İzin verildi:", "[i] Allowed:"));
            ok()
        }
        "/api/autostart" => {
            match tokio::task::spawn_blocking(move || crate::autostart::set(en)).await {
                Ok(Ok(())) => {
                    crate::applog!(
                        "{} {}",
                        tr("[i] Açılışta başlatma:", "[i] Start at boot:"),
                        on_off(en)
                    );
                    ok()
                }
                Ok(Err(e)) => err(e),
                Err(e) => err(e),
            }
        }
        "/api/autoconnect" => {
            config::update(|c| c.auto_connect = en);
            ok()
        }
        "/api/hotkey" => match crate::hotkey::set(en) {
            Ok(()) => {
                config::update(|c| c.hotkey = en);
                crate::applog!(
                    "{} ({}): {}",
                    tr("[i] Kısayol tuşu", "[i] Shortcut"),
                    crate::hotkey::LABEL,
                    on_off(en)
                );
                ok()
            }
            Err(e) => err(e),
        },
        "/api/notify" => {
            config::update(|c| c.no_notify = !en);
            ok()
        }
        "/api/prefs" => {
            let (th, lg, ic) = (s("theme"), s("lang"), s("iconColor"));
            config::update(|c| {
                if valid_theme(&th) {
                    c.theme = th;
                }
                if crate::i18n::valid(&lg) {
                    c.lang = lg;
                }
                if valid_icon(&ic) {
                    c.icon_color = ic.to_lowercase();
                }
            });
            prefs()
        }
        "/api/whatsnew/seen" => {
            WHATS_NEW.lock().unwrap().clear();
            config::update(|c| c.seen_version = crate::autostart::VERSION.into());
            ok()
        }
        "/api/history/reset" => {
            crate::history::reset();
            ok()
        }
        "/api/settings/export" => {
            let p = export_path();
            let data = serde_json::to_vec_pretty(&export()).unwrap_or_default();
            match std::fs::write(&p, data) {
                Ok(()) => {
                    crate::applog!(
                        "{} {}",
                        tr("[OK] Ayarlar dışa aktarıldı:", "[OK] Settings exported:"),
                        p.display()
                    );
                    json!({"path": p.to_string_lossy()})
                }
                Err(e) => err(e),
            }
        }
        "/api/settings/reveal" => {
            let p = std::path::PathBuf::from(s("path"));
            let want = export_path();
            if p.parent() == want.parent() && p.extension().is_some_and(|e| e == "json") {
                if let Some(d) = p.parent() {
                    crate::open_path(d);
                }
            }
            ok()
        }
        "/api/settings/import" => match import(raw) {
            Ok(()) => ok(),
            Err(e) => err(e),
        },
        "/api/doctor/start" => {
            json!({"started": crate::doctor::start(engine::snapshot().state == State::On)})
        }
        "/api/doctor" => crate::doctor::view(),
        "/api/sitetest" => {
            let h = match crate::sitetest::normalize_host(&s("host")) {
                Ok(h) => h,
                Err(e) => return Some(err(e)),
            };
            let Ok(_g) = SITE_TEST.try_lock() else {
                return Some(err(tr(
                    "Başka bir test sürüyor, bitmesini bekle.",
                    "Another test is running; wait for it to finish.",
                )));
            };
            crate::sitetest::run(h).await.json()
        }
        "/api/report/issue" => {
            let u = issue_url(&report_text());
            open_url(&u);
            json!({"url": u})
        }
        "/api/install" => match crate::install::install_from_app() {
            Ok(()) => ok(),
            Err(e) => err(e),
        },
        "/api/uninstall" => match crate::install::uninstall_from_app() {
            Ok(()) => ok(),
            Err(e) => err(e),
        },
        _ => return None,
    })
}

fn valid_theme(t: &str) -> bool {
    matches!(t, "dark" | "light" | "system")
}

fn valid_icon(c: &str) -> bool {
    matches!(c, "blue" | "teal" | "violet" | "orange" | "pink")
        || c.len() == 7 && c.starts_with('#') && c[1..].bytes().all(|b| b.is_ascii_hexdigit())
}

fn state_str(s: State) -> &'static str {
    match s {
        State::Off => "kapalı",
        State::Starting => "başlıyor",
        State::On => "açık",
        State::Stopping => "duruyor",
        State::Error => "hata",
    }
}

fn platform() -> &'static str {
    match std::env::consts::OS {
        "macos" => "darwin",
        o => o,
    }
}

fn prefs() -> Value {
    let c = config::get();
    let theme = if valid_theme(&c.theme) {
        c.theme.clone()
    } else {
        "dark".into()
    };
    let lang = if crate::i18n::valid(&c.lang) {
        c.lang.clone()
    } else {
        "tr".into()
    };
    let icon = if valid_icon(&c.icon_color) {
        c.icon_color.clone()
    } else {
        "blue".into()
    };
    json!({
        "theme": theme, "lang": lang, "autoStart": c.auto_start, "autoConnect": c.auto_connect,
        "notify": !c.no_notify, "dnsAuto": c.dns_auto, "canAutostart": crate::autostart::supported(),
        "platform": platform(), "hotkey": c.hotkey,
        "hotkeyLabel": if crate::hotkey::supported() { crate::hotkey::LABEL } else { "" },
        "whatsNew": WHATS_NEW.lock().unwrap().clone(), "install": crate::install::info(), "iconColor": icon,
    })
}

fn tray_snap() -> (String, String) {
    let c = config::get();
    let core = json!({
        "state": state_str(engine::snapshot().state),
        "prefs": {
            "lang": if crate::i18n::valid(&c.lang) { c.lang.as_str() } else { "tr" },
            "iconColor": if valid_icon(&c.icon_color) { c.icon_color.as_str() } else { "blue" },
            "theme": if valid_theme(&c.theme) { c.theme.as_str() } else { "dark" },
        },
        "showReq": SHOW_REQ.load(Ordering::Relaxed),
    })
    .to_string();
    // FNV-1a: durumun kısa özeti
    let h = core.bytes().fold(0xcbf29ce484222325u64, |h, b| {
        (h ^ b as u64).wrapping_mul(0x100000001b3)
    });
    let h = format!("{h:x}");
    (format!("{{\"h\":\"{h}\",{}", &core[1..]), h)
}

fn filter_json(f: &crate::adblock::Filter) -> Value {
    let st = f.status();
    let mut v = json!({
        "on": st.on, "level": st.level, "allow": config::get().ad_allow, "state": st.state,
        "count": st.count, "blocked": st.blocked,
    });
    if !st.err.is_empty() {
        v["err"] = st.err.into();
    }
    if !st.updated.is_empty() {
        v["updated"] = st.updated.into();
    }
    v
}

fn speed_json(res: &[crate::speed::Result]) -> Value {
    res.iter()
        .map(|r| json!({"id": r.id, "name": r.name, "ms": r.ms.unwrap_or(0), "ok": r.ms.is_some()}))
        .collect::<Vec<_>>()
        .into()
}

const TIER_NAMES: [&str; 4] = [
    "DoH",
    "DoT / IPv6",
    "yedek sunucular",
    "sağlayıcının DNS'i (şifresiz)",
];

fn dns_status() -> Value {
    let (sel, cu) = crate::upstream::selection();
    let provs: Vec<Value> = crate::upstream::PROVIDERS
        .iter()
        .map(|p| json!({"id": p.id, "name": p.name, "ips": p.ips.join(", ")}))
        .collect();
    let ups: Vec<Value> = crate::upstream::group_stats()
        .iter()
        .map(|g| json!({"name": g.name, "ms": g.ms, "fails": g.fails, "wins": g.wins}))
        .collect();
    let t = crate::upstream::CUR_TIER
        .load(Ordering::Relaxed)
        .clamp(0, 3) as usize;
    json!({"providers": provs, "selected": sel, "custom": cu, "upstreams": ups, "path": {"tier": t, "name": TIER_NAMES[t]}})
}

fn stats() -> Value {
    let s = engine::snapshot();
    let st = &crate::dns::STATS;
    let n = st.total.load(Ordering::Relaxed);
    let avg = if n > 0 {
        st.sum_ms.load(Ordering::Relaxed) / n
    } else {
        0
    };
    let run_for = if s.since > 0 {
        crate::util::unix() - s.since
    } else {
        0
    };
    let strat: serde_json::Map<String, Value> = crate::block::LEARNED
        .lock()
        .unwrap()
        .iter()
        .map(|(k, (m, _))| (k.clone(), Value::from(m.as_str())))
        .collect();
    let recent: Vec<Value> = crate::dns::recent()
        .iter()
        .take(25)
        .map(|r| json!({"t": r.t, "name": r.name, "type": r.typ, "src": r.src, "ms": r.ms}))
        .collect();
    let blocked: Vec<Value> = crate::history::recent_blocked()
        .iter()
        .map(|b| json!({"name": b.name, "threat": b.threat, "count": b.count, "t": b.t}))
        .collect();
    let v = crate::tunnel::VOICE.lock().unwrap().0.clone();
    let mut voice = json!({});
    if let Some(ok) = v.ok {
        voice = json!({"ok": ok, "host": v.host, "strat": v.strat, "err": v.err});
    }
    let log: Vec<String> = crate::log::recent(60);
    json!({
        "state": state_str(s.state), "mode": "web", "msg": s.msg, "admin": s.admin,
        "version": crate::autostart::VERSION, "dns": dns_status(),
        "pacFetches": crate::tunnel::PAC_FETCHES.load(Ordering::Relaxed),
        "webBlocked": crate::block::blocked_names(), "showReq": SHOW_REQ.load(Ordering::Relaxed),
        "browserConns": crate::tunnel::BROWSER_CONNS.load(Ordering::Relaxed), "browserDoH": crate::browserdoh::json(),
        "runFor": run_for, "total": n, "hits": st.hits.load(Ordering::Relaxed), "errors": st.errors.load(Ordering::Relaxed),
        "tunnels": st.tunnels.load(Ordering::Relaxed), "failures": st.failures.load(Ordering::Relaxed),
        "cached": crate::dns::cache_size(), "avgMs": avg, "voice": voice, "strategies": strat, "recent": recent,
        "log": log, "adblock": filter_json(&crate::adblock::AD), "threat": filter_json(&crate::adblock::THREAT),
        "alert": alert(), "speed": speed_json(&crate::speed::last()), "prefs": prefs(), "blocked": blocked,
        "in": crate::tunnel::TUN_IN.load(Ordering::Relaxed), "out": crate::tunnel::TUN_OUT.load(Ordering::Relaxed),
        "platform": platform(),
    })
}

fn alert() -> Value {
    match crate::notify::LAST.lock().unwrap().clone() {
        Some(a) => json!({"title": a.title, "text": a.text, "bad": a.bad, "t": a.t}),
        None => Value::Null,
    }
}

fn history() -> Value {
    let h = crate::history::view();
    let days: Vec<Value> = h
        .days
        .iter()
        .map(|d| json!({"date": d.date, "queries": d.queries, "ads": d.ads, "threats": d.threats, "tunnels": d.tunnels}))
        .collect();
    let top = |l: &[(String, i64)]| -> Value {
        l.iter()
            .map(|(k, v)| json!([k, v]))
            .collect::<Vec<_>>()
            .into()
    };
    json!({"since": h.since, "days": days, "topAds": top(&h.top_ads), "topThreats": top(&h.top_threats), "topTunnels": top(&h.top_tunnels)})
}

// ---------- Ayarlar dosyası (Windows ve Android ile aynı biçim) ----------

fn export_path() -> std::path::PathBuf {
    let name = format!("LocalDNS-ayarlar-{}.json", crate::util::now_local().ymd());
    let dl = downloads_dir();
    match dl {
        Some(d) if d.is_dir() => d.join(name),
        _ => config::data_dir().join(name),
    }
}

fn downloads_dir() -> Option<std::path::PathBuf> {
    #[cfg(windows)]
    let home = std::env::var_os("USERPROFILE");
    #[cfg(not(windows))]
    let home = match std::env::var("SUDO_USER") {
        Ok(u) if !u.is_empty() && u != "root" => Some(
            if cfg!(target_os = "macos") {
                format!("/Users/{u}")
            } else {
                format!("/home/{u}")
            }
            .into(),
        ),
        _ => std::env::var_os("HOME"),
    };
    home.map(|h| std::path::PathBuf::from(h).join("Downloads"))
}

fn export() -> Value {
    let c = config::get();
    json!({
        "app": "LocalDNS", "format": 1, "mode": "web", "dns": c.dns, "dnsCustom": c.dns_custom, "dnsAuto": c.dns_auto,
        "adBlock": c.ad_block, "adLevel": c.ad_level, "adAllow": c.ad_allow, "threat": c.threat,
        "autoStart": c.auto_start, "autoConnect": c.auto_connect, "notify": !c.no_notify, "hotkey": c.hotkey,
        "theme": c.theme, "lang": c.lang, "iconColor": c.icon_color,
    })
}

fn import(raw: &[u8]) -> Result<(), String> {
    let s: Value = serde_json::from_slice(raw).unwrap_or(Value::Null);
    if s["app"].as_str() != Some("LocalDNS") {
        return Err(tr(
            "Bu bir LocalDNS ayar dosyası değil.",
            "This is not a LocalDNS settings file.",
        )
        .into());
    }
    let strs = |k: &str| -> Option<Vec<String>> {
        s[k].as_array().map(|a| {
            a.iter()
                .filter_map(|x| x.as_str().map(String::from))
                .collect()
        })
    };
    let st = |k: &str| s[k].as_str().unwrap_or("").to_string();
    let bo = |k: &str| s[k].as_bool();
    let dns = strs("dns");
    if dns.is_some() || !st("dnsCustom").is_empty() {
        let ids = dns.unwrap_or_default();
        let r = crate::upstream::set_servers(&ids, &st("dnsCustom"))
            .or_else(|_| crate::upstream::set_servers(&ids, ""));
        if let Ok((ids, cu)) = r {
            save_dns(ids, cu);
        }
    }
    let c = config::get();
    let (ad, lvl, allow, thr) = (
        bo("adBlock").unwrap_or(c.ad_block),
        if st("adLevel").is_empty() {
            c.ad_level.clone()
        } else {
            st("adLevel")
        },
        strs("adAllow")
            .map(|a| crate::adblock::normalize_allow(&a))
            .unwrap_or(c.ad_allow.clone()),
        bo("threat").unwrap_or(c.threat),
    );
    config::update(|c| {
        if let Some(v) = bo("dnsAuto") {
            c.dns_auto = v;
        }
        if let Some(v) = bo("autoConnect") {
            c.auto_connect = v;
        }
        if let Some(v) = bo("notify") {
            c.no_notify = !v;
        }
        if valid_theme(&st("theme")) {
            c.theme = st("theme");
        }
        if crate::i18n::valid(&st("lang")) {
            c.lang = st("lang");
        }
        if valid_icon(&st("iconColor")) {
            c.icon_color = st("iconColor").to_lowercase();
        }
        c.ad_block = ad;
        c.ad_level = if lvl == "pro" {
            "pro".into()
        } else {
            "normal".into()
        };
        c.ad_allow = allow.clone();
        c.threat = thr;
    });
    crate::adblock::set_allow(&allow);
    crate::adblock::AD.set(ad, &lvl);
    crate::adblock::THREAT.set(thr, "tif");
    if let Some(v) = bo("autoStart") {
        if v != c.auto_start && crate::autostart::supported() {
            crate::autostart::set(v)?;
        }
    }
    if let Some(v) = bo("hotkey") {
        if crate::hotkey::supported() && v != c.hotkey && crate::hotkey::set(v).is_ok() {
            config::update(|c| c.hotkey = v);
        }
    }
    crate::applog!(
        "{}",
        tr("[OK] Ayarlar içe aktarıldı.", "[OK] Settings imported.")
    );
    Ok(())
}

// ---------- Sorun raporu ----------

fn os_version() -> String {
    #[cfg(target_os = "macos")]
    if let Ok(o) = std::process::Command::new("/usr/bin/sw_vers")
        .arg("-productVersion")
        .output()
    {
        return format!(
            "macOS {} ({}/{})",
            String::from_utf8_lossy(&o.stdout).trim(),
            platform(),
            std::env::consts::ARCH
        );
    }
    #[cfg(target_os = "linux")]
    if let Ok(s) = std::fs::read_to_string("/etc/os-release") {
        if let Some(n) = s.lines().find_map(|l| l.strip_prefix("PRETTY_NAME=")) {
            return format!("{} (linux/{})", n.trim_matches('"'), std::env::consts::ARCH);
        }
    }
    format!("{}/{}", platform(), std::env::consts::ARCH)
}

fn filter_line(f: &crate::adblock::Filter) -> String {
    let st = f.status();
    if !st.on {
        return tr("kapalı", "off").into();
    }
    let mut t = format!(
        "{} · {} {}",
        tr("açık", "on"),
        st.count,
        tr("adres", "addresses")
    );
    if !st.err.is_empty() {
        t += &format!(" · {}", st.err);
    }
    t
}

pub fn report_text() -> String {
    use std::fmt::Write;
    let mut b = String::new();
    let mut w = |k: &str, v: &str| {
        let _ = writeln!(b, "{:<22} {v}", format!("{k}:"));
    };
    let s = engine::snapshot();
    let c = config::get();
    let yes = |x: bool| {
        if x {
            tr("evet", "yes")
        } else {
            tr("hayır", "no")
        }
    };
    let head = format!(
        "{} · {} {}\n\n",
        tr("LocalDNS sorun raporu", "LocalDNS problem report"),
        crate::util::now_local().ymd(),
        crate::util::now_local().hms()
    );
    w(
        tr("Sürüm", "Version"),
        &format!("{} (Rust)", crate::autostart::VERSION),
    );
    w(tr("Sistem", "System"), &os_version());
    w(tr("Yönetici", "Administrator"), yes(s.admin));
    let msg = if s.msg.is_empty() {
        String::new()
    } else {
        format!(" · {}", s.msg)
    };
    w(
        tr("Durum", "State"),
        &format!("{}{msg}", state_str(s.state)),
    );
    // özel DoH adresi (içinde kişisel anahtar olabilir) rapora yazılmaz, yalnızca varlığı belirtilir
    let (ids, cu) = crate::upstream::selection();
    let mut d: Vec<String> = ids
        .iter()
        .filter_map(|i| crate::upstream::provider(i))
        .map(|p| p.name.to_string())
        .collect();
    if !cu.is_empty() {
        d.push(tr("özel adres", "custom address").into());
    }
    let auto = if c.dns_auto {
        tr(" · otomatik", " · automatic")
    } else {
        ""
    };
    w("DNS", &format!("{}{auto}", d.join(" + ")));
    w(
        tr("Reklam engelleyici", "Ad blocker"),
        &filter_line(&crate::adblock::AD),
    );
    w(
        tr("Zararlı site koruması", "Malicious sites"),
        &filter_line(&crate::adblock::THREAT),
    );
    if !c.ad_allow.is_empty() {
        w(
            tr("İzin verilen", "Allowed"),
            &format!("{}{}", c.ad_allow.len(), tr(" site", " sites")),
        );
    }
    let v = crate::tunnel::VOICE.lock().unwrap().0.clone();
    let vs = match v.ok {
        None => tr("henüz yok", "none yet").to_string(),
        Some(true) => format!(
            "{} · {}",
            tr("bağlandı", "connected"),
            crate::desync::strat_tr(&v.strat)
        ),
        Some(false) => format!("{} · {}", tr("bağlanamadı", "failed"), v.err),
    };
    w(tr("Ses sunucusu", "Voice server"), &vs);
    let st = &crate::dns::STATS;
    let n = st.total.load(Ordering::Relaxed);
    let avg = if n > 0 {
        st.sum_ms.load(Ordering::Relaxed) / n
    } else {
        0
    };
    w(
        tr("Sorgular", "Queries"),
        &format!(
            "{n} · {} {avg} ms · {} {}",
            tr("ort.", "avg."),
            tr("hata", "errors"),
            st.errors.load(Ordering::Relaxed)
        ),
    );
    w(
        tr("Tünel", "Tunnel"),
        &format!(
            "{} · {} {}",
            st.tunnels.load(Ordering::Relaxed),
            tr("başarısız", "failed"),
            st.failures.load(Ordering::Relaxed)
        ),
    );
    if cfg!(windows) {
        w(
            tr("Tarayıcı", "Browser"),
            &format!(
                "PAC {} · {} {}",
                crate::tunnel::PAC_FETCHES.load(Ordering::Relaxed),
                tr("bağlantı", "connections"),
                crate::tunnel::BROWSER_CONNS.load(Ordering::Relaxed)
            ),
        );
    }
    let mut out = head + &b;
    out += &format!("\n{}:\n", tr("Son kayıtlar", "Recent log"));
    let hide = cu
        .split("://")
        .nth(1)
        .and_then(|r| r.split(['/', ':']).next())
        .unwrap_or("")
        .to_string();
    for mut l in crate::log::recent(60) {
        if !hide.is_empty() {
            l = l.replace(&hide, tr("<özel adres>", "<custom address>"));
        }
        for h in &c.ad_allow {
            l = l.replace(h.as_str(), tr("<izinli site>", "<allowed site>"));
        }
        out += &l;
        out.push('\n');
    }
    out
}

fn url_enc(s: &str) -> String {
    let mut o = String::with_capacity(s.len() * 3);
    for b in s.bytes() {
        if b.is_ascii_alphanumeric() || b"-_.~".contains(&b) {
            o.push(b as char);
        } else {
            o += &format!("%{b:02X}");
        }
    }
    o
}

/// GitHub'da hazır doldurulmuş hata kaydı; adres çok uzunsa en eski kayıt satırları atılır
fn issue_url(report: &str) -> String {
    let mut lines: Vec<&str> = report.trim_end().lines().collect();
    let head = lines
        .iter()
        .position(|l| {
            l.ends_with(':') && (l.starts_with("Son kayıtlar") || l.starts_with("Recent log"))
        })
        .map_or(lines.len(), |i| i + 1);
    let plat = match std::env::consts::OS {
        "windows" => "Windows",
        "macos" => "macOS",
        _ => "Linux",
    };
    loop {
        let u = format!(
            "https://github.com/{}/issues/new?template=hata.yml&platform={}&log={}",
            crate::update::REPO,
            url_enc(plat),
            url_enc(&lines.join("\n"))
        );
        if u.len() <= 7000 || head >= lines.len() {
            return u;
        }
        lines.remove(head);
    }
}

/// adresi kullanıcının tarayıcısında açar (Linux / macOS'ta sudo ile açıldıysa o kullanıcı olarak)
pub fn open_url(u: &str) {
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        let _ = std::process::Command::new("rundll32.exe")
            .args(["url.dll,FileProtocolHandler", u])
            .creation_flags(0x0800_0000)
            .spawn();
    }
    #[cfg(not(windows))]
    {
        let opener = if cfg!(target_os = "macos") {
            "/usr/bin/open"
        } else {
            "xdg-open"
        };
        let mut cmd = user_command(opener);
        cmd.arg(u);
        spawn_quiet(cmd);
    }
}

/// Programı masaüstündeki kullanıcı adına çalıştırır. LocalDNS sudo ile root olarak açıldıysa tarayıcı, bildirim
/// gibi şeyler o kullanıcının oturumunda açılmalı.
#[cfg(not(windows))]
pub fn user_command(program: &str) -> std::process::Command {
    let user = std::env::var("SUDO_USER").unwrap_or_default();
    if user.is_empty() || user == "root" {
        return std::process::Command::new(program);
    }
    let mut c = std::process::Command::new("sudo");
    c.args(["-u", &user, "--"]);
    if cfg!(target_os = "linux") {
        let uid = std::env::var("SUDO_UID").unwrap_or_default();
        c.arg("env");
        c.arg(format!("XDG_RUNTIME_DIR=/run/user/{uid}"));
        c.arg(format!(
            "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/{uid}/bus"
        ));
        for k in ["DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY"] {
            if let Ok(v) = std::env::var(k) {
                c.arg(format!("{k}={v}"));
            }
        }
        if std::env::var_os("DISPLAY").is_none() && std::env::var_os("WAYLAND_DISPLAY").is_none() {
            c.arg("DISPLAY=:0");
        }
    }
    c.arg(program);
    c
}

/// çıktısını atarak başlatır, bitince süreci toplar
#[cfg(not(windows))]
pub fn spawn_quiet(mut cmd: std::process::Command) {
    cmd.stdout(std::process::Stdio::null())
        .stderr(std::process::Stdio::null());
    if let Ok(mut ch) = cmd.spawn() {
        std::thread::spawn(move || {
            let _ = ch.wait();
        });
    }
}

/// arayüzün adresi (anahtar "#k=" kısmında: sunucuya, kayıtlara ve Referer'a gitmez)
pub fn ui_url() -> String {
    format!(
        "http://127.0.0.1:{}/#k={}",
        crate::PORTS.ui.load(Ordering::Relaxed),
        *KEY
    )
}

pub fn open_ui() {
    open_url(&ui_url());
}

#[derive(Debug, PartialEq)]
pub enum Other {
    /// başka bir program ya da cevap yok
    None,
    /// açık olan LocalDNS penceresini öne getirdi
    Shown,
    /// açık olan LocalDNS penceresiz çalışıyor (bağlı mı)
    Headless(bool),
}

fn post_local(port: u16, path: &str) -> Option<String> {
    use std::io::{Read, Write};
    let mut s = std::net::TcpStream::connect_timeout(
        &([127, 0, 0, 1], port).into(),
        Duration::from_secs(2),
    )
    .ok()?;
    let _ = s.set_read_timeout(Some(Duration::from_secs(2)));
    write!(s, "POST {path} HTTP/1.1\r\nHost: 127.0.0.1:{port}\r\nx-localdns: 1\r\nContent-Length: 0\r\nConnection: close\r\n\r\n").ok()?;
    let mut b = Vec::new();
    let _ = s.read_to_end(&mut b);
    Some(String::from_utf8_lossy(&b).into_owned())
}

/// açık olan LocalDNS'e pencereyi öne getirmesini söyler
pub fn ask_show(port: u16) -> Other {
    match post_local(port, "/api/show") {
        Some(r) if r.starts_with("HTTP/1.1 200") => Other::Shown,
        Some(r) if r.starts_with("HTTP/1.1 409") => Other::Headless(r.ends_with("on")),
        _ => Other::None,
    }
}

/// penceresiz kopyadan kapanmasını ister
pub fn ask_handover(port: u16) -> bool {
    post_local(port, "/api/handover").is_some_and(|r| r.starts_with("HTTP/1.1 200"))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn helpers() {
        assert!(
            host_ok("127.0.0.1:8053")
                && host_ok("localhost")
                && !host_ok("ornek.com:8053")
                && !host_ok("127.0.0.1.ornek.com")
        );
        assert!(key_ok(&KEY) && !key_ok("1") && !key_ok(""));
        assert!(
            valid_icon("#A0b1c2")
                && valid_icon("teal")
                && !valid_icon("#12345")
                && !valid_icon("red")
        );
        assert_eq!(url_enc("a b/ç"), "a%20b%2F%C3%A7");
        let r = format!("x\nSon kayıtlar:\n{}", "satır\n".repeat(3000));
        let u = issue_url(&r);
        assert!(u.len() <= 7000 && u.contains("template=hata.yml"));
        let (body, h) = tray_snap();
        assert!(body.starts_with(&format!("{{\"h\":\"{h}\",\"")));
        assert!(serde_json::from_str::<Value>(&body).is_ok());
    }
}
