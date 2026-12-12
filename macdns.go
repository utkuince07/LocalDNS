// macOS DNS yönlendirmesi: her açık ağ hizmetinin (Wi-Fi, Ethernet...) DNS sunucusu networksetup ile 127.0.0.1
// yapılır; eski değerler yedeklenir ve kesince aynen geri konur. Komut çalıştırıcı değişken: testler sahte
// networksetup ile her sistemde çalışır.
package main

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
)

const macBackup = "macdns-backup.json"

// macRun: networksetup'ı çalıştırıp çıktısını döner (sysnet_darwin.go gerçeğini koyar)
var macRun = func(args ...string) (string, error) { return "", errors.New("networksetup yok") }

// macServices: açık ağ hizmetleri ("*" ile başlayanlar kapalıdır)
func macServices() ([]string, error) {
	out, err := macRun("-listallnetworkservices")
	if err != nil {
		return nil, err
	}
	var s []string
	for i, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if i == 0 || l == "" || strings.HasPrefix(l, "*") || strings.HasPrefix(l, "An asterisk") {
			continue
		}
		s = append(s, l)
	}
	return s, nil
}

// macGetDNS: hizmetin elle verilmiş DNS sunucuları (boşsa sistem DHCP'den alır)
func macGetDNS(svc string) ([]string, error) {
	out, err := macRun("-getdnsservers", svc)
	if err != nil {
		return nil, err
	}
	var ips []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); net.ParseIP(l) != nil {
			ips = append(ips, l)
		}
	}
	return ips, nil
}

func macSetDNS(svc string, ips []string) error {
	if len(ips) == 0 {
		ips = []string{"Empty"} // elle verilmiş sunucu yok: DHCP'ye dön
	}
	_, err := macRun(append([]string{"-setdnsservers", svc}, ips...)...)
	return err
}

func macBackupPath() string { return filepath.Join(secureDir(), macBackup) }

func macRoute() error {
	if err := os.MkdirAll(secureDir(), 0o700); err != nil {
		return err
	}
	bk := map[string][]string{}
	if b, err := os.ReadFile(macBackupPath()); err == nil {
		_ = json.Unmarshal(b, &bk) // yeniden kurulum: ilk yedek korunur
	}
	svcs, err := macServices()
	if err != nil {
		return err
	}
	if len(svcs) == 0 {
		return errors.New("açık ağ hizmeti bulunamadı")
	}
	for _, s := range svcs {
		if _, ok := bk[s]; ok {
			continue
		}
		ips, err := macGetDNS(s)
		if err != nil {
			return err
		}
		if ips == nil {
			ips = []string{}
		}
		bk[s] = ips
	}
	b, _ := json.Marshal(bk)
	if err := os.WriteFile(macBackupPath(), b, 0o600); err != nil {
		return err
	}
	ok := 0
	for _, s := range svcs {
		if err := macSetDNS(s, []string{"127.0.0.1"}); err != nil {
			applog("[!] %s: %v", s, err)
			continue
		}
		ok++
	}
	if ok == 0 {
		return errors.New("hiçbir ağ hizmetinin DNS'i değiştirilemedi")
	}
	applog("[i] macOS DNS'i LocalDNS'e (127.0.0.1) yönlendirildi: %s", strings.Join(svcs, ", "))
	return nil
}

func macRestore() error {
	b, err := os.ReadFile(macBackupPath())
	if err != nil {
		return nil // yedek yok: geri alınacak bir şey yok
	}
	bk := map[string][]string{}
	if err := json.Unmarshal(b, &bk); err != nil {
		return err
	}
	for s, ips := range bk {
		if err := macSetDNS(s, ips); err != nil {
			applog("[!] %s: %v", s, err) // hizmet bu arada silinmiş olabilir; diğerleri yine geri alınır
		}
	}
	_ = os.Remove(macBackupPath())
	applog("[OK] macOS DNS ayarı geri alındı.")
	return nil
}

// macBackupDNS: yedekteki elle verilmiş sunucular (DHCP'den gelenler scutil'den okunur)
func macBackupDNS() []string {
	b, err := os.ReadFile(macBackupPath())
	if err != nil {
		return nil
	}
	bk := map[string][]string{}
	_ = json.Unmarshal(b, &bk)
	var out []string
	for _, ips := range bk {
		for _, ip := range ips {
			if p := net.ParseIP(ip); p != nil && p.To4() != nil && !p.IsLoopback() {
				out = append(out, ip)
			}
		}
	}
	return out
}

// parseScutilDNS: "scutil --dns" çıktısındaki sunucular (127.0.0.1 hariç)
func parseScutilDNS(out string) []string {
	seen := map[string]bool{}
	var res []string
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "nameserver[") {
			continue
		}
		i := strings.Index(l, ":")
		if i < 0 {
			continue
		}
		ip := strings.TrimSpace(l[i+1:])
		if p := net.ParseIP(ip); p != nil && p.To4() != nil && !p.IsLoopback() && !seen[ip] {
			seen[ip] = true
			res = append(res, ip)
		}
	}
	return res
}
