// "Discord açılmıyor" sihirbazı: Discord'un ana adreslerini site testiyle sırayla dener, Discord uygulamasının
// LocalDNS'i kullanıp kullanmadığına ve ses sunucusuna bakar; sonucu adım adım ve sade bir öneriyle verir.
// Masaüstünde /api/doctor, telefonda motora "doctor" komutuyla çalışır. Sonuç kayda da yazılır.
package main

import (
	"fmt"
	"strings"
	"sync"
)

type docStep struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"` // wait | run | ok | warn | bad | info
	Text   string `json:"text"`
}

type docReport struct {
	Running bool      `json:"running"`
	Done    bool      `json:"done"`
	Kind    string    `json:"kind,omitempty"` // ok | warn | bad
	Summary string    `json:"summary,omitempty"`
	Steps   []docStep `json:"steps"`
}

var (
	docMu  sync.Mutex
	docCur docReport
	docRun sync.Mutex // aynı anda tek sihirbaz
)

// Denenen Discord adresleri: site/uygulama, sohbet bağlantısı (gateway), resim ve dosyalar
var docHosts = [][4]string{
	{"site", "discord.com", "Discord (discord.com)", "Discord (discord.com)"},
	{"gw", "gateway.discord.gg", "Sohbet bağlantısı (gateway)", "Chat connection (gateway)"},
	{"cdn", "cdn.discordapp.com", "Resim ve dosyalar (CDN)", "Images and files (CDN)"},
}

func doctorView() docReport {
	docMu.Lock()
	defer docMu.Unlock()
	r := docCur
	r.Steps = append([]docStep{}, docCur.Steps...)
	return r
}

func docSet(i int, status, text string) {
	docMu.Lock()
	docCur.Steps[i].Status, docCur.Steps[i].Text = status, text
	docMu.Unlock()
}

// discordSeen: Discord uygulaması (ya da tarayıcı) Discord adlarını LocalDNS'e sordu mu
func discordSeen() bool {
	stats.mu.Lock()
	defer stats.mu.Unlock()
	for n := range stats.seenDNS {
		for _, d := range discordDomains {
			if n == d || strings.HasSuffix(n, "."+d) {
				return true
			}
		}
	}
	return false
}

// startDoctor: sihirbazı arka planda başlatır; ilerleme doctorView ile okunur. connected: LocalDNS bağlı mı.
// update: her adımdan sonra çağrılır (telefonda sonucu Java'ya iletmek için). Zaten çalışıyorsa false döner.
func startDoctor(connected, phone bool, update func()) bool {
	if !docRun.TryLock() {
		return false
	}
	steps := []docStep{{ID: "conn", Name: tr("LocalDNS bağlantısı", "LocalDNS connection"), Status: "run"},
		{ID: "app", Name: tr("Discord uygulaması LocalDNS'i kullanıyor mu", "Is the Discord app using LocalDNS"), Status: "wait"}}
	for _, h := range docHosts {
		steps = append(steps, docStep{ID: h[0], Name: tr(h[2], h[3]), Status: "wait"})
	}
	steps = append(steps, docStep{ID: "voice", Name: tr("Ses sunucusu", "Voice server"), Status: "wait"})
	docMu.Lock()
	docCur = docReport{Running: true, Steps: steps}
	docMu.Unlock()
	if update == nil {
		update = func() {}
	}
	update()
	go func() {
		defer docRun.Unlock()
		runDoctor(connected, phone, update)
	}()
	return true
}

