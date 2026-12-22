//! macOS: her açık ağ hizmetinin (Wi-Fi, Ethernet...) DNS sunucusu networksetup ile 127.0.0.1 yapılır; eski
//! değerler yedeklenir ve kesince aynen geri konur. Ayrıştırıcılar her sistemde test edilir.
#![cfg_attr(not(target_os = "macos"), allow(dead_code))]
use std::collections::BTreeMap;
use std::net::IpAddr;
use std::path::PathBuf;

const BACKUP: &str = "macdns-backup.json";

type Backup = BTreeMap<String, Vec<String>>;

pub fn is_admin() -> bool {
    unsafe { libc::geteuid() == 0 }
}

pub fn secure_dir() -> PathBuf {
    if is_admin() {
        PathBuf::from("/Library/Application Support/LocalDNS/system")
    } else {
        crate::config::data_dir().join("system")
    }
}

pub fn lock_dir() {
    use std::os::unix::fs::PermissionsExt;
    let d = secure_dir();
    let _ = std::fs::create_dir_all(&d);
    let _ = std::fs::set_permissions(&d, std::fs::Permissions::from_mode(0o700));
}

fn networksetup(args: &[&str]) -> Result<String, String> {
    let o = std::process::Command::new("/usr/sbin/networksetup")
        .args(args)
        .output()
        .map_err(|e| e.to_string())?;
    let out = String::from_utf8_lossy(&o.stdout).into_owned();
    if !o.status.success() {
        return Err(format!(
            "networksetup {}: {}",
            args.first().unwrap_or(&""),
            out.trim()
        ));
    }
    Ok(out)
}

/// açık ağ hizmetleri ("*" ile başlayanlar kapalıdır)
pub fn parse_services(out: &str) -> Vec<String> {
    out.lines()
        .skip(1)
        .map(str::trim)
        .filter(|l| !l.is_empty() && !l.starts_with('*') && !l.starts_with("An asterisk"))
        .map(String::from)
        .collect()
}

/// hizmetin elle verilmiş DNS sunucuları (yoksa "There aren't any DNS Servers..." yazar: boş liste)
pub fn parse_dns(out: &str) -> Vec<String> {
    out.lines()
        .map(str::trim)
        .filter(|l| l.parse::<IpAddr>().is_ok())
        .map(String::from)
        .collect()
}

/// "scutil --dns" çıktısındaki IPv4 sunucular (127.0.0.1 hariç, tekrarsız)
pub fn parse_scutil(out: &str) -> Vec<IpAddr> {
    let mut res: Vec<IpAddr> = Vec::new();
    for l in out.lines().map(str::trim) {
        if !l.starts_with("nameserver[") {
            continue;
        }
        let Some((_, ip)) = l.split_once(':') else {
            continue;
        };
        if let Ok(ip @ IpAddr::V4(v4)) = ip.trim().parse::<IpAddr>() {
            if !v4.is_loopback() && !res.contains(&ip) {
                res.push(ip);
            }
        }
    }
    res
}

fn set_dns(svc: &str, ips: &[String]) -> Result<(), String> {
    let mut a = vec!["-setdnsservers", svc];
    if ips.is_empty() {
        a.push("Empty"); // elle verilmiş sunucu yok: DHCP'ye dön
    } else {
        a.extend(ips.iter().map(String::as_str));
    }
    networksetup(&a).map(|_| ())
}

fn backup_path() -> PathBuf {
    super::secure_dir().join(BACKUP)
}

fn read_backup() -> Option<Backup> {
    std::fs::read(backup_path())
        .ok()
        .and_then(|b| serde_json::from_slice(&b).ok())
}

fn route() -> Result<(), String> {
    use std::io::Write;
    use std::os::unix::fs::OpenOptionsExt;
    std::fs::create_dir_all(super::secure_dir()).map_err(|e| e.to_string())?;
    let mut bk = read_backup().unwrap_or_default(); // yeniden kurulum: ilk yedek korunur
    let svcs = parse_services(&networksetup(&["-listallnetworkservices"])?);
    if svcs.is_empty() {
        return Err("açık ağ hizmeti bulunamadı".into());
    }
    for s in &svcs {
        if !bk.contains_key(s) {
            bk.insert(s.clone(), parse_dns(&networksetup(&["-getdnsservers", s])?));
        }
    }
    let mut f = std::fs::OpenOptions::new()
        .write(true)
        .create(true)
        .truncate(true)
        .mode(0o600)
        .open(backup_path())
        .map_err(|e| e.to_string())?;
    f.write_all(&serde_json::to_vec(&bk).unwrap_or_default())
        .map_err(|e| e.to_string())?;
    let mut ok = 0;
    for s in &svcs {
        match set_dns(s, &["127.0.0.1".into()]) {
            Ok(()) => ok += 1,
            Err(e) => crate::applog!("[!] {s}: {e}"),
        }
    }
    if ok == 0 {
        return Err("hiçbir ağ hizmetinin DNS'i değiştirilemedi".into());
    }
    crate::applog!(
        "[i] macOS DNS'i LocalDNS'e (127.0.0.1) yönlendirildi: {}",
        svcs.join(", ")
    );
    Ok(())
}

