//go:build darwin || (linux && !android && !androidlinux)

// Linux / macOS açılınca başlatma: Windows'taki gibi programın root'a ait klasördeki kopyası (secureDir/app)
// sistem açılınca arka planda başlar; arayüz tarayıcıda http://127.0.0.1:8053 adresindedir.
//   - Linux: systemd servisi (/etc/systemd/system/localdns.service), "enable" ile bir sonraki açılışta başlar.
//   - macOS: launchd (/Library/LaunchDaemons/com.localdns.app.plist), bir sonraki açılışta yüklenir.
//
// İkisi de yalnızca çökünce yeniden başlatır; arayüzden "Çıkış" denince kapalı kalır.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var autostartFlag = flag.Bool("autostart", false, "sistem açılışında servisten başlatıldı (arayüz açılmaz)")

var (
	systemdUnit = "/etc/systemd/system/localdns.service"
	launchPlist = "/Library/LaunchDaemons/com.localdns.app.plist"
	svcRun      = func(name string, args ...string) ([]byte, error) { return exec.Command(name, args...).CombinedOutput() }
)

func autostartDir() string { return filepath.Join(secureDir(), "app") }
func autostartExe() string { return filepath.Join(autostartDir(), "localdns") }

func sameFile(a, b string) bool { return filepath.Clean(a) == filepath.Clean(b) }

func autostartSupported() bool {
	if runtime.GOOS == "darwin" {
		return true
	}
	fi, err := os.Stat("/run/systemd/system")
	return err == nil && fi.IsDir()
}

func unitText(exe string) string {
	return `[Unit]
Description=LocalDNS (güvenli DNS, Discord ve engelli siteler)
Documentation=https://github.com/` + appRepo + `
After=network-online.target
Wants=network-online.target

[Service]
ExecStart="` + exe + `" -autostart -no-open
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
`
}

func xmlText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func plistText(exe string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.localdns.app</string>
	<key>ProgramArguments</key>
	<array><string>` + xmlText(exe) + `</string><string>-autostart</string><string>-no-open</string></array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><dict><key>SuccessfulExit</key><false/></dict>
	<key>StandardOutPath</key><string>/var/log/localdns.log</string>
	<key>StandardErrorPath</key><string>/var/log/localdns.log</string>
</dict>
</plist>
`
}

func installService() error {
	if !autostartSupported() {
		return errors.New(tr("Bu sistemde systemd yok", "systemd is not available on this system"))
	}
	if err := installCopy(); err != nil {
		return fmt.Errorf("program kopyalanamadı: %w", err)
	}
	if runtime.GOOS == "darwin" {
		return os.WriteFile(launchPlist, []byte(plistText(autostartExe())), 0o644)
	}
	if err := os.WriteFile(systemdUnit, []byte(unitText(autostartExe())), 0o644); err != nil {
		return err
	}
	_, _ = svcRun("systemctl", "daemon-reload")
	if out, err := svcRun("systemctl", "enable", "localdns.service"); err != nil {
		return fmt.Errorf("servis etkinleştirilemedi: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

func serviceInstalled() bool {
	p := systemdUnit
	if runtime.GOOS == "darwin" {
		p = launchPlist
	}
	_, err := os.Stat(p)
	return err == nil
}

// setAutostart: servisi ekler ya da kaldırır (root gerekir). Çalışan LocalDNS durdurulmaz.
func setAutostart(on bool) error {
	if !eng.snapshot().Admin || !linuxOrMacSys() {
		return errors.New(tr("Root gerekli: sudo ./localdns", "Root is required: sudo ./localdns"))
	}
	if on {
		return installService()
	}
	if runtime.GOOS == "darwin" {
		if err := os.Remove(launchPlist); err != nil && !os.IsNotExist(err) {
			return err
		}
	} else if serviceInstalled() {
		_, _ = svcRun("systemctl", "disable", "localdns.service")
		if err := os.Remove(systemdUnit); err != nil && !os.IsNotExist(err) {
			return err
		}
		_, _ = svcRun("systemctl", "daemon-reload")
	}
	if !sameFile(selfExe(), autostartExe()) {
		_ = os.RemoveAll(autostartDir())
	}
	return nil
}

// syncAutostart: açılışta: ayar açıksa kopyayı güncel tutar ve servis silinmişse yeniden ekler
func syncAutostart() {
	cfgMu.Lock()
	on := cfg.AutoStart
	cfgMu.Unlock()
	if !on || !linuxOrMacSys() {
		return
	}
	if err := installCopy(); err != nil {
		applog("[!] Açılışta başlatma: program kopyalanamadı: %v", err)
	}
	if !serviceInstalled() {
		if err := installService(); err != nil {
			applog("[!] Açılışta başlatma servisi eklenemedi: %v", err)
		}
	}
}

func startedHidden() bool { return *autostartFlag }
