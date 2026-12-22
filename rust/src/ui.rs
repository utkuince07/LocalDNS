//! Pencere (Slint, yazılım çizici): motorun durumunu yarım saniyede bir okur, yalnızca değişeni günceller.
use crate::config;
use crate::engine::{self, State};
use slint::{ComponentHandle, Model, ModelRc, SharedString, VecModel};
use std::rc::Rc;
use std::sync::atomic::Ordering;

slint::include_modules!();

pub fn show_balloon(_title: &str, _text: &str) {
    // Pencere uyarıyı notify::LAST'tan okur; tepsi balonu bir sonraki adımda.
}

fn fmt_bytes(b: f64) -> String {
    if b < 1024.0 {
        format!("{b:.0} B/s")
    } else if b < 1024.0 * 1024.0 {
        format!("{:.0} KB/s", b / 1024.0)
    } else {
        format!("{:.1} MB/s", b / 1024.0 / 1024.0)
    }
}

fn fmt_dur(s: i64) -> String {
    format!("{:02}:{:02}:{:02}", s / 3600, s % 3600 / 60, s % 60)
}

fn state_num(s: State) -> i32 {
    match s {
        State::Off => 0,
        State::Starting => 1,
        State::On => 2,
        State::Stopping => 3,
        State::Error => 4,
    }
}

fn log_kind(l: &str) -> i32 {
    if l.contains("[HATA]") {
        2
    } else if l.contains("[!]") {
        1
    } else if l.contains("[OK]") {
        3
    } else {
        0
    }
}

fn providers(en: bool) -> Vec<Prov> {
    let (sel, _) = crate::upstream::selection();
    let groups = crate::upstream::group_stats();
    crate::upstream::PROVIDERS
        .iter()
        .map(|p| {
            let sp = crate::speed::last();
            if let Some(r) = sp.iter().find(|r| r.id == p.id) {
                let ms = r.ms.map(|m| format!("{m} ms")).unwrap_or_else(|| {
                    if en {
                        "unreachable".into()
                    } else {
                        "ulaşılamıyor".into()
                    }
                });
                return Prov {
                    id: p.id.into(),
                    name: p.name.into(),
                    ips: p.ips.join(", ").into(),
                    on: sel.iter().any(|s| s == p.id),
                    ms: ms.into(),
                };
            }
            let ms = groups
                .iter()
                .find(|g| g.name == p.name)
                .filter(|g| g.ms > 0)
                .map(|g| format!("{} ms", g.ms));
            let ms = ms.unwrap_or_else(|| {
                if groups
                    .iter()
                    .any(|g| g.name == p.name && g.fails > 0 && g.wins == 0)
                {
                    if en {
                        "unreachable".into()
                    } else {
                        "ulaşılamıyor".into()
                    }
                } else {
                    String::new()
                }
            });
            Prov {
                id: p.id.into(),
                name: p.name.into(),
                ips: p.ips.join(", ").into(),
                on: sel.iter().any(|s| s == p.id),
                ms: ms.into(),
            }
        })
        .collect()
}

