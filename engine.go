// Motor: modları başlatır, durdurur, ayarları geri alır.
//
//	Tek mod (Discord + Web): bütün DNS sorguları güvenli DNS'ten çözülür (NRPT "." kuralı), böylece sağlayıcının
//	engel sayfası adresi hiç dönmez. Discord adresleri ve engelli algılanan siteler 443 yönlendirmesiyle tünelden
//	geçer; tarayıcıya proxy betiği (PAC) verilir ve proxy'yi kullanan programlarda bağlantının ilk paketi bölünerek
//	ad (SNI) engeli aşılır. İsteğe bağlı zapret ile Discord sesi (UDP) de aşılır.
package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

type Engine struct {
	mu            sync.Mutex
	State         string `json:"state"` // kapalı | başlıyor | açık | duruyor | hata
	Mode          string `json:"mode"`
	Msg           string `json:"msg"`
	Admin         bool   `json:"admin"`
	ZapretState   string `json:"zapretState"` // kapalı | indiriliyor | açık | hata
	ZapretMsg     string `json:"zapretMsg"`
	ZapretOn      bool   `json:"zapretOn"`
	ZapretVersion string `json:"zapretVersion"`
	Since         int64  `json:"-"`
	applied       bool
	cancel        context.CancelFunc // bağlıyken çalışan denetim ve istatistik döngüleri
}

var eng = &Engine{State: "kapalı", Mode: "discord", ZapretState: "kapalı"}

