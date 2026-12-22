//! Windows: NRPT kuralı (kayıt defteri) ile bütün DNS soruları LocalDNS'e; WinINet ile tarayıcıya proxy betiği.
//! Önceki ayarlar ProgramData\LocalDNS'e (yalnızca yöneticilerin yazabildiği klasör) yedeklenir ve geri konur.
//! Doğrudan yazma tutmazsa Go sürümündeki PowerShell betiği (localdns.ps1) aynen kullanılır.
#![allow(non_snake_case)]
use serde::{Deserialize, Serialize};
use std::ffi::c_void;
use std::net::{IpAddr, Ipv4Addr};
use std::os::windows::process::CommandExt;
use std::path::PathBuf;
use std::ptr::{null, null_mut};
use std::time::{Duration, Instant};
use windows_sys::Win32::Foundation::*;
use windows_sys::Win32::System::Registry::*;

const NRPT_BASE: &str = r"SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig";
const INET_SETTINGS: &str = r"Software\Microsoft\Windows\CurrentVersion\Internet Settings";
const NRPT_COMMENT: &str = "LocalDNS";
const NRPT_MARKER: &str = "v2";
const CREATE_NO_WINDOW: u32 = 0x0800_0000;

fn w(s: &str) -> Vec<u16> {
    s.encode_utf16().chain(std::iter::once(0)).collect()
}

unsafe fn from_wide(p: *const u16) -> String {
    if p.is_null() {
        return String::new();
    }
    let mut n = 0;
    while *p.add(n) != 0 {
        n += 1;
    }
    String::from_utf16_lossy(std::slice::from_raw_parts(p, n))
}

// ---------- Genel ----------
pub fn is_admin() -> bool {
    use windows_sys::Win32::Security::*;
    use windows_sys::Win32::System::Threading::*;
    unsafe {
        let mut h: HANDLE = null_mut();
        if OpenProcessToken(GetCurrentProcess(), TOKEN_QUERY, &mut h) == 0 {
            return false;
        }
        let mut e = TOKEN_ELEVATION { TokenIsElevated: 0 };
        let mut ret = 0u32;
        let ok = GetTokenInformation(
            h,
            TokenElevation,
            &mut e as *mut _ as *mut c_void,
            std::mem::size_of::<TOKEN_ELEVATION>() as u32,
            &mut ret,
        );
        CloseHandle(h);
        ok != 0 && e.TokenIsElevated != 0
    }
}

/// Yerel saat farkı (saniye)
pub fn tz_offset() -> i64 {
    use windows_sys::Win32::Storage::FileSystem::FileTimeToLocalFileTime;
    use windows_sys::Win32::System::SystemInformation::GetSystemTimeAsFileTime;
    unsafe {
        let mut ft = std::mem::zeroed::<FILETIME>();
        GetSystemTimeAsFileTime(&mut ft);
        let mut lt = std::mem::zeroed::<FILETIME>();
        if FileTimeToLocalFileTime(&ft, &mut lt) == 0 {
            return 0;
        }
        let a = ((ft.dwHighDateTime as i64) << 32) | ft.dwLowDateTime as i64;
        let b = ((lt.dwHighDateTime as i64) << 32) | lt.dwLowDateTime as i64;
        (b - a) / 10_000_000
    }
}

pub fn system_dir() -> PathBuf {
    use windows_sys::Win32::System::SystemInformation::GetSystemDirectoryW;
    let mut buf = [0u16; 260];
    let n = unsafe { GetSystemDirectoryW(buf.as_mut_ptr(), buf.len() as u32) } as usize;
    if n == 0 || n >= buf.len() {
        return PathBuf::from(r"C:\Windows\System32");
    }
    PathBuf::from(String::from_utf16_lossy(&buf[..n]))
}

