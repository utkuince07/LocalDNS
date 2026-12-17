//go:build linux && !android && !androidlinux

// Linux masaüstü: sistemin DNS'i LocalDNS'e yönlendirilir, kesince ya da çökmeden sonraki açılışta geri alınır.
//   - systemd-resolved kullanılıyorsa (/etc/resolv.conf 127.0.0.53'ü gösterir): /run altına geçici bir ayar
//     dosyası yazılır (DNS=127.0.0.1, Domains=~.). /run yeniden başlatınca silindiği için çökme sonrası da
//     sistem kendiliğinden eski haline döner.
//   - Değilse /etc/resolv.conf yedeklenip "nameserver 127.0.0.1" yazılır; bağlantı kesilince aynen geri konur.
//
// Testlerde ve -dry ile hiçbir sistem ayarına dokunulmaz (yalnızca kayda yazılır).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// linuxSys: gerçek çalışma (root, -dry yok). main() açılışta belirler.
var linuxSys bool

func linuxOrMacSys() bool { return linuxSys }

// Dosya yolları değişken: testler geçici dosyalarla çalışır.
var (
	resolvConf   = "/etc/resolv.conf"
	resolvedDrop = "/run/systemd/resolved.conf.d/localdns.conf"
	useResolved  = usesResolved
)

const (
	resolvBackup  = "resolv-backup.json"
	resolvContent = "resolv.conf.bak"
)

type resolvState struct {
	Mode string `json:"mode"`           // resolved | file
	Link string `json:"link,omitempty"` // file: /etc/resolv.conf bir bağlantıydıysa hedefi
	Perm uint32 `json:"perm,omitempty"`
}

var linuxMu sync.Mutex

// platformInit: açılışta bir kez. Yönetici (root) mi döner.
func platformInit(dry bool) bool {
	if dry {
		return true
	}
	linuxSys = os.Geteuid() == 0
	if linuxSys {
		adoptPkexecUser()
	}
	if linuxSys && os.Getenv("LOCALAPPDATA") == "" {
		_ = os.Setenv("LOCALAPPDATA", "/var/lib") // ayarlar ve yedekler: /var/lib/LocalDNS
	}
	routeCheck = func([]string) bool { return linuxRouteIntact() }
	return linuxSys
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		if s := strings.TrimSpace(string(out)); s != "" {
			return fmt.Errorf("%s: %s", name, s)
		}
		return fmt.Errorf("%s: %v", name, err)
	}
	return nil
}

// usesResolved: systemd-resolved çalışıyor ve /etc/resolv.conf onun yerel adresini (127.0.0.53) gösteriyor
func usesResolved() bool {
	if exec.Command("systemctl", "is-active", "--quiet", "systemd-resolved").Run() != nil {
		return false
	}
	b, err := os.ReadFile(resolvConf)
	return err == nil && bytes.Contains(b, []byte("127.0.0.53"))
}

func ourResolv() []byte {
	return []byte("# LocalDNS bağlıyken bu dosyayı yazar; bağlantı kesilince eski hali geri konur.\nnameserver 127.0.0.1\noptions edns0 trust-ad\n")
}

func dnsTarget() string {
	if *dnsPort == 53 {
		return "127.0.0.1"
	}
	return fmt.Sprintf("127.0.0.1:%d", *dnsPort)
}

func routeOn(domains []string) bool {
	if !linuxSys {
		return ps("nrpt", domains)
	}
	linuxMu.Lock()
	defer linuxMu.Unlock()
	if err := linuxRoute(); err != nil {
		applog("[HATA] DNS yönlendirmesi kurulamadı: %v", err)
		return false
	}
	return true
}

