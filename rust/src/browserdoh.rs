//! Tarayıcının kendi güvenli DNS'i (DNS-over-HTTPS). Bu ayar açıkken tarayıcı adresleri LocalDNS'e sormaz. Bu yüzden
//! engelli siteler algılanmaz ve proxy betiği onları "doğrudan" gönderir. "Bağlıyım ama site açılmıyor"
//! şikayetinin en sık nedeni budur.
//!
//! Ayarın tutulduğu yerler:
//! - Chromium tabanlı tarayıcılar: "Local State" dosyası (dns_over_https.mode). Windows'ta kuruluş ilkesi
//!   olarak kayıt defterinde de tutulabilir.
//! - Firefox: profildeki prefs.js (network.trr.mode).
//!
//! Bu dosyalar yalnızca okunur, hiçbir şey değiştirilmez (Go sürümündeki browserdoh.go).
use serde::Serialize;
use std::io::{BufRead, BufReader, Read};
use std::path::{Path, PathBuf};
use std::sync::Mutex;
use std::time::{Duration, Instant};

/// Güvenli DNS'i açık bir tarayıcı ve ayarın yeri (adres çubuğuna yazılacak sayfa)
#[derive(Clone, Serialize, PartialEq, Debug)]
pub struct Hit {
    pub browser: &'static str,
    pub settings: &'static str,
    /// kuruluş ilkesiyle zorlanmış: kullanıcı kapatamaz
    #[serde(skip_serializing_if = "std::ops::Not::not")]
    pub policy: bool,
}

struct Chromium {
    name: &'static str,
    settings: &'static str,
    /// Windows: 'L' = LOCALAPPDATA, 'R' = APPDATA altında
    win: &'static [&'static str],
    mac: &'static [&'static str],
    linux: &'static [&'static str],
    /// Windows ilke anahtarı (HKLM / HKCU altında)
    #[cfg_attr(not(windows), allow(dead_code))]
    policy: &'static str,
}

const CHROMIUMS: &[Chromium] = &[
    Chromium {
        name: "Chrome",
        settings: "chrome://settings/security",
        win: &[r"L|Google\Chrome\User Data"],
        mac: &["Google/Chrome"],
        linux: &[".config/google-chrome"],
        policy: r"SOFTWARE\Policies\Google\Chrome",
    },
    Chromium {
        name: "Edge",
        settings: "edge://settings/privacy",
        win: &[r"L|Microsoft\Edge\User Data"],
        mac: &["Microsoft Edge"],
        linux: &[".config/microsoft-edge"],
        policy: r"SOFTWARE\Policies\Microsoft\Edge",
    },
    Chromium {
        name: "Brave",
        settings: "brave://settings/security",
        win: &[r"L|BraveSoftware\Brave-Browser\User Data"],
        mac: &["BraveSoftware/Brave-Browser"],
        linux: &[".config/BraveSoftware/Brave-Browser"],
        policy: r"SOFTWARE\Policies\BraveSoftware\Brave",
    },
    Chromium {
        name: "Opera",
        settings: "opera://settings/privacy",
        win: &[
            r"R|Opera Software\Opera Stable",
            r"R|Opera Software\Opera GX Stable",
        ],
        mac: &["com.operasoftware.Opera", "com.operasoftware.OperaGX"],
        linux: &[".config/opera"],
        policy: "",
    },
    Chromium {
        name: "Vivaldi",
        settings: "vivaldi://settings/privacy",
        win: &[r"L|Vivaldi\User Data"],
        mac: &["Vivaldi"],
        linux: &[".config/vivaldi"],
        policy: "",
    },
    Chromium {
        name: "Yandex",
        settings: "browser://settings/system",
        win: &[r"L|Yandex\YandexBrowser\User Data"],
        mac: &["Yandex/YandexBrowser"],
        linux: &[".config/yandex-browser"],
        policy: "",
    },
    Chromium {
        name: "Chromium",
        settings: "chrome://settings/security",
        win: &[r"L|Chromium\User Data"],
        mac: &["Chromium"],
        linux: &[".config/chromium", "snap/chromium/common/chromium"],
        policy: r"SOFTWARE\Policies\Chromium",
    },
];

