// LocalDNS: Discord / Oyun / Web modlu, yalnızca seçili adresleri yönlendiren DNS + DPI aşma uygulaması.
// Ortak parçalar: bayraklar, yollar, kayıt, ayarlar, PowerShell betiği.
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed localdns.ps1
var ps1Source []byte

//go:embed ui.html
var uiHTML []byte

// Test bayrakları (Windows'ta varsayılanlar kullanılır)
var (
	dnsPort      = flag.Int("port", 53, "DNS portu")
	uiPort       = flag.Int("ui", 8053, "arayüz/API portu")
	proxyPort    = flag.Int("proxy", 8153, "CONNECT proxy portu")
	tlsPort      = flag.Int("tls", 443, "yerel 443 dinleyicisi")
	fragFlag     = flag.String("frag", "both", "ilk denenecek parçalama: both|tcp|none")
	delayMs      = flag.Int("delay", 5, "parçalar arası bekleme (ms)")
	helloTimeout = flag.Duration("hello-timeout", 5*time.Second, "ServerHello bekleme süresi")
	startFlag    = flag.String("start", "", "açılınca başlat: discord|oyun|web")
)

var dataDir string

func initPaths() {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	dataDir = filepath.Join(base, "LocalDNS")
	_ = os.MkdirAll(dataDir, 0o755)
	if fi, err := os.Stat(logFile()); err == nil && fi.Size() > 1<<20 {
		_ = os.Remove(logFile())
	}
}

func logFile() string { return filepath.Join(dataDir, "log.txt") }

// ---------- Kayıt ----------
var (
	logMu    sync.Mutex
	logLines []string
)

func applog(format string, a ...any) {
	msg := fmt.Sprintf(format, a...)
	now := time.Now()
	line := now.Format("15:04:05") + "  " + msg
	logMu.Lock()
	logLines = append(logLines, line)
	if len(logLines) > 200 {
		logLines = logLines[len(logLines)-200:]
	}
	logMu.Unlock()
	if f, err := os.OpenFile(logFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		_, _ = f.WriteString(now.Format("2006-01-02 ") + line + "\r\n")
		_ = f.Close()
	}
	if consoleLog {
		fmt.Println(line)
	}
}

func recentLog(n int) []string {
	logMu.Lock()
	defer logMu.Unlock()
	if len(logLines) <= n {
		return append([]string(nil), logLines...)
	}
	return append([]string(nil), logLines[len(logLines)-n:]...)
}

// ---------- Ayarlar (%LOCALAPPDATA%\LocalDNS\config.json) ----------
type Config struct {
	Mode    string   `json:"mode"`
	Domains []string `json:"domains"`
	Zapret  *bool    `json:"zapret,omitempty"`
	// Ses aşma yöntemi (1-3); 0 = varsayılan (1)
	ZapretProfile int `json:"zapretProfile,omitempty"`
}

var (
	cfgMu sync.Mutex
	cfg   = Config{Mode: "discord"}
)

func loadConfig() {
	if b, err := os.ReadFile(filepath.Join(dataDir, "config.json")); err == nil {
		_ = json.Unmarshal(b, &cfg)
	}
	if !validMode(cfg.Mode) {
		cfg.Mode = "discord"
	}
}

func saveConfig() {
	cfgMu.Lock()
	b, _ := json.MarshalIndent(cfg, "", "  ")
	cfgMu.Unlock()
	_ = os.WriteFile(filepath.Join(dataDir, "config.json"), b, 0o644)
}

func zapretEnabled() bool {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return cfg.Zapret != nil && *cfg.Zapret // varsayılan kapalı: yalnızca ses bağlanmıyorsa açılır
}

func zapretProfile() int {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	if cfg.ZapretProfile < 1 || cfg.ZapretProfile > len(zapretProfiles) {
		return 1
	}
	return cfg.ZapretProfile
}

func validMode(m string) bool { return m == "discord" || m == "oyun" || m == "web" }

var modeNames = map[string]string{"discord": "Discord", "oyun": "Oyun", "web": "Web"}

// ---------- PowerShell betiği (NRPT / PAC ayarla, geri al) ----------
var ps1Path string

func writePS1() {
	ps1Path = filepath.Join(os.TempDir(), "localdns.ps1")
	if err := os.WriteFile(ps1Path, ps1Source, 0o644); err != nil {
		applog("[!] localdns.ps1 yazılamadı: %v", err)
	}
}

// ps betiği çalıştırır; çıktısını kayda yazar. Başarılıysa true.
func ps(action string, domains []string) bool {
	if !isWindows {
		extra := ""
		if len(domains) > 0 {
			extra = " " + strings.Join(domains, ",")
		}
		applog("[test] ps %s%s", action, extra)
		return true
	}
	args := []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-File", ps1Path, "-Action", action}
	if len(domains) > 0 {
		args = append(args, "-Domains", strings.Join(domains, ","))
	}
	cmd := exec.Command("powershell", args...)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	for _, l := range strings.Split(strings.ReplaceAll(string(out), "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			applog("    %s", l)
		}
	}
	return err == nil
}

func runHidden(name string, args ...string) {
	cmd := exec.Command(name, args...)
	hideWindow(cmd)
	_ = cmd.Run()
}

func hasLeftovers() bool {
	pd := os.Getenv("ProgramData")
	if pd == "" {
		pd = `C:\ProgramData`
	}
	for _, f := range []string{"dns-backup.json", "pac-backup.json", "nrpt-active"} {
		if _, err := os.Stat(filepath.Join(pd, "LocalDNS", f)); err == nil {
			return true
		}
	}
	return false
}
