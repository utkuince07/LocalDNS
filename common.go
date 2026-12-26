// LocalDNS: Discord'u ve erişim engelli siteleri açan DNS + DPI aşma uygulaması (Windows: tek mod, Discord + Web).
// Ortak parçalar: bayraklar, yollar, kayıt, ayarlar, PowerShell betiği.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed localdns.ps1
var ps1Source string

//go:embed ui.html
var uiHTML string // string: salt okunur bölümde durur, her istekte kopyalanmaz

// Test bayrakları (Windows'ta varsayılanlar kullanılır)
var (
	dnsPort      = flag.Int("port", 53, "DNS portu")
	uiPort       = flag.Int("ui", 8053, "arayüz/API portu")
	tlsPort      = flag.Int("tls", 443, "yerel 443 dinleyicisi")
	proxyPort    = flag.Int("proxy", 8153, "CONNECT proxy portu (Web modu)")
	fragFlag     = flag.String("frag", "both", "ilk denenecek parçalama: both|tcp|none")
	delayMs      = flag.Int("delay", 5, "parçalar arası bekleme (ms)")
	helloTimeout = flag.Duration("hello-timeout", 5*time.Second, "ServerHello bekleme süresi")
	startFlag    = flag.String("start", "", "açılınca başlat: discord|web")
)

var dataDir string

func initPaths() {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		// Kullanıcının kendi ayar klasörü; /tmp herkesin yazabildiği ortak bir yer (bağlantı / symlink saldırısı)
		if d, err := os.UserConfigDir(); err == nil && d != "" {
			base = d
		} else {
			base = os.TempDir()
		}
	}
	dataDir = filepath.Join(base, "LocalDNS")
	_ = os.MkdirAll(dataDir, 0o700)
	// Kayıtlar ve geçmiş ziyaret edilen adları içerir: Linux / macOS'ta yalnızca sahibi (root) okuyabilsin.
	// Windows'ta %LOCALAPPDATA% zaten kullanıcıya özel; bu çağrı orada bir şey değiştirmez.
	_ = os.Chmod(dataDir, 0o700)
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
	Mode string `json:"mode"` // discord | web (eski sürümlerden kalan diğer değerler yok sayılır)
	// Seçili DNS sağlayıcıları (boşsa Cloudflare) ve isteğe bağlı özel DoH adresi
	DNS       []string `json:"dns,omitempty"`
	DNSCustom string   `json:"dnsCustom,omitempty"`
	// Bu bilgisayarda doğrudan yazılan DNS yönlendirmesi tutmadı: PowerShell ile kurulur (Windows)
	NrptPS bool `json:"nrptPS,omitempty"`
	// Reklam engelleyici: açık mı, liste seviyesi (normal | pro), izin verilen siteler
	AdBlock bool     `json:"adBlock,omitempty"`
	AdLevel string   `json:"adLevel,omitempty"`
	AdAllow []string `json:"adAllow,omitempty"`
	// Zararlı site koruması (dolandırıcılık, oltalama, virüs adresleri)
	Threat bool `json:"threat,omitempty"`
	// Bağlanırken en hızlı DNS sunucularını kendisi seçer
	DNSAuto bool `json:"dnsAuto,omitempty"`
	// Windows açılınca tepside başlar; LocalDNS açılınca son modla bağlanır
	AutoStart   bool `json:"autoStart,omitempty"`
	AutoConnect bool `json:"autoConnect,omitempty"`
	// Bağlantı uyarıları (kopma, geri gelme) kapalı mı
	NoNotify bool `json:"noNotify,omitempty"`
	// Windows: açılışta yönetici izni isteme, normal modda (yalnızca proxy ayarı) çalış
	NoAdmin bool `json:"noAdmin,omitempty"`
	Hotkey  bool `json:"hotkey,omitempty"` // Windows: Ctrl+Alt+D ile bağlan / kes
	// Görünüm: tema (dark | light | system) ve dil (tr | en)
	Theme string `json:"theme,omitempty"`
	Lang  string `json:"lang,omitempty"`
	// Windows: görev çubuğu ve tepsi simgesinin rengi ("" = mavi, asıl simge)
	IconColor string `json:"iconColor,omitempty"`
	// Yenilikler penceresi gösterilmiş son sürüm
	SeenVersion string `json:"seenVersion,omitempty"`
}

// whatsNew: güncellemeden sonra ilk açılışta arayüzün göstereceği sürüm ("" = gösterme). Arayüz gösterince
// /api/whatsnew/seen ile kapatılır; pencere hiç açılmadıysa sonraki açılışta yine gösterilir.
var whatsNew string

func checkWhatsNew(hadConfig bool) {
	cfgMu.Lock()
	seen := cfg.SeenVersion
	if appVersion == "dev" || seen == appVersion {
		cfgMu.Unlock()
		return
	}
	if !hadConfig || (seen != "" && !newer(appVersion, seen)) {
		// ilk kurulum ya da eski sürüme dönüş: gösterilecek yenilik yok
		cfg.SeenVersion = appVersion
		cfgMu.Unlock()
		saveConfig()
		return
	}
	whatsNew = appVersion
	cfgMu.Unlock()
}