pub fn secure_dir() -> PathBuf {
    use windows_sys::Win32::System::Com::CoTaskMemFree;
    use windows_sys::Win32::UI::Shell::{FOLDERID_ProgramData, SHGetKnownFolderPath};
    unsafe {
        let mut p: *mut u16 = null_mut();
        let base = if SHGetKnownFolderPath(&FOLDERID_ProgramData, 0, null_mut(), &mut p) == 0 {
            let s = from_wide(p);
            CoTaskMemFree(p as *const c_void);
            s
        } else {
            String::new()
        };
        PathBuf::from(if base.is_empty() {
            r"C:\ProgramData".to_string()
        } else {
            base
        })
        .join("LocalDNS")
    }
}

/// Yedek klasörü yalnızca SYSTEM ve Yöneticiler yazabilsin (kullanıcılar okuyabilir). Klasör bir bağlantıysa
/// (başka yere yönlendiren junction) önce kaldırılır.
pub fn lock_dir() {
    use windows_sys::Win32::Security::Authorization::*;
    use windows_sys::Win32::Security::*;
    use windows_sys::Win32::Storage::FileSystem::*;
    let dir = secure_dir();
    let wd = w(&dir.to_string_lossy());
    unsafe {
        let a = GetFileAttributesW(wd.as_ptr());
        if a != INVALID_FILE_ATTRIBUTES && a & FILE_ATTRIBUTE_REPARSE_POINT != 0 {
            RemoveDirectoryW(wd.as_ptr());
        }
    }
    if std::fs::create_dir_all(&dir).is_err() {
        return;
    }
    let sddl = w("O:BAG:BAD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)");
    unsafe {
        let mut sd: PSECURITY_DESCRIPTOR = null_mut();
        if ConvertStringSecurityDescriptorToSecurityDescriptorW(
            sddl.as_ptr(),
            SDDL_REVISION_1,
            &mut sd,
            null_mut(),
        ) == 0
        {
            return;
        }
        let (mut owner, mut dacl): (PSID, *mut ACL) = (null_mut(), null_mut());
        let (mut d1, mut present, mut d2) = (0, 0, 0);
        GetSecurityDescriptorOwner(sd, &mut owner, &mut d1);
        GetSecurityDescriptorDacl(sd, &mut present, &mut dacl, &mut d2);
        let info = OWNER_SECURITY_INFORMATION
            | DACL_SECURITY_INFORMATION
            | PROTECTED_DACL_SECURITY_INFORMATION;
        let r = SetNamedSecurityInfoW(
            wd.as_ptr(),
            SE_FILE_OBJECT,
            info,
            owner,
            null_mut(),
            dacl,
            null_mut(),
        );
        if r != 0 {
            crate::applog!("[!] Güvenli klasör kilitlenemedi (hata {r})");
        }
        LocalFree(sd as HLOCAL);
    }
}

/// Çalışan ağ bağdaştırıcılarının DNS sunucuları (IPv4; LocalDNS'in kendisi hariç)
pub fn system_dns_servers() -> Vec<IpAddr> {
    use windows_sys::Win32::NetworkManagement::IpHelper::*;
    let mut size: u32 = 15000;
    let mut buf: Vec<u64> = Vec::new();
    for _ in 0..3 {
        buf = vec![0u64; size as usize / 8 + 1];
        let r = unsafe {
            GetAdaptersAddresses(
                0,
                GAA_FLAG_SKIP_ANYCAST | GAA_FLAG_SKIP_MULTICAST,
                null(),
                buf.as_mut_ptr() as *mut IP_ADAPTER_ADDRESSES_LH,
                &mut size,
            )
        };
        if r == 0 {
            break;
        }
        if r != ERROR_BUFFER_OVERFLOW {
            return vec![];
        }
        buf.clear();
    }
    let mut out = Vec::new();
    if buf.is_empty() {
        return out;
    }
    unsafe {
        let mut a = buf.as_ptr() as *const IP_ADAPTER_ADDRESSES_LH;
        while !a.is_null() {
            let ad = &*a;
            if ad.OperStatus == 1 && ad.IfType != 24 {
                let mut d = ad.FirstDnsServerAddress;
                while !d.is_null() {
                    let sa = (*d).Address.lpSockaddr as *const u8;
                    if !sa.is_null()
                        && (*d).Address.iSockaddrLength >= 8
                        && u16::from_ne_bytes([*sa, *sa.add(1)]) == 2
                    {
                        let ip = Ipv4Addr::new(*sa.add(4), *sa.add(5), *sa.add(6), *sa.add(7));
                        let ip = IpAddr::V4(ip);
                        if !ip.is_loopback() && !ip.is_unspecified() && !out.contains(&ip) {
                            out.push(ip);
                        }
                    }
                    d = (*d).Next;
                }
            }
            a = ad.Next;
        }
    }
    out
}

