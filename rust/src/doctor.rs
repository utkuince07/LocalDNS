//! Discord sorun giderme sihirbazı (Go sürümündeki doctor.go): bağlantı, Discord uygulamasının LocalDNS'i kullanıp
//! kullanmadığı, Discord'un üç adresi (site testiyle) ve ses sunucusu sırayla denenir; arayüz ilerlemeyi yoklar.
use crate::config::tr;
use std::sync::Mutex;

#[derive(Clone)]
struct Step {
    id: &'static str,
    name: String,
    status: &'static str, // wait | run | ok | warn | bad | info
    text: String,
}

#[derive(Clone, Default)]
struct Report {
    running: bool,
    done: bool,
    kind: &'static str,
    summary: String,
    steps: Vec<Step>,
}

static CUR: Mutex<Option<Report>> = Mutex::new(None);
static RUN: tokio::sync::Mutex<()> = tokio::sync::Mutex::const_new(());

const HOSTS: [(&str, &str, &str, &str); 3] = [
    (
        "site",
        "discord.com",
        "Discord (discord.com)",
        "Discord (discord.com)",
    ),
    (
        "gw",
        "gateway.discord.gg",
        "Sohbet bağlantısı (gateway)",
        "Chat connection (gateway)",
    ),
    (
        "cdn",
        "cdn.discordapp.com",
        "Resim ve dosyalar (CDN)",
        "Images and files (CDN)",
    ),
];

pub fn view() -> serde_json::Value {
    let r = CUR.lock().unwrap().clone().unwrap_or_default();
    let mut v = serde_json::json!({
        "running": r.running, "done": r.done,
        "steps": r.steps.iter().map(|s| serde_json::json!({"id": s.id, "name": s.name, "status": s.status, "text": s.text})).collect::<Vec<_>>(),
    });
    if !r.kind.is_empty() {
        v["kind"] = r.kind.into();
        v["summary"] = r.summary.into();
    }
    v
}

fn set(i: usize, status: &'static str, text: &str) {
    if let Some(r) = CUR.lock().unwrap().as_mut() {
        if let Some(s) = r.steps.get_mut(i) {
            s.status = status;
            s.text = text.to_string();
        }
    }
}

/// başlatır; zaten çalışıyorsa false
pub fn start(connected: bool) -> bool {
    let Ok(guard) = RUN.try_lock() else {
        return false;
    };
    let mut steps = vec![
        Step {
            id: "conn",
            name: tr("LocalDNS bağlantısı", "LocalDNS connection").into(),
            status: "run",
            text: String::new(),
        },
        Step {
            id: "app",
            name: tr(
                "Discord uygulaması LocalDNS'i kullanıyor mu",
                "Is the Discord app using LocalDNS",
            )
            .into(),
            status: "wait",
            text: String::new(),
        },
    ];
    for h in HOSTS {
        steps.push(Step {
            id: h.0,
            name: tr(h.2, h.3).into(),
            status: "wait",
            text: String::new(),
        });
    }
    steps.push(Step {
        id: "voice",
        name: tr("Ses sunucusu", "Voice server").into(),
        status: "wait",
        text: String::new(),
    });
    *CUR.lock().unwrap() = Some(Report {
        running: true,
        steps,
        ..Default::default()
    });
    crate::rt().spawn(async move {
        let _g = guard;
        run(connected).await;
    });
    true
}

