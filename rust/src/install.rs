//! Windows kurulumu (Go sürümündeki install_windows.go). Program kurulmadan da olduğu gibi çalışır. İsteyen
//! "Bilgisayara kur" ile (ya da "LocalDNS-Setup….exe" adıyla açarak) programı kurar. Kurulum şunları yapar:
//! - programı %ProgramFiles%\LocalDNS\LocalDNS.exe olarak kopyalar (yalnızca yöneticiler yazabilir; İndirilenler'den
//!   daha güvenli);
//! - Başlat menüsüne kısayol ekler (bütün kullanıcılar);
//! - Ayarlar > Uygulamalar listesine kaydeder; oradan "--uninstall" ile kaldırılır.
//!
//! Kaldırınca DNS / proxy ayarları geri alınır. Açılış görevi, kısayol, kayıt ve LocalDNS klasörleri silinir.
//! Linux / macOS'ta kurulum install.sh ve paket yöneticileriyle yapılır; buradaki işlevler orada boştur.

#[cfg(windows)]
pub use imp::*;

#[cfg(not(windows))]
mod none {
    pub fn info() -> serde_json::Value {
        serde_json::json!({"canInstall": false})
    }
    #[allow(dead_code)]
    pub fn sync() {}
    pub fn install_from_app() -> Result<(), String> {
        Err("yalnızca Windows".into())
    }
    pub fn uninstall_from_app() -> Result<(), String> {
        Err("yalnızca Windows".into())
    }
}
#[cfg(not(windows))]
pub use none::*;

#[cfg(windows)]
mod imp {
    use crate::config::tr;
    use std::ffi::c_void;
    use std::os::windows::process::CommandExt;
    use std::path::{Path, PathBuf};
    use std::ptr::null_mut;
    use windows_sys::core::GUID;
    use windows_sys::Win32::System::Com::{
        CoCreateInstance, CoInitializeEx, CoUninitialize, CLSCTX_INPROC_SERVER,
        COINIT_APARTMENTTHREADED,
    };
    use windows_sys::Win32::UI::WindowsAndMessaging::{
        MessageBoxW, IDYES, MB_ICONERROR, MB_ICONINFORMATION, MB_ICONQUESTION, MB_OK, MB_YESNO,
    };

    const UNINSTALL_KEY: &str = r"SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\LocalDNS";
    const REPO: &str = "utkuince07/LocalDNS";
    const NO_WINDOW: u32 = 0x0800_0000;

    fn w(s: &str) -> Vec<u16> {
        s.encode_utf16().chain(std::iter::once(0)).collect()
    }

    fn env_dir(k: &str) -> Option<PathBuf> {
        std::env::var_os(k)
            .filter(|v| !v.is_empty())
            .map(PathBuf::from)
    }

    pub fn install_dir() -> PathBuf {
        // 64 bit Windows'ta ProgramW6432 her zaman asıl "Program Files"
        env_dir("ProgramW6432")
            .or_else(|| env_dir("ProgramFiles"))
            .unwrap_or_else(|| PathBuf::from(r"C:\Program Files"))
            .join("LocalDNS")
    }

    pub fn install_exe() -> PathBuf {
        install_dir().join("LocalDNS.exe")
    }

