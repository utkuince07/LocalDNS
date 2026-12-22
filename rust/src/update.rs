//! Uygulama güncellemesi: kullanıcı "Güncellemeleri denetle"ye basınca GitHub'daki sürümler yenilikleriyle
//! listelenir; açılışta da (günde en çok bir kez) sessizce bakılır ve yeni sürüm varsa haber verilir. Hiçbir şey
//! kendiliğinden kurulmaz: kullanıcı "Kur"a basınca bu sistemin paketi yalnızca bu deponun GitHub sürümünden,
//! GitHub'ın bildirdiği SHA-256 özetiyle indirilir; program dosyası yenisiyle değiştirilir ve LocalDNS yeni sürümle
//! yeniden açılır (bağlıysa yine bağlanır).
use crate::autostart::{newer, VERSION};
use std::sync::Mutex;

pub const REPO: &str = "utkuince07/LocalDNS";
const API: &str = "https://api.github.com/repos/utkuince07/LocalDNS";
const DL_PREFIX: &str = "https://github.com/utkuince07/LocalDNS/releases/download/";

#[derive(Clone, Default, Debug)]
pub struct Release {
    pub version: String,
    pub date: String,
    pub notes: Vec<String>,
    pub page: String,
    pub newer: bool,
    url: String,
    digest: String,
}

#[derive(Clone, Default)]
pub struct Info {
    pub checked: bool,
    pub latest: Option<Release>, // kullanılandan yeni en son sürüm
    pub releases: Vec<Release>,  // GitHub'daki sürümler, en yenisi önce
    pub target: String,          // kurulmakta olan sürüm
    pub time: Option<std::time::Instant>,
    pub error: String,
    pub state: String, // "" | indiriliyor | yeniden başlatılıyor | hata
    pub state_err: String,
    pub manager: String, // paket yöneticisiyle kurulduysa güncelleme komutu
}

static INFO: Mutex<Option<Info>> = Mutex::new(None);
/// kapanışta çalıştırılacak yeni sürüm (program ve argümanlar)
pub static RELAUNCH: Mutex<Option<(std::path::PathBuf, Vec<String>)>> = Mutex::new(None);

pub fn info() -> Info {
    INFO.lock().unwrap().clone().unwrap_or_default()
}

fn set_state(s: &str, e: &str) {
    let mut g = INFO.lock().unwrap();
    let i = g.get_or_insert_with(Info::default);
    i.state = s.into();
    i.state_err = e.into();
}

/// sürümdeki bu sistemin paketi
pub fn pkg_name() -> String {
    let arch = match std::env::consts::ARCH {
        "x86_64" => "amd64",
        "aarch64" => "arm64",
        a => a,
    };
    match std::env::consts::OS {
        "linux" => format!("LocalDNS-linux-{arch}.tar.gz"),
        "macos" => format!("LocalDNS-macos-{arch}.tar.gz"),
        _ if arch == "arm64" => "LocalDNS-Setup-arm64.exe".into(),
        _ => "LocalDNS-Setup.exe".into(),
    }
}

/// program bir paket yöneticisinin klasöründeyse onun güncelleme komutu (uygulama kendini değiştirmez)
pub fn package_manager(exe: &str) -> String {
    let e = exe.to_lowercase().replace('\\', "/");
    if e.contains("/cellar/localdns/") {
        "brew upgrade localdns".into()
    } else if e.contains("/microsoft/winget/packages/") {
        "winget upgrade utkuince07.LocalDNS".into()
    } else if e.contains("/windowsapps/") {
        "Microsoft Store › Kitaplık".into()
    } else {
        String::new()
    }
}

fn valid_tag(t: &str) -> bool {
    let Some(v) = t.strip_prefix('v') else {
        return false;
    };
    let p: Vec<&str> = v.split('.').collect();
    p.len() == 3
        && p.iter()
            .all(|x| !x.is_empty() && x.bytes().all(|c| c.is_ascii_digit()))
}

/// sürüm açıklamasından madde satırları
pub fn notes_from_body(body: &str) -> Vec<String> {
    body.replace('\r', "")
        .lines()
        .map(str::trim)
        .filter(|l| !l.starts_with('#'))
        .map(|l| l.trim_start_matches(['-', '*', '•']).trim().to_string())
        .filter(|l| {
            !l.is_empty()
                && !l.starts_with("**Full Changelog**")
                && !l.starts_with("Full Changelog")
        })
        .take(40)
        .collect()
}