func linuxRoute() error {
	if err := os.MkdirAll(secureDir(), 0o700); err != nil {
		return err
	}
	bk := filepath.Join(secureDir(), resolvBackup)
	var st resolvState
	if b, err := os.ReadFile(bk); err == nil && json.Unmarshal(b, &st) == nil {
		// zaten kurulu (yeniden kurulum): yedek korunur, yalnızca ayar yeniden yazılır
	} else if useResolved() {
		st = resolvState{Mode: "resolved"}
	} else {
		st = resolvState{Mode: "file"}
		fi, err := os.Lstat(resolvConf)
		if err != nil {
			return err
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			st.Link, _ = os.Readlink(resolvConf)
		} else {
			old, err := os.ReadFile(resolvConf)
			if err != nil {
				return err
			}
			st.Perm = uint32(fi.Mode().Perm())
			if err := os.WriteFile(filepath.Join(secureDir(), resolvContent), old, 0o600); err != nil {
				return err
			}
		}
	}
	b, _ := json.Marshal(st)
	if err := os.WriteFile(bk, b, 0o600); err != nil {
		return err
	}
	if st.Mode == "resolved" {
		if err := os.MkdirAll(filepath.Dir(resolvedDrop), 0o755); err != nil {
			return err
		}
		conf := "# LocalDNS bağlıyken yazılır, kesince silinir.\n[Resolve]\nDNS=" + dnsTarget() + "\nDomains=~.\nDNSSEC=no\nDNSOverTLS=no\nCache=no\n"
		if err := os.WriteFile(resolvedDrop, []byte(conf), 0o644); err != nil {
			return err
		}
		if err := run("systemctl", "restart", "systemd-resolved"); err != nil {
			return err
		}
		_ = run("resolvectl", "flush-caches")
		applog("[i] systemd-resolved, LocalDNS'e (%s) yönlendirildi.", dnsTarget())
		return nil
	}
	tmp := resolvConf + ".localdns"
	if err := os.WriteFile(tmp, ourResolv(), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, resolvConf); err != nil { // bağlantıysa bağlantının yerine dosya konur
		_ = os.Remove(tmp)
		return err
	}
	applog("[i] /etc/resolv.conf, LocalDNS'e (127.0.0.1) yönlendirildi.")
	return nil
}

// linuxRouteIntact: yönlendirme hâlâ yerinde mi (ağ yöneticisi resolv.conf'u yeniden yazmış olabilir)
func linuxRouteIntact() bool {
	if !linuxSys {
		return true
	}
	b, err := os.ReadFile(filepath.Join(secureDir(), resolvBackup))
	var st resolvState
	if err != nil || json.Unmarshal(b, &st) != nil {
		return true
	}
	if st.Mode == "resolved" {
		_, err := os.Stat(resolvedDrop)
		return err == nil
	}
	cur, err := os.ReadFile(resolvConf)
	return err == nil && bytes.Equal(cur, ourResolv())
}

// pacOn: Linux'ta tarayıcı proxy'si kendiliğinden ayarlanmaz; DNS yönlendirmesi tarayıcıları da kapsar.
// İstenirse tarayıcıya elle http://127.0.0.1:8153/proxy.pac verilebilir.
func pacOn() bool {
	if !linuxSys {
		return ps("pac", nil)
	}
	return true
}

func sysRestore() bool {
	if !linuxSys {
		return ps("restore", nil)
	}
	linuxMu.Lock()
	defer linuxMu.Unlock()
	if err := linuxRestore(); err != nil {
		applog("[HATA] DNS ayarı geri alınamadı: %v", err)
		return false
	}
	return true
}

