//go:build windows

// Windows açılınca başlatma: LocalDNS yönetici izniyle çalışır; Windows'un "Başlangıç" listesi yönetici izni
// isteyen programları açmaz. Bunun yerine Görev Zamanlayıcı'ya oturum açılınca "en yüksek izinle" çalışan bir
// görev eklenir. Görev, programın yalnızca yöneticilerin yazabildiği klasördeki kopyasını çalıştırır
// (%ProgramData%\LocalDNS\app): yönetici olmayan bir program İndirilenler'deki dosyayı değiştirip kendi kodunu
// açılışta yönetici olarak çalıştıramasın.
package main

import (
	"errors"
	"flag"
	"fmt"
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

func sameFile(a, b string) bool { return strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) }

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

// setAutostart: görevi ekler ya da kaldırır. Normal modda (izinsiz) görev yerine kullanıcının "Başlangıç" kaydı.
func setAutostart(on bool) error {
	if !eng.snapshot().Admin {
		if on && taskExists() {
			return nil // tam mod görevi zaten var (yönetici izniyle açılır)
		}
		if !on && taskExists() {
			return errors.New(tr("Kapatmak için LocalDNS'i yönetici izniyle aç.", "Open LocalDNS as administrator to turn this off."))
		}
		return setRunKey(on)
	}
	_ = setRunKey(false) // normal moddan kalan kayıt: görev varken iki kez açılmasın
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
	if !on || !autostartSupported() {
		return
	}
	if !isElevated() {
		if !taskExists() && !runKeySet() {
			if err := setRunKey(true); err != nil {
				applog("[!] Açılışta başlatma kaydı eklenemedi: %v", err)
			}
		}
		return
	}
	_ = setRunKey(false)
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

// Store paketinde açılışta başlatma yok: Windows paketli programların yönetici izniyle açılışta başlamasına izin vermez
func autostartSupported() bool { return !storePackaged() }
