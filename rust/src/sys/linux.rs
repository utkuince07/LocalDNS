//! Linux: /etc/resolv.conf'u (ya da systemd-resolved'i) LocalDNS'e yönlendirir; eski hali yedeklenir.
use serde::{Deserialize, Serialize};
use std::net::IpAddr;
use std::path::PathBuf;
use std::process::Command;
use std::sync::atomic::Ordering;

const RESOLV: &str = "/etc/resolv.conf";
const DROP: &str = "/run/systemd/resolved.conf.d/localdns.conf";
const BACKUP: &str = "resolv-backup.json";
const CONTENT: &str = "resolv.conf.bak";

#[derive(Serialize, Deserialize, Default)]
struct State {
    mode: String, // resolved | file
    #[serde(default, skip_serializing_if = "String::is_empty")]
    link: String,
    #[serde(default, skip_serializing_if = "is_zero")]
    perm: u32,
}

fn is_zero(v: &u32) -> bool {
    *v == 0
}

pub fn is_admin() -> bool {
    unsafe { libc::geteuid() == 0 }
}

pub fn secure_dir() -> PathBuf {
    crate::config::data_dir().join("system")
}

pub fn lock_dir() {
    use std::os::unix::fs::PermissionsExt;
    let d = secure_dir();
    let _ = std::fs::create_dir_all(&d);
    let _ = std::fs::set_permissions(&d, std::fs::Permissions::from_mode(0o700));
}

pub fn system_dns_servers() -> Vec<IpAddr> {
    let bak = secure_dir().join(CONTENT);
    for p in [
        bak.to_string_lossy().into_owned(),
        RESOLV.into(),
        "/run/systemd/resolve/resolv.conf".into(),
    ] {
        let v = super::linux_resolv::parse(&p);
        if !v.is_empty() {
            return v;
        }
    }
    vec![]
}

fn run(name: &str, args: &[&str]) -> Result<(), String> {
    let o = Command::new(name)
        .args(args)
        .output()
        .map_err(|e| format!("{name}: {e}"))?;
    if o.status.success() {
        return Ok(());
    }
    let s = String::from_utf8_lossy(&o.stderr).trim().to_string();
    Err(format!(
        "{name}: {}",
        if s.is_empty() {
            o.status.to_string()
        } else {
            s
        }
    ))
}

fn uses_resolved() -> bool {
    Command::new("systemctl")
        .args(["is-active", "--quiet", "systemd-resolved"])
        .status()
        .map(|s| s.success())
        .unwrap_or(false)
        && std::fs::read_to_string(RESOLV)
            .map(|s| s.contains("127.0.0.53"))
            .unwrap_or(false)
}

fn ours() -> &'static str {
    "# LocalDNS bağlıyken bu dosyayı yazar; bağlantı kesilince eski hali geri konur.\nnameserver 127.0.0.1\noptions edns0 trust-ad\n"
}

fn target() -> String {
    match crate::PORTS.dns.load(Ordering::Relaxed) {
        53 => "127.0.0.1".into(),
        p => format!("127.0.0.1:{p}"),
    }
}

fn route() -> Result<(), String> {
    use std::os::unix::fs::PermissionsExt;
    let e = |e: std::io::Error| e.to_string();
    std::fs::create_dir_all(secure_dir()).map_err(e)?;
    let bk = secure_dir().join(BACKUP);
    let st: State = match std::fs::read(&bk)
        .ok()
        .and_then(|b| serde_json::from_slice(&b).ok())
    {
        Some(s) => s, // önceki yedek korunur (asıl ayar odur)
        None if uses_resolved() => State {
            mode: "resolved".into(),
            ..Default::default()
        },
        None => {
            let md = std::fs::symlink_metadata(RESOLV).map_err(e)?;
            let mut s = State {
                mode: "file".into(),
                ..Default::default()
            };
            if md.file_type().is_symlink() {
                s.link = std::fs::read_link(RESOLV)
                    .map_err(e)?
                    .to_string_lossy()
                    .into_owned();
            } else {
                let old = std::fs::read(RESOLV).map_err(e)?;
                s.perm = md.permissions().mode() & 0o777;
                std::fs::write(secure_dir().join(CONTENT), old).map_err(e)?;
            }
            s
        }
    };
    std::fs::write(&bk, serde_json::to_vec(&st).unwrap()).map_err(e)?;
    if st.mode == "resolved" {
        std::fs::create_dir_all("/run/systemd/resolved.conf.d").map_err(e)?;
        let conf = format!("# LocalDNS bağlıyken yazılır, kesince silinir.\n[Resolve]\nDNS={}\nDomains=~.\nDNSSEC=no\nDNSOverTLS=no\nCache=no\n", target());
        std::fs::write(DROP, conf).map_err(e)?;
        run("systemctl", &["restart", "systemd-resolved"])?;
        let _ = run("resolvectl", &["flush-caches"]);
        crate::applog!(
            "[i] systemd-resolved, LocalDNS'e ({}) yönlendirildi.",
            target()
        );
        return Ok(());
    }
    let tmp = format!("{RESOLV}.localdns");
    std::fs::write(&tmp, ours()).map_err(e)?;
    if let Err(err) = std::fs::rename(&tmp, RESOLV) {
        let _ = std::fs::remove_file(&tmp);
        return Err(err.to_string());
    }
    crate::applog!("[i] /etc/resolv.conf, LocalDNS'e (127.0.0.1) yönlendirildi.");
    Ok(())
}