fn flush_system_dns() {
    use windows_sys::Win32::System::LibraryLoader::*;
    unsafe {
        let dll = w("dnsapi.dll");
        let h = LoadLibraryExW(dll.as_ptr(), null_mut(), LOAD_LIBRARY_SEARCH_SYSTEM32);
        if !h.is_null() {
            if let Some(f) = GetProcAddress(h, b"DnsFlushResolverCache\0".as_ptr()) {
                let f: unsafe extern "system" fn() -> i32 = std::mem::transmute(f);
                f();
                return;
            }
        }
    }
    let _ = std::process::Command::new(system_dir().join("ipconfig.exe"))
        .arg("/flushdns")
        .creation_flags(CREATE_NO_WINDOW)
        .output();
}

/// DNS istemcisi hizmetine "ayarlar değişti" haberi (NRPT kuralını hemen görsün)
fn nudge_dnscache() {
    use windows_sys::Win32::System::Services::*;
    unsafe {
        let m = OpenSCManagerW(null(), null(), SC_MANAGER_CONNECT);
        if m.is_null() {
            return;
        }
        let name = w("Dnscache");
        let s = OpenServiceW(m, name.as_ptr(), SERVICE_PAUSE_CONTINUE);
        if !s.is_null() {
            let mut st = std::mem::zeroed::<SERVICE_STATUS>();
            ControlService(s, SERVICE_CONTROL_PARAMCHANGE, &mut st);
            CloseServiceHandle(s);
        }
        CloseServiceHandle(m);
    }
}

// ---------- Kayıt defteri ----------
/// Kuruluş ilkesindeki bir metin değeri: önce bilgisayarın, sonra kullanıcının ilkesine bakılır
pub fn policy_str(path: &str, name: &str) -> Option<String> {
    [HKEY_LOCAL_MACHINE, HKEY_CURRENT_USER]
        .into_iter()
        .find_map(|root| Key::open(root, path, KEY_QUERY_VALUE).ok()?.get_str(name))
}

/// Kayıt defterine metin ve sayı değerleri yazar (anahtar yoksa oluşturur)
pub fn reg_write(path: &str, strs: &[(&str, &str)], dwords: &[(&str, u32)]) -> Result<(), String> {
    let k = Key::create(HKEY_LOCAL_MACHINE, path).map_err(|e| format!("kayıt defteri: {e}"))?;
    for (n, v) in strs {
        k.set_str(n, v)
            .map_err(|e| format!("kayıt defteri ({n}): {e}"))?;
    }
    for (n, v) in dwords {
        let _ = k.set_dword(n, *v);
    }
    Ok(())
}

pub fn reg_read(path: &str, name: &str) -> Option<String> {
    Key::open(HKEY_LOCAL_MACHINE, path, KEY_QUERY_VALUE)
        .ok()?
        .get_str(name)
}

pub fn reg_delete_tree(path: &str) {
    let p = w(path);
    unsafe {
        RegDeleteTreeW(HKEY_LOCAL_MACHINE, p.as_ptr());
    }
}

struct Key(HKEY);

impl Drop for Key {
    fn drop(&mut self) {
        unsafe {
            RegCloseKey(self.0);
        }
    }
}

