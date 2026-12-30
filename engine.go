// Motor: modları başlatır, durdurur, ayarları geri alır.
//
//	Tek mod (Discord + Web): bütün DNS sorguları güvenli DNS'ten çözülür (NRPT "." kuralı), böylece sağlayıcının
//	engel sayfası adresi hiç dönmez. Discord adresleri ve engelli algılanan siteler 443 yönlendirmesiyle tünelden
//	geçer; tarayıcıya proxy betiği (PAC) verilir ve proxy'yi kullanan programlarda bağlantının ilk paketi bölünerek
//	ad (SNI) engeli aşılır. Discord sesi (UDP) güvenli DNS ile bulunan ses sunucusuna doğrudan gider.
package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	mu      sync.Mutex
	State   string `json:"state"` // kapalı | başlıyor | açık | duruyor | hata
	Mode    string `json:"mode"`
	Msg     string `json:"msg"`
	Admin   bool   `json:"admin"`
	Since   int64  `json:"-"`
	applied bool
	cancel  context.CancelFunc // bağlıyken çalışan denetim ve istatistik döngüleri
}

var eng = &Engine{State: "kapalı", Mode: "discord"}

func (e *Engine) snapshot() Engine {
	e.mu.Lock()
	defer e.mu.Unlock()
	return Engine{State: e.State, Mode: e.Mode, Msg: e.Msg, Admin: e.Admin, Since: e.Since}
}

func (e *Engine) set(state, msg string) {
	e.mu.Lock()
	e.State, e.Msg = state, msg
	e.mu.Unlock()
}

func (e *Engine) isActive() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.State == "açık" || e.State == "başlıyor"
}

// Start arka planda çalışır; ilerleme durum alanlarından izlenir.
func (e *Engine) Start(mode string) {
	e.mu.Lock()
	if e.State != "kapalı" && e.State != "hata" {
		e.mu.Unlock()
		return
	}
	mode = normMode(mode)
	e.Mode = mode
	domains := routeDomains()
	if !e.Admin && !isWindows { // Windows'ta izinsiz: normal mod (yalnızca proxy betiği)
		e.State, e.Msg = "hata", tr("Yönetici izni gerekli. LocalDNS'i sağ tıklayıp \"Yönetici olarak çalıştır\" ile aç.", "Administrator permission is required. Right-click LocalDNS and choose \"Run as administrator\".")
		if !isWindows {
			e.Msg = tr("Root izni gerekli. LocalDNS'i \"sudo ./localdns\" ile başlat.", "Root permission is required. Start LocalDNS with \"sudo ./localdns\".")
		}
		e.mu.Unlock()
		return
	}
	e.State, e.Msg = "başlıyor", ""
	e.mu.Unlock()
	cfgMu.Lock()
	cfg.Mode = mode
	cfgMu.Unlock()
	saveConfig()

	go func() {
		waitBoot() // açılış temizliği bitmeden kurallara dokunma
		resetVoice()
		applog("--- %s modu başlatılıyor ---", modeNames[mode])
		if dnsAutoOn() {
			autoPickDNS()
		}
		msg, err := e.apply(domains)
		if err != nil {
			applog("[HATA] %v", err)
			e.teardown()
			e.set("hata", err.Error())
			return
		}
		ctx, cancel := context.WithCancel(context.Background())
		e.mu.Lock()
		e.State, e.Msg, e.Since, e.cancel = "açık", msg, time.Now().Unix(), cancel
		e.mu.Unlock()
		go historyLoop(ctx)
		go voicePingLoop(ctx)
		var reroute func() bool
		if e.Admin {
			reroute = func() bool { return routeOn(domains) }
		} else {
			go bypassLoop(ctx) // normal mod: proxy'yi kullanmayan programlar
		}
		go healthLoop(ctx, domains, reroute)
		trimSoon()
		applog("[OK] Bağlı: Discord ve engelli siteler (kendiliğinden algılanır) güvenli DNS'ten (%s) çözülüp tünelden açılıyor; engelsiz siteler sağlayıcının yakındaki sunucusundan, olduğu gibi açılıyor.", dnsLabel())
		if h := browserDoH(); len(h) > 0 {
			applog("[!] %s tarayıcısında \"güvenli DNS\" açık: bu tarayıcı engelli siteleri açamaz. Tarayıcının ayarlarından kapat (ana sayfada nasıl yapılacağı yazıyor).", dohNames(h))
		}
		go func() {
			if !probe() {
				applog("[!] DNS sunucularına (%s) ulaşılamadı. İnternet bağlantını ya da güvenlik duvarını kontrol et; Ayarlar'dan başka bir DNS sunucusu da seçebilirsin.", dnsLabel())
			}
		}()
	}()
}