pub async fn route_on() -> bool {
    match tokio::task::spawn_blocking(route)
        .await
        .unwrap_or(Err("iç hata".into()))
    {
        Ok(()) => true,
        Err(e) => {
            crate::applog!("[HATA] DNS yönlendirmesi kurulamadı: {e}");
            false
        }
    }
}

pub async fn route_check() -> bool {
    let Some(st) = std::fs::read(secure_dir().join(BACKUP))
        .ok()
        .and_then(|b| serde_json::from_slice::<State>(&b).ok())
    else {
        return true;
    };
    if st.mode == "resolved" {
        return std::path::Path::new(DROP).exists();
    }
    std::fs::read_to_string(RESOLV)
        .map(|s| s == ours())
        .unwrap_or(false)
}

/// Linux'ta tarayıcılar sistemin DNS'ini kullanır; proxy betiği gerekmez
pub async fn pac_on() -> bool {
    true
}

fn restore_sync() -> Result<(), String> {
    use std::os::unix::fs::PermissionsExt;
    let e = |e: std::io::Error| e.to_string();
    let bk = secure_dir().join(BACKUP);
    let Some(st) = std::fs::read(&bk)
        .ok()
        .and_then(|b| serde_json::from_slice::<State>(&b).ok())
    else {
        if std::fs::remove_file(DROP).is_ok() {
            let _ = run("systemctl", &["restart", "systemd-resolved"]);
        }
        return Ok(());
    };
    let cur = std::fs::read_to_string(RESOLV).unwrap_or_default();
    if st.mode == "resolved" {
        match std::fs::remove_file(DROP) {
            Err(err) if err.kind() != std::io::ErrorKind::NotFound => return Err(err.to_string()),
            _ => {}
        }
        run("systemctl", &["restart", "systemd-resolved"])?;
    } else if !st.link.is_empty() {
        if cur == ours() || std::fs::symlink_metadata(RESOLV).is_err() {
            let _ = std::fs::remove_file(RESOLV);
            std::os::unix::fs::symlink(&st.link, RESOLV).map_err(e)?;
        }
    } else {
        let old = std::fs::read(secure_dir().join(CONTENT)).map_err(e)?;
        if cur == ours() || cur.is_empty() {
            let tmp = format!("{RESOLV}.localdns");
            std::fs::write(&tmp, old).map_err(e)?;
            let perm = if st.perm == 0 { 0o644 } else { st.perm };
            let _ = std::fs::set_permissions(&tmp, std::fs::Permissions::from_mode(perm));
            std::fs::rename(&tmp, RESOLV).map_err(e)?;
        }
    }
    let _ = std::fs::remove_file(secure_dir().join(CONTENT));
    let _ = std::fs::remove_file(&bk);
    crate::applog!("[OK] Sistemin DNS ayarı geri alındı.");
    Ok(())
}

pub async fn restore() -> bool {
    match tokio::task::spawn_blocking(restore_sync)
        .await
        .unwrap_or(Err("iç hata".into()))
    {
        Ok(()) => {
            let _ = Command::new("resolvectl").arg("flush-caches").output();
            true
        }
        Err(e) => {
            crate::applog!("[HATA] DNS ayarı geri alınamadı: {e}");
            false
        }
    }
}
