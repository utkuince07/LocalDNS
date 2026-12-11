// Arayüz ve API (yalnızca 127.0.0.1). Pencere bu adresi içeriden yükler; Web modunda PAC dosyasını da verir.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
)

var hostOK = regexp.MustCompile(`^(127\.0\.0\.1|localhost)(:\d+)?$`)

// Pencere kapatma isteği (main_windows.go doldurur)
var quitFn = func() {}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	send := func(code int, ctype, body string) {
		w.Header().Set("content-type", ctype)
		w.Header().Set("cache-control", "no-store")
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
	switch r.URL.Path {
	case "/":
		send(200, "text/html; charset=utf-8", string(uiHTML))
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
	case "/api/stats":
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
			"zapretState": s.ZapretState, "zapretMsg": s.ZapretMsg, "zapretOn": s.ZapretOn, "zapretVersion": s.ZapretVersion, "zapretProfile": zapretProfile(), "version": appVersion, "dns": dnsStatus(), "pacFetches": pacFetches.Load(), "webBlocked": blockedNames(), "showReq": showReq.Load(), "browserConns": browserConns.Load(),
			"zapretAV": s.ZapretState == "hata" && strings.HasPrefix(s.ZapretMsg, avPrefix),
			"zapret":   s.ZapretState == "açık", "runFor": runFor,
			"total": n, "hits": stats.hits.Load(), "errors": stats.errors.Load(), "tunnels": stats.tunnels.Load(),
			"failures": stats.failures.Load(), "cached": cacheSize(), "avgMs": avg,
			"voice": v, "strategies": strat, "recent": recent, "log": recentLog(60), "adblock": adSnapshot(),
		})
		return
	}
	// Durum değiştiren istekler yalnızca arayüzden: özel başlık, başka sitelerin istek atmasını engeller
	if r.Method != "POST" || r.Header.Get("x-localdns") != "1" {
		send(404, "text/plain", "yok")
		return
	}
	var body struct {
		Mode    string   `json:"mode"`
		Enabled bool     `json:"enabled"`
		Profile int      `json:"profile"`
		Force   bool     `json:"force"`
		Version string   `json:"version"`
		Servers []string `json:"servers"`
		Custom  string   `json:"custom"`
		Host    string   `json:"host"`
		Level   string   `json:"level"`
		Allow   []string `json:"allow"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 10000)).Decode(&body)
	mode := body.Mode
	if !validMode(mode) {
		mode = "discord"
	}
	switch r.URL.Path {
	case "/api/start":
		eng.Start(mode)
	case "/api/stop":
		eng.Stop()
	case "/api/mode":
		eng.setMode(mode)
	case "/api/repair":
		eng.Repair()
	case "/api/zapret":
		eng.SetZapretEnabled(body.Enabled)
	case "/api/zapret/update":
		eng.UpdateZapret()
	case "/api/zapret/profile":
		eng.SetZapretProfile(body.Profile)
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
	case "/api/zapret/exclude":
		if err := eng.ExcludeZapret(); err != nil {
			js(map[string]string{"error": err.Error()})
			return
		}
	case "/api/adblock":
		eng.SetAdblock(body.Enabled, body.Level, body.Allow)
		js(adSnapshot())
		return
	case "/api/adblock/update":
		go loadAdList(true)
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
		js(siteTest(h))
		return
	case "/api/quit":
		js(map[string]bool{"ok": true})
		go func() { time.Sleep(100 * time.Millisecond); quitFn() }()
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
	eng.Mode, eng.Admin, eng.ZapretOn = cfg.Mode, admin, zapretEnabled()
	setAdblock(cfg.AdBlock, cfg.AdLevel, cfg.AdAllow)
	go adRefresher(context.Background())
	eng.ZapretVersion = zapretVersion()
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

// bootDone: açılıştaki arka plan işleri bitince kapanır
var bootDone = make(chan struct{})

func waitBoot() { <-bootDone }

func bootSlow(admin bool) {
	if admin {
		if err := lockDir(secureDir()); err != nil { // ayar yedekleri ve zapret yalnızca yöneticilere açık
			applog("[!] Güvenli klasör kilitlenemedi: %v", err)
		}
		migrateOldZapret()
	}
	if hasLeftovers() { // önceki çalışma düzgün kapanmamış: kalan kuralları kaldır
		applog("[i] Önceki oturumdan kalan DNS/proxy ayarı bulundu, geri alınıyor…")
		sysRestore()
	}
}