/// Tarayıcı ayarlarının durduğu kullanıcı klasörü. LocalDNS Linux / macOS'ta sudo ile root olarak çalışır; ayarlar
/// sudo'yu çağıran kullanıcınındır.
pub fn user_home() -> PathBuf {
    #[cfg(unix)]
    if let Ok(u) = std::env::var("SUDO_USER") {
        if !u.is_empty() && u != "root" {
            if let Ok(f) = std::fs::read_to_string("/etc/passwd") {
                for l in f.lines() {
                    let p: Vec<&str> = l.split(':').collect();
                    if p.len() >= 6 && p[0] == u && !p[5].is_empty() {
                        return PathBuf::from(p[5]);
                    }
                }
            }
            #[cfg(target_os = "macos")]
            return PathBuf::from("/Users").join(&u);
            #[cfg(not(target_os = "macos"))]
            return PathBuf::from("/home").join(&u);
        }
    }
    std::env::var_os(if cfg!(windows) { "USERPROFILE" } else { "HOME" })
        .map(PathBuf::from)
        .unwrap_or_default()
}

fn chromium_dirs(c: &Chromium) -> Vec<PathBuf> {
    if cfg!(windows) {
        c.win
            .iter()
            .filter_map(|p| {
                let env = if p.starts_with('L') {
                    "LOCALAPPDATA"
                } else {
                    "APPDATA"
                };
                std::env::var_os(env).map(|b| PathBuf::from(b).join(&p[2..]))
            })
            .collect()
    } else if cfg!(target_os = "macos") {
        let base = user_home().join("Library/Application Support");
        c.mac.iter().map(|p| base.join(p)).collect()
    } else {
        let h = user_home();
        c.linux.iter().map(|p| h.join(p)).collect()
    }
}

/// Local State'teki dns_over_https.mode ("secure" | "automatic" | "off" | "" = varsayılan)
fn chromium_mode(dir: &Path) -> String {
    let Ok(f) = std::fs::File::open(dir.join("Local State")) else {
        return String::new();
    };
    let mut s = String::new();
    if f.take(32 << 20).read_to_string(&mut s).is_err() {
        return String::new();
    }
    serde_json::from_str::<serde_json::Value>(&s)
        .ok()
        .and_then(|v| v["dns_over_https"]["mode"].as_str().map(String::from))
        .unwrap_or_default()
}

fn firefox_dirs() -> Vec<PathBuf> {
    let roots: Vec<PathBuf> = if cfg!(windows) {
        std::env::var_os("APPDATA")
            .map(|a| PathBuf::from(a).join(r"Mozilla\Firefox\Profiles"))
            .into_iter()
            .collect()
    } else if cfg!(target_os = "macos") {
        vec![user_home().join("Library/Application Support/Firefox/Profiles")]
    } else {
        let h = user_home();
        vec![
            h.join(".mozilla/firefox"),
            h.join("snap/firefox/common/.mozilla/firefox"),
            h.join(".var/app/org.mozilla.firefox/.mozilla/firefox"),
        ]
    };
    let mut out = vec![];
    for r in roots {
        let Ok(rd) = std::fs::read_dir(&r) else {
            continue;
        };
        for e in rd.flatten() {
            if e.file_type().map(|t| t.is_dir()).unwrap_or(false) {
                out.push(e.path());
            }
        }
    }
    out
}

/// prefs.js satırındaki network.trr.mode değeri (2 = önce DoH, 3 = yalnızca DoH)
fn trr_line(l: &str) -> Option<u8> {
    let rest = l.strip_prefix("user_pref(\"network.trr.mode\",")?;
    let rest = rest.trim_start();
    let d = *rest.as_bytes().first()?;
    if !d.is_ascii_digit() || !rest[1..].starts_with(");") {
        return None;
    }
    Some(d - b'0')
}