impl Key {
    fn open(root: HKEY, path: &str, access: u32) -> Result<Key, u32> {
        let mut h: HKEY = null_mut();
        let p = w(path);
        let r = unsafe { RegOpenKeyExW(root, p.as_ptr(), 0, access, &mut h) };
        if r != 0 {
            return Err(r);
        }
        Ok(Key(h))
    }

    fn create(root: HKEY, path: &str) -> Result<Key, u32> {
        let mut h: HKEY = null_mut();
        let p = w(path);
        let r = unsafe {
            RegCreateKeyExW(
                root,
                p.as_ptr(),
                0,
                null(),
                REG_OPTION_NON_VOLATILE,
                KEY_SET_VALUE,
                null(),
                &mut h,
                null_mut(),
            )
        };
        if r != 0 {
            return Err(r);
        }
        Ok(Key(h))
    }

    fn set_raw(&self, name: &str, typ: u32, data: &[u8]) -> Result<(), u32> {
        let n = w(name);
        let r =
            unsafe { RegSetValueExW(self.0, n.as_ptr(), 0, typ, data.as_ptr(), data.len() as u32) };
        if r != 0 {
            Err(r)
        } else {
            Ok(())
        }
    }

    fn set_str(&self, name: &str, v: &str) -> Result<(), u32> {
        let d: Vec<u8> = w(v).iter().flat_map(|c| c.to_le_bytes()).collect();
        self.set_raw(name, REG_SZ, &d)
    }

    fn set_dword(&self, name: &str, v: u32) -> Result<(), u32> {
        self.set_raw(name, REG_DWORD, &v.to_le_bytes())
    }

    fn set_multi(&self, name: &str, v: &[String]) -> Result<(), u32> {
        let mut u: Vec<u16> = Vec::new();
        for s in v {
            u.extend(s.encode_utf16());
            u.push(0);
        }
        u.push(0);
        let d: Vec<u8> = u.iter().flat_map(|c| c.to_le_bytes()).collect();
        self.set_raw(name, REG_MULTI_SZ, &d)
    }

    fn get_str(&self, name: &str) -> Option<String> {
        let n = w(name);
        let mut typ = 0u32;
        let mut size = 0u32;
        unsafe {
            if RegQueryValueExW(self.0, n.as_ptr(), null(), &mut typ, null_mut(), &mut size) != 0
                || (typ != REG_SZ && typ != REG_EXPAND_SZ)
            {
                return None;
            }
            let mut buf = vec![0u16; size as usize / 2 + 1];
            if RegQueryValueExW(
                self.0,
                n.as_ptr(),
                null(),
                &mut typ,
                buf.as_mut_ptr() as *mut u8,
                &mut size,
            ) != 0
            {
                return None;
            }
            Some(from_wide(buf.as_ptr()))
        }
    }

    fn delete_value(&self, name: &str) {
        let n = w(name);
        unsafe {
            RegDeleteValueW(self.0, n.as_ptr());
        }
    }

    fn subkeys(&self) -> Vec<String> {
        let mut out = Vec::new();
        let mut i = 0u32;
        loop {
            let mut buf = [0u16; 256];
            let mut len = buf.len() as u32;
            let r = unsafe {
                RegEnumKeyExW(
                    self.0,
                    i,
                    buf.as_mut_ptr(),
                    &mut len,
                    null(),
                    null_mut(),
                    null_mut(),
                    null_mut(),
                )
            };
            if r != 0 {
                break;
            }
            out.push(String::from_utf16_lossy(&buf[..len as usize]));
            i += 1;
        }
        out
    }
}

// ---------- NRPT ----------
fn nrpt_mark() -> PathBuf {
    secure_dir().join("nrpt-active")
}
fn pac_backup() -> PathBuf {
    secure_dir().join("pac-backup.json")
}
fn dns_backup() -> PathBuf {
    secure_dir().join("dns-backup.json")
}

