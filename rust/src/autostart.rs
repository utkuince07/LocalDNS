//! Windows açılınca başlatma. LocalDNS yönetici izniyle çalışır; Windows'un "Başlangıç" listesi yönetici izni
//! isteyen programları açmaz. Bunun yerine Görev Zamanlayıcı'ya oturum açılınca "en yüksek izinle" çalışan bir görev
//! eklenir. Görev, programın yalnızca yöneticilerin yazabildiği klasördeki kopyasını çalıştırır
//! (%ProgramData%\LocalDNS\app): yönetici olmayan bir program İndirilenler'deki dosyayı değiştirip kendi kodunu
//! açılışta yönetici olarak çalıştıramasın.
//!
//! Linux / macOS: programın root'a ait klasördeki kopyası sistem açılınca penceresiz başlar ve bağlanır
//! (Linux: systemd servisi, macOS: launchd). Pencere açılınca bu arka plan kopyası ona yerini bırakır.
#![cfg_attr(not(windows), allow(dead_code))]
use std::path::{Path, PathBuf};

const TASK: &str = "LocalDNS";
pub const VERSION: &str = env!("CARGO_PKG_VERSION");

const SYSTEMD_UNIT: &str = "/etc/systemd/system/localdns.service";
const LAUNCH_PLIST: &str = "/Library/LaunchDaemons/com.localdns.app.plist";

pub fn supported() -> bool {
    if cfg!(windows) || cfg!(target_os = "macos") {
        return true;
    }
    cfg!(target_os = "linux") && Path::new("/run/systemd/system").is_dir()
}

pub fn unit_text(exe: &Path) -> String {
    format!(
        "[Unit]\nDescription=LocalDNS (güvenli DNS, Discord ve engelli siteler)\nDocumentation=https://github.com/{}\nAfter=network-online.target\nWants=network-online.target\n\n[Service]\nExecStart=\"{}\" --autostart --headless --start\nRestart=on-failure\nRestartSec=5\n\n[Install]\nWantedBy=multi-user.target\n",
        crate::update::REPO,
        exe.display()
    )
}

pub fn plist_text(exe: &Path) -> String {
    let x = |s: &str| {
        s.replace('&', "&amp;")
            .replace('<', "&lt;")
            .replace('>', "&gt;")
    };
    format!(
        r#"<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.localdns.app</string>
	<key>ProgramArguments</key>
	<array><string>{}</string><string>--autostart</string><string>--headless</string><string>--start</string></array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
	<key>StandardOutPath</key><string>/var/log/localdns.log</string>
	<key>StandardErrorPath</key><string>/var/log/localdns.log</string>
</dict>
</plist>
"#,
        x(&exe.to_string_lossy())
    )
}

fn run(cmd: &str, args: &[&str]) -> Result<(), String> {
    let o = std::process::Command::new(cmd)
        .args(args)
        .output()
        .map_err(|e| e.to_string())?;
    if o.status.success() {
        Ok(())
    } else {
        Err(String::from_utf8_lossy(&o.stderr).trim().to_string())
    }
}

fn service_installed() -> bool {
    Path::new(if cfg!(target_os = "macos") {
        LAUNCH_PLIST
    } else {
        SYSTEMD_UNIT
    })
    .exists()
}

fn install_service() -> Result<(), String> {
    install_copy().map_err(|e| format!("program kopyalanamadı: {e}"))?;
    if cfg!(target_os = "macos") {
        return std::fs::write(LAUNCH_PLIST, plist_text(&app_exe())).map_err(|e| e.to_string());
    }
    std::fs::write(SYSTEMD_UNIT, unit_text(&app_exe())).map_err(|e| e.to_string())?;
    let _ = run("systemctl", &["daemon-reload"]);
    run("systemctl", &["enable", "localdns.service"])
        .map_err(|e| format!("servis etkinleştirilemedi: {e}"))
}

fn remove_service() -> Result<(), String> {
    if cfg!(target_os = "macos") {
        return match std::fs::remove_file(LAUNCH_PLIST) {
            Err(e) if e.kind() != std::io::ErrorKind::NotFound => Err(e.to_string()),
            _ => Ok(()),
        };
    }
    if service_installed() {
        let _ = run("systemctl", &["disable", "localdns.service"]);
        std::fs::remove_file(SYSTEMD_UNIT).map_err(|e| e.to_string())?;
        let _ = run("systemctl", &["daemon-reload"]);
    }
    Ok(())
}