fn firefox_trr(dir: &Path) -> u8 {
    let Ok(f) = std::fs::File::open(dir.join("prefs.js")) else {
        return 0;
    };
    for l in BufReader::new(f.take(16 << 20)).lines() {
        let Ok(l) = l else { break };
        if let Some(m) = trr_line(&l) {
            return m;
        }
    }
    0
}

#[cfg(windows)]
fn chromium_policy(key: &str) -> Option<String> {
    if key.is_empty() {
        return None;
    }
    crate::sys::windows::policy_str(key, "DnsOverHttpsMode")
}

#[cfg(not(windows))]
fn chromium_policy(_: &str) -> Option<String> {
    None
}

fn detect() -> Vec<Hit> {
    let mut hits = vec![];
    for c in CHROMIUMS {
        // ilke ayarı her zaman kullanıcının seçiminin önüne geçer
        if let Some(pol) = chromium_policy(c.policy) {
            if pol == "secure" {
                hits.push(Hit {
                    browser: c.name,
                    settings: c.settings,
                    policy: true,
                });
            }
            continue;
        }
        if chromium_dirs(c)
            .iter()
            .any(|d| chromium_mode(d) == "secure")
        {
            hits.push(Hit {
                browser: c.name,
                settings: c.settings,
                policy: false,
            });
        }
    }
    if firefox_dirs()
        .iter()
        .any(|d| matches!(firefox_trr(d), 2 | 3))
    {
        hits.push(Hit {
            browser: "Firefox",
            settings: "about:preferences#privacy",
            policy: false,
        });
    }
    hits
}

static CACHE: Mutex<Option<(Instant, Vec<Hit>)>> = Mutex::new(None);

/// Arayüz sık sorar; dosyalar en çok 20 saniyede bir okunur
pub fn hits() -> Vec<Hit> {
    let mut c = CACHE.lock().unwrap();
    match &*c {
        Some((t, h)) if t.elapsed() < Duration::from_secs(20) => h.clone(),
        _ => {
            let h = detect();
            *c = Some((Instant::now(), h.clone()));
            h
        }
    }
}

pub fn json() -> serde_json::Value {
    serde_json::to_value(hits()).unwrap_or_default()
}

pub fn names(h: &[Hit]) -> String {
    h.iter().map(|x| x.browser).collect::<Vec<_>>().join(", ")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn detects() {
        assert_eq!(trr_line(r#"user_pref("network.trr.mode", 3);"#), Some(3));
        assert_eq!(trr_line(r#"user_pref("network.trr.mode",2);"#), Some(2));
        assert_eq!(trr_line(r#"user_pref("network.trr.uri", "x");"#), None);
        let d = std::env::temp_dir().join(format!("ld-doh-{}", std::process::id()));
        std::fs::create_dir_all(&d).unwrap();
        std::fs::write(
            d.join("Local State"),
            r#"{"browser":{},"dns_over_https":{"mode":"secure","templates":""}}"#,
        )
        .unwrap();
        assert_eq!(chromium_mode(&d), "secure");
        std::fs::write(
            d.join("prefs.js"),
            "// x\nuser_pref(\"network.trr.mode\", 5);\n",
        )
        .unwrap();
        assert_eq!(firefox_trr(&d), 5);
        let _ = std::fs::remove_dir_all(&d);
        let h = [Hit {
            browser: "Chrome",
            settings: "chrome://settings/security",
            policy: false,
        }];
        assert_eq!(
            serde_json::to_string(&h[..]).unwrap(),
            r#"[{"browser":"Chrome","settings":"chrome://settings/security"}]"#
        );
        assert_eq!(names(&h), "Chrome");
    }
}
