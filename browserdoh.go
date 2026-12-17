//go:build !android

// Tarayıcının kendi güvenli DNS'i (DNS-over-HTTPS): açıkken tarayıcı adları LocalDNS'e sormaz, engelli siteler
// algılanmaz ve proxy betiği onları "doğrudan" gönderir. "Bağlıyım ama site açılmıyor" şikayetinin en sık nedeni bu.
// Chromium tabanlı tarayıcılar ayarı "Local State" dosyasında (dns_over_https.mode), Windows'ta kuruluş ilkesi olarak
// da kayıt defterinde tutar; Firefox profilindeki prefs.js'te (network.trr.mode) tutar. Yalnızca okunur, hiçbir şey değiştirilmez.
package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

// dohHit: güvenli DNS'i açık bir tarayıcı ve ayarın yeri (adres çubuğuna yazılacak sayfa)
type dohHit struct {
	Browser  string `json:"browser"`
	Settings string `json:"settings"`
	Policy   bool   `json:"policy,omitempty"` // kuruluş ilkesiyle zorlanmış: kullanıcı kapatamaz
}

type chromium struct {
	name, settings  string
	win, mac, linux []string // Local State dosyasının yolu (kullanıcı klasörüne göre)
	policy          string   // Windows ilke anahtarı (HKLM / HKCU altında)
}

var chromiums = []chromium{
	{"Chrome", "chrome://settings/security",
		[]string{`L|Google\Chrome\User Data`}, []string{"Google/Chrome"}, []string{".config/google-chrome"}, `SOFTWARE\Policies\Google\Chrome`},
	{"Edge", "edge://settings/privacy",
		[]string{`L|Microsoft\Edge\User Data`}, []string{"Microsoft Edge"}, []string{".config/microsoft-edge"}, `SOFTWARE\Policies\Microsoft\Edge`},
	{"Brave", "brave://settings/security",
		[]string{`L|BraveSoftware\Brave-Browser\User Data`}, []string{"BraveSoftware/Brave-Browser"}, []string{".config/BraveSoftware/Brave-Browser"}, `SOFTWARE\Policies\BraveSoftware\Brave`},
	{"Opera", "opera://settings/privacy",
		[]string{`R|Opera Software\Opera Stable`, `R|Opera Software\Opera GX Stable`}, []string{"com.operasoftware.Opera", "com.operasoftware.OperaGX"}, []string{".config/opera"}, ""},
	{"Vivaldi", "vivaldi://settings/privacy",
		[]string{`L|Vivaldi\User Data`}, []string{"Vivaldi"}, []string{".config/vivaldi"}, ""},
	{"Yandex", "browser://settings/system",
		[]string{`L|Yandex\YandexBrowser\User Data`}, []string{"Yandex/YandexBrowser"}, []string{".config/yandex-browser"}, ""},
	{"Chromium", "chrome://settings/security",
		[]string{`L|Chromium\User Data`}, []string{"Chromium"}, []string{".config/chromium", "snap/chromium/common/chromium"}, `SOFTWARE\Policies\Chromium`},
}

// userDirs: tarayıcı ayarlarının durduğu kullanıcı klasörleri. LocalDNS Linux / macOS'ta sudo ile root olarak
// çalışır; ayarlar sudo'yu çağıran kullanıcınındır.
func userHome() string {
	if u := os.Getenv("SUDO_USER"); u != "" && u != "root" {
		if x, err := user.Lookup(u); err == nil && x.HomeDir != "" {
			return x.HomeDir
		}
	}
	h, _ := os.UserHomeDir()
	return h
}

func chromiumDirs(c chromium) []string {
	var out []string
	switch runtime.GOOS {
	case "windows":
		for _, p := range c.win {
			env := map[byte]string{'L': "LOCALAPPDATA", 'R': "APPDATA"}[p[0]]
			if base := os.Getenv(env); base != "" {
				out = append(out, filepath.Join(base, p[2:]))
			}
		}
	case "darwin":
		for _, p := range c.mac {
			out = append(out, filepath.Join(userHome(), "Library", "Application Support", p))
		}
	default:
		for _, p := range c.linux {
			out = append(out, filepath.Join(userHome(), p))
		}
	}
	return out
}