fn guid() -> String {
    use windows_sys::Win32::System::Com::CoCreateGuid;
    let mut g = unsafe { std::mem::zeroed::<windows_sys::core::GUID>() };
    unsafe { CoCreateGuid(&mut g) };
    let d = g.data4;
    format!(
        "{{{:08X}-{:04X}-{:04X}-{:02X}{:02X}-{:02X}{:02X}{:02X}{:02X}{:02X}{:02X}}}",
        g.data1, g.data2, g.data3, d[0], d[1], d[2], d[3], d[4], d[5], d[6], d[7]
    )
}

/// LocalDNS'in yazdığı NRPT kurallarını siler (yorumu "LocalDNS" olanlar)
fn nrpt_clear() -> Result<usize, String> {
    let base = match Key::open(
        HKEY_LOCAL_MACHINE,
        NRPT_BASE,
        KEY_ENUMERATE_SUB_KEYS | KEY_QUERY_VALUE,
    ) {
        Ok(k) => k,
        Err(ERROR_FILE_NOT_FOUND) => return Ok(0),
        Err(e) => return Err(format!("hata {e}")),
    };
    let mut n = 0;
    let mut first = None;
    for id in base.subkeys() {
        let ours = Key::open(base.0, &id, KEY_QUERY_VALUE)
            .ok()
            .and_then(|k| k.get_str("Comment"))
            .is_some_and(|c| c == NRPT_COMMENT);
        if !ours {
            continue;
        }
        let wid = w(&id);
        let r = unsafe { RegDeleteTreeW(base.0, wid.as_ptr()) };
        if r != 0 {
            first.get_or_insert(r);
            continue;
        }
        let _ = unsafe { RegDeleteKeyW(base.0, wid.as_ptr()) };
        n += 1;
    }
    match first {
        Some(e) => Err(format!("hata {e}")),
        None => Ok(n),
    }
}

fn nrpt_write() -> Result<(), String> {
    nrpt_clear()?;
    std::fs::create_dir_all(secure_dir()).map_err(|e| e.to_string())?;
    std::fs::write(nrpt_mark(), format!("{NRPT_MARKER}\n.")).map_err(|e| e.to_string())?;
    let k = Key::create(HKEY_LOCAL_MACHINE, &format!(r"{NRPT_BASE}\{}", guid()))
        .map_err(|e| format!("hata {e}"))?;
    (|| {
        k.set_str("Comment", NRPT_COMMENT)?;
        k.set_dword("Version", 1)?;
        k.set_str("GenericDNSServers", "127.0.0.1")?;
        k.set_dword("ConfigOptions", 0x8)?; // 8 = bu DNS sunucularını kullan
        k.set_multi("Name", &[".".to_string()])
    })()
    .map_err(|e| format!("hata {e}"))
}

/// Kural gerçekten uygulanıyor mu? Rastgele bir ad sistemin çözücüsüyle sorulur; LocalDNS'e gelirse tamam.
async fn nrpt_verify(limit: Duration, nudge: bool) -> bool {
    let start = Instant::now();
    let mut nudged = !nudge;
    let mut ok = false;
    while start.elapsed() < limit {
        if !nudged && start.elapsed() > Duration::from_millis(1200) {
            nudged = true;
            nudge_dnscache();
            flush_system_dns();
        }
        let name = super::new_check_name();
        let hits = crate::dns::CHECK_HITS.load(std::sync::atomic::Ordering::Relaxed);
        let r = tokio::time::timeout(
            Duration::from_millis(700),
            tokio::net::lookup_host(format!("{name}:443")),
        )
        .await;
        let got = match r {
            Ok(Ok(mut it)) => it.any(|a| a.ip() == IpAddr::V4(Ipv4Addr::new(127, 0, 0, 2))),
            _ => false,
        };
        if crate::dns::CHECK_HITS.load(std::sync::atomic::Ordering::Relaxed) != hits || got {
            ok = true;
            break;
        }
        tokio::time::sleep(Duration::from_millis(120)).await;
    }
    crate::dns::CHECK_NAME.lock().unwrap().clear();
    ok
}