func (e *Engine) snapshot() Engine {
	e.mu.Lock()
	defer e.mu.Unlock()
	return Engine{State: e.State, Mode: e.Mode, Msg: e.Msg, Admin: e.Admin, ZapretState: e.ZapretState,
		ZapretMsg: e.ZapretMsg, ZapretOn: e.ZapretOn, ZapretVersion: e.ZapretVersion, Since: e.Since}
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

func (e *Engine) setZapret(state, msg string) {
	e.mu.Lock()
	e.ZapretState, e.ZapretMsg = state, msg
	e.mu.Unlock()
}

func (e *Engine) setZapretMsg(msg string) {
	e.mu.Lock()
	e.ZapretMsg = msg
	e.mu.Unlock()
}

func (e *Engine) setZapretVersion(v string) {
	e.mu.Lock()
	e.ZapretVersion = v
	e.mu.Unlock()
}

func (e *Engine) setMode(m string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.State != "kapalı" && e.State != "hata" {
		return
	}
	m = normMode(m)
	e.Mode, e.Msg = m, ""
	if e.State == "hata" {
		e.State = "kapalı"
	}
	cfgMu.Lock()
	cfg.Mode = m
	cfgMu.Unlock()
	go saveConfig()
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
	domains := domainsFor(mode)
	if !e.Admin {
		e.State, e.Msg = "hata", tr("Yönetici izni gerekli. LocalDNS'i sağ tıklayıp \"Yönetici olarak çalıştır\" ile aç.", "Administrator permission is required. Right-click LocalDNS and choose \"Run as administrator\".")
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
		msg, err := e.apply(mode, domains)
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
		go healthLoop(ctx, domains, func() bool { return routeOn(domains) })
		applog("[OK] Bağlı: Discord ve bütün adresler güvenli DNS'ten (%s) çözülüyor; engelli siteler kendiliğinden algılanıp tünelden açılıyor.", dnsLabel())
		go startZapret() // açıksa ve gerekirse indirir; bağlantıyı bekletmez
		go func() {
			if !probe() {
				applog("[!] DNS sunucularına (%s) ulaşılamadı. İnternet bağlantını ya da güvenlik duvarını kontrol et; Ayarlar'dan başka bir DNS sunucusu da seçebilirsin.", dnsLabel())
			}
		}()
	}()
}

func (e *Engine) apply(mode string, domains []string) (string, error) {
	e.mu.Lock()
	e.applied = true
	e.mu.Unlock()
	pacFetches.Store(0)
	browserConns.Store(0)
	if err := startDNS(); err != nil {
		return "", err
	}
	if mode == "web" {
		resetWebBlock()
		isp := systemDNSServers()
		setISPDNS(isp)
		if len(isp) == 0 {
			applog("[!] Sağlayıcının DNS sunucusu bulunamadı; engelli siteler kendiliğinden algılanamaz.")
		} else {
			applog("[i] Engel algılama için sağlayıcı DNS'i: %s", strings.Join(isp, ", "))
		}
		sni := startSNI() // 443 doluysa tarayıcılar yine proxy'den (PAC) geçer
		startHTTP80()
		webOn.Store(true)
		dnsOK := routeOn(domains)
		pacOK := pacOn()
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
	sni := startSNI()
	if !routeOn(domains) {
		return "", errors.New(tr("DNS yönlendirmesi kurulamadı", "Couldn't set up the DNS redirect"))
	}
	var warn []string
	if !sni {
		warn = append(warn, tr("443 portu başka bir program tarafından kullanılıyor: bağlantı kurulamayabilir.", "Port 443 is used by another program: connections may fail."))
	}
	return strings.Join(warn, " "), nil
}

func (e *Engine) teardown() {
	e.mu.Lock()
	if e.cancel != nil {
		e.cancel()
		e.cancel = nil
	}
	e.mu.Unlock()
	stopZapretWizard()
	stopZapret()
	e.setZapret("kapalı", "")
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
	} else {
		stopZapret()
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
	applog("[OK] Onarım tamamlandı.")
}

func (e *Engine) SetZapretEnabled(on bool) {
	cfgMu.Lock()
	cfg.Zapret = &on
	cfgMu.Unlock()
	saveConfig()
	e.mu.Lock()
	e.ZapretOn = on
	discordOn := e.State == "açık" && hasDiscord(e.Mode)
	e.mu.Unlock()
	if on {
		applog("[i] Ses düzeltmesi (zapret) açıldı.")
	} else {
		applog("[i] Ses düzeltmesi (zapret) kapatıldı.")
	}
	if !discordOn {
		return
	}
	if on {
		go startZapret()
	} else {
		stopZapret()
		e.setZapret("kapalı", tr("Ayarlardan kapatıldı", "Turned off in Settings"))
	}
}

// Ses aşma yöntemini değiştir; winws çalışıyorsa yeni yöntemle yeniden başlat.
func (e *Engine) SetZapretProfile(p int) {
	if p < 1 || p > len(zapretProfiles) {
		return
	}
	cfgMu.Lock()
	cfg.ZapretProfile = p
	cfgMu.Unlock()
	saveConfig()
	applog("[i] Ses aşma yöntemi: %d", p)
	if !zapretRunning() {
		return
	}
	go func() {
		stopZapret()
		e.setZapret("indiriliyor", tr("Yeniden başlatılıyor…", "Restarting…"))
		time.Sleep(700 * time.Millisecond) // WinDivert bıraksın
		s := e.snapshot()
		if s.State == "açık" && hasDiscord(s.Mode) && zapretEnabled() {
			startZapret()
		} else {
			e.setZapret("kapalı", "")
		}
	}()
}

// Kullanıcı düğmeye bastığında: Defender istisnası ekle, sonra zapret'i yeniden indir.
func (e *Engine) ExcludeZapret() error {
	if !e.snapshot().Admin {
		return errors.New(tr("Yönetici izni gerekli.", "Administrator permission is required."))
	}
	if err := addDefenderExclusion(); err != nil {
		applog("[!] Defender istisnası eklenemedi: %v", err)
		return errors.New("İstisna eklenemedi. Windows Güvenliği > Virüs ve tehdit koruması > Dışlamalar bölümünden " + zapretHome() + " klasörünü elle ekle.")
	}
	e.UpdateZapret()
	return nil
}

func (e *Engine) UpdateZapret() {
	go func() {
		running := zapretRunning()
		stopZapret()
		e.setZapret("kapalı", "")
		time.Sleep(500 * time.Millisecond) // WinDivert sürücüsü dosyayı bıraksın
		ok := downloadZapret()
		e.setZapretVersion(zapretVersion())
		s := e.snapshot()
		if s.State == "açık" && hasDiscord(s.Mode) && zapretEnabled() {
			startZapret()
		} else if ok {
			m := "Kuruldu: " + s.ZapretVersion
			if !running {
				m += ". Bağlanınca açılır."
			}
			e.setZapret("kapalı", m)
		}
	}()
}

func dnsAutoOn() bool {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return cfg.DNSAuto
}

// restartIfRouteChanged: Discord modunda bağlıyken engel listelerinden biri açılıp kapanınca DNS yönlendirmesi
// değişir (yalnızca Discord adresleri <-> bütün adresler): bağlantı kendiliğinden yeniden kurulur.
func (e *Engine) restartIfRouteChanged(before bool) {
	cfgMu.Lock()
	after := cfg.AdBlock || cfg.Threat
	cfgMu.Unlock()
	s := e.snapshot()
	if before == after || s.State != "açık" || s.Mode != "discord" {
		return
	}
	go e.Restart()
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
	was, before := cfg.AdBlock, cfg.AdBlock || cfg.Threat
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
	e.restartIfRouteChanged(before)
	if on {
		flushCache() // önceden çözülmüş reklam adresleri önbellekten dönmesin
	}
}

// SetThreat: zararlı site koruması
func (e *Engine) SetThreat(on bool) {
	cfgMu.Lock()
	was, before := cfg.Threat, cfg.AdBlock || cfg.Threat
	cfg.Threat = on
	cfgMu.Unlock()
	saveConfig()
	setThreat(on)
	if on != was {
		applog("[i] Zararlı site koruması %s.", map[bool]string{true: "açıldı", false: "kapatıldı"}[on])
	}
	e.restartIfRouteChanged(before)
	if on {
		flushCache()
	}
}