/// a, b'den yeni mi ("2.0.43" < "3.0.0"); b boşsa ya da "dev" ise a dolu olduğunda yeni sayılır
pub fn newer(a: &str, b: &str) -> bool {
    if b.is_empty() || b == "dev" {
        return !a.is_empty();
    }
    let parts = |s: &str| -> Vec<u64> {
        s.trim_start_matches('v')
            .split(['.', '-'])
            .map_while(|p| p.parse().ok())
            .collect()
    };
    let (pa, pb) = (parts(a), parts(b));
    for i in 0..pa.len().max(pb.len()) {
        let (x, y) = (
            pa.get(i).copied().unwrap_or(0),
            pb.get(i).copied().unwrap_or(0),
        );
        if x != y {
            return x > y;
        }
    }
    false
}

fn app_dir() -> PathBuf {
    crate::sys::secure_dir().join("app")
}

pub fn app_exe() -> PathBuf {
    app_dir().join(if cfg!(windows) {
        "LocalDNS.exe"
    } else {
        "localdns"
    })
}

fn self_exe() -> Option<PathBuf> {
    std::env::current_exe()
        .ok()
        .map(|p| std::fs::canonicalize(&p).unwrap_or(p))
}

fn same_file(a: &Path, b: &Path) -> bool {
    let c = |p: &Path| {
        std::fs::canonicalize(p)
            .unwrap_or_else(|_| p.to_path_buf())
            .to_string_lossy()
            .to_lowercase()
    };
    c(a) == c(b)
}

/// çalışan programı güvenli klasöre kopyalar. Oradaki sürüm daha yeniyse dokunmaz (eski bir kopyadan açılınca
/// yeni sürümün üzerine yazılmasın).
pub fn install_copy() -> Result<(), String> {
    let e = |e: std::io::Error| e.to_string();
    let me = self_exe().ok_or("program yolu bulunamadı")?;
    let dst = app_exe();
    let ver = app_dir().join("version.txt");
    if same_file(&me, &dst) {
        let _ = std::fs::write(&ver, VERSION);
        return Ok(());
    }
    if let Ok(have) = std::fs::read_to_string(&ver) {
        if newer(have.trim(), VERSION) {
            return Ok(());
        }
    }
    let data = std::fs::read(&me).map_err(e)?;
    if std::fs::read(&dst).map(|d| d == data).unwrap_or(false) {
        return Ok(());
    }
    crate::sys::lock_dir();
    std::fs::create_dir_all(app_dir()).map_err(e)?;
    let tmp = dst.with_extension("new");
    let old = dst.with_extension("old");
    std::fs::write(&tmp, &data).map_err(e)?;
    let _ = std::fs::remove_file(&old);
    if dst.exists() {
        // çalışan bir .exe silinemez ama yeniden adlandırılabilir
        if let Err(err) = std::fs::rename(&dst, &old) {
            let _ = std::fs::remove_file(&tmp);
            return Err(err.to_string());
        }
    }
    std::fs::rename(&tmp, &dst).map_err(e)?;
    let _ = std::fs::remove_file(&old);
    std::fs::write(&ver, VERSION).map_err(e)
}

fn xml_esc(s: &str) -> String {
    s.replace('&', "&amp;")
        .replace('<', "&lt;")
        .replace('>', "&gt;")
        .replace('"', "&quot;")
        .replace('\'', "&apos;")
}

/// oturum açılınca, en yüksek izinle, pilde de çalışan, süre sınırı olmayan görev
pub fn task_xml(user: &str, exe: &Path) -> String {
    let (u, x) = (xml_esc(user), xml_esc(&exe.to_string_lossy()));
    let dir = xml_esc(
        &exe.parent()
            .map(|p| p.to_string_lossy().into_owned())
            .unwrap_or_default(),
    );
    format!(
        r#"<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>LocalDNS: Windows açılınca sistem tepsisinde başlar.</Description></RegistrationInfo>
  <Triggers>
    <LogonTrigger><Enabled>true</Enabled><UserId>{u}</UserId><Delay>PT5S</Delay></LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author"><UserId>{u}</UserId><LogonType>InteractiveToken</LogonType><RunLevel>HighestAvailable</RunLevel></Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>false</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings><StopOnIdleEnd>false</StopOnIdleEnd><RestartOnIdle>false</RestartOnIdle></IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec><Command>{x}</Command><Arguments>-autostart</Arguments><WorkingDirectory>{dir}</WorkingDirectory></Exec>
  </Actions>
</Task>"#
    )
}

fn utf16_file(s: &str) -> Vec<u8> {
    let mut b = vec![0xFF, 0xFE];
    for c in s.encode_utf16() {
        b.extend_from_slice(&c.to_le_bytes());
    }
    b
}