func runDoctor(connected, phone bool, update func()) {
	kind, summary := "ok", ""
	advise := func(k, s string) { // en kötü sonucun önerisi kalır
		rank := map[string]int{"ok": 0, "warn": 1, "bad": 2}
		if rank[k] > rank[kind] || summary == "" && k != "ok" {
			kind, summary = k, s
		}
	}
	finish := func() {
		if summary == "" {
			summary = tr("Discord'a giden yol açık. Hâlâ açılmıyorsa Discord'u tamamen kapatıp (tepsiden çıkıp) yeniden aç; tarayıcıda açıyorsan tarayıcının VPN'i ve \"güvenli DNS\" ayarı kapalı olsun.",
				"The path to Discord is open. If it still doesn't load, fully quit Discord (also from the tray) and open it again; in a browser, turn off its VPN and \"secure DNS\" setting.")
			if phone {
				summary = tr("Discord'a giden yol açık. Hâlâ açılmıyorsa Discord'u son kullanılanlardan kaydırıp kapat ve yeniden aç.",
					"The path to Discord is open. If it still doesn't load, swipe Discord away from recent apps and open it again.")
			}
		}
		docMu.Lock()
		docCur.Running, docCur.Done, docCur.Kind, docCur.Summary = false, true, kind, summary
		docMu.Unlock()
		applog("[i] %s %s", tr("Discord sorun giderme:", "Discord troubleshooter:"), summary)
		update()
	}
	if !connected {
		docSet(0, "bad", tr("Bağlı değil.", "Not connected."))
		for i := 1; i < len(docHosts)+3; i++ {
			docSet(i, "info", tr("Bağlanınca denenir.", "Checked once connected."))
		}
		advise("bad", tr("LocalDNS bağlı değil. Önce güç düğmesine basıp bağlan, sonra yeniden dene.", "LocalDNS is not connected. Press the power button to connect, then try again."))
		finish()
		return
	}
	docSet(0, "ok", tr("Bağlı.", "Connected."))
	// Uygulamanın sorgularına testin kendi sorgularından önce bakılır
	docSet(1, "run", "")
	update()
	if discordSeen() {
		docSet(1, "ok", tr("Evet, Discord'un adresleri LocalDNS'ten soruluyor.", "Yes, Discord's addresses are resolved through LocalDNS."))
	} else if phone {
		docSet(1, "warn", tr("Henüz sorulmadı.", "Not yet."))
		advise("warn", tr("Discord, LocalDNS bağlandıktan sonra hiç açılmamış ya da telefonun \"Özel DNS\" ayarı açık. Ayarlar › Ağ › Özel DNS'i \"Kapalı\" yap, Discord'u son kullanılanlardan kapatıp yeniden aç.",
			"Discord hasn't been opened since LocalDNS connected, or the phone's \"Private DNS\" is on. Set Settings › Network › Private DNS to \"Off\", then swipe Discord away and open it again."))
	} else {
		docSet(1, "warn", tr("Henüz sorulmadı.", "Not yet."))
		advise("warn", tr("Discord, LocalDNS bağlandıktan sonra yeniden açılmamış. Discord'u tepsideki simgesinden \"Çık\" diyerek tamamen kapat ve yeniden aç.",
			"Discord hasn't been restarted since LocalDNS connected. Quit it completely (right-click its tray icon › Quit) and open it again."))
	}
	update()
	siteTestMu.Lock() // elle başlatılan site testiyle aynı anda çalışmasın
	defer siteTestMu.Unlock()
	for i, h := range docHosts {
		si := i + 2
		docSet(si, "run", "")
		update()
		r := siteTest(h[1])
		st, txt := docVerdict(r)
		docSet(si, st, txt)
		switch {
		case r.Error != "" || r.Kind == "nodns":
			advise("bad", tr("Güvenli DNS sunucusuna ulaşılamıyor. Ayarlar › DNS sunucusu'ndan başka bir sunucu seç (ya da Otomatik seç'i aç) ve yeniden dene.",
				"The secure DNS server can't be reached. Pick another server in Settings › DNS server (or turn on Auto-select) and try again."))
		case r.Kind == "ip":
			advise("bad", tr("Discord'un adresine hiç ulaşılamıyor: sağlayıcı IP adresini engelliyor ya da Discord'da kesinti var. Bu engeli LocalDNS aşamaz; Wi‑Fi ile mobil veri arasında geçip yeniden dene.",
				"Discord's address can't be reached at all: the provider blocks the IP or Discord has an outage. LocalDNS can't bypass this; switch between Wi‑Fi and mobile data and try again."))
		case r.Kind == "dpi":
			advise("bad", tr("Sağlayıcının filtresi LocalDNS'in yöntemlerini bu bağlantıda tanıyor. Wi‑Fi ile mobil veri arasında geçip yeniden dene; olmazsa Loglar › Sorun raporu › GitHub'da bildir.",
				"The provider's filter recognises LocalDNS's methods on this connection. Switch between Wi‑Fi and mobile data and try again; if it still fails, use Logs › Problem report › Report on GitHub."))
		}
		update()
	}
	vi := len(docHosts) + 2
	voiceMu.Lock()
	v := voice
	voiceMu.Unlock()
	switch {
	case v.OK == nil:
		docSet(vi, "info", tr("Henüz bir ses kanalına girilmedi; girince burada görünür.", "No voice channel joined yet; it shows here once you join."))
	case *v.OK:
		t := tr("Bağlanıldı", "Connected")
		if v.Ms > 0 {
			t += fmt.Sprintf(" · %d ms", v.Ms)
		}
		docSet(vi, "ok", t+".")
	default:
		docSet(vi, "bad", tr("Bağlanılamadı", "Failed")+": "+enOr(v.Err))
		advise("warn", tr("Ses sunucusuna bağlanılamadı. Kanaldan çıkıp yeniden gir; olmazsa kanal ayarlarından başka bir ses bölgesi (ör. Rotterdam) seç.",
			"Couldn't reach the voice server. Leave and rejoin the channel; if it persists, pick another voice region (e.g. Rotterdam) in the channel settings."))
	}
	finish()
}

// docVerdict: site testinin sonucu tek satırda
func docVerdict(r siteReport) (string, string) {
	if r.Error != "" {
		return "bad", r.Error
	}
	switch r.Kind {
	case "ok":
		return "ok", tr("Engelsiz açılıyor.", "Opens without a block.")
	case "dns":
		return "ok", tr("DNS ile engelli; LocalDNS güvenli DNS ile açıyor.", "Blocked by DNS; LocalDNS opens it with secure DNS.")
	case "sni":
		w := localNames(r.works())
		m := ""
		if len(w) > 0 {
			m = " (" + w[0] + ")"
		}
		return "ok", tr("Adına bakılarak engelli; LocalDNS bölerek açıyor", "Blocked by name; LocalDNS opens it by splitting") + m + "."
	case "dpi":
		return "bad", tr("Engelli; LocalDNS'in yöntemleri bu bağlantıda işe yaramadı.", "Blocked; LocalDNS's methods didn't work on this connection.")
	case "ip":
		return "bad", tr("Adresine hiç ulaşılamıyor.", "Its address can't be reached at all.")
	case "nodns":
		return "bad", tr("Güvenli DNS bu adı çözemedi.", "Secure DNS couldn't resolve it.")
	}
	return "info", r.Verdict
}
