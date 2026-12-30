// Arayüz ve API (yalnızca 127.0.0.1). Pencere bu adresi içeriden yükler; Web modunda PAC dosyasını da verir.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var hostOK = regexp.MustCompile(`^(127\.0\.0\.1|localhost)(:\d+)?$`)

// Pencere kapatma isteği (main_windows.go doldurur)
var quitFn = func() {}

// quitApp: LocalDNS'i kapatır (pencere / tepsi yoluyla). Pencere hiç açılamadıysa ya da takıldıysa süreç 10 sn
// sonra ayarları geri alıp kendisi çıkar: güncellemede yeni sürüm eskisinin kapanmasını bekler.
func quitApp() {
	quitFn()
	go func() {
		time.Sleep(10 * time.Second)
		applog("[!] Pencere kapanmadı; LocalDNS kendini kapatıyor.")
		eng.Shutdown()
		os.Exit(0)
	}()
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	send := func(code int, ctype, body string) {
		w.Header().Set("content-type", ctype)
		w.Header().Set("cache-control", "no-store")
		w.Header().Set("x-content-type-options", "nosniff")
		w.Header().Set("x-frame-options", "DENY") // başka bir site arayüzü çerçeve içinde açamasın
		w.Header().Set("content-security-policy", "frame-ancestors 'none'")
		w.Header().Set("referrer-policy", "no-referrer")
		w.WriteHeader(code)
		_, _ = io.WriteString(w, body)
	}
	js := func(v any) {
		b, _ := json.Marshal(v)
		send(200, "application/json", string(b))
	}
	if !hostOK.MatchString(r.Host) {
		send(403, "text/plain", "yasak")
		return
	}
	// Ayar okuyan ve değiştiren her istek bu oturumun anahtarını ister (bkz. apikey.go)
	if needsKey(r.URL.Path) && !keyOK(r) {
		send(401, "text/plain", "anahtar gerekli")
		return
	}
	switch r.URL.Path {
	case "/":
		send(200, "text/html; charset=utf-8", uiHTML)
		return
	case "/i18n/es.js", "/i18n/de.js", "/i18n/fr.js", "/i18n/pt.js", "/i18n/it.js", "/i18n/ru.js", "/i18n/ar.js", "/i18n/zh.js",
		"/i18n/ja.js", "/i18n/ko.js", "/i18n/hi.js", "/i18n/bn.js", "/i18n/id.js", "/i18n/vi.js":
		c := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/i18n/"), ".js")
		b, err := i18nFS.ReadFile("i18n/" + c + ".json")
		if err != nil {
			send(404, "text/plain", "yok")
			return
		}
		send(200, "text/javascript; charset=utf-8", "LDL("+strconv.Quote(c)+","+string(b)+");")
		return
	case "/proxy.pac":
		if pacFetches.Add(1) == 1 {
			ua := r.Header.Get("User-Agent")
			if len(ua) > 80 {
				ua = ua[:80]
			}
			applog("[OK] Tarayıcı proxy betiğini aldı (%s)", ua)
		}
		send(200, "application/x-ns-proxy-autoconfig", pac())
		return
	case "/api/show": // ikinci kez açılan LocalDNS: pencere öne gelsin (Tauri penceresi durumu izler)
		if r.Method == "POST" && r.Header.Get("x-localdns") == "1" {
			showReq.Add(1)
			js(map[string]bool{"ok": true})
			return
		}
		send(404, "text/plain", "yok")
		return
	case "/api/ping":
		js(map[string]string{"app": "localdns"})
		return
	case "/api/tray":
		// Tepsi simgesi (Tauri penceresi, Linux / macOS tepsisi): yalnızca simgenin ve menünün ihtiyacı olan küçük
		// durum. "h" son alınan durumun özetidir: durum değişene kadar (en çok trayWait) cevap bekletilir.
		// Böylece tepsi her saniye sormaz; değişiklik ise en geç trayTick içinde ulaşır. Arayüz açık sayılmaz.
		prev := r.URL.Query().Get("h")
		limit := time.Now().Add(trayWait)
		for {
			body, h := traySnap()
			if h != prev || time.Now().After(limit) {
				send(200, "application/json", body)
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-time.After(trayTick):
			}
		}
	case "/api/stats":
		if r.URL.Query().Get("tray") == "" { // tepsi simgesinin yoklaması arayüz açık sayılmaz (ölçümler boşuna çalışmasın)
			markUI()
		}
		s := eng.snapshot()
		n := stats.total.Load()
		avg := int64(0)
		if n > 0 {
			avg = stats.sumMs.Load() / n
		}
		runFor := int64(0)
		if s.Since > 0 {
			runFor = time.Now().Unix() - s.Since
		}
		stats.mu.Lock()
		recent := append([]recentItem{}, stats.recent[:min(25, len(stats.recent))]...)
		stats.mu.Unlock()
		voiceMu.Lock()
		v := voice
		voiceMu.Unlock()
		learnMu.Lock()
		strat := map[string]string{}
		for k, x := range learned {
			strat[k] = x
		}
		learnMu.Unlock()
		js(map[string]any{
			"state": s.State, "mode": s.Mode, "msg": s.Msg, "admin": s.Admin,
			"version": appVersion, "dns": dnsStatus(), "pacFetches": pacFetches.Load(), "webBlocked": blockedNames(), "showReq": showReq.Load(), "browserConns": browserConns.Load(), "browserDoH": browserDoH(), "bypass": bypassSnapshot(),
			"runFor": runFor,
			"total":  n, "hits": stats.hits.Load(), "errors": stats.errors.Load(), "tunnels": stats.tunnels.Load(),
			"failures": stats.failures.Load(), "cached": cacheSize(), "avgMs": avg,
			"voice": v, "strategies": strat, "recent": recent, "log": recentLog(60), "adblock": adSnapshot(),
			"threat": threatSnapshot(), "alert": alertSnapshot(), "speed": speedSnapshot(),
			"prefs": uiPrefs(), "blocked": recentBlocked(), "in": tunIn.Load(), "out": tunOut.Load(), "platform": runtime.GOOS,
		})
		return
	case "/api/history":
		js(historyView())
		return
	case "/api/report":
		js(map[string]string{"text": reportText()})
		return
	}
	// Durum değiştiren istekler yalnızca POST (anahtar yukarıda denetlendi)
	if r.Method != "POST" {
		send(404, "text/plain", "yok")
		return
	}
	if r.URL.Path == "/api/report/issue" {
		u := issueURL(platformName(), reportText())
		openURL(u)
		js(map[string]string{"url": u})
		return
	}
	if r.URL.Path == "/api/settings/import" {
		b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		st, err := parseSettings(b)
		if err == nil {
			err = eng.importSettings(st)
		}
		if err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		js(map[string]bool{"ok": true})
		return
	}
	var body struct {
		Theme   string   `json:"theme"`
		Lang    string   `json:"lang"`
		Icon    string   `json:"iconColor"`
		Path    string   `json:"path"`
		Mode    string   `json:"mode"`
		Enabled bool     `json:"enabled"`
		Force   bool     `json:"force"`
		Version string   `json:"version"`
		Servers []string `json:"servers"`
		Custom  string   `json:"custom"`
		Host    string   `json:"host"`
		Fix     string   `json:"fix"`
		Level   string   `json:"level"`
		Allow   []string `json:"allow"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 10000)).Decode(&body)
	mode := body.Mode
	mode = normMode(mode)
	switch r.URL.Path {
	case "/api/start":
		eng.Start(mode)
	case "/api/stop":
		eng.Stop()
	case "/api/repair":
		eng.Repair()
	case "/api/dns":
		ids, cu, err := setDNSServers(body.Servers, body.Custom)
		if err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		cfgMu.Lock()
		cfg.DNS, cfg.DNSCustom = ids, cu
		cfgMu.Unlock()
		saveConfig()
		applog("[i] DNS sunucusu: %s", dnsLabel())
		go probe()
	case "/api/update":
		js(checkUpdate(body.Force))
		return
	case "/api/update/apply":
		if err := startUpdate(body.Version); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
	case "/api/adblock":
		eng.SetAdblock(body.Enabled, body.Level, body.Allow)
		js(adSnapshot())
		return
	case "/api/adblock/update":
		go loadAdList(true)
		if thrF.on.Load() {
			go thrF.load(true)
		}
	case "/api/threat":
		eng.SetThreat(body.Enabled)
		js(threatSnapshot())
		return
	case "/api/dns/auto":
		cfgMu.Lock()
		cfg.DNSAuto = body.Enabled
		cfgMu.Unlock()
		saveConfig()
		if body.Enabled {
			applog("%s", tr("[i] DNS sunucusu otomatik seçilecek (en hızlı iki sunucu).", "[i] DNS server will be picked automatically (fastest two)."))
			res := autoPickDNS()
			js(res)
			return
		}
		cfgMu.Lock()
		ids, cu := cfg.DNS, cfg.DNSCustom
		cfgMu.Unlock()
		_, _, _ = setDNSServers(ids, cu)
		applog(tr("[i] DNS sunucusu: %s", "[i] DNS server: %s"), dnsLabel())
	case "/api/dns/speed":
		_, cu := dnsSelection()
		res := dnsSpeedTest(cu)
		speedMu.Lock()
		lastSpeed = res
		speedMu.Unlock()
		js(res)
		return
	case "/api/autostart":
		if body.Enabled && !autostartSupported() {
			js(map[string]string{"error": tr("Bu sürümde açılışta başlatma yok.", "Start at boot isn't available in this version.")})
			return
		}
		if err := setAutostart(body.Enabled); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		cfgMu.Lock()
		cfg.AutoStart = body.Enabled
		cfgMu.Unlock()
		saveConfig()
		applog(tr("[i] Açılışta başlatma: %s", "[i] Start at boot: %s"), onOff(body.Enabled))
	case "/api/elevate": // Tam moda geç: yönetici izniyle yeniden açılır
		if err := elevateNow(); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
	case "/api/noadmin": // açılışta yönetici izni isteme (normal mod)
		cfgMu.Lock()
		cfg.NoAdmin = body.Enabled
		cfgMu.Unlock()
		saveConfig()
		applog(tr("[i] Açılışta yönetici izni isteme: %s", "[i] Don't ask for administrator permission at start: %s"), onOff(body.Enabled))
	case "/api/autoconnect":
		cfgMu.Lock()
		cfg.AutoConnect = body.Enabled
		cfgMu.Unlock()
		saveConfig()
	case "/api/allow":
		if err := allowHost(body.Host); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
	case "/api/hotkey":
		if err := setHotkey(body.Enabled); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		cfgMu.Lock()
		cfg.Hotkey = body.Enabled
		cfgMu.Unlock()
		saveConfig()
		applog(tr("[i] Kısayol tuşu (%s): %s", "[i] Shortcut (%s): %s"), hotkeyLabel, onOff(body.Enabled))
	case "/api/notify":
		cfgMu.Lock()
		cfg.NoNotify = !body.Enabled
		cfgMu.Unlock()
		saveConfig()
	case "/api/prefs":
		cfgMu.Lock()
		if validTheme(body.Theme) {
			cfg.Theme = body.Theme
		}
		if validLang(body.Lang) {
			cfg.Lang = body.Lang
		}
		if validIconColor(body.Icon) {
			cfg.IconColor = normIconColor(body.Icon)
		}
		cfgMu.Unlock()
		saveConfig()
		js(uiPrefs())
		return
	case "/api/whatsnew/seen":
		cfgMu.Lock()
		cfg.SeenVersion, whatsNew = appVersion, ""
		cfgMu.Unlock()
		saveConfig()
	case "/api/history/reset":
		resetHistory()
	case "/api/settings/export":
		p, err := writeExport()
		if err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		applog(tr("[OK] Ayarlar dışa aktarıldı: %s", "[OK] Settings exported: %s"), p)
		js(map[string]string{"path": p})
		return
	case "/api/settings/reveal":
		if p := exportPath(); body.Path != "" && sameDir(body.Path, p) {
			revealFile(body.Path)
		}
	case "/api/doctor/start":
		js(map[string]bool{"started": startDoctor(eng.snapshot().State == "açık", false, nil)})
		return
	case "/api/doctor":
		js(doctorView())
		return
	case "/api/doctor/fix":
		if err := applyDoctorFix(body.Fix); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		js(map[string]bool{"ok": true})
		return
	case "/api/sitetest":
		h, err := normalizeHost(body.Host)
		if err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		if !siteTestMu.TryLock() {
			js(map[string]string{"error": "Başka bir test sürüyor, bitmesini bekle."})
			return
		}
		defer siteTestMu.Unlock()
		r := siteTest(h)
		siteFix(&r)
		js(r)
		return
	case "/api/sitetest/fix":
		if err := applySiteFix(body.Fix); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
		js(map[string]bool{"ok": true})
		return
	case "/api/install":
		if err := installFromApp(); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
	case "/api/uninstall":
		if err := uninstallFromApp(); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
	case "/api/quit":
		js(map[string]bool{"ok": true})
		go func() { time.Sleep(100 * time.Millisecond); quitApp() }()
		return
	default:
		send(404, "text/plain", "yok")
		return
	}
	js(map[string]bool{"ok": true})
}

var apiLn net.Listener

func startAPI() error {
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *uiPort))
	if err != nil {
		return portErr("Arayüz", *uiPort, err)
	}
	apiLn = ln
	go func() {
		_ = (&http.Server{Handler: http.HandlerFunc(apiHandler), ReadHeaderTimeout: 10 * time.Second}).Serve(ln)
	}()
	return nil
}

// Pencereyi öne getirme istekleri (sayaç)
var showReq atomic.Int64

// requestShow: çalışan LocalDNS'ten penceresini göstermesini ister
func requestShow() bool {
	c := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil}}
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d/api/show", *uiPort), strings.NewReader("{}"))
	req.Header.Set("x-localdns", "1")
	resp, err := c.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}

// Zaten çalışan bir LocalDNS var mı?
func alreadyRunning() bool {
	c := &http.Client{Timeout: 1500 * time.Millisecond, Transport: &http.Transport{Proxy: nil}}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/api/ping", *uiPort))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 200))
	return regexp.MustCompile(`localdns`).Match(b)
}

// Ortak açılış: ayarlar, sunucular, önceki oturumdan kalanların temizliği
func boot(admin bool) error {
	initPaths()
	loadConfig()
	if _, _, err := setDNSServers(cfg.DNS, cfg.DNSCustom); err != nil {
		_, _, _ = setDNSServers(cfg.DNS, "")
	}
	eng.Mode, eng.Admin = cfg.Mode, admin
	setAdblock(cfg.AdBlock, cfg.AdLevel, cfg.AdAllow)
	setThreat(cfg.Threat)
	go adRefresher(context.Background())
	loadHistory()
	if cfg.Hotkey {
		if err := setHotkey(true); err != nil {
			applog("[!] %v", err)
		}
	}
	if err := startAPI(); err != nil {
		return err
	}
	if err := startProxy(); err != nil {
		return err
	}
	applog("LocalDNS hazır%s.", map[bool]string{true: " (yönetici)", false: ""}[admin])
	// Yavaş işler (klasör izinleri, önceki oturumdan kalanlar) pencereyi bekletmez; bağlanma bunları bekler.
	go func() {
		defer close(bootDone)
		bootSlow(admin)
	}()
	return nil
}

func onOff(b bool) string {
	if b {
		return tr("açık", "on")
	}
	return tr("kapalı", "off")
}

// sameDir: dışa aktarılan dosya beklenen klasörde mi (yalnızca orası gösterilir)
func sameDir(a, b string) bool {
	return strings.EqualFold(filepath.Dir(filepath.Clean(a)), filepath.Dir(filepath.Clean(b))) &&
		strings.HasSuffix(strings.ToLower(a), ".json")
}

// uiPrefs: arayüzün görünüm ve açılış ayarları
func uiPrefs() map[string]any {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	th, lg := cfg.Theme, cfg.Lang
	if !validTheme(th) {
		th = "dark"
	}
	if !validLang(lg) {
		lg = "tr"
	}
	return map[string]any{"theme": th, "lang": lg, "autoStart": cfg.AutoStart, "autoConnect": cfg.AutoConnect,
		"notify": !cfg.NoNotify, "dnsAuto": cfg.DNSAuto, "canAutostart": autostartSupported(), "platform": runtime.GOOS,
		"hotkey": cfg.Hotkey, "hotkeyLabel": hotkeyLabel, "whatsNew": whatsNew, "install": installInfo(),
		"iconColor": iconColorOr(cfg.IconColor), "noAdmin": cfg.NoAdmin, "canElevate": canElevate(),
		"elevateDeclined": elevateDeclined}
}

// launchMode: açılışta bağlanılacak mod ("" = bağlanma): -start bayrağı ya da "Açılınca bağlan" ayarı
func launchMode() string {
	if validMode(*startFlag) {
		return *startFlag
	}
	cfgMu.Lock()
	defer cfgMu.Unlock()
	if cfg.AutoConnect {
		return cfg.Mode
	}
	return ""
}

// bootDone: açılıştaki arka plan işleri bitince kapanır
var bootDone = make(chan struct{})

func waitBoot() { <-bootDone }

func bootSlow(admin bool) {
	if admin {
		if err := lockDir(secureDir()); err != nil { // ayar yedekleri yalnızca yöneticilere açık
			applog("[!] Güvenli klasör kilitlenemedi: %v", err)
		}
		removeOldZapret()
		syncAutostart()
		syncInstallInfo()
	}
	if hasLeftovers() { // önceki çalışma düzgün kapanmamış: kalan kuralları kaldır
		applog("[i] Önceki oturumdan kalan DNS/proxy ayarı bulundu, geri alınıyor…")
		sysRestore()
	}
}

// Tepsinin uzun yoklaması: durum değişmezse cevap en çok trayWait bekletilir, durum trayTick'te bir yoklanır
// (işlem içinde, ağ kullanmadan).
var trayWait, trayTick = 25 * time.Second, 150 * time.Millisecond

// traySnap: tepsinin gördüğü durum ve özeti. Alan adları /api/stats ile aynı (state, prefs.lang, prefs.iconColor,
// showReq): tepsiler ikisini de aynı biçimde okur.
func traySnap() (string, string) {
	s := eng.snapshot()
	cfgMu.Lock()
	lang, icon, theme := cfg.Lang, iconColorOr(cfg.IconColor), cfg.Theme
	cfgMu.Unlock()
	if !validLang(lang) {
		lang = "tr"
	}
	if !validTheme(theme) {
		theme = "dark"
	}
	core, _ := json.Marshal(map[string]any{"state": s.State, "prefs": map[string]string{"lang": lang, "iconColor": icon, "theme": theme},
		"showReq": showReq.Load()})
	f := fnv.New64a()
	f.Write(core)
	h := strconv.FormatUint(f.Sum64(), 16)
	return `{"h":"` + h + `",` + string(core[1:]), h
}