func (e *Engine) apply(domains []string) (string, error) {
	e.mu.Lock()
	e.applied = true
	e.mu.Unlock()
	pacFetches.Store(0)
	browserConns.Store(0)
	if err := startDNS(); err != nil {
		return "", err
	}
	resetWebBlock()
	isp := systemDNSServers()
	setISPDNS(isp)
	if len(isp) == 0 {
		applog("[!] Sağlayıcının DNS sunucusu bulunamadı; engelli siteler kendiliğinden algılanamaz.")
	} else {
		applog("[i] Engel algılama için sağlayıcı DNS'i: %s", strings.Join(isp, ", "))
	}
	// normal mod: DNS yönlendirmesi (yönetici izni gerekir) yok, yalnızca proxy betiği; 443/80 dinleyicileri
	// yalnızca yönlendirilen adlar için gerekir
	normal := !e.snapshot().Admin
	sni := false
	if !normal {
		sni = startSNI() // 443 doluysa tarayıcılar yine proxy'den (PAC) geçer
		startHTTP80()
	}
	webOn.Store(true)
	dnsOK := !normal && routeOn(domains)
	pacOK := pacOn()
	if normal {
		if !pacOK {
			return "", errors.New(tr("Tarayıcı proxy ayarı yapılamadı", "The browser proxy couldn't be set"))
		}
		applog("[i] Normal mod (yönetici izni yok): yalnızca Windows proxy ayarı kullanılıyor.")
		return tr("Normal mod: tarayıcılar ve Discord uygulaması Windows'un proxy ayarından çalışır. Tarayıcın açıksa tamamen kapatıp yeniden aç. Proxy ayarını kullanmayan programlar için Tam mod gerekir.",
			"Normal mode: browsers and the Discord app work through the Windows proxy setting. If your browser is open, close it completely and reopen it. Programs that ignore the proxy setting need Full mode."), nil
	}
	if !dnsOK && !pacOK {
		return "", errors.New(tr("DNS yönlendirmesi ve tarayıcı proxy ayarı kurulamadı", "Couldn't set up the DNS redirect or the browser proxy"))
	}
	msg := tr("Tarayıcın açıksa tamamen kapatıp yeniden aç. Tarayıcıda \"güvenli DNS / DNS-over-HTTPS\" ve tarayıcı VPN'i kapalı olmalı.",
		"If your browser is open, close it completely and reopen it. The browser's \"secure DNS / DNS-over-HTTPS\" and browser VPN must be off.")
	if !dnsOK {
		msg = tr("Bütün DNS yönlendirmesi kurulamadı; yalnızca proxy ayarını kullanan tarayıcılar çalışır. ", "The full DNS redirect couldn't be set up; only browsers using the proxy will work. ") + msg
	}
	if !pacOK {
		msg = tr("Tarayıcı proxy ayarı yapılamadı; adresler yine güvenli DNS'ten çözülür. ", "The browser proxy couldn't be set; addresses are still resolved via secure DNS. ") + msg
	}
	if !sni {
		if !pacOK {
			return "", errors.New(tr("443 portu başka bir program tarafından kullanılıyor ve tarayıcı proxy ayarı yapılamadı", "Port 443 is used by another program and the browser proxy couldn't be set"))
		}
		msg = tr("443 portu başka bir program tarafından kullanılıyor: Discord uygulaması bağlanamayabilir, tarayıcılar proxy'den çalışır. ", "Port 443 is used by another program: the Discord app may not connect; browsers work through the proxy. ") + msg
	}
	return msg, nil
}