// chromiumMode: Local State'teki dns_over_https.mode ("secure" | "automatic" | "off" | "" = varsayılan)
func chromiumMode(dir string) string {
	f, err := os.Open(filepath.Join(dir, "Local State"))
	if err != nil {
		return ""
	}
	defer f.Close()
	var st struct {
		DoH struct {
			Mode string `json:"mode"`
		} `json:"dns_over_https"`
	}
	_ = json.NewDecoder(io.LimitReader(f, 32<<20)).Decode(&st)
	return st.DoH.Mode
}

func firefoxDirs() []string {
	var roots []string
	switch runtime.GOOS {
	case "windows":
		if a := os.Getenv("APPDATA"); a != "" {
			roots = append(roots, filepath.Join(a, "Mozilla", "Firefox", "Profiles"))
		}
	case "darwin":
		roots = append(roots, filepath.Join(userHome(), "Library", "Application Support", "Firefox", "Profiles"))
	default:
		h := userHome()
		roots = append(roots, filepath.Join(h, ".mozilla", "firefox"), filepath.Join(h, "snap", "firefox", "common", ".mozilla", "firefox"),
			filepath.Join(h, ".var", "app", "org.mozilla.firefox", ".mozilla", "firefox"))
	}
	var out []string
	for _, r := range roots {
		ents, err := os.ReadDir(r)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if e.IsDir() {
				out = append(out, filepath.Join(r, e.Name()))
			}
		}
	}
	return out
}

var trrMode = regexp.MustCompile(`^user_pref\("network\.trr\.mode",\s*(\d+)\);`)

// firefoxTRR: profildeki network.trr.mode (2 = önce DoH, 3 = yalnızca DoH; yoksa 0)
func firefoxTRR(dir string) int {
	f, err := os.Open(filepath.Join(dir, "prefs.js"))
	if err != nil {
		return 0
	}
	defer f.Close()
	sc := bufio.NewScanner(io.LimitReader(f, 16<<20))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		if m := trrMode.FindStringSubmatch(sc.Text()); m != nil {
			return int(m[1][0] - '0')
		}
	}
	return 0
}

func detectBrowserDoH() []dohHit {
	var hits []dohHit
	for _, c := range chromiums {
		if pol, ok := chromiumPolicy(c.policy); ok { // ilke ayarı her zaman kullanıcının seçiminin önüne geçer
			if pol == "secure" {
				hits = append(hits, dohHit{Browser: c.name, Settings: c.settings, Policy: true})
			}
			continue
		}
		for _, d := range chromiumDirs(c) {
			if chromiumMode(d) == "secure" {
				hits = append(hits, dohHit{Browser: c.name, Settings: c.settings})
				break
			}
		}
	}
	for _, d := range firefoxDirs() {
		if m := firefoxTRR(d); m == 2 || m == 3 {
			hits = append(hits, dohHit{Browser: "Firefox", Settings: "about:preferences#privacy"})
			break
		}
	}
	return hits
}

var (
	dohMu    sync.Mutex
	dohCache []dohHit
	dohAt    time.Time
)

// browserDoH: arayüz sık sorar; dosyalar en çok 20 saniyede bir okunur
func browserDoH() []dohHit {
	dohMu.Lock()
	defer dohMu.Unlock()
	if time.Since(dohAt) > 20*time.Second {
		dohCache, dohAt = detectBrowserDoH(), time.Now()
	}
	return dohCache
}

func dohNames(h []dohHit) string {
	n := make([]string, len(h))
	for i, x := range h {
		n[i] = x.Browser
	}
	return strings.Join(n, ", ")
}
