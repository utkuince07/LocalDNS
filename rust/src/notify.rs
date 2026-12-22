//! Bağlantı uyarıları (kopma, geri gelme, güncelleme): kayda yazılır, arayüz son uyarıyı okur ve "Uyarılar" açıksa
//! sistem bildirimi gösterilir. Windows'ta görev çubuğunun köşesindeki bildirim balonu, Linux'ta masaüstünün
//! bildirimi (notify-send), macOS'ta Bildirim Merkezi kullanılır.
use std::sync::Mutex;

#[derive(Clone, Default)]
pub struct Alert {
    pub title: String,
    pub text: String,
    pub bad: bool,
    pub t: i64,
}

pub static LAST: Mutex<Option<Alert>> = Mutex::new(None);

pub fn alert(title: &str, text: &str, bad: bool) {
    crate::applog!("{} {title} {text}", if bad { "[!]" } else { "[OK]" });
    *LAST.lock().unwrap() = Some(Alert {
        title: title.into(),
        text: text.into(),
        bad,
        t: crate::util::unix(),
    });
    if !crate::config::get().no_notify
        && !crate::sys::DRY.load(std::sync::atomic::Ordering::Relaxed)
    {
        show(title, text, bad);
    }
}

#[cfg(windows)]
use win::show;

#[cfg(target_os = "linux")]
fn show(title: &str, text: &str, bad: bool) {
    let mut c = crate::api::user_command("notify-send");
    c.args([
        "-a",
        "LocalDNS",
        "-u",
        if bad { "critical" } else { "normal" },
        "-t",
        "8000",
        "--",
        title,
        text,
    ]);
    crate::api::spawn_quiet(c);
}

#[cfg(target_os = "macos")]
fn show(title: &str, text: &str, _bad: bool) {
    // AppleScript metni: tırnak ve ters bölü kaçırılır
    let q = |s: &str| s.replace('\\', "\\\\").replace('"', "\\\"");
    let mut c = crate::api::user_command("/usr/bin/osascript");
    c.args([
        "-e",
        &format!(
            "display notification \"{}\" with title \"{}\"",
            q(text),
            q(title)
        ),
    ]);
    crate::api::spawn_quiet(c);
}

#[cfg(not(any(windows, target_os = "linux", target_os = "macos")))]
fn show(_: &str, _: &str, _: bool) {}

/// Windows bildirimi: görünmez bir pencereye birkaç saniyeliğine simge eklenir ve onun balonu gösterilir (tepsideki
/// asıl simge Tauri'nindir ve balon göstermez). Windows 10 / 11 bunu sağ alttaki bildirim olarak gösterir.
#[cfg(windows)]
mod win {
    use std::sync::atomic::{AtomicUsize, Ordering};
    use std::sync::{Mutex, OnceLock};
    use std::time::Duration;
    use windows_sys::Win32::System::LibraryLoader::GetModuleHandleW;
    use windows_sys::Win32::UI::Shell::{
        Shell_NotifyIconW, NIF_ICON, NIF_INFO, NIF_TIP, NIIF_INFO, NIIF_WARNING, NIM_ADD,
        NIM_DELETE, NIM_MODIFY, NOTIFYICONDATAW,
    };
    use windows_sys::Win32::UI::WindowsAndMessaging::{
        CreateWindowExW, DispatchMessageW, GetMessageW, GetSystemMetrics, LoadIconW, LoadImageW,
        TranslateMessage, IDI_APPLICATION, IMAGE_ICON, MSG, SM_CXSMICON, SM_CYSMICON,
    };

    static HWND_: OnceLock<usize> = OnceLock::new();
    static ICON: AtomicUsize = AtomicUsize::new(0);
    /// (gösterilen balonun sırası, simge ekli mi)
    static STATE: Mutex<(u64, bool)> = Mutex::new((0, false));
    const UID: u32 = 77;

    fn w(s: &str) -> Vec<u16> {
        s.encode_utf16().chain(std::iter::once(0)).collect()
    }

    fn copy(dst: &mut [u16], s: &str) {
        let n = dst.len() - 1;
        for (d, c) in dst.iter_mut().zip(s.encode_utf16().take(n)) {
            *d = c;
        }
    }

