//! macOS ve diğer sistemler: henüz Rust sürümünde yok (Go sürümü kullanılır).
use std::net::IpAddr;
use std::path::PathBuf;

pub fn is_admin() -> bool {
    unsafe { libc::geteuid() == 0 }
}
pub fn secure_dir() -> PathBuf {
    crate::config::data_dir().join("system")
}
pub fn lock_dir() {}
pub fn system_dns_servers() -> Vec<IpAddr> {
    super::linux_resolv::parse("/etc/resolv.conf")
}
pub async fn route_on() -> bool {
    crate::applog!("[HATA] Bu sistemde DNS yönlendirmesi henüz desteklenmiyor.");
    false
}
pub async fn route_check() -> bool {
    true
}
pub async fn pac_on() -> bool {
    false
}
pub async fn restore() -> bool {
    true
}
