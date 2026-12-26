//go:build windows

// Yönetici olarak çalışan LocalDNS'in kullandığı dosyalar yalnızca yöneticilerin yazabildiği bir klasörde durur.
// Böylece yönetici olmayan bir kötü amaçlı yazılım bu dosyaları değiştirip LocalDNS'e kendi kodunu yönetici
// olarak çalıştıramaz.
package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Sahip: Administrators. Erişim: SYSTEM ve Administrators tam, Users yalnızca okuma/çalıştırma. Üst klasörden
// izin devralınmaz (P), alt klasör ve dosyalara aktarılır (OICI).
const secureSDDL = "O:BAG:BAD:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)"

// secureDir: %ProgramData%\LocalDNS. Ortam değişkeni değil Windows'un bilinen klasör kaydı kullanılır
// (kullanıcı kendi ProgramData değişkeniyle burayı başka yere yönlendiremesin).
// Normal modda (yönetici izni olmadan) oraya yazılamaz; kullanıcının kendi klasörü kullanılır
// (%LOCALAPPDATA%\LocalDNS\system). Yönetici izniyle çalışan LocalDNS oradaki dosyalardan yalnızca proxy yedeğini
// okur (aynı kullanıcının kendi ayarı; bkz. restoreUserPac).
func secureDir() string {
	if !isElevated() {
		return userSecureDir()
	}
	base, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil || base == "" {
		base = `C:\ProgramData`
	}
	return filepath.Join(base, "LocalDNS")
}

// sysExe: Windows'un kendi programının tam yolu (PATH'e bakılmaz).
func sysExe(name string) string {
	sys, err := windows.GetSystemDirectory()
	if err != nil || sys == "" {
		sys = `C:\Windows\System32`
	}
	if name == "powershell" {
		return filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe")
	}
	return filepath.Join(sys, name+".exe")
}

func psModulePath() string {
	return filepath.Join(filepath.Dir(sysExe("powershell")), "Modules")
}

func programData() string {
	base, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil || base == "" {
		base = `C:\ProgramData`
	}
	return base
}

// userSecureDir: normal modun (yönetici izni olmadan) yedek klasörü
func userSecureDir() string {
	base := dataDir
	if base == "" {
		base = filepath.Join(os.Getenv("LOCALAPPDATA"), "LocalDNS")
	}
	return filepath.Join(base, "system")
}

func enablePrivileges(names ...string) {
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &tok); err != nil {
		return
	}
	defer tok.Close()
	for _, n := range names {
		var luid windows.LUID
		if windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr(n), &luid) != nil {
			continue
		}
		tp := windows.Tokenprivileges{PrivilegeCount: 1}
		tp.Privileges[0] = windows.LUIDAndAttributes{Luid: luid, Attributes: windows.SE_PRIVILEGE_ENABLED}
		_ = windows.AdjustTokenPrivileges(tok, false, &tp, uint32(unsafe.Sizeof(tp)), nil, nil)
	}
}

// lockDir: klasörü (yoksa oluşturur) ve içindeki her şeyi yalnızca yöneticilerin yazabileceği hâle getirir.
// Klasörü önceden başka biri oluşturmuşsa sahipliği de geri alınır.
func lockDir(dir string) error {
	if !isElevated() { // normal mod: kullanıcının kendi klasörü, kilitlenemez ve gerekmez
		return os.MkdirAll(dir, 0o755)
	}
	// Klasörün kendisi ya da üst klasörü bir bağlantıysa (junction/symlink) izlemeden kaldır
	if isReparse(dir) {
		if err := removeReparse(dir); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sd, err := windows.SecurityDescriptorFromString(secureSDDL)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	enablePrivileges("SeTakeOwnershipPrivilege", "SeRestorePrivilege")
	info := windows.SECURITY_INFORMATION(windows.OWNER_SECURITY_INFORMATION | windows.DACL_SECURITY_INFORMATION | windows.PROTECTED_DACL_SECURITY_INFORMATION)
	var errs []error
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			errs = append(errs, werr)
			return nil
		}
		if p != dir && isReparse(p) { // bağlantılar (symlink, junction) izlenmez, silinir
			if e := removeReparse(p); e != nil {
				errs = append(errs, e)
			}
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if e := windows.SetNamedSecurityInfo(p, windows.SE_FILE_OBJECT, info, owner, nil, dacl, nil); e != nil {
			errs = append(errs, errors.New(p+": "+e.Error()))
		}
		return nil
	})
	return errors.Join(errs...)
}

// isReparse: yol bir yönlendirme noktası mı (symlink, junction, mount point)? Hedefe bakılmaz.
func isReparse(p string) bool {
	ptr, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return false
	}
	a, err := windows.GetFileAttributes(ptr)
	return err == nil && a&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// removeReparse: bağlantının kendisini siler; gösterdiği yere dokunmaz.
func removeReparse(p string) error {
	ptr, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return err
	}
	a, err := windows.GetFileAttributes(ptr)
	if err != nil {
		return err
	}
	if a&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return windows.RemoveDirectory(ptr) // junction/dizin bağlantısı: yalnızca bağlantı kaldırılır
	}
	return windows.DeleteFile(ptr)
}

// userPacBackup: normal modda yazılan proxy yedeği (kullanıcının kendi klasöründe)
func userPacBackup() string { return filepath.Join(userSecureDir(), "pac-backup.json") }

// adoptUserPacBackup: normal modda bağlıyken kapanıp sonra yönetici izniyle açıldıysa, kalan proxy yedeği oradan
// alınır. Yedek yalnızca bu kullanıcının kendi proxy ayarını içerir (kullanıcının zaten değiştirebildiği bir ayar).
func adoptUserPacBackup() {
	if !isElevated() || userPacBackup() == pacBackupPath() {
		return
	}
	b, err := os.ReadFile(userPacBackup())
	if err != nil {
		return
	}
	if _, err := os.Stat(pacBackupPath()); os.IsNotExist(err) {
		if err := os.MkdirAll(secureDir(), 0o755); err != nil {
			return
		}
		if os.WriteFile(pacBackupPath(), b, 0o644) != nil {
			return
		}
	}
	_ = os.Remove(userPacBackup())
}

func userLeftovers() bool {
	if !isElevated() {
		return false
	}
	_, err := os.Stat(userPacBackup())
	return err == nil
}