func (e *Engine) teardown() {
	e.mu.Lock()
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.mu.Unlock()
	webOn.Store(false)
	stopHTTP80()
	stopSNI()
	stopDNS()
	e.mu.Lock()
	applied := e.applied
	e.applied, e.Since = false, 0
	e.mu.Unlock()
	if applied {
		sysRestore()
	}
}

func (e *Engine) Stop() {
	e.mu.Lock()
	if e.State != "açık" {
		e.mu.Unlock()
		return
	}
	e.State, e.Msg = "duruyor", ""
	e.mu.Unlock()
	go func() {
		e.teardown()
		flushCache()
		applog("[OK] Bağlantı kesildi, ayarlar geri alındı.")
		e.set("kapalı", "")
	}()
}

// Kapanışta senkron temizlik
var shutdownOnce sync.Once

// Bir kez çalışır (Windows kapanırken ve program çıkarken ikisi de çağırabilir).
func (e *Engine) Shutdown() { shutdownOnce.Do(e.shutdown) }

func (e *Engine) shutdown() {
	e.mu.Lock()
	st := e.State
	e.mu.Unlock()
	applog("[i] Kapatılıyor…")
	if st != "kapalı" && st != "hata" {
		e.teardown()
	}
	saveHistory()
}

func (e *Engine) Repair() {
	waitBoot()
	if e.snapshot().State == "açık" {
		e.Stop()
		for i := 0; i < 100 && e.snapshot().State != "kapalı"; i++ {
			time.Sleep(100 * time.Millisecond)
		}
	}
	applog("[i] DNS ve proxy ayarları geri alınıyor…")
	sysRestore()
	if isWindows {
		ps("restore", nil) // eski sürümlerden kalmış olabilecek her şey için
	}
	forgetLearned() // siteler yöntemleri baştan öğrensin
	applog("[OK] Onarım tamamlandı.")
}

func dnsAutoOn() bool {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return cfg.DNSAuto
}

// Restart: bağlantıyı kesip aynı modla yeniden kurar
func (e *Engine) Restart() {
	s := e.snapshot()
	if s.State != "açık" {
		return
	}
	e.Stop()
	for i := 0; i < 100 && e.snapshot().State != "kapalı"; i++ {
		time.Sleep(100 * time.Millisecond)
	}
	e.Start(s.Mode)
}

// SetAdblock: reklam engelleyici ayarı
func (e *Engine) SetAdblock(on bool, level string, allow []string) {
	cfgMu.Lock()
	was := cfg.AdBlock
	cfg.AdBlock, cfg.AdLevel, cfg.AdAllow = on, level, normalizeAllow(allow)
	if adLevelByID(cfg.AdLevel) == nil {
		cfg.AdLevel = "normal"
	}
	lvl, al := cfg.AdLevel, cfg.AdAllow
	cfgMu.Unlock()
	saveConfig()
	setAdblock(on, lvl, al)
	if on != was {
		applog("[i] Reklam engelleyici %s.", map[bool]string{true: "açıldı", false: "kapatıldı"}[on])
	}
	if on {
		flushCache() // önceden çözülmüş reklam adresleri önbellekten dönmesin
	}
}

// SetThreat: zararlı site koruması
func (e *Engine) SetThreat(on bool) {
	cfgMu.Lock()
	was := cfg.Threat
	cfg.Threat = on
	cfgMu.Unlock()
	saveConfig()
	setThreat(on)
	if on != was {
		applog("[i] Zararlı site koruması %s.", map[bool]string{true: "açıldı", false: "kapatıldı"}[on])
	}
	if on {
		flushCache()
	}
}
