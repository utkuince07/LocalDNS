//go:build darwin

// macOS: sudo ./localdns ile çalışır, arayüz tarayıcıda açılır. Bağlanınca ağ hizmetlerinin DNS'i 127.0.0.1
// yapılır (macdns.go), kesince ve çökmeden sonraki açılışta geri alınır. -dry ile sistem ayarına dokunulmaz.
package main

import (
	"os"
	"os/exec"
	"sync"
	"time"
)

var (
	macSys bool // gerçek çalışma (root, -dry yok)
	macMu  sync.Mutex
)

func linuxOrMacSys() bool { return macSys }

func platformInit(dry bool) bool {
	noZapret = true
	macRun = func(args ...string) (string, error) {
		out, err := exec.Command("/usr/sbin/networksetup", args...).CombinedOutput()
		return string(out), err
	}
	if dry {
		return true
	}
	macSys = os.Geteuid() == 0
	if macSys && os.Getenv("LOCALAPPDATA") == "" {
		_ = os.Setenv("LOCALAPPDATA", "/Library/Application Support") // ayarlar ve yedekler
	}
	return macSys
}

func routeOn(domains []string) bool {
	if !macSys {
		return ps("nrpt", domains)
	}
	macMu.Lock()
	defer macMu.Unlock()
	if err := macRoute(); err != nil {
		applog("[HATA] DNS yönlendirmesi kurulamadı: %v", err)
		return false
	}
	flushSystemDNS()
	return true
}

// pacOn: tarayıcı proxy'si kendiliğinden ayarlanmaz; DNS yönlendirmesi tarayıcıları da kapsar
func pacOn() bool {
	if !macSys {
		return ps("pac", nil)
	}
	return true
}

func sysRestore() bool {
	if !macSys {
		return ps("restore", nil)
	}
	macMu.Lock()
	defer macMu.Unlock()
	if err := macRestore(); err != nil {
		applog("[HATA] DNS ayarı geri alınamadı: %v", err)
		return false
	}
	flushSystemDNS()
	return true
}

func flushSystemDNS() {
	if macSys {
		_ = exec.Command("/usr/bin/dscacheutil", "-flushcache").Run()
		_ = exec.Command("/usr/bin/killall", "-HUP", "mDNSResponder").Run()
	}
}

// platformDNSServers: sağlayıcının DNS'i (engel algılama için): yedekteki elle verilmiş sunucular, yoksa scutil
func platformDNSServers() []string {
	if ips := macBackupDNS(); len(ips) > 0 {
		return ips
	}
	out, err := exec.Command("/usr/sbin/scutil", "--dns").Output()
	if err != nil {
		return nil
	}
	return parseScutilDNS(string(out))
}

// openUI: sudo'yu çalıştıran kullanıcının tarayıcısında açar
func openUI(url string) {
	var cmd *exec.Cmd
	if u := os.Getenv("SUDO_USER"); macSys && u != "" && u != "root" {
		cmd = exec.Command("/usr/bin/sudo", "-u", u, "/usr/bin/open", url)
	} else {
		cmd = exec.Command("/usr/bin/open", url)
	}
	if cmd.Start() == nil {
		go func() {
			t := time.AfterFunc(20*time.Second, func() { _ = cmd.Process.Kill() })
			_ = cmd.Wait()
			t.Stop()
		}()
	}
}