async fn run(connected: bool) {
    let mut kind = "ok";
    let mut summary = String::new();
    let mut advise = |k: &'static str, s: &str| {
        let rank = |k: &str| match k {
            "bad" => 2,
            "warn" => 1,
            _ => 0,
        };
        if rank(k) > rank(kind) || summary.is_empty() && k != "ok" {
            kind = k;
            summary = s.to_string();
        }
    };
    let n = HOSTS.len() + 3;
    if !connected {
        set(0, "bad", tr("Bağlı değil.", "Not connected."));
        for i in 1..n {
            set(
                i,
                "info",
                tr("Bağlanınca denenir.", "Checked once connected."),
            );
        }
        advise(
            "bad",
            tr(
                "LocalDNS bağlı değil. Önce güç düğmesine basıp bağlan, sonra yeniden dene.",
                "LocalDNS is not connected. Press the power button to connect, then try again.",
            ),
        );
    } else {
        set(0, "ok", tr("Bağlı.", "Connected."));
        set(1, "run", "");
        let seen = [
            "discord.com",
            "discord.gg",
            "gateway.discord.gg",
            "discordapp.com",
            "discord.media",
        ]
        .iter()
        .any(|h| crate::dns::seen_host(h).0);
        if seen {
            set(
                1,
                "ok",
                tr(
                    "Evet, Discord'un adresleri LocalDNS'ten soruluyor.",
                    "Yes, Discord's addresses are resolved through LocalDNS.",
                ),
            );
        } else {
            set(1, "warn", tr("Henüz sorulmadı.", "Not yet."));
            advise("warn", tr("Discord, LocalDNS bağlandıktan sonra yeniden açılmamış. Discord'u tepsideki simgesinden \"Çık\" diyerek tamamen kapat ve yeniden aç.",
                "Discord hasn't been restarted since LocalDNS connected. Quit it completely (right-click its tray icon › Quit) and open it again."));
        }
        let _st = crate::api::SITE_TEST.lock().await; // elle başlatılan site testiyle aynı anda çalışmasın
        for (i, h) in HOSTS.iter().enumerate() {
            let si = i + 2;
            set(si, "run", "");
            let r = crate::sitetest::run(h.1.to_string()).await;
            let (st, txt) = verdict(&r);
            set(si, st, &txt);
            match r.kind {
                "nodns" => advise("bad", tr("Güvenli DNS sunucusuna ulaşılamıyor. Ayarlar › DNS sunucusu'ndan başka bir sunucu seç (ya da Otomatik seç'i aç) ve yeniden dene.",
                    "The secure DNS server can't be reached. Pick another server in Settings › DNS server (or turn on Auto-select) and try again.")),
                "ip" => advise("bad", tr("Discord'un adresine hiç ulaşılamıyor: sağlayıcı IP adresini engelliyor ya da Discord'da kesinti var. Bu engeli LocalDNS aşamaz; Wi‑Fi ile mobil veri arasında geçip yeniden dene.",
                    "Discord's address can't be reached at all: the provider blocks the IP or Discord has an outage. LocalDNS can't bypass this; switch between Wi‑Fi and mobile data and try again.")),
                "dpi" => advise("bad", tr("Sağlayıcının filtresi LocalDNS'in yöntemlerini bu bağlantıda tanıyor. Wi‑Fi ile mobil veri arasında geçip yeniden dene; olmazsa Loglar › Sorun raporu › GitHub'da bildir.",
                    "The provider's filter recognises LocalDNS's methods on this connection. Switch between Wi‑Fi and mobile data and try again; if it still fails, use Logs › Problem report › Report on GitHub.")),
                _ => {}
            }
        }
        let vi = HOSTS.len() + 2;
        let v = crate::tunnel::VOICE.lock().unwrap().0.clone();
        match v.ok {
            None => set(
                vi,
                "info",
                tr(
                    "Henüz bir ses kanalına girilmedi; girince burada görünür.",
                    "No voice channel joined yet; it shows here once you join.",
                ),
            ),
            Some(true) => set(vi, "ok", &format!("{}.", tr("Bağlanıldı", "Connected"))),
            Some(false) => {
                set(
                    vi,
                    "bad",
                    &format!("{}: {}", tr("Bağlanılamadı", "Failed"), v.err),
                );
                advise("warn", tr("Ses sunucusuna bağlanılamadı. Kanaldan çıkıp yeniden gir; olmazsa kanal ayarlarından başka bir ses bölgesi (ör. Rotterdam) seç.",
                    "Couldn't reach the voice server. Leave and rejoin the channel; if it persists, pick another voice region (e.g. Rotterdam) in the channel settings."));
            }
        }
    }
    if summary.is_empty() {
        summary = tr("Discord'a giden yol açık. Hâlâ açılmıyorsa Discord'u tamamen kapatıp (tepsiden çıkıp) yeniden aç; tarayıcıda açıyorsan tarayıcının VPN'i ve \"güvenli DNS\" ayarı kapalı olsun.",
            "The path to Discord is open. If it still doesn't load, fully quit Discord (also from the tray) and open it again; in a browser, turn off its VPN and \"secure DNS\" setting.").into();
    }
    crate::applog!(
        "[i] {} {summary}",
        tr("Discord sorun giderme:", "Discord troubleshooter:")
    );
    if let Some(r) = CUR.lock().unwrap().as_mut() {
        (r.running, r.done, r.kind, r.summary) = (false, true, kind, summary);
    }
}

fn verdict(r: &crate::sitetest::Report) -> (&'static str, String) {
    match r.kind {
        "ok" => (
            "ok",
            tr("Engelsiz açılıyor.", "Opens without a block.").into(),
        ),
        "dns" => (
            "ok",
            tr(
                "DNS ile engelli; LocalDNS güvenli DNS ile açıyor.",
                "Blocked by DNS; LocalDNS opens it with secure DNS.",
            )
            .into(),
        ),
        "sni" => {
            let m = r
                .strats
                .iter()
                .find(|s| s.ok)
                .map(|s| format!(" ({})", s.name))
                .unwrap_or_default();
            (
                "ok",
                format!(
                    "{}{m}.",
                    tr(
                        "Adına bakılarak engelli; LocalDNS bölerek açıyor",
                        "Blocked by name; LocalDNS opens it by splitting"
                    )
                ),
            )
        }
        "dpi" => (
            "bad",
            tr(
                "Engelli; LocalDNS'in yöntemleri bu bağlantıda işe yaramadı.",
                "Blocked; LocalDNS's methods didn't work on this connection.",
            )
            .into(),
        ),
        "ip" => (
            "bad",
            tr(
                "Adresine hiç ulaşılamıyor.",
                "Its address can't be reached at all.",
            )
            .into(),
        ),
        "nodns" => (
            "bad",
            tr(
                "Güvenli DNS bu adı çözemedi.",
                "Secure DNS couldn't resolve it.",
            )
            .into(),
        ),
        _ => ("info", r.verdict.clone()),
    }
}
