//! İşletim sistemi ayarları: DNS yönlendirmesi, tarayıcı proxy'si, geri alma.
//! Windows: NRPT (kayıt defteri) + WinINet proxy betiği; Linux: /etc/resolv.conf ya da systemd-resolved;
//! macOS: networksetup ile ağ hizmetlerinin DNS'i.
use std::net::IpAddr;
use std::path::PathBuf;
use std::sync::atomic::{AtomicBool, Ordering};

#[cfg(target_os = "linux")]
mod linux;
#[cfg(target_os = "linux")]
use linux as imp;

#[cfg(windows)]
pub mod windows;
#[cfg(windows)]
use windows as imp;

#[cfg(unix)]
mod macos;
#[cfg(not(any(windows, target_os = "linux")))]
use macos as imp;

#[cfg(unix)]
pub mod linux_resolv;

/// Deneme modu: sistem ayarlarına dokunulmaz, yapılacak iş kayda yazılır
pub static DRY: AtomicBool = AtomicBool::new(false);

fn dry(what: &str) -> bool {
    if DRY.load(Ordering::Relaxed) {
        crate::applog!("[test] {what}");
        return true;
    }
    false
}

pub fn is_admin() -> bool {
    DRY.load(Ordering::Relaxed) || imp::is_admin()
}

/// Ayar yedekleri: yalnızca yöneticilerin yazabildiği klasör (Windows: ProgramData\LocalDNS, Linux: /var/lib/LocalDNS/system)
pub fn secure_dir() -> PathBuf {
    if DRY.load(Ordering::Relaxed) {
        return crate::config::data_dir().join("system");
    }
    imp::secure_dir()
}

/// güvenli klasörü yalnızca yöneticilere aç (deneme modunda dokunulmaz)
pub fn lock_dir() {
    if !DRY.load(Ordering::Relaxed) {
        imp::lock_dir();
    }
}

pub fn has_leftovers() -> bool {
    [
        "dns-backup.json",
        "pac-backup.json",
        "nrpt-active",
        "resolv-backup.json",
        "macdns-backup.json",
    ]
    .iter()
    .any(|f| secure_dir().join(f).exists())
}

pub fn system_dns_servers() -> Vec<IpAddr> {
    imp::system_dns_servers()
}

pub async fn route_on() -> bool {
    if dry("DNS yönlendirmesi: \".\" -> 127.0.0.1") {
        return true;
    }
    imp::route_on().await
}

pub async fn route_check() -> bool {
    if DRY.load(Ordering::Relaxed) {
        return true;
    }
    imp::route_check().await
}

pub async fn pac_on() -> bool {
    if dry("tarayıcı proxy betiği") {
        return true;
    }
    imp::pac_on().await
}

pub async fn restore() -> bool {
    if dry("ayarlar geri alındı") {
        return true;
    }
    imp::restore().await
}

/// Eski sürümlerden kalmış olabilecek her şey (Windows: PowerShell betiğinin "restore" işi)
pub async fn restore_legacy() {
    if DRY.load(Ordering::Relaxed) {
        return;
    }
    #[cfg(windows)]
    windows::ps("restore", &[]).await;
}

/// Açılışta: güvenli klasörü kilitle, önceki çalışmadan kalan ayarları geri al
pub async fn boot(admin: bool) {
    if admin && !DRY.load(Ordering::Relaxed) {
        imp::lock_dir();
    }
    if admin && has_leftovers() {
        crate::applog!("[i] Önceki oturumdan kalan DNS/proxy ayarı bulundu, geri alınıyor…");
        restore().await;
    }
}

/// DNS yönlendirmesinin öz-denetimi için rastgele ad (127.0.0.2 ile cevaplanır)
pub fn new_check_name() -> String {
    let mut b = [0u8; 6];
    crate::util::fill_random(&mut b);
    let n = format!("localdns-check-{}.discord.com", crate::util::hex(&b));
    *crate::dns::CHECK_NAME.lock().unwrap() = n.clone();
    n
}
