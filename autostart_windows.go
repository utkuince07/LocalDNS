//go:build windows

// Windows açılınca başlatma: LocalDNS yönetici izniyle çalışır; Windows'un "Başlangıç" listesi yönetici izni
// isteyen programları açmaz. Bunun yerine Görev Zamanlayıcı'ya oturum açılınca "en yüksek izinle" çalışan bir
// görev eklenir. Görev, programın yalnızca yöneticilerin yazabildiği klasördeki kopyasını çalıştırır
// (%ProgramData%\LocalDNS\app): yönetici olmayan bir program İndirilenler'deki dosyayı değiştirip kendi kodunu
// açılışta yönetici olarak çalıştıramasın.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

var autostartFlag = flag.Bool("autostart", false, "Windows açılışında görevden başlatıldı (pencere gizli)")

const taskName = "LocalDNS"

func autostartDir() string { return filepath.Join(secureDir(), "app") }
func autostartExe() string { return filepath.Join(autostartDir(), "LocalDNS.exe") }

func selfExe() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return exe
}

func sameFile(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

func fileSum(p string) []byte {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil
	}
	return h.Sum(nil)
}

// installCopy: çalışan programı güvenli klasöre kopyalar. Oradaki sürüm daha yeniyse dokunmaz (eski bir
// kopyadan açılınca yeni sürümün üzerine yazılmasın).
func installCopy() error {
	self := selfExe()
	if self == "" {
		return errors.New("program yolu bulunamadı")
	}
	dst := autostartExe()
	verFile := filepath.Join(autostartDir(), "version.txt")
	if sameFile(self, dst) {
		_ = os.WriteFile(verFile, []byte(appVersion), 0o644)
		return nil
	}
	if b, err := os.ReadFile(verFile); err == nil {
		if have := strings.TrimSpace(string(b)); newer(have, appVersion) {
			return nil
		}
	}
	if s := fileSum(dst); s != nil && bytes.Equal(s, fileSum(self)) {
		return nil
	}
	if err := lockDir(secureDir()); err != nil {
		return err
	}
	if err := os.MkdirAll(autostartDir(), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	tmp := dst + ".new"
	if err := os.WriteFile(tmp, data, 0o755); err != nil {
		return err
	}
	_ = os.Remove(dst + ".old")
	if _, err := os.Stat(dst); err == nil {
		if err := os.Rename(dst, dst+".old"); err != nil {
			_ = os.Remove(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	_ = os.Remove(dst + ".old")
	return os.WriteFile(verFile, []byte(appVersion), 0o644)
}

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

// taskXML: oturum açılınca, en yüksek izinle, pilde de çalışan, süre sınırı olmayan görev
func taskXML(userID, exe string) string {
	return `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo><Description>LocalDNS: Windows açılınca sistem tepsisinde başlar.</Description></RegistrationInfo>
  <Triggers>
    <LogonTrigger><Enabled>true</Enabled><UserId>` + xmlEsc(userID) + `</UserId><Delay>PT5S</Delay></LogonTrigger>
  </Triggers>
  <Principals>
    <Principal id="Author"><UserId>` + xmlEsc(userID) + `</UserId><LogonType>InteractiveToken</LogonType><RunLevel>HighestAvailable</RunLevel></Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>false</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings><StopOnIdleEnd>false</StopOnIdleEnd><RestartOnIdle>false</RestartOnIdle></IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>false</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec><Command>` + xmlEsc(exe) + `</Command><Arguments>-autostart</Arguments><WorkingDirectory>` + xmlEsc(filepath.Dir(exe)) + `</WorkingDirectory></Exec>
  </Actions>
</Task>`
}

func utf16File(s string) []byte {
	u := utf16.Encode([]rune(s))
	b := make([]byte, 2+2*len(u))
	b[0], b[1] = 0xFF, 0xFE
	for i, c := range u {
		b[2+2*i], b[3+2*i] = byte(c), byte(c>>8)
	}
	return b
}

func schtasks(args ...string) ([]byte, error) {
	cmd := exec.Command(sysExe("schtasks"), args...)
	hideWindow(cmd)
	return cmd.CombinedOutput()
}

func createTask() error {
	u, err := user.Current()
	if err != nil {
		return err
	}
	if err := installCopy(); err != nil {
		return fmt.Errorf("program kopyalanamadı: %w", err)
	}
	f := filepath.Join(secureDir(), "gorev.xml")
	if err := os.WriteFile(f, utf16File(taskXML(u.Username, autostartExe())), 0o644); err != nil {
		return err
	}
	defer os.Remove(f)
	if out, err := schtasks("/Create", "/TN", taskName, "/XML", f, "/F"); err != nil {
		return fmt.Errorf("görev eklenemedi: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func taskExists() bool {
	_, err := schtasks("/Query", "/TN", taskName)
	return err == nil
}

// setAutostart: görevi ekler ya da kaldırır (yönetici izni gerekir)
func setAutostart(on bool) error {
	if !eng.snapshot().Admin {
		return errors.New(tr("Yönetici izni gerekli.", "Administrator permission is required."))
	}
	if on {
		return createTask()
	}
	if taskExists() {
		if out, err := schtasks("/Delete", "/TN", taskName, "/F"); err != nil {
			return fmt.Errorf("görev kaldırılamadı: %s", strings.TrimSpace(string(out)))
		}
	}
	if !sameFile(selfExe(), autostartExe()) {
		_ = os.RemoveAll(autostartDir())
	}
	return nil
}

// syncAutostart: açılışta: ayar açıksa kopyayı güncel tutar ve görev silinmişse yeniden ekler
func syncAutostart() {
	cfgMu.Lock()
	on := cfg.AutoStart
	cfgMu.Unlock()
	if !on {
		return
	}
	if err := installCopy(); err != nil {
		applog("[!] Açılışta başlatma: program kopyalanamadı: %v", err)
	}
	if !taskExists() {
		if err := createTask(); err != nil {
			applog("[!] Açılışta başlatma görevi eklenemedi: %v", err)
		}
	}
}

func startedHidden() bool { return *autostartFlag }
