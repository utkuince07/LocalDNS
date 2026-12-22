//! Kısayol tuşu (isteğe bağlı, Ayarlar'dan açılır, yalnızca Windows): Ctrl+Alt+D her yerden, pencereyi açmadan
//! bağlanır ya da keser; sonuç bildirimle gösterilir.
#![cfg_attr(not(windows), allow(dead_code))]
use std::sync::Mutex;

pub const LABEL: &str = "Ctrl+Alt+D";

pub fn supported() -> bool {
    cfg!(windows)
}

/// mesaj döngüsünün iş parçacığı kimliği (0: kayıtlı değil)
static TID: Mutex<u32> = Mutex::new(0);

fn toggle() {
    use crate::engine::{snapshot, State};
    let tr = crate::config::tr;
    match snapshot().state {
        State::On => {
            crate::engine::stop();
            crate::notify::alert("LocalDNS", tr("Bağlantı kesildi.", "Disconnected."), false);
        }
        State::Off | State::Error => {
            crate::engine::start();
            for _ in 0..600 {
                if snapshot().state != State::Starting {
                    break;
                }
                std::thread::sleep(std::time::Duration::from_millis(100));
            }
            let s = snapshot();
            if s.state == State::On {
                crate::notify::alert("LocalDNS", tr("Bağlandı.", "Connected."), false);
            } else {
                crate::notify::alert(
                    tr("LocalDNS bağlanamadı", "LocalDNS couldn't connect"),
                    &s.msg,
                    true,
                );
            }
        }
        _ => {}
    }
}

/// kısayolu kaydeder ya da kaldırır. Başka bir program aynı tuşları kullanıyorsa hata döner.
#[cfg(windows)]
pub fn set(on: bool) -> Result<(), String> {
    use windows_sys::Win32::System::Threading::GetCurrentThreadId;
    use windows_sys::Win32::UI::Input::KeyboardAndMouse::{
        RegisterHotKey, UnregisterHotKey, MOD_ALT, MOD_CONTROL, MOD_NOREPEAT,
    };
    use windows_sys::Win32::UI::WindowsAndMessaging::{
        GetMessageW, PeekMessageW, PostThreadMessageW, MSG, WM_HOTKEY, WM_QUIT,
    };
    let mut tid = TID.lock().unwrap();
    if !on {
        if *tid != 0 {
            unsafe { PostThreadMessageW(*tid, WM_QUIT, 0, 0) };
            *tid = 0;
        }
        return Ok(());
    }
    if *tid != 0 {
        return Ok(());
    }
    let (tx, rx) = std::sync::mpsc::channel::<u32>();
    std::thread::spawn(move || unsafe {
        let mut m: MSG = std::mem::zeroed();
        PeekMessageW(&mut m, std::ptr::null_mut(), 0, 0, 0); // iş parçacığının mesaj kuyruğu oluşsun
        if RegisterHotKey(
            std::ptr::null_mut(),
            1,
            MOD_ALT | MOD_CONTROL | MOD_NOREPEAT,
            b'D' as u32,
        ) == 0
        {
            let _ = tx.send(0);
            return;
        }
        let _ = tx.send(GetCurrentThreadId());
        while GetMessageW(&mut m, std::ptr::null_mut(), 0, 0) > 0 {
            if m.message == WM_HOTKEY {
                std::thread::spawn(toggle);
            }
        }
        UnregisterHotKey(std::ptr::null_mut(), 1);
    });
    match rx.recv().unwrap_or(0) {
        0 => Err(crate::config::tr(
            &format!("{LABEL} başka bir program tarafından kullanılıyor."),
            &format!("{LABEL} is used by another program."),
        )
        .into()),
        t => {
            *tid = t;
            Ok(())
        }
    }
}

#[cfg(not(windows))]
pub fn set(_on: bool) -> Result<(), String> {
    Err("yalnızca Windows".into())
}

/// açılışta: ayar açıksa kaydet
pub fn init() {
    if supported() && crate::config::get().hotkey {
        if let Err(e) = set(true) {
            crate::applog!("[!] Kısayol: {e}");
        }
    }
}