/// GitHub cevabındaki sürümler, en yenisi önce
pub fn parse_releases(json: &[u8]) -> Result<Vec<Release>, String> {
    let v: serde_json::Value = serde_json::from_slice(json).map_err(|e| e.to_string())?;
    let arr = v.as_array().ok_or("beklenmeyen cevap")?;
    let pkg = pkg_name();
    let mut out: Vec<Release> = Vec::new();
    for r in arr {
        let s = |k: &str| r[k].as_str().unwrap_or("").to_string();
        let tag = s("tag_name");
        if r["draft"].as_bool() == Some(true)
            || r["prerelease"].as_bool() == Some(true)
            || !valid_tag(&tag)
        {
            continue;
        }
        let version = tag[1..].to_string();
        let mut rel = Release {
            newer: newer(&version, VERSION),
            version,
            date: s("published_at").chars().take(10).collect(),
            notes: notes_from_body(&s("body")),
            page: s("html_url"),
            ..Default::default()
        };
        for a in r["assets"].as_array().into_iter().flatten() {
            if a["name"]
                .as_str()
                .is_some_and(|n| n.eq_ignore_ascii_case(&pkg))
            {
                rel.url = a["browser_download_url"].as_str().unwrap_or("").into();
                rel.digest = a["digest"].as_str().unwrap_or("").into();
            }
        }
        out.push(rel);
    }
    out.sort_by(|a, b| {
        if newer(&a.version, &b.version) {
            std::cmp::Ordering::Less
        } else if newer(&b.version, &a.version) {
            std::cmp::Ordering::Greater
        } else {
            std::cmp::Ordering::Equal
        }
    });
    Ok(out)
}

/// GitHub'a sorar; yeni sürüm varsa en yenisini saklar
pub async fn check() -> Info {
    let r = crate::netget::get(&format!("{API}/releases?per_page=10"), 4 << 20).await;
    let res = match r {
        Ok(r) if r.status == 200 => parse_releases(&r.body),
        Ok(r) => Err(format!("HTTP {}", r.status)),
        Err(e) => Err(e),
    };
    let manager = std::env::current_exe()
        .map(|p| package_manager(&p.to_string_lossy()))
        .unwrap_or_default();
    let mut g = INFO.lock().unwrap();
    let i = g.get_or_insert_with(Info::default);
    i.manager = manager;
    match res {
        Ok(list) if list.is_empty() => i.error = "GitHub'da yayımlanmış sürüm bulunamadı".into(),
        Ok(list) => {
            i.checked = true;
            i.error.clear();
            i.time = Some(std::time::Instant::now());
            i.latest = list.iter().find(|r| r.newer).cloned();
            i.releases = list;
        }
        Err(e) => {
            i.error = format!(
                "{} {e}",
                crate::config::tr(
                    "Güncellemeler denetlenemedi:",
                    "Couldn't check for updates:"
                )
            )
        }
    }
    i.clone()
}

/// açılışta günde en çok bir kez sessizce bakar; yeni sürüm varsa bildirir
pub async fn background_check() {
    tokio::time::sleep(std::time::Duration::from_secs(20)).await;
    let stamp = crate::config::data_dir().join("update-check");
    let last = std::fs::metadata(&stamp)
        .and_then(|m| m.modified())
        .ok()
        .and_then(|t| t.elapsed().ok());
    if last.is_some_and(|a| a.as_secs() < 24 * 3600) {
        return;
    }
    let _ = std::fs::write(&stamp, VERSION);
    if let Some(r) = check().await.latest {
        crate::notify::alert(
            crate::config::tr(
                &format!("LocalDNS {} çıktı.", r.version),
                &format!("LocalDNS {} is out.", r.version),
            ),
            crate::config::tr(
                "Ayarlar › Güncelleme'den kurabilirsin.",
                "You can install it from Settings › Update.",
            ),
            false,
        );
    }
}

fn check_digest(data: &[u8], digest: &str) -> Result<(), String> {
    let Some(want) = digest
        .to_lowercase()
        .strip_prefix("sha256:")
        .map(String::from)
    else {
        return Err("GitHub dosya özeti vermedi; güvenlik için güncellenmedi".into());
    };
    let sum = ring::digest::digest(&ring::digest::SHA256, data);
    if crate::util::hex(sum.as_ref()) != want {
        return Err(
            "indirilen dosyanın özeti GitHub'daki ile uyuşmuyor (dosya bozuk ya da değiştirilmiş)"
                .into(),
        );
    }
    Ok(())
}