    fn self_exe() -> Option<PathBuf> {
        std::env::current_exe().ok()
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

    /// bu program Program Files'taki kurulu program mı
    pub fn is_installed() -> bool {
        self_exe().is_some_and(|me| same_file(&me, &install_exe()))
    }

    /// Program Files'ta kurulu bir LocalDNS var mı (bu program o olmasa da)
    fn installed_somewhere() -> bool {
        install_exe().exists()
    }

    /// program "LocalDNS-Setup…exe" adıyla mı açıldı (sürümdeki kurulum dosyası)
    fn setup_named() -> bool {
        self_exe()
            .and_then(|p| p.file_name().map(|n| n.to_string_lossy().to_lowercase()))
            .is_some_and(|n| n.starts_with("localdns-setup"))
    }

    fn start_menu_link() -> PathBuf {
        env_dir("ProgramData")
            .unwrap_or_else(|| PathBuf::from(r"C:\ProgramData"))
            .join(r"Microsoft\Windows\Start Menu\Programs\LocalDNS.lnk")
    }

    fn sys_exe(name: &str) -> PathBuf {
        crate::sys::windows::system_dir().join(format!("{name}.exe"))
    }

    /// Çalışan programı Program Files'a kopyalar; kısayolu ve kaldırma kaydını yazar
    fn install_self() -> Result<(), String> {
        let me = self_exe().ok_or("program yolu bulunamadı")?;
        let (dir, dst) = (install_dir(), install_exe());
        std::fs::create_dir_all(&dir).map_err(|e| e.to_string())?;
        if !same_file(&me, &dst) {
            let data = std::fs::read(&me).map_err(|e| e.to_string())?;
            let newp = dst.with_extension("new");
            let old = dst.with_extension("old");
            std::fs::write(&newp, data).map_err(|e| e.to_string())?;
            let _ = std::fs::remove_file(&old);
            if dst.exists() {
                // çalışan eski kurulum silinemez ama adı değiştirilebilir
                if let Err(e) = std::fs::rename(&dst, &old) {
                    let _ = std::fs::remove_file(&newp);
                    return Err(e.to_string());
                }
            }
            if let Err(e) = std::fs::rename(&newp, &dst) {
                let _ = std::fs::rename(&old, &dst);
                return Err(e.to_string());
            }
        }
        if let Err(e) = create_shortcut(
            &start_menu_link(),
            &dst,
            &dir,
            "LocalDNS: Discord ve engelli siteler, VPN'siz",
        ) {
            crate::applog!("[!] Başlat menüsü kısayolu oluşturulamadı: {e}");
        }
        write_uninstall_key(&dst).map_err(|e| format!("kaldırma kaydı yazılamadı: {e}"))?;
        crate::applog!("[OK] LocalDNS kuruldu: {}", dir.display());
        Ok(())
    }

    fn write_uninstall_key(exe: &Path) -> Result<(), String> {
        let e = exe.to_string_lossy();
        let q = format!("\"{e}\"");
        let size = std::fs::metadata(exe)
            .map(|m| (m.len() / 1024) as u32)
            .unwrap_or(0);
        let (icon, loc) = (
            format!("{e},0"),
            install_dir().to_string_lossy().into_owned(),
        );
        let (un, quiet) = (
            format!("{q} --uninstall"),
            format!("{q} --uninstall --quiet"),
        );
        let (about, help) = (
            format!("https://github.com/{REPO}"),
            format!("https://github.com/{REPO}/discussions"),
        );
        crate::sys::windows::reg_write(
            UNINSTALL_KEY,
            &[
                ("DisplayName", "LocalDNS"),
                ("DisplayVersion", crate::autostart::VERSION),
                ("Publisher", "LocalDNS"),
                ("DisplayIcon", &icon),
                ("InstallLocation", &loc),
                ("UninstallString", &un),
                ("QuietUninstallString", &quiet),
                ("URLInfoAbout", &about),
                ("HelpLink", &help),
            ],
            &[("NoModify", 1), ("NoRepair", 1), ("EstimatedSize", size)],
        )
    }

    /// Kurulu sürüm güncellendiyse (uygulama içi güncelleme) listedeki sürüm numarası da güncellenir
    pub fn sync() {
        if !is_installed() {
            return;
        }
        if crate::sys::windows::reg_read(UNINSTALL_KEY, "DisplayVersion").as_deref()
            != Some(crate::autostart::VERSION)
        {
            let _ = write_uninstall_key(&install_exe()); // kayıt silinmişse yeniden yazılır
        }
    }

    pub fn info() -> serde_json::Value {
        serde_json::json!({
            "canInstall": true,
            "installed": is_installed(),
            "dir": install_dir().to_string_lossy(),
        })
    }

    pub fn msg_box(text: &str, flags: u32) -> i32 {
        let (t, c) = (w(text), w("LocalDNS"));
        unsafe { MessageBoxW(null_mut(), t.as_ptr(), c.as_ptr(), flags) }
    }

    fn ask_yes_no(text: &str) -> bool {
        msg_box(text, MB_YESNO | MB_ICONQUESTION) == IDYES
    }

    /// Bu program dışındaki LocalDNS süreçlerini (ve eski sürümün penceresini) kapatır
    fn kill_others() {
        let pid = format!("PID ne {}", std::process::id());
        for args in [
            vec!["/F", "/IM", "LocalDNS.exe", "/FI", pid.as_str()],
            vec!["/F", "/IM", "LocalDNS-UI.exe"],
        ] {
            let _ = std::process::Command::new(sys_exe("taskkill"))
                .args(&args)
                .creation_flags(NO_WINDOW)
                .stdout(std::process::Stdio::null())
                .stderr(std::process::Stdio::null())
                .status();
        }
        std::thread::sleep(std::time::Duration::from_millis(500));
    }

    /// Çalışan program kendi klasörünü silemez; birkaç saniye sonra Windows'un cmd'si siler
    fn remove_dir_later(dir: &Path) {
        let _ = std::process::Command::new(sys_exe("cmd"))
            .raw_arg(format!(
                "/c \"\"{}\" -n 4 127.0.0.1 >nul & rd /s /q \"{}\"\"",
                sys_exe("ping").display(),
                dir.display()
            ))
            .creation_flags(NO_WINDOW)
            .spawn();
    }

    /// "--uninstall": her şeyi geri alır ve siler
    pub fn run_uninstall(rt: &tokio::runtime::Runtime, quiet: bool) {
        if !quiet
            && !ask_yes_no(tr(
                "LocalDNS bilgisayardan kaldırılsın mı?\n\nDNS ve proxy ayarları geri alınır; ayarlar, istatistikler ve öğrenilen yöntemler silinir.",
                "Remove LocalDNS from this computer?\n\nDNS and proxy settings are restored; settings, statistics and learned methods are deleted.",
            ))
        {
            return;
        }
        kill_others();
        // bağlıyken kapatıldıysa kalan DNS kuralı ve proxy ayarı
        rt.block_on(crate::sys::restore());
        let _ = std::process::Command::new(sys_exe("schtasks"))
            .args(["/Delete", "/TN", "LocalDNS", "/F"])
            .creation_flags(NO_WINDOW)
            .stdout(std::process::Stdio::null())
            .stderr(std::process::Stdio::null())
            .status();
        let _ = std::fs::remove_file(start_menu_link());
        crate::sys::windows::reg_delete_tree(UNINSTALL_KEY);
        let _ = std::fs::remove_dir_all(crate::sys::secure_dir());
        let _ = std::fs::remove_dir_all(crate::config::data_dir());
        if installed_somewhere() || is_installed() {
            remove_dir_later(&install_dir());
        }
        if !quiet {
            msg_box(
                tr("LocalDNS kaldırıldı.", "LocalDNS was removed."),
                MB_OK | MB_ICONINFORMATION,
            );
        }
    }

    /// "LocalDNS-Setup.exe" ya da "--install": kurar ve kurulu programı açar. true: bu süreç kapanmalı.
    pub fn run_setup(flag: bool) -> bool {
        if (!flag && !setup_named()) || is_installed() {
            return false;
        }
        if !flag
            && !ask_yes_no(tr(
                "LocalDNS bilgisayara kurulsun mu?\n\nProgram Files klasörüne kopyalanır, Başlat menüsüne eklenir ve Ayarlar > Uygulamalar'dan kaldırılabilir.",
                "Install LocalDNS on this computer?\n\nIt is copied to Program Files, added to the Start menu and can be removed from Settings > Apps.",
            ))
        {
            return true;
        }
        kill_others(); // eski kurulum çalışıyorsa (yeni açılışta kalan ayarlar kendiliğinden temizlenir)
        if let Err(e) = install_self() {
            msg_box(
                &format!(
                    "{}\n{e}",
                    tr("LocalDNS kurulamadı:", "LocalDNS couldn't be installed:")
                ),
                MB_OK | MB_ICONERROR,
            );
            return true;
        }
        if let Err(e) = std::process::Command::new(install_exe()).spawn() {
            msg_box(
                &format!(
                    "{}\n{e}",
                    tr(
                        "LocalDNS kuruldu ama açılamadı:",
                        "LocalDNS was installed but couldn't be opened:"
                    )
                ),
                MB_OK | MB_ICONERROR,
            );
        }
        true
    }

    /// Arayüzdeki "Bilgisayara kur": kurar, kurulu programı açar ve bu programı kapatır
    pub fn install_from_app() -> Result<(), String> {
        if is_installed() {
            return Err(tr("LocalDNS zaten kurulu.", "LocalDNS is already installed.").into());
        }
        install_self()?;
        let mut args = vec!["--after-update"];
        if crate::engine::snapshot().state == crate::engine::State::On {
            args.push("--start");
        }
        // yeni program bu program kapanıp port boşalınca açılır (--after-update bekler)
        std::process::Command::new(install_exe())
            .args(&args)
            .spawn()
            .map_err(|e| e.to_string())?;
        crate::rt().spawn(async {
            tokio::time::sleep(std::time::Duration::from_millis(300)).await;
            crate::api::quit_app();
        });
        Ok(())
    }

    /// Arayüzdeki "Kaldır": kurulu programın kaldırıcısını açar (soru orada sorulur)
    pub fn uninstall_from_app() -> Result<(), String> {
        if !installed_somewhere() {
            return Err(tr("LocalDNS kurulu değil.", "LocalDNS isn't installed.").into());
        }
        std::process::Command::new(install_exe())
            .arg("--uninstall")
            .spawn()
            .map(|_| ())
            .map_err(|e| e.to_string())
    }

    // ---------- Başlat menüsü kısayolu (IShellLinkW, ek kütüphane olmadan) ----------

    const CLSID_SHELL_LINK: GUID = guid(0x0002_1401);
    const IID_SHELL_LINK_W: GUID = guid(0x0002_14F9);
    const IID_PERSIST_FILE: GUID = guid(0x0000_010B);

    const fn guid(d1: u32) -> GUID {
        GUID {
            data1: d1,
            data2: 0,
            data3: 0,
            data4: [0xC0, 0, 0, 0, 0, 0, 0, 0x46],
        }
    }

    /// COM nesnesinin sanal tablosundaki idx. yöntem
    unsafe fn method(obj: *mut c_void, idx: usize) -> *const c_void {
        let vtbl = *(obj as *const *const *const c_void);
        *vtbl.add(idx)
    }

    type FnStr = unsafe extern "system" fn(*mut c_void, *const u16) -> i32;
    type FnStrInt = unsafe extern "system" fn(*mut c_void, *const u16, i32) -> i32;
    type FnQi = unsafe extern "system" fn(*mut c_void, *const GUID, *mut *mut c_void) -> i32;
    type FnRelease = unsafe extern "system" fn(*mut c_void) -> u32;

    struct Com(*mut c_void);
    impl Drop for Com {
        fn drop(&mut self) {
            unsafe {
                let f: FnRelease = std::mem::transmute(method(self.0, 2));
                f(self.0);
            }
        }
    }

    fn create_shortcut(
        lnk: &Path,
        target: &Path,
        workdir: &Path,
        desc: &str,
    ) -> Result<(), String> {
        let (target, workdir, lnk) = (
            w(&target.to_string_lossy()),
            w(&workdir.to_string_lossy()),
            w(&lnk.to_string_lossy()),
        );
        let desc = w(desc);
        unsafe {
            // S_OK ya da S_FALSE (zaten açık): ikisinde de kapatılmalı
            let inited = CoInitializeEx(std::ptr::null(), COINIT_APARTMENTTHREADED as _) >= 0;
            let r = (|| {
                let mut sl: *mut c_void = null_mut();
                let hr = CoCreateInstance(
                    &CLSID_SHELL_LINK,
                    null_mut(),
                    CLSCTX_INPROC_SERVER,
                    &IID_SHELL_LINK_W,
                    &mut sl,
                );
                if hr != 0 || sl.is_null() {
                    return Err(format!("CoCreateInstance: 0x{hr:x}"));
                }
                let sl = Com(sl);
                let set: FnStr = std::mem::transmute(method(sl.0, 20)); // SetPath
                set(sl.0, target.as_ptr());
                let set: FnStr = std::mem::transmute(method(sl.0, 9)); // SetWorkingDirectory
                set(sl.0, workdir.as_ptr());
                let set: FnStr = std::mem::transmute(method(sl.0, 7)); // SetDescription
                set(sl.0, desc.as_ptr());
                let set: FnStrInt = std::mem::transmute(method(sl.0, 17)); // SetIconLocation
                set(sl.0, target.as_ptr(), 0);
                let qi: FnQi = std::mem::transmute(method(sl.0, 0));
                let mut pf: *mut c_void = null_mut();
                let hr = qi(sl.0, &IID_PERSIST_FILE, &mut pf);
                if hr != 0 || pf.is_null() {
                    return Err(format!("IPersistFile: 0x{hr:x}"));
                }
                let pf = Com(pf);
                let save: FnStrInt = std::mem::transmute(method(pf.0, 6)); // Save
                let hr = save(pf.0, lnk.as_ptr(), 1);
                if hr != 0 {
                    return Err(format!("kısayol kaydedilemedi: 0x{hr:x}"));
                }
                Ok(())
            })();
            if inited {
                CoUninitialize();
            }
            r
        }
    }
}
