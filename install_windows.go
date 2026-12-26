//go:build windows

// Windows kurulumu. Program kurulmadan da olduğu gibi çalışır (eski sürümlerin zip paketi gibi).
// İsteyen "Bilgisayara kur" ile (ya da sürümdeki LocalDNS-Setup.exe ile) programı Program Files'a kurar:
//   - %ProgramFiles%\LocalDNS\LocalDNS.exe (yalnızca yöneticiler yazabilir; İndirilenler'den daha güvenli)
//   - Başlat menüsü kısayolu (bütün kullanıcılar)
//   - Ayarlar > Uygulamalar listesinde kayıt: oradan kaldırılır ("-uninstall")
//
// Kaldırınca DNS / proxy ayarları geri alınır, açılış görevi, kısayol, kayıt ve LocalDNS klasörleri silinir.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	installFlag   = flag.Bool("install", false, "programı Program Files'a kur (Başlat menüsü, kaldırma kaydı)")
	uninstallFlag = flag.Bool("uninstall", false, "programı kaldır")
)

const uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\LocalDNS`

func installDir() string {
	base, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil || base == "" {
		base = `C:\Program Files`
	}
	return filepath.Join(base, "LocalDNS")
}

func installExe() string { return filepath.Join(installDir(), "LocalDNS.exe") }

func isInstalled() bool { return sameFile(selfExe(), installExe()) }

// installedSomewhere: Program Files'ta kurulu bir LocalDNS var mı (bu program o olmasa da)
func installedSomewhere() bool {
	_, err := os.Stat(installExe())
	return err == nil
}

// setupNamed: program "LocalDNS-Setup…exe" adıyla mı açıldı (sürümdeki kurulum dosyası)
func setupNamed() bool {
	return strings.HasPrefix(strings.ToLower(filepath.Base(selfExe())), "localdns-setup")
}

func startMenuLink() string {
	base, err := windows.KnownFolderPath(windows.FOLDERID_CommonPrograms, 0)
	if err != nil || base == "" {
		base = filepath.Join(programData(), `Microsoft\Windows\Start Menu\Programs`)
	}
	return filepath.Join(base, "LocalDNS.lnk")
}

// installSelf: çalışan programı Program Files'a kopyalar, kısayolu ve kaldırma kaydını yazar
func installSelf() error {
	self := selfExe()
	if self == "" {
		return errors.New("program yolu bulunamadı")
	}
	dir, dst := installDir(), installExe()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if !sameFile(self, dst) {
		data, err := os.ReadFile(self)
		if err != nil {
			return err
		}
		newp, old := dst+".new", dst+".old"
		if err := os.WriteFile(newp, data, 0o755); err != nil {
			return err
		}
		_ = os.Remove(old)
		if _, err := os.Stat(dst); err == nil {
			if err := os.Rename(dst, old); err != nil { // çalışan eski kurulum: adı değiştirilebilir
				_ = os.Remove(newp)
				return err
			}
		}
		if err := os.Rename(newp, dst); err != nil {
			_ = os.Rename(old, dst)
			return err
		}
	}
	if err := createShortcut(startMenuLink(), dst, dir, "LocalDNS: Discord ve engelli siteler, VPN'siz"); err != nil {
		applog("[!] Başlat menüsü kısayolu oluşturulamadı: %v", err)
	}
	if err := writeUninstallKey(dst); err != nil {
		return fmt.Errorf("kaldırma kaydı yazılamadı: %w", err)
	}
	applog("[OK] LocalDNS kuruldu: %s", dir)
	return nil
}

func writeUninstallKey(exe string) error {
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, uninstallKey, registry.ALL_ACCESS)
	if err != nil {
		return err
	}
	defer k.Close()
	q := `"` + exe + `"`
	size := uint32(0)
	if fi, err := os.Stat(exe); err == nil {
		size = uint32(fi.Size() / 1024)
	}
	for _, kv := range [][2]string{
		{"DisplayName", "LocalDNS"},
		{"DisplayVersion", appVersion},
		{"Publisher", "LocalDNS"},
		{"DisplayIcon", exe + ",0"},
		{"InstallLocation", filepath.Dir(exe)},
		{"UninstallString", q + " -uninstall"},
		{"QuietUninstallString", q + " -uninstall -quiet"},
		{"URLInfoAbout", "https://github.com/" + appRepo},
		{"HelpLink", "https://github.com/" + appRepo + "/discussions"},
	} {
		if err := k.SetStringValue(kv[0], kv[1]); err != nil {
			return err
		}
	}
	_ = k.SetDWordValue("NoModify", 1)
	_ = k.SetDWordValue("NoRepair", 1)
	_ = k.SetDWordValue("EstimatedSize", size)
	return nil
}

// syncInstallInfo: kurulu sürüm güncellendiyse (uygulama içi güncelleme) listedeki sürüm numarası da güncellenir
func syncInstallInfo() {
	if !isInstalled() {
		return
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, uninstallKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		_ = writeUninstallKey(installExe()) // kayıt silinmişse yeniden
		return
	}
	defer k.Close()
	if v, _, _ := k.GetStringValue("DisplayVersion"); v != appVersion {
		_ = k.SetStringValue("DisplayVersion", appVersion)
	}
}

var quietFlag = flag.Bool("quiet", false, "kaldırırken soru sorma")

// runUninstall: "-uninstall": her şeyi geri alır ve siler
func runUninstall() {
	if !*quietFlag && !askYesNo("LocalDNS bilgisayardan kaldırılsın mı?\n\nDNS ve proxy ayarları geri alınır; ayarlar, istatistikler ve öğrenilen yöntemler silinir.") {
		return
	}
	if elevateSelf("kaldırma", "-quiet") { // soru yukarıda soruldu
		return
	}
	initPaths()
	killOthers()
	sysRestore() // bağlıyken kapatıldıysa kalan DNS kuralı ve proxy ayarı
	_, _ = schtasks("/Delete", "/TN", taskName, "/F")
	_ = setRunKey(false)
	_ = os.Remove(startMenuLink())
	_ = registry.DeleteKey(registry.LOCAL_MACHINE, uninstallKey)
	_ = os.RemoveAll(secureDir())
	_ = os.RemoveAll(dataDir)
	if dir := installDir(); installedSomewhere() || isInstalled() {
		removeDirLater(dir)
	}
	if !*quietFlag {
		msgBox("LocalDNS kaldırıldı.", false)
	}
}

// killOthers: bu program dışındaki LocalDNS süreçlerini (ve pencerelerini) kapatır
func killOthers() {
	for _, args := range [][]string{
		{"/F", "/IM", "LocalDNS.exe", "/FI", "PID ne " + strconv.Itoa(os.Getpid())},
		{"/F", "/IM", "LocalDNS-UI.exe"},
	} {
		c := exec.Command(sysExe("taskkill"), args...)
		hideWindow(c)
		_ = c.Run()
	}
}

// removeDirLater: çalışan program kendi klasörünü silemez; birkaç saniye sonra Windows'un cmd'si siler
func removeDirLater(dir string) {
	c := exec.Command(sysExe("cmd"))
	c.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
		CmdLine:       `/c "` + sysExe("ping") + `" -n 4 127.0.0.1 >nul & rd /s /q "` + dir + `"`,
	}
	_ = c.Start()
}

func askYesNo(text string) bool {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("LocalDNS")
	r, _, _ := pMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), 0x4|0x20) // MB_YESNO | MB_ICONQUESTION
	return r == 6                                                                                     // IDYES
}

// runSetup: "LocalDNS-Setup.exe" ya da "-install": kurar ve kurulu programı açar. true: bu süreç çıkmalı.
func runSetup() bool {
	if !*installFlag && !setupNamed() {
		return false
	}
	if isInstalled() {
		return false
	}
	if !*installFlag && !askYesNo("LocalDNS bilgisayara kurulsun mu?\n\nProgram Files klasörüne kopyalanır, Başlat menüsüne eklenir ve Ayarlar > Uygulamalar'dan kaldırılabilir.") {
		return true
	}
	if elevateSelf("kurulum", "-install") { // Program Files'a yazmak yönetici izni ister; soru yeniden sorulmasın
		return true
	}
	initPaths()
	killOthers() // eski kurulum çalışıyorsa (yeni açılışta kalan ayarlar kendiliğinden temizlenir)
	if err := installSelf(); err != nil {
		msgBox("LocalDNS kurulamadı:\n"+err.Error(), true)
		return true
	}
	if err := exec.Command(installExe()).Start(); err != nil {
		msgBox("LocalDNS kuruldu ama açılamadı:\n"+err.Error(), true)
	}
	return true
}

// installFromApp: arayüzdeki "Bilgisayara kur": kurar, kurulu programı açar ve bu süreci kapatır
func installFromApp() error {
	if storePackaged() {
		return errors.New(tr("Microsoft Store'dan kuruldu.", "Installed from the Microsoft Store."))
	}
	if isInstalled() {
		return errors.New(tr("LocalDNS zaten kurulu.", "LocalDNS is already installed."))
	}
	if !isElevated() { // Program Files'a yazmak yönetici izni ister: kurulum izin isteyerek ayrı süreçte yapılır
		if err := runAs(selfExe(), []string{"-install"}); err != nil {
			if isCancelled(err) {
				return errors.New(tr("Yönetici izni verilmedi.", "Administrator permission wasn't given."))
			}
			return err
		}
		return nil // kurulum bu süreci kapatıp kurulu programı açar
	}
	if err := installSelf(); err != nil {
		return err
	}
	args := []string{"-after-update"}
	if s := eng.snapshot(); s.State == "açık" {
		args = append(args, "-start", s.Mode)
	}
	if err := relaunch(installExe(), args); err != nil {
		return err
	}
	go quitApp()
	return nil
}

// uninstallFromApp: arayüzdeki "Kaldır": kurulu programın kaldırıcısını açar (soru orada sorulur)
func uninstallFromApp() error {
	if !installedSomewhere() {
		return errors.New(tr("LocalDNS kurulu değil.", "LocalDNS isn't installed."))
	}
	return exec.Command(installExe(), "-uninstall").Start()
}

func installInfo() map[string]any {
	return map[string]any{"canInstall": !storePackaged(), "installed": isInstalled(), "dir": installDir()}
}

// ---------- Başlat menüsü kısayolu (IShellLinkW, ek kütüphane olmadan) ----------

var (
	ole32             = windows.NewLazySystemDLL("ole32.dll")
	pCoCreateInstance = ole32.NewProc("CoCreateInstance")
	clsidShellLink    = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellLinkW     = windows.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPersistFile    = windows.GUID{Data1: 0x0000010B, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// vcall: COM nesnesinin sanal tablosundaki idx. yöntemi çağırır
func vcall(obj unsafe.Pointer, idx int, args ...uintptr) uintptr {
	vtbl := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(vtbl, idx*int(unsafe.Sizeof(uintptr(0)))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{uintptr(obj)}, args...)...)
	return r
}

func wstr(s string) uintptr {
	p, _ := windows.UTF16PtrFromString(s)
	return uintptr(unsafe.Pointer(p))
}

func createShortcut(lnk, target, workdir, desc string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err == nil || err == syscall.Errno(1) { // S_FALSE: zaten açık
		defer windows.CoUninitialize()
	}
	var sl unsafe.Pointer
	if hr, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&sl))); hr != 0 || sl == nil {
		return fmt.Errorf("CoCreateInstance: 0x%x", hr)
	}
	defer vcall(sl, 2)             // Release
	vcall(sl, 20, wstr(target))    // SetPath
	vcall(sl, 9, wstr(workdir))    // SetWorkingDirectory
	vcall(sl, 7, wstr(desc))       // SetDescription
	vcall(sl, 17, wstr(target), 0) // SetIconLocation
	var pf unsafe.Pointer
	if hr := vcall(sl, 0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&pf))); hr != 0 || pf == nil { // QueryInterface
		return fmt.Errorf("IPersistFile: 0x%x", hr)
	}
	defer vcall(pf, 2)
	if hr := vcall(pf, 6, wstr(lnk), 1); hr != 0 { // Save
		return fmt.Errorf("kısayol kaydedilemedi: 0x%x", hr)
	}
	return nil
}