/// paketten program dosyası
fn bin_from_package(data: Vec<u8>) -> Result<Vec<u8>, String> {
    #[cfg(windows)]
    {
        if data.starts_with(b"MZ") {
            return Ok(data);
        }
        Err("pakette geçerli bir LocalDNS.exe yok".into())
    }
    #[cfg(unix)]
    {
        use std::io::Read;
        let magic: &[u8] = if cfg!(target_os = "macos") {
            &[0xcf, 0xfa, 0xed, 0xfe]
        } else {
            b"\x7fELF"
        };
        let mut ar = tar::Archive::new(flate2::read::GzDecoder::new(&data[..]));
        for e in ar.entries().map_err(|e| e.to_string())? {
            let mut e = e.map_err(|e| e.to_string())?;
            let is_bin = e.header().entry_type().is_file()
                && e.path()
                    .ok()
                    .and_then(|p| p.file_name().map(|n| n == "localdns"))
                    .unwrap_or(false);
            if !is_bin {
                continue;
            }
            let mut b = Vec::new();
            e.by_ref()
                .take(100 << 20)
                .read_to_end(&mut b)
                .map_err(|e| e.to_string())?;
            if b.len() < 1 << 20 || !b.starts_with(magic) {
                return Err("pakette geçerli bir localdns programı yok".into());
            }
            return Ok(b);
        }
        Err("pakette localdns programı yok".into())
    }
}

/// kullanıcının seçtiği (en yeni) sürümü indirip kurar; bitince `quit` çağrılır (pencere kapanır, yeni sürüm açılır)
pub async fn install(version: String, quit: impl FnOnce() + Send + 'static) {
    let i = info();
    let pick = i.releases.iter().find(|r| r.version == version).cloned();
    let Some(r) = pick.or_else(|| i.latest.clone().filter(|_| version.is_empty())) else {
        set_state(
            "hata",
            &crate::config::tr(
                "Önce Güncellemeleri denetle'ye basın",
                "Check for updates first",
            ),
        );
        return;
    };
    if !i.manager.is_empty() {
        set_state("hata", &i.manager);
        return;
    }
    if !i.state.is_empty() && i.state != "hata" {
        return;
    }
    set_state("indiriliyor", "");
    INFO.lock()
        .unwrap()
        .get_or_insert_with(Info::default)
        .target = r.version.clone();
    crate::applog!("[i] LocalDNS {} indiriliyor (kullanıcı seçti)…", r.version);
    match do_install(&r).await {
        Ok(()) => {
            crate::applog!("[OK] LocalDNS {} kuruldu, yeniden başlatılıyor…", r.version);
            set_state("yeniden başlatılıyor", "");
            tokio::time::sleep(std::time::Duration::from_millis(700)).await;
            quit();
        }
        Err(e) => {
            crate::applog!("[HATA] Güncelleme: {e}");
            set_state("hata", &e);
        }
    }
}

async fn do_install(r: &Release) -> Result<(), String> {
    if r.url.is_empty() {
        return Err(crate::config::tr(
            "Bu sürümde bu sistem için paket yok",
            "This release has no package for this system",
        )
        .into());
    }
    if !r.url.starts_with(DL_PREFIX) {
        return Err("beklenmeyen indirme adresi".into());
    }
    let resp = crate::netget::get(&r.url, 150 << 20).await?;
    if resp.status != 200 {
        return Err(format!("HTTP {}", resp.status));
    }
    check_digest(&resp.body, &r.digest)?;
    let bin = tokio::task::spawn_blocking(move || bin_from_package(resp.body))
        .await
        .map_err(|e| e.to_string())??;
    let exe = std::env::current_exe().map_err(|e| e.to_string())?;
    let exe = std::fs::canonicalize(&exe).unwrap_or(exe);
    let newp = exe.with_extension("new");
    let old = exe.with_extension("old");
    std::fs::write(&newp, &bin).map_err(|e| e.to_string())?;
    #[cfg(unix)]
    {
        use std::os::unix::fs::{MetadataExt, PermissionsExt};
        if let Ok(m) = std::fs::metadata(&exe) {
            let _ = std::os::unix::fs::chown(&newp, Some(m.uid()), Some(m.gid()));
            let _ = std::fs::set_permissions(
                &newp,
                std::fs::Permissions::from_mode((m.mode() & 0o777) | 0o100),
            );
        }
    }
    let _ = std::fs::remove_file(&old);
    // çalışan .exe silinemez ama adı değiştirilebilir
    std::fs::rename(&exe, &old).map_err(|e| {
        let _ = std::fs::remove_file(&newp);
        e.to_string()
    })?;
    if let Err(e) = std::fs::rename(&newp, &exe) {
        let _ = std::fs::rename(&old, &exe);
        return Err(e.to_string());
    }
    let mut args = vec!["--after-update".to_string()];
    if crate::engine::snapshot().state == crate::engine::State::On {
        args.push("--start".into()); // bağlıysa yeni sürüm de bağlanarak açılır
    }
    if crate::START_HIDDEN.load(std::sync::atomic::Ordering::Relaxed) {
        args.push("--hidden".into());
    }
    *RELAUNCH.lock().unwrap() = Some((exe, args));
    Ok(())
}