pub fn run() -> Result<(), slint::PlatformError> {
    let app = AppWindow::new()?;
    let c = config::get();
    app.global::<Theme>().set_dark(c.theme != "light");
    app.set_en(!c.lang.is_empty() && c.lang != "tr");
    app.set_notify(!c.no_notify);
    app.set_version(format!("v{}", env!("CARGO_PKG_VERSION")).into());
    app.set_custom_dns(crate::upstream::selection().1.into());
    app.set_providers(ModelRc::new(VecModel::from(providers(app.get_en()))));

    app.on_toggle(engine::toggle);
    app.on_repair(engine::repair);
    {
        let w = app.as_weak();
        app.on_set_provider(move |id, on| {
            let (mut sel, cu) = crate::upstream::selection();
            sel.retain(|s| s != id.as_str());
            if on {
                sel.push(id.to_string());
            }
            if sel.is_empty() && cu.is_empty() {
                // en az bir sunucu seçili kalmalı
                if let Some(a) = w.upgrade() {
                    a.set_providers(ModelRc::new(VecModel::from(providers(a.get_en()))));
                }
                return;
            }
            if let Ok((got, cu)) = crate::upstream::set_servers(&sel, &cu) {
                config::update(|c| {
                    c.dns = got;
                    c.dns_custom = cu;
                });
                crate::applog!("[i] DNS sunucuları: {}", crate::upstream::label());
            }
        });
    }
    {
        let w = app.as_weak();
        app.on_save_custom(move |s| {
            let Some(a) = w.upgrade() else { return };
            let (sel, _) = crate::upstream::selection();
            match crate::upstream::set_servers(&sel, &s) {
                Ok((got, cu)) => {
                    a.set_custom_err("".into());
                    a.set_custom_dns(cu.clone().into());
                    config::update(|c| {
                        c.dns = got;
                        c.dns_custom = cu;
                    });
                    crate::applog!("[i] DNS sunucuları: {}", crate::upstream::label());
                }
                Err(e) => a.set_custom_err(e.into()),
            }
        });
    }
    app.set_ad_on(c.ad_block);
    app.set_ad_pro(c.ad_level == "pro");
    app.set_threat_on(c.threat);
    app.on_set_ad(|on, pro| {
        let lv = if pro { "pro" } else { "normal" };
        config::update(|c| {
            c.ad_block = on;
            c.ad_level = lv.into();
        });
        crate::adblock::AD.set(on, lv);
    });
    app.on_set_threat(|on| {
        config::update(|c| c.threat = on);
        crate::adblock::THREAT.set(on, "tif");
    });
    {
        let w = app.as_weak();
        app.on_speed_test(move || {
            if let Some(a) = w.upgrade() {
                a.set_speed_busy(true);
            }
            let w = w.clone();
            crate::rt().spawn(async move {
                crate::speed::run().await;
                let _ = slint::invoke_from_event_loop(move || {
                    if let Some(a) = w.upgrade() {
                        a.set_speed_busy(false);
                        a.set_speed_done(true);
                        a.set_providers(ModelRc::new(VecModel::from(providers(a.get_en()))));
                    }
                });
            });
        });
    }
    {
        let w = app.as_weak();
        app.on_pick_fastest(move || {
            let ids = crate::speed::fastest_ids(&crate::speed::last());
            if ids.is_empty() {
                return;
            }
            let (_, cu) = crate::upstream::selection();
            if let Ok((got, cu)) = crate::upstream::set_servers(&ids, &cu) {
                config::update(|c| {
                    c.dns = got;
                    c.dns_custom = cu;
                });
                crate::applog!("[OK] En hızlı DNS seçildi: {}", crate::upstream::label());
            }
            if let Some(a) = w.upgrade() {
                a.set_speed_done(false);
                a.set_providers(ModelRc::new(VecModel::from(providers(a.get_en()))));
            }
        });
    }
    {
        let w = app.as_weak();
        app.on_site_test(move |text| {
            let Some(a) = w.upgrade() else { return };
            let host = match crate::sitetest::normalize_host(&text) {
                Ok(h) => h,
                Err(e) => {
                    a.set_site_kind(2);
                    a.set_site_verdict(e.into());
                    a.set_site_lines(ModelRc::default());
                    return;
                }
            };
            a.set_site_busy(true);
            a.set_site_kind(0);
            a.set_site_verdict(
                format!(
                    "{host}: {}",
                    if a.get_en() {
                        "testing…"
                    } else {
                        "deneniyor…"
                    }
                )
                .into(),
            );
            a.set_site_lines(ModelRc::default());
            let w = w.clone();
            crate::rt().spawn(async move {
                let r = crate::sitetest::run(host).await;
                let _ = slint::invoke_from_event_loop(move || {
                    let Some(a) = w.upgrade() else { return };
                    let en = a.get_en();
                    let l = |t: String, k: i32| LogLine {
                        text: t.into(),
                        kind: k,
                    };
                    let mut lines = vec![
                        l(
                            format!(
                                "{} {}",
                                if en {
                                    "ISP DNS:"
                                } else {
                                    "Sağlayıcı DNS'i:"
                                },
                                r.isp
                            ),
                            0,
                        ),
                        l(
                            format!(
                                "{} {}",
                                if en { "Secure DNS:" } else { "Güvenli DNS:" },
                                r.doh
                            ),
                            0,
                        ),
                    ];
                    if !r.tcp.is_empty() {
                        lines.push(l(
                            format!("TCP: {}", r.tcp),
                            if r.kind == "ip" { 2 } else { 0 },
                        ));
                    }
                    for s in &r.strats {
                        lines.push(l(
                            format!("{}: {} ({} ms)", s.name, s.res, s.ms),
                            if s.ok { 3 } else { 2 },
                        ));
                    }
                    if !r.direct.is_empty() {
                        lines.push(l(
                            format!("{} {}", if en { "Direct:" } else { "Doğrudan:" }, r.direct),
                            0,
                        ));
                    }
                    a.set_site_busy(false);
                    a.set_site_kind(if matches!(r.kind, "ok" | "dns" | "sni") {
                        1
                    } else {
                        2
                    });
                    a.set_site_verdict(r.verdict.into());
                    a.set_site_lines(ModelRc::new(VecModel::from(lines)));
                });
            });
        });
    }
    app.on_reset_history(crate::history::reset);
    app.on_check_update(|| {
        crate::rt().spawn(crate::update::check());
    });
    {
        let w = app.as_weak();
        app.on_install_update(move || {
            let w = w.clone();
            crate::rt().spawn(crate::update::install(move || {
                let _ = slint::invoke_from_event_loop(move || {
                    drop(w);
                    let _ = slint::quit_event_loop();
                });
            }));
        });
    }
    app.set_can_hotkey(crate::hotkey::supported());
    app.set_hotkey(c.hotkey);
    {
        let w = app.as_weak();
        app.on_set_hotkey(move |on| {
            let Some(a) = w.upgrade() else { return };
            match crate::hotkey::set(on) {
                Ok(()) => {
                    config::update(|c| c.hotkey = on);
                    a.set_hotkey_err("".into());
                }
                Err(e) => {
                    a.set_hotkey(false);
                    a.set_hotkey_err(e.into());
                }
            }
        });
    }
    app.set_can_autostart(crate::autostart::supported());
    app.set_autostart(c.auto_start);
    let sub = |en: bool| -> SharedString {
        match (cfg!(windows), en) {
            (true, false) => "Tepside sessizce açılır".into(),
            (true, true) => "Opens quietly in the tray".into(),
            (false, false) => "Arka planda açılır ve bağlanır; pencereyi açınca o devralır".into(),
            (false, true) => {
                "Starts in the background and connects; the window takes over when opened".into()
            }
        }
    };
    app.set_autostart_sub(sub(app.get_en()));
    {
        let w = app.as_weak();
        app.on_set_autostart(move |on| {
            let w = w.clone();
            // görev eklemek birkaç saniye sürebilir: pencere donmasın
            std::thread::spawn(move || {
                let r = crate::autostart::set(on);
                let _ = slint::invoke_from_event_loop(move || {
                    if let Some(a) = w.upgrade() {
                        match r {
                            Ok(()) => a.set_autostart_err("".into()),
                            Err(e) => {
                                a.set_autostart(!on);
                                a.set_autostart_err(e.into());
                            }
                        }
                    }
                });
            });
        });
    }
    app.on_set_notify(|v| config::update(|c| c.no_notify = !v));
    {
        let w = app.as_weak();
        app.on_set_lang(move |en| {
            config::update(|c| c.lang = if en { "en".into() } else { "tr".into() });
            if let Some(a) = w.upgrade() {
                a.set_en(en);
                a.set_autostart_sub(sub(en));
            }
        });
    }
    {
        let w = app.as_weak();
        app.on_set_dark(move |d| {
            config::update(|c| c.theme = if d { "dark".into() } else { "light".into() });
            if let Some(a) = w.upgrade() {
                a.global::<Theme>().set_dark(d);
            }
        });
    }
    app.on_open_folder(|| crate::open_path(config::data_dir()));

    // Tepsi: pencere kapatılınca program tepside çalışmaya devam eder (Windows); tepsiden "Çıkış" ile kapanır.
    // Tepsi simgesi gösterilemeyen masaüstlerinde (Linux'ta bazıları) pencereyi kapatmak programı kapatır.
    let tray = Tray::new().ok();
    if let Some(t) = &tray {
        t.set_en(app.get_en());
        let w = app.as_weak();
        t.on_open(move || {
            if let Some(a) = w.upgrade() {
                let _ = a.show();
            }
        });
        t.on_toggle(engine::toggle);
        t.on_quit(|| {
            let _ = slint::quit_event_loop();
        });
    }
    let to_tray = tray.is_some() && cfg!(windows);
    app.window().on_close_requested(move || {
        if !to_tray {
            let _ = slint::quit_event_loop();
        }
        slint::CloseRequestResponse::HideWindow
    });
    let tw = tray.as_ref().map(|t| t.as_weak());

    let w = app.as_weak();
    let mut last_log = u64::MAX;
    let mut last_bytes = (0i64, 0i64, std::time::Instant::now());
    let mut ticks = 0u32;
    let timer = slint::Timer::default();
    timer.start(
        slint::TimerMode::Repeated,
        std::time::Duration::from_millis(500),
        move || {
            let Some(a) = w.upgrade() else { return };
            ticks += 1;
            let en = a.get_en();
            let t = |tr: &str, e: &str| -> SharedString {
                if en {
                    e.into()
                } else {
                    tr.into()
                }
            };
            let s = engine::snapshot();
            a.set_admin(s.admin);
            a.set_state(state_num(s.state));
            if let Some(t) = tw.as_ref().and_then(|t| t.upgrade()) {
                t.set_en(en);
                t.set_on(s.state == State::On);
                t.set_busy(matches!(s.state, State::Starting | State::Stopping));
            }
            let (title, sub) = match s.state {
                State::Off => (
                    t("Kapalı", "Off"),
                    t("Bağlanmak için dokun", "Tap to connect"),
                ),
                State::Starting => (
                    t("Bağlanıyor…", "Connecting…"),
                    t("Ayarlar kuruluyor", "Setting things up"),
                ),
                State::On => (
                    t("Bağlı", "Connected"),
                    t("Kesmek için dokun", "Tap to disconnect"),
                ),
                State::Stopping => (
                    t("Kesiliyor…", "Disconnecting…"),
                    t("Ayarlar geri alınıyor", "Restoring settings"),
                ),
                State::Error => (
                    t("Bağlanamadı", "Couldn't connect"),
                    t("Yeniden denemek için dokun", "Tap to try again"),
                ),
            };
            a.set_state_title(title);
            a.set_state_sub(sub);
            a.set_msg(s.msg.into());
            if crate::pacsrv::SHOW_REQ.swap(false, Ordering::Relaxed) {
                let _ = a.show();
                a.window().request_redraw();
            }
            if let Some(al) = crate::notify::LAST.lock().unwrap().clone() {
                if crate::util::unix() - al.t < 60 {
                    a.set_alert(format!("{} {}", al.title, al.text).into());
                    a.set_alert_bad(al.bad);
                } else {
                    a.set_alert("".into());
                }
            }
            if s.state == State::On {
                a.set_uptime(fmt_dur(crate::util::unix() - s.since).into());
                let (i, o) = (
                    crate::tunnel::TUN_IN.load(Ordering::Relaxed),
                    crate::tunnel::TUN_OUT.load(Ordering::Relaxed),
                );
                let dt = last_bytes.2.elapsed().as_secs_f64().max(0.1);
                if ticks % 2 == 0 {
                    a.set_down(fmt_bytes((i - last_bytes.0) as f64 / dt).into());
                    a.set_up(fmt_bytes((o - last_bytes.1) as f64 / dt).into());
                    last_bytes = (i, o, std::time::Instant::now());
                }
                let tier = crate::upstream::CUR_TIER.load(Ordering::Relaxed) as usize;
                a.set_dns_path(
                    format!(
                        "{} · {}",
                        crate::upstream::label(),
                        crate::upstream::TIER_NAMES[tier.min(3)]
                    )
                    .into(),
                );
                let v = crate::tunnel::VOICE.lock().unwrap().0.clone();
                a.set_voice(match v.ok {
                    Some(true) => {
                        format!("{} · {}", v.host, crate::desync::strat_tr(&v.strat)).into()
                    }
                    Some(false) => format!("{} · {}", v.host, v.err).into(),
                    None => SharedString::new(),
                });
            }
            // istatistik ve kayıtlar yalnızca o sekme açıkken (ve değiştiyse) güncellenir
            let page = a.get_page();
            if page == 1 && ticks % 2 == 0 {
                let desc = |f: &crate::adblock::Filter, idle: SharedString| -> SharedString {
                    let st = f.status();
                    if !st.on {
                        return idle;
                    }
                    match st.state.as_str() {
                        "indiriliyor" => t("Liste indiriliyor…", "Downloading the list…"),
                        "hata" => st.err.into(),
                        _ if st.count > 0 => format!(
                            "{} {} · {} {} · {}",
                            st.count,
                            if en { "addresses" } else { "adres" },
                            st.blocked,
                            if en { "blocked" } else { "engellendi" },
                            st.updated
                        )
                        .into(),
                        _ => t("Hazırlanıyor…", "Preparing…"),
                    }
                };
                a.set_ad_status(desc(
                    &crate::adblock::AD,
                    t(
                        "Reklam ve izleme adreslerini engeller",
                        "Blocks ad and tracking addresses",
                    ),
                ));
                a.set_threat_status(desc(
                    &crate::adblock::THREAT,
                    t(
                        "Dolandırıcılık ve oltalama sitelerini engeller",
                        "Blocks scam and phishing sites",
                    ),
                ));
            }
            if page == 1 && ticks % 2 == 0 {
                let u = crate::update::info();
                let cur = format!(
                    "{} {}",
                    t("Kullanılan sürüm:", "Current version:"),
                    crate::autostart::VERSION
                );
                let status = match u.state.as_str() {
                    "indiriliyor" => {
                        t("İndiriliyor ve doğrulanıyor…", "Downloading and verifying…").to_string()
                    }
                    "yeniden başlatılıyor" => {
                        t("Kuruldu, yeniden başlatılıyor…", "Installed, restarting…").to_string()
                    }
                    "hata" => u.state_err.clone(),
                    _ if !u.error.is_empty() => u.error.clone(),
                    _ if !u.manager.is_empty() && u.latest.is_some() => format!(
                        "{cur}. {} {}",
                        t("Güncellemek için:", "To update:"),
                        u.manager
                    ),
                    _ if u.checked && u.latest.is_none() => format!(
                        "{cur}. {}",
                        t(
                            "En son sürümü kullanıyorsun.",
                            "You're on the latest version."
                        )
                    ),
                    _ => cur,
                };
                a.set_upd_status(status.into());
                a.set_upd_busy(
                    matches!(u.state.as_str(), "indiriliyor" | "yeniden başlatılıyor")
                        || !u.manager.is_empty(),
                );
                let (v, notes) = u
                    .latest
                    .map(|r| {
                        (
                            format!("{} · {}", r.version, r.date),
                            r.notes
                                .into_iter()
                                .take(8)
                                .map(SharedString::from)
                                .collect::<Vec<_>>(),
                        )
                    })
                    .unwrap_or_default();
                if a.get_upd_new().as_str() != v {
                    a.set_upd_new(v.into());
                    a.set_upd_notes(ModelRc::new(VecModel::from(notes)));
                }
            }
            if page == 1 && ticks % 4 == 0 {
                let fresh = providers(en);
                let cur = a.get_providers();
                if cur.row_count() != fresh.len()
                    || (0..fresh.len()).any(|i| cur.row_data(i).as_ref() != Some(&fresh[i]))
                {
                    a.set_providers(ModelRc::new(VecModel::from(fresh)));
                }
            }
            if page == 2 && ticks % 2 == 0 {
                let st = &crate::dns::STATS;
                let total = st.total.load(Ordering::Relaxed);
                let hits = st.hits.load(Ordering::Relaxed);
                let avg = if total > hits {
                    st.sum_ms.load(Ordering::Relaxed) / (total - hits).max(1)
                } else {
                    0
                };
                let rows = vec![
                    Stat {
                        label: t("DNS sorusu", "DNS queries"),
                        value: total.to_string().into(),
                    },
                    Stat {
                        label: t("Önbellekten", "From cache"),
                        value: hits.to_string().into(),
                    },
                    Stat {
                        label: t("Ortalama süre", "Average time"),
                        value: format!("{avg} ms").into(),
                    },
                    Stat {
                        label: t("Tünel", "Tunnels"),
                        value: st.tunnels.load(Ordering::Relaxed).to_string().into(),
                    },
                    Stat {
                        label: t("Başarısız tünel", "Failed tunnels"),
                        value: st.failures.load(Ordering::Relaxed).to_string().into(),
                    },
                    Stat {
                        label: t("Öğrenilen site", "Learned sites"),
                        value: crate::tunnel::learned_count().to_string().into(),
                    },
                ];
                a.set_stats(ModelRc::new(VecModel::from(rows)));
                if ticks % 10 == 0 || a.get_period().row_count() == 0 {
                    let h = crate::history::view();
                    let max = h.days.iter().map(|d| d.queries).max().unwrap_or(0).max(1);
                    let bars: Vec<Bar> = h
                        .days
                        .iter()
                        .map(|d| Bar {
                            label: d.date[5..].replace('-', ".").into(),
                            value: d.queries.min(i32::MAX as i64) as i32,
                            frac: d.queries as f32 / max as f32,
                        })
                        .collect();
                    a.set_days_max(if h.days.is_empty() {
                        SharedString::new()
                    } else {
                        format!("{} {max}", t("en çok", "max")).into()
                    });
                    a.set_days_range(match (h.days.first(), h.days.last()) {
                        (Some(f), Some(l)) => format!("{} – {}", f.date, l.date).into(),
                        _ => SharedString::new(),
                    });
                    a.set_days(ModelRc::new(VecModel::from(bars)));
                    let sum = |f: fn(&crate::history::Day) -> i64| {
                        h.days.iter().map(f).sum::<i64>().to_string()
                    };
                    a.set_period(ModelRc::new(VecModel::from(vec![
                        Stat {
                            label: t("DNS sorgusu (30 gün)", "DNS queries (30 days)"),
                            value: sum(|d| d.queries).into(),
                        },
                        Stat {
                            label: t("Tünelden açılan", "Opened via tunnel"),
                            value: sum(|d| d.tunnels).into(),
                        },
                        Stat {
                            label: t("Engellenen reklam", "Blocked ads"),
                            value: sum(|d| d.ads).into(),
                        },
                        Stat {
                            label: t("Engellenen zararlı site", "Blocked malicious sites"),
                            value: sum(|d| d.threats).into(),
                        },
                    ])));
                    let tops = |v: Vec<(String, i64)>| {
                        ModelRc::new(VecModel::from(
                            v.into_iter()
                                .map(|(n, c)| TopItem {
                                    name: n.into(),
                                    count: c.to_string().into(),
                                })
                                .collect::<Vec<_>>(),
                        ))
                    };
                    a.set_top_tunnels(tops(h.top_tunnels));
                    let mut ads = h.top_threats;
                    ads.extend(h.top_ads);
                    ads.sort_by(|x, y| y.1.cmp(&x.1));
                    ads.truncate(10);
                    a.set_top_ads(tops(ads));
                }
                let b: Vec<SharedString> = crate::block::blocked_names()
                    .into_iter()
                    .map(Into::into)
                    .collect();
                a.set_blocked(ModelRc::new(VecModel::from(b)));
            }
            if page == 3 && crate::log::version() != last_log {
                last_log = crate::log::version();
                let lines: Vec<LogLine> = crate::log::recent(200)
                    .into_iter()
                    .rev()
                    .map(|l| LogLine {
                        kind: log_kind(&l),
                        text: l.into(),
                    })
                    .collect();
                a.set_logs(Rc::new(VecModel::from(lines)).into());
            }
        },
    );
    if !(crate::START_HIDDEN.load(Ordering::Relaxed) && tray.is_some()) {
        app.show()?;
    }
    slint::run_event_loop_until_quit()?;
    drop(timer);
    drop(tray);
    app.hide()
}