    /// Bildirim penceresi kendi iş parçacığında, mesajları işleyerek yaşar
    fn hwnd() -> usize {
        *HWND_.get_or_init(|| {
            let (tx, rx) = std::sync::mpsc::channel();
            std::thread::spawn(move || unsafe {
                let hinst = GetModuleHandleW(std::ptr::null());
                let (cls, name) = (w("STATIC"), w("LocalDNS"));
                let h = CreateWindowExW(
                    0,
                    cls.as_ptr(),
                    name.as_ptr(),
                    0,
                    0,
                    0,
                    0,
                    0,
                    (-3isize) as _, // HWND_MESSAGE: yalnızca mesaj alan, hiç görünmeyen pencere
                    std::ptr::null_mut(),
                    hinst,
                    std::ptr::null(),
                );
                // uygulama simgesi (tauri-build onu 32512 numarasıyla ekler); bulunamazsa Windows'un simgesi
                let (cx, cy) = (GetSystemMetrics(SM_CXSMICON), GetSystemMetrics(SM_CYSMICON));
                let mut icon = LoadImageW(hinst, 32512 as _, IMAGE_ICON, cx, cy, 0);
                if icon.is_null() {
                    icon = LoadIconW(std::ptr::null_mut(), IDI_APPLICATION) as _;
                }
                ICON.store(icon as usize, Ordering::Relaxed);
                let _ = tx.send(h as usize);
                if h.is_null() {
                    return;
                }
                let mut m: MSG = std::mem::zeroed();
                while GetMessageW(&mut m, std::ptr::null_mut(), 0, 0) > 0 {
                    TranslateMessage(&m);
                    DispatchMessageW(&m);
                }
            });
            rx.recv_timeout(Duration::from_secs(3)).unwrap_or(0)
        })
    }

    fn data(h: usize) -> NOTIFYICONDATAW {
        let mut d: NOTIFYICONDATAW = unsafe { std::mem::zeroed() };
        d.cbSize = std::mem::size_of::<NOTIFYICONDATAW>() as u32;
        d.hWnd = h as _;
        d.uID = UID;
        d
    }

    pub fn show(title: &str, text: &str, bad: bool) {
        let h = hwnd();
        if h == 0 {
            return;
        }
        let mut d = data(h);
        d.uFlags = NIF_ICON | NIF_TIP | NIF_INFO;
        d.hIcon = ICON.load(Ordering::Relaxed) as _;
        d.dwInfoFlags = if bad { NIIF_WARNING } else { NIIF_INFO };
        copy(&mut d.szTip, "LocalDNS");
        copy(&mut d.szInfoTitle, title);
        copy(&mut d.szInfo, if text.is_empty() { " " } else { text });
        let gen = {
            let mut st = STATE.lock().unwrap();
            unsafe {
                if st.1 {
                    Shell_NotifyIconW(NIM_MODIFY, &d);
                } else {
                    st.1 = Shell_NotifyIconW(NIM_ADD, &d) != 0;
                }
            }
            st.0 += 1;
            st.0
        };
        // 15 sn sonra geçici simge kaldırılır (bu arada yeni bildirim geldiyse onunki beklenir)
        std::thread::spawn(move || {
            std::thread::sleep(Duration::from_secs(15));
            let mut st = STATE.lock().unwrap();
            if st.0 != gen || !st.1 {
                return;
            }
            let d = data(h);
            unsafe {
                Shell_NotifyIconW(NIM_DELETE, &d);
            }
            st.1 = false;
        });
    }

    /// program kapanırken simge kalmasın
    pub fn cleanup() {
        let Some(&h) = HWND_.get() else { return };
        let mut st = STATE.lock().unwrap();
        if st.1 {
            let d = data(h);
            unsafe {
                Shell_NotifyIconW(NIM_DELETE, &d);
            }
            st.1 = false;
        }
    }
}

/// program kapanırken (Windows'ta geçici bildirim simgesini kaldırır)
pub fn cleanup() {
    #[cfg(windows)]
    win::cleanup();
}