pub async fn route_on() -> bool {
    let t0 = Instant::now();
    let use_ps = crate::config::get().nrpt_ps;
    if !use_ps {
        match tokio::task::spawn_blocking(nrpt_write)
            .await
            .unwrap_or(Err("iç hata".into()))
        {
            Ok(()) => {
                flush_system_dns();
                if nrpt_verify(Duration::from_secs(4), true).await {
                    crate::applog!(
                        "[i] DNS yönlendirmesi kuruldu ({} ms).",
                        t0.elapsed().as_millis()
                    );
                    return true;
                }
                crate::applog!(
                    "[!] Windows DNS yönlendirmesini uygulamadı; PowerShell ile yeniden deneniyor…"
                );
            }
            Err(e) => {
                crate::applog!("[!] DNS yönlendirmesi yazılamadı ({e}); PowerShell ile deneniyor…")
            }
        }
        let _ = nrpt_clear();
    }
    if !ps("nrpt", &["."]).await {
        return false;
    }
    if !use_ps {
        if nrpt_verify(Duration::from_millis(1500), true).await {
            crate::applog!(
                "[i] Bu bilgisayarda DNS yönlendirmesi bundan sonra PowerShell ile kurulacak."
            );
            crate::config::update(|c| c.nrpt_ps = true);
        } else {
            crate::applog!("[!] DNS yönlendirmesi doğrulanamadı: başka bir program (VPN, güvenlik yazılımı, şirket ilkesi) Windows DNS ayarlarını yönetiyor olabilir.");
        }
    }
    true
}

pub async fn route_check() -> bool {
    nrpt_verify(Duration::from_secs(3), false).await
}

// ---------- Tarayıcı proxy'si (WinINet) ----------
#[repr(C)]
struct InetOpt {
    option: u32,
    value: u64, // birlik: DWORD ya da metin işaretçisi
}

#[repr(C)]
struct InetOptList {
    size: u32,
    conn: *const u16,
    count: u32,
    error: u32,
    opts: *mut InetOpt,
}

const PER_CONN_OPTION: u32 = 75;
const SETTINGS_CHANGED: u32 = 39;
const REFRESH: u32 = 37;
const OPT_FLAGS: u32 = 1;
const OPT_AUTOCONFIG_URL: u32 = 4;
const OPT_FLAGS_UI: u32 = 10;
const FLAG_DIRECT: u32 = 1;
const FLAG_AUTO_PROXY_URL: u32 = 4;

#[derive(Serialize, Deserialize)]
struct PacBackup {
    #[serde(rename = "Value", default)]
    value: String,
    #[serde(rename = "Flags", default, skip_serializing_if = "Option::is_none")]
    flags: Option<i64>,
}

fn inet_call(set: bool, opts: &mut [InetOpt]) -> bool {
    use windows_sys::Win32::Networking::WinInet::*;
    let mut l = InetOptList {
        size: 0,
        conn: null(),
        count: opts.len() as u32,
        error: 0,
        opts: opts.as_mut_ptr(),
    };
    l.size = std::mem::size_of::<InetOptList>() as u32;
    let mut n = l.size;
    unsafe {
        if set {
            InternetSetOptionW(null(), PER_CONN_OPTION, &l as *const _ as *const c_void, n) != 0
        } else {
            InternetQueryOptionW(
                null(),
                PER_CONN_OPTION,
                &mut l as *mut _ as *mut c_void,
                &mut n,
            ) != 0
        }
    }
}

fn pac_get() -> Option<(u32, String)> {
    for fo in [OPT_FLAGS_UI, OPT_FLAGS] {
        let mut opts = [
            InetOpt {
                option: fo,
                value: 0,
            },
            InetOpt {
                option: OPT_AUTOCONFIG_URL,
                value: 0,
            },
        ];
        if !inet_call(false, &mut opts) {
            continue;
        }
        let p = opts[1].value as usize as *mut u16;
        let url = unsafe { from_wide(p) };
        if !p.is_null() {
            unsafe { GlobalFree(p as HGLOBAL) };
        }
        return Some((opts[0].value as u32, url));
    }
    None
}