pub fn system_dns_servers() -> Vec<IpAddr> {
    // bağlıyken sistemin DNS'i 127.0.0.1: sağlayıcınınkini yedekten ya da scutil'den (DHCP) oku
    let mut out: Vec<IpAddr> = read_backup()
        .unwrap_or_default()
        .into_values()
        .flatten()
        .filter_map(|s| s.parse().ok())
        .filter(|ip: &IpAddr| ip.is_ipv4() && !ip.is_loopback())
        .collect();
    if out.is_empty() {
        if let Ok(o) = std::process::Command::new("/usr/sbin/scutil")
            .arg("--dns")
            .output()
        {
            out = parse_scutil(&String::from_utf8_lossy(&o.stdout));
        }
    }
    if out.is_empty() {
        out = super::linux_resolv::parse("/etc/resolv.conf");
    }
    out.retain(|ip| !ip.is_loopback());
    out
}

pub async fn route_on() -> bool {
    match tokio::task::spawn_blocking(route)
        .await
        .unwrap_or(Err("iç hata".into()))
    {
        Ok(()) => {
            flush();
            true
        }
        Err(e) => {
            crate::applog!("[HATA] DNS yönlendirmesi kurulamadı: {e}");
            false
        }
    }
}

pub async fn route_check() -> bool {
    tokio::task::spawn_blocking(|| {
        let Ok(o) = networksetup(&["-listallnetworkservices"]) else {
            return true;
        };
        parse_services(&o).iter().any(|s| {
            networksetup(&["-getdnsservers", s])
                .map(|d| parse_dns(&d) == ["127.0.0.1"])
                .unwrap_or(false)
        })
    })
    .await
    .unwrap_or(true)
}

/// macOS'ta tarayıcılar sistemin DNS'ini kullanır; proxy betiği gerekmez
pub async fn pac_on() -> bool {
    true
}

fn flush() {
    let _ = std::process::Command::new("/usr/bin/dscacheutil")
        .arg("-flushcache")
        .output();
    let _ = std::process::Command::new("/usr/bin/killall")
        .args(["-HUP", "mDNSResponder"])
        .output();
}

pub async fn restore() -> bool {
    tokio::task::spawn_blocking(|| {
        let Some(bk) = read_backup() else { return true }; // yedek yok: geri alınacak bir şey yok
        for (s, ips) in &bk {
            if let Err(e) = set_dns(s, ips) {
                crate::applog!("[!] {s}: {e}"); // hizmet bu arada silinmiş olabilir; diğerleri yine geri alınır
            }
        }
        let _ = std::fs::remove_file(backup_path());
        flush();
        crate::applog!("[OK] macOS DNS ayarı geri alındı.");
        true
    })
    .await
    .unwrap_or(false)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parsers() {
        let s = "An asterisk (*) denotes that a network service is disabled.\nWi-Fi\n*Bluetooth PAN\nUSB 10/100 LAN\n\n";
        assert_eq!(parse_services(s), vec!["Wi-Fi", "USB 10/100 LAN"]);
        assert!(parse_dns("There aren't any DNS Servers set on Wi-Fi.\n").is_empty());
        assert_eq!(
            parse_dns("1.1.1.1\n2606:4700::1111\n"),
            vec!["1.1.1.1", "2606:4700::1111"]
        );
        let sc = "resolver #1\n  nameserver[0] : 192.168.1.1\n  nameserver[1] : 127.0.0.1\n  nameserver[2] : fe80::1\nresolver #2\n  nameserver[0] : 192.168.1.1\n";
        assert_eq!(
            parse_scutil(sc),
            vec!["192.168.1.1".parse::<IpAddr>().unwrap()]
        );
    }
}