func linuxRestore() error {
	bk := filepath.Join(secureDir(), resolvBackup)
	b, err := os.ReadFile(bk)
	if err != nil {
		// yedek yok: yalnızca bizim resolved ayarımız kalmışsa kaldır
		if os.Remove(resolvedDrop) == nil {
			_ = run("systemctl", "restart", "systemd-resolved")
		}
		return nil
	}
	var st resolvState
	if err := json.Unmarshal(b, &st); err != nil {
		return err
	}
	switch {
	case st.Mode == "resolved":
		if err := os.Remove(resolvedDrop); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := run("systemctl", "restart", "systemd-resolved"); err != nil {
			return err
		}
	case st.Link != "":
		cur, _ := os.ReadFile(resolvConf)
		if bytes.Equal(cur, ourResolv()) || os.IsNotExist(statErr(resolvConf)) {
			_ = os.Remove(resolvConf)
			if err := os.Symlink(st.Link, resolvConf); err != nil {
				return err
			}
		}
	default:
		old, err := os.ReadFile(filepath.Join(secureDir(), resolvContent))
		if err != nil {
			return err
		}
		cur, _ := os.ReadFile(resolvConf)
		// ağ yöneticisi arada kendi dosyasını yazdıysa ona dokunulmaz
		if bytes.Equal(cur, ourResolv()) || len(cur) == 0 {
			perm := os.FileMode(st.Perm)
			if perm == 0 {
				perm = 0o644
			}
			tmp := resolvConf + ".localdns"
			if err := os.WriteFile(tmp, old, perm); err != nil {
				return err
			}
			if err := os.Rename(tmp, resolvConf); err != nil {
				return err
			}
		}
	}
	_ = os.Remove(filepath.Join(secureDir(), resolvContent))
	_ = os.Remove(bk)
	applog("[OK] Sistemin DNS ayarı geri alındı.")
	return nil
}

func statErr(p string) error { _, err := os.Lstat(p); return err }

func flushSystemDNS() {
	if linuxSys {
		_ = exec.Command("resolvectl", "flush-caches").Run()
	}
}

// openUI: arayüzü sudo'yu çalıştıran kullanıcının tarayıcısında açmayı dener (olmazsa adres yazılıdır)
func openUI(url string) {
	uid, user := os.Getenv("SUDO_UID"), os.Getenv("SUDO_USER")
	var cmd *exec.Cmd
	if linuxSys && user != "" && user != "root" {
		env := []string{"XDG_RUNTIME_DIR=/run/user/" + uid, "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/" + uid + "/bus"}
		for _, k := range []string{"DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY"} {
			if v := os.Getenv(k); v != "" {
				env = append(env, k+"="+v)
			}
		}
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			env = append(env, "DISPLAY=:0")
		}
		args := append([]string{"-u", user, "--", "env"}, env...)
		cmd = exec.Command("runuser", append(args, "xdg-open", url)...)
	} else {
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Stdout, cmd.Stderr = nil, nil
	if cmd.Start() == nil {
		go func() {
			t := time.AfterFunc(20*time.Second, func() { _ = cmd.Process.Kill() })
			_ = cmd.Wait()
			t.Stop()
		}()
	}
}

func platformDNSServers() []string { return nil }

// adoptPkexecUser: menüdeki kısayol LocalDNS'i "pkexec" ile açar. pkexec ortamı siler ve SUDO_USER vermez;
// arayüzün ve tepsi simgesinin açan kullanıcının masaüstünde açılması için onu PKEXEC_UID'den bulur.
func adoptPkexecUser() {
	if os.Getenv("SUDO_USER") != "" {
		return
	}
	uid := os.Getenv("PKEXEC_UID")
	if uid == "" || uid == "0" {
		return
	}
	u, err := user.LookupId(uid)
	if err != nil || u.Username == "" {
		return
	}
	_ = os.Setenv("SUDO_USER", u.Username)
	_ = os.Setenv("SUDO_UID", uid)
	run := "/run/user/" + uid
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		if _, err := os.Stat(run + "/wayland-0"); err == nil {
			_ = os.Setenv("WAYLAND_DISPLAY", "wayland-0")
		}
	}
	if os.Getenv("XAUTHORITY") == "" {
		for _, x := range []string{run + "/gdm/Xauthority", filepath.Join(u.HomeDir, ".Xauthority")} {
			if _, err := os.Stat(x); err == nil {
				_ = os.Setenv("XAUTHORITY", x)
				break
			}
		}
	}
}
