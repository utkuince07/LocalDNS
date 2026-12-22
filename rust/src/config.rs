//! Ayarlar: Go sürümüyle aynı dosya ve aynı alanlar (%LOCALAPPDATA%\LocalDNS\config.json): güncelleyince ayarlar kalır.
use serde::{Deserialize, Serialize};
use std::path::PathBuf;
use std::sync::{Mutex, OnceLock};

#[derive(Serialize, Deserialize, Clone, Default, Debug)]
#[serde(rename_all = "camelCase")]
pub struct Config {
    #[serde(default)]
    pub mode: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub dns: Vec<String>,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub dns_custom: String,
    #[serde(default, rename = "nrptPS", skip_serializing_if = "is_false")]
    pub nrpt_ps: bool,
    #[serde(default, skip_serializing_if = "is_false")]
    pub ad_block: bool,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub ad_level: String,
    #[serde(default, skip_serializing_if = "Vec::is_empty")]
    pub ad_allow: Vec<String>,
    #[serde(default, skip_serializing_if = "is_false")]
    pub threat: bool,
    #[serde(default, rename = "dnsAuto", skip_serializing_if = "is_false")]
    pub dns_auto: bool,
    #[serde(default, skip_serializing_if = "is_false")]
    pub auto_start: bool,
    #[serde(default, skip_serializing_if = "is_false")]
    pub auto_connect: bool,
    #[serde(default, skip_serializing_if = "is_false")]
    pub no_notify: bool,
    #[serde(default, skip_serializing_if = "is_false")]
    pub hotkey: bool,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub theme: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub lang: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub icon_color: String,
    #[serde(default, skip_serializing_if = "String::is_empty")]
    pub seen_version: String,
}

fn is_false(b: &bool) -> bool {
    !*b
}

static DATA_DIR: OnceLock<PathBuf> = OnceLock::new();
pub static CFG: Mutex<Option<Config>> = Mutex::new(None);

pub fn data_dir() -> &'static PathBuf {
    DATA_DIR.get_or_init(|| {
        let base = std::env::var_os("LOCALAPPDATA")
            .map(PathBuf::from)
            .unwrap_or_else(|| {
                // kullanıcının kendi ayar klasörü; /tmp herkesin yazabildiği ortak bir yer
                #[cfg(unix)]
                {
                    if unsafe { libc::geteuid() } == 0 {
                        return PathBuf::from("/var/lib");
                    }
                    std::env::var_os("XDG_CONFIG_HOME")
                        .map(PathBuf::from)
                        .or_else(|| {
                            std::env::var_os("HOME").map(|h| PathBuf::from(h).join(".config"))
                        })
                        .unwrap_or_else(std::env::temp_dir)
                }
                #[cfg(not(unix))]
                std::env::temp_dir()
            });
        let d = base.join("LocalDNS");
        let _ = std::fs::create_dir_all(&d);
        #[cfg(unix)]
        {
            use std::os::unix::fs::PermissionsExt;
            let _ = std::fs::set_permissions(&d, std::fs::Permissions::from_mode(0o700));
        }
        d
    })
}

pub fn log_file() -> PathBuf {
    data_dir().join("log.txt")
}

pub fn init() {
    if let Ok(m) = std::fs::metadata(log_file()) {
        if m.len() > 1 << 20 {
            let _ = std::fs::remove_file(log_file());
        }
    }
    let had = std::fs::read(data_dir().join("config.json")).ok();
    let mut c: Config = had
        .as_deref()
        .and_then(|b| serde_json::from_slice(b).ok())
        .unwrap_or_default();
    c.mode = "web".into(); // tek mod: Discord + Web
    *CFG.lock().unwrap() = Some(c);
}

pub fn get() -> Config {
    CFG.lock().unwrap().clone().unwrap_or_default()
}

pub fn update(f: impl FnOnce(&mut Config)) {
    {
        let mut g = CFG.lock().unwrap();
        f(g.get_or_insert_with(Config::default));
    }
    save();
}

pub fn save() {
    let c = get();
    if let Ok(b) = serde_json::to_vec_pretty(&c) {
        let _ = std::fs::write(data_dir().join("config.json"), b);
    }
}

/// Motorun yazdığı metnin seçili dildeki hali (Türkçe dışındaki dillerde İngilizce)
pub fn tr<'a>(tr_text: &'a str, en_text: &'a str) -> &'a str {
    let g = CFG.lock().unwrap();
    match g.as_ref().map(|c| c.lang.as_str()) {
        Some(l) if !l.is_empty() && l != "tr" => en_text,
        _ => tr_text,
    }
}