// uiLangs: arayüz dilleri (ui.html ve app.html'deki LANGS ile aynı sırada)
var uiLangs = []string{"tr", "en", "es", "de", "fr", "pt", "it", "ru", "ar", "zh", "ja", "ko", "hi", "bn", "id", "vi"}

// tr: motorun yazdığı bir metnin seçili dildeki hali. Kayıt satırları ve bildirimler Türkçe ya da İngilizcedir;
// diğer diller seçiliyse İngilizce gösterilir.
func tr(trText, enText string) string {
	cfgMu.Lock()
	en := cfg.Lang != "" && cfg.Lang != "tr"
	cfgMu.Unlock()
	if en {
		return enText
	}
	return trText
}

var (
	cfgMu sync.Mutex
	cfg   = Config{Mode: "web"}
)

func loadConfig() {
	b, err := os.ReadFile(filepath.Join(dataDir, "config.json"))
	if err == nil {
		_ = json.Unmarshal(b, &cfg)
	}
	cfg.Mode = normMode(cfg.Mode)
	checkWhatsNew(err == nil)
}

func saveConfig() {
	cfgMu.Lock()
	b, _ := json.MarshalIndent(cfg, "", "  ")
	cfgMu.Unlock()
	_ = os.WriteFile(filepath.Join(dataDir, "config.json"), b, 0o644)
}

// Windows'ta tek mod var: "web" = Discord (ses dahil) + erişim engelli siteler birlikte. Eski sürümlerin
// "discord" değeri (ayar dosyası, ayar dışa aktarımı, güncelleyicinin -start bayrağı) aynı moda çevrilir.
func validMode(m string) bool { return m == "discord" || m == "web" }

func normMode(string) string { return "web" }

var modeNames = map[string]string{"web": "Discord + Web"}

// ---------- PowerShell betiği (NRPT / PAC ayarla, geri al) ----------
// Betik diske yazılmaz: yönetici olarak çalışan PowerShell'e ortam değişkeniyle verilir. Böylece başka bir
// program betiği çalıştırılmadan önce değiştiremez. Modüller yalnızca Windows'un kendi klasöründen yüklenir
// (kullanıcının Belgeler klasörüne konmuş sahte bir "DnsClient" modülü yüklenemez).

// psInvocation: powershell.exe'nin argümanları ve ek ortam değişkenleri (test edilebilsin diye ayrı).
func psInvocation(script string, extraEnv ...string) (args []string, env []string) {
	args = []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command",
		"$env:PSModulePath = $PSHOME + '\\Modules'; " + script}
	for _, kv := range os.Environ() {
		k := strings.ToUpper(strings.SplitN(kv, "=", 2)[0])
		if k == "PSMODULEPATH" || k == "PROGRAMDATA" || strings.HasPrefix(k, "LOCALDNS_") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "PSModulePath="+psModulePath(), "ProgramData="+programData())
	return args, append(env, extraEnv...)
}

func psCommand(script string, extraEnv ...string) *exec.Cmd {
	args, env := psInvocation(script, extraEnv...)
	cmd := exec.Command(sysExe("powershell"), args...)
	cmd.Env = env
	hideWindow(cmd)
	return cmd
}

const psRunScript = "& ([scriptblock]::Create($env:LOCALDNS_PS1)) -Action $env:LOCALDNS_ACTION -Domains $env:LOCALDNS_DOMAINS"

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
	out, err := psCommand(psRunScript,
		"LOCALDNS_PS1="+ps1Source, "LOCALDNS_ACTION="+action, "LOCALDNS_DOMAINS="+strings.Join(domains, ",")).CombinedOutput()
	for _, l := range strings.Split(strings.ReplaceAll(string(out), "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			applog("    %s", l)
		}
	}
	return err == nil
}

// runHidden: Windows'un kendi programını (System32'den, PATH'e bakmadan) penceresiz çalıştırır.
func runHidden(name string, args ...string) {
	cmd := exec.Command(sysExe(name), args...)
	hideWindow(cmd)
	_ = cmd.Run()
}

func hasLeftovers() bool {
	if userLeftovers() {
		return true
	}
	for _, f := range []string{"dns-backup.json", "pac-backup.json", "nrpt-active", "resolv-backup.json", "macdns-backup.json"} {
		if _, err := os.Stat(filepath.Join(secureDir(), f)); err == nil {
			return true
		}
	}
	return false
}

// upKeepAlive: dışarıya açılan TCP bağlantılarının canlı tutma yoklama aralığı (0 = Go'nun varsayılanı, 15 sn;
// telefonda -1 = kapalı, bekleyen her bağlantı radyoyu uyandırıp pil harcamasın)
var upKeepAlive time.Duration

// dialNet: motorun dışarıya açtığı bağlantılar (canlı tutma ayarıyla)
func dialNet(ctx context.Context, network, addr string, timeout time.Duration) (net.Conn, error) {
	d := net.Dialer{Timeout: timeout, KeepAlive: upKeepAlive}
	return d.DialContext(ctx, network, addr)
}