fn pac_set(flags: u32, url: &str) -> bool {
    use windows_sys::Win32::Networking::WinInet::InternetSetOptionW;
    let wu = w(url);
    let mut opts = [
        InetOpt {
            option: OPT_FLAGS,
            value: flags as u64,
        },
        InetOpt {
            option: OPT_AUTOCONFIG_URL,
            value: if url.is_empty() {
                0
            } else {
                wu.as_ptr() as usize as u64
            },
        },
    ];
    let ok = inet_call(true, &mut opts);
    if ok {
        unsafe {
            InternetSetOptionW(null(), SETTINGS_CHANGED, null(), 0);
            InternetSetOptionW(null(), REFRESH, null(), 0);
        }
    }
    drop(wu);
    ok
}

fn is_our_pac(u: &str) -> bool {
    u.to_lowercase().starts_with("http://127.0.0.1:")
}

fn remove_legacy_pac() {
    if let Ok(k) = Key::open(
        HKEY_CURRENT_USER,
        INET_SETTINGS,
        KEY_QUERY_VALUE | KEY_SET_VALUE,
    ) {
        if k.get_str("AutoConfigURL").is_some_and(|v| is_our_pac(&v)) {
            k.delete_value("AutoConfigURL");
        }
    }
}

fn pac_on_native() -> Result<(), String> {
    if !pac_backup().exists() {
        let (mut flags, mut old) = pac_get().ok_or("şimdiki proxy ayarı okunamadı")?;
        if is_our_pac(&old) {
            old.clear();
            flags &= !FLAG_AUTO_PROXY_URL;
        }
        std::fs::create_dir_all(secure_dir()).map_err(|e| e.to_string())?;
        let b = serde_json::to_vec(&PacBackup {
            value: old,
            flags: Some(flags as i64),
        })
        .unwrap();
        std::fs::write(pac_backup(), b).map_err(|e| e.to_string())?;
    }
    // her seferinde farklı adres: tarayıcı betiği önbellekten almaz
    let url = format!(
        "http://127.0.0.1:{}/proxy.pac?v={}",
        crate::PORTS.ui.load(std::sync::atomic::Ordering::Relaxed),
        crate::util::unix()
    );
    if !pac_set(FLAG_DIRECT | FLAG_AUTO_PROXY_URL, &url) {
        return Err("proxy ayarı yazılamadı".into());
    }
    remove_legacy_pac();
    if let Some((f, cur)) = pac_get() {
        if f & FLAG_AUTO_PROXY_URL == 0 || cur != url {
            return Err("Windows proxy ayarı tutmadı".into());
        }
    }
    crate::applog!("[i] Tarayıcı proxy betiği ayarlandı.");
    Ok(())
}

pub async fn pac_on() -> bool {
    match pac_on_native() {
        Ok(()) => true,
        Err(e) => {
            crate::applog!(
                "[!] Tarayıcı proxy ayarı doğrudan yazılamadı ({e}); PowerShell ile deneniyor…"
            );
            ps("pac", &[]).await
        }
    }
}

fn pac_restore() -> bool {
    let b = match std::fs::read(pac_backup()) {
        Err(e) if e.kind() == std::io::ErrorKind::NotFound => return true,
        Err(e) => {
            crate::applog!("[!] Proxy yedeği okunamadı: {e}");
            return false;
        }
        Ok(b) => b,
    };
    let s = String::from_utf8_lossy(&b);
    let Ok(bk) = serde_json::from_str::<PacBackup>(s.trim_start_matches('\u{feff}')) else {
        crate::applog!("[!] Proxy yedeği okunamadı.");
        return false;
    };
    let ok = match bk.flags {
        Some(f) => pac_set(if f == 0 { FLAG_DIRECT } else { f as u32 }, &bk.value),
        None => {
            // eski sürümün yedeği: yalnızca betik adresi geri konur ya da kaldırılır
            let cur = pac_get().map(|x| x.0).unwrap_or(FLAG_DIRECT);
            let ok = if bk.value.is_empty() {
                pac_set((cur & !FLAG_AUTO_PROXY_URL) | FLAG_DIRECT, "")
            } else {
                pac_set(cur | FLAG_AUTO_PROXY_URL, &bk.value)
            };
            remove_legacy_pac();
            if !bk.value.is_empty() {
                if let Ok(k) = Key::open(HKEY_CURRENT_USER, INET_SETTINGS, KEY_SET_VALUE) {
                    let _ = k.set_str("AutoConfigURL", &bk.value);
                }
            }
            ok
        }
    };
    remove_legacy_pac();
    if !ok {
        crate::applog!("[!] Proxy ayarı geri alınamadı.");
        return false;
    }
    let _ = std::fs::remove_file(pac_backup());
    crate::applog!("[i] Proxy ayarı geri alındı.");
    true
}