#[cfg(windows)]
fn schtasks(args: &[&str]) -> Result<String, String> {
    use std::os::windows::process::CommandExt;
    let exe = crate::sys::windows::system_dir().join("schtasks.exe");
    let o = std::process::Command::new(exe)
        .args(args)
        .creation_flags(0x0800_0000)
        .output()
        .map_err(|e| e.to_string())?;
    let out = String::from_utf8_lossy(&o.stdout).into_owned() + &String::from_utf8_lossy(&o.stderr);
    if o.status.success() {
        Ok(out)
    } else {
        Err(out.trim().to_string())
    }
}

#[cfg(not(windows))]
fn schtasks(_: &[&str]) -> Result<String, String> {
    Err("bu sistemde yok".into())
}

fn user_id() -> String {
    let u = std::env::var("USERNAME").unwrap_or_default();
    match std::env::var("USERDOMAIN") {
        Ok(d) if !d.is_empty() => format!("{d}\\{u}"),
        _ => u,
    }
}

fn create_task() -> Result<(), String> {
    install_copy().map_err(|e| format!("program kopyalanamadı: {e}"))?;
    let f = crate::sys::secure_dir().join("gorev.xml");
    std::fs::write(&f, utf16_file(&task_xml(&user_id(), &app_exe()))).map_err(|e| e.to_string())?;
    let r = schtasks(&["/Create", "/TN", TASK, "/XML", &f.to_string_lossy(), "/F"]);
    let _ = std::fs::remove_file(&f);
    r.map(|_| ()).map_err(|e| format!("görev eklenemedi: {e}"))
}

fn task_exists() -> bool {
    schtasks(&["/Query", "/TN", TASK]).is_ok()
}

/// görevi ekler ya da kaldırır (yönetici izni gerekir)
pub fn set(on: bool) -> Result<(), String> {
    if !supported() {
        return Err(crate::config::tr(
            "Bu sistemde systemd yok.",
            "systemd is not available on this system.",
        )
        .into());
    }
    if !crate::sys::is_admin() {
        return Err(crate::config::tr(
            if cfg!(windows) {
                "Yönetici izni gerekli."
            } else {
                "Root gerekli: sudo ile aç."
            },
            "Administrator permission is required.",
        )
        .into());
    }
    if on {
        if cfg!(windows) {
            create_task()?;
        } else {
            install_service()?;
        }
    } else {
        if !cfg!(windows) {
            remove_service()?;
        } else if task_exists() {
            schtasks(&["/Delete", "/TN", TASK, "/F"])
                .map_err(|e| format!("görev kaldırılamadı: {e}"))?;
        }
        if let Some(me) = self_exe() {
            if !same_file(&me, &app_exe()) {
                let _ = std::fs::remove_dir_all(app_dir());
            }
        }
    }
    crate::config::update(|c| c.auto_start = on);
    Ok(())
}

/// açılışta: ayar açıksa kopyayı güncel tutar ve görev silinmişse yeniden ekler
pub fn sync() {
    if !supported()
        || !crate::config::get().auto_start
        || crate::sys::DRY.load(std::sync::atomic::Ordering::Relaxed)
    {
        return;
    }
    if let Err(e) = install_copy() {
        crate::applog!("[!] Açılışta başlatma: program kopyalanamadı: {e}");
    }
    if cfg!(windows) && !task_exists() {
        if let Err(e) = create_task() {
            crate::applog!("[!] Açılışta başlatma görevi eklenemedi: {e}");
        }
    }
    if !cfg!(windows) && !service_installed() {
        if let Err(e) = install_service() {
            crate::applog!("[!] Açılışta başlatma servisi eklenemedi: {e}");
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn versions_and_task() {
        assert!(newer("3.0.0", "2.0.43"));
        assert!(newer("2.0.43", "2.0.9"));
        assert!(!newer("2.0.43", "2.0.43"));
        assert!(!newer("v2.1", "3.0.0"));
        assert!(newer("1.0", "dev"));
        let x = task_xml(
            "PC\\Ali & Veli",
            Path::new("C:\\ProgramData\\LocalDNS\\app\\LocalDNS.exe"),
        );
        assert!(x.contains("<UserId>PC\\Ali &amp; Veli</UserId>"));
        assert!(x.contains("<RunLevel>HighestAvailable</RunLevel>"));
        assert!(x.contains("<Arguments>-autostart</Arguments>"));
        assert_eq!(&utf16_file("A")[..], &[0xFF, 0xFE, b'A', 0]);
        let u = unit_text(Path::new("/var/lib/LocalDNS/system/app/localdns"));
        assert!(u.contains(
            "ExecStart=\"/var/lib/LocalDNS/system/app/localdns\" --autostart --headless --start"
        ));
        assert!(
            plist_text(Path::new("/a&b/localdns")).contains("<string>/a&amp;b/localdns</string>")
        );
    }
}