/// kapanışta (ayarlar geri alındıktan sonra) yeni sürümü başlatır
pub fn relaunch_pending() {
    let Some((exe, args)) = RELAUNCH.lock().unwrap().take() else {
        return;
    };
    #[cfg(unix)]
    {
        use std::os::unix::process::CommandExt;
        let e = std::process::Command::new(&exe).args(&args).exec();
        crate::applog!("[HATA] Yeni sürüm açılamadı: {e}");
    }
    #[cfg(not(unix))]
    if let Err(e) = std::process::Command::new(&exe).args(&args).spawn() {
        crate::applog!("[HATA] Yeni sürüm açılamadı: {e}");
        let old = exe.with_extension("old");
        let _ = std::fs::rename(&exe, exe.with_extension("bad"));
        let _ = std::fs::rename(&old, &exe);
    }
}

/// güncellemeden sonra: önceki sürümün dosyalarını sil (eski süreç kapanana dek birkaç kez dener)
pub fn cleanup_old() {
    let Ok(exe) = std::env::current_exe() else {
        return;
    };
    std::thread::spawn(move || {
        for _ in 0..20 {
            let done = ["old", "new", "bad"].iter().all(|x| {
                match std::fs::remove_file(exe.with_extension(x)) {
                    Ok(()) => true,
                    Err(e) => e.kind() == std::io::ErrorKind::NotFound,
                }
            });
            if done {
                return;
            }
            std::thread::sleep(std::time::Duration::from_secs(3));
        }
    });
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn releases() {
        let j = br###"[
          {"tag_name":"v2.0.43","body":"## Yenilikler\r\n- Bir\r\n* Iki\r\n\r\n**Full Changelog**: x","html_url":"p","draft":false,"prerelease":false,"published_at":"2026-12-01T10:00:00Z","assets":[]},
          {"tag_name":"v99.0.1","body":"","html_url":"p2","draft":false,"prerelease":false,"published_at":"2027-01-01T10:00:00Z",
           "assets":[{"name":"LocalDNS-Setup.exe","browser_download_url":"https://github.com/utkuince07/LocalDNS/releases/download/v99.0.1/LocalDNS-Setup.exe","digest":"sha256:ab"},
                     {"name":"LocalDNS-linux-amd64.tar.gz","browser_download_url":"u2","digest":"sha256:cd"}]},
          {"tag_name":"v2.02","draft":false,"prerelease":false,"assets":[]},
          {"tag_name":"v100.0.0","draft":true,"prerelease":false,"assets":[]}
        ]"###;
        let l = parse_releases(j).unwrap();
        assert_eq!(l.len(), 2);
        assert_eq!(l[0].version, "99.0.1");
        assert!(l[0].newer && !l[1].newer);
        assert_eq!(l[0].date, "2027-01-01");
        assert_eq!(l[1].notes, vec!["Bir", "Iki"]);
        #[cfg(all(target_os = "linux", target_arch = "x86_64"))]
        assert_eq!(l[0].digest, "sha256:cd");
        assert!(check_digest(
            b"abc",
            "sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
        )
        .is_ok());
        assert!(check_digest(
            b"abd",
            "sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
        )
        .is_err());
        assert!(check_digest(b"abc", "").is_err());
        assert_eq!(
            package_manager(
                "C:\\Users\\a\\AppData\\Local\\Microsoft\\WinGet\\Packages\\x\\LocalDNS.exe"
            ),
            "winget upgrade utkuince07.LocalDNS"
        );
    }
}

/// arayüzün (ui.html) beklediği güncelleme bilgisi. force: GitHub'a sor (en çok dakikada bir)
pub async fn view(force: bool) -> serde_json::Value {
    let cur = info();
    let i = if force && cur.time.is_none_or(|t| t.elapsed().as_secs() > 60) || force && !cur.checked
    {
        check().await
    } else {
        cur
    };
    let rels: Vec<_> = i
        .releases
        .iter()
        .map(|r| serde_json::json!({"version": r.version, "date": r.date, "notes": r.notes, "page": r.page, "newer": r.newer, "current": r.version == VERSION}))
        .collect();
    serde_json::json!({
        "current": VERSION,
        "available": i.releases.iter().any(|r| r.newer),
        "latest": i.releases.first().map(|r| r.version.clone()).unwrap_or_default(),
        "releases": rels,
        "checked": i.checked,
        "error": i.error,
        "state": i.state,
        "stateErr": i.state_err,
        "target": i.target,
        "canApply": i.manager.is_empty(),
        "manager": i.manager,
    })
}