fn legacy_rules() -> bool {
    dns_backup().exists()
        || std::fs::read_to_string(nrpt_mark()).is_ok_and(|s| !s.starts_with(NRPT_MARKER))
}

pub async fn restore() -> bool {
    let mut ran_ps = false;
    let mut ok = true;
    if legacy_rules() {
        ran_ps = true;
        ok = ps("restore", &[]).await;
    }
    match nrpt_clear() {
        Err(e) => {
            crate::applog!("[!] DNS yönlendirme kuralları silinemedi: {e}");
            ok = false;
        }
        Ok(n) if n > 0 => {
            crate::applog!("[i] DNS yönlendirme kuralları kaldırıldı.");
            nudge_dnscache();
        }
        _ => {}
    }
    if !pac_restore() {
        ok = false;
    }
    if !ok && !ran_ps {
        ok = ps("restore", &[]).await;
    }
    if ok {
        let _ = std::fs::remove_file(nrpt_mark());
    }
    flush_system_dns();
    ok
}

// ---------- PowerShell (yedek yol) ----------
const PS1: &str = include_str!("../../../localdns.ps1");

/// Betik diske yazılmaz: PowerShell'e ortam değişkeniyle verilir. Modüller yalnızca Windows'un kendi klasöründen
/// yüklenir (kullanıcının klasörüne konmuş sahte bir modül yüklenemez).
pub async fn ps(action: &str, domains: &[&str]) -> bool {
    let exe = system_dir().join(r"WindowsPowerShell\v1.0\powershell.exe");
    let modules = exe.parent().unwrap().join("Modules");
    let script = "$env:PSModulePath = $PSHOME + '\\Modules'; & ([scriptblock]::Create($env:LOCALDNS_PS1)) -Action $env:LOCALDNS_ACTION -Domains $env:LOCALDNS_DOMAINS";
    let mut cmd = tokio::process::Command::new(&exe);
    cmd.args([
        "-NoProfile",
        "-NonInteractive",
        "-ExecutionPolicy",
        "Bypass",
        "-Command",
        script,
    ]);
    for (k, _) in std::env::vars_os() {
        let ku = k.to_string_lossy().to_uppercase();
        if ku == "PSMODULEPATH" || ku == "PROGRAMDATA" || ku.starts_with("LOCALDNS_") {
            cmd.env_remove(&k);
        }
    }
    cmd.env("PSModulePath", modules)
        .env("ProgramData", secure_dir().parent().unwrap())
        .env("LOCALDNS_PS1", PS1)
        .env("LOCALDNS_ACTION", action)
        .env("LOCALDNS_DOMAINS", domains.join(","))
        .creation_flags(CREATE_NO_WINDOW);
    match cmd.output().await {
        Ok(o) => {
            for l in String::from_utf8_lossy(&o.stdout)
                .lines()
                .chain(String::from_utf8_lossy(&o.stderr).lines())
            {
                let l = l.trim();
                if !l.is_empty() {
                    crate::applog!("    {l}");
                }
            }
            o.status.success()
        }
        Err(e) => {
            crate::applog!("[!] PowerShell çalıştırılamadı: {e}");
            false
        }
    }
}
