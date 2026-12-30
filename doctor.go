// "Discord açılmıyor" sihirbazı: Discord'un ana adreslerini site testiyle sırayla dener, Discord uygulamasının
// LocalDNS'i kullanıp kullanmadığına ve ses sunucusuna bakar; sonucu adım adım ve sade bir öneriyle verir.
// Masaüstünde /api/doctor, telefonda motora "doctor" komutuyla çalışır. Sonuç kayda da yazılır.
package main

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"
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
	// Fix: önerinin tek düğmeyle uygulanabilen hali (connect | dnsauto | relearn | discord | browserdoh; telefonda
	// ayrıca privatedns | discordinfo: uygulama ilgili ayar sayfasını açar); yoksa boş
	Fix      string `json:"fix,omitempty"`
	FixLabel string `json:"fixLabel,omitempty"`
	// browserdoh: düğme tarayıcının ayar sayfasının adresini panoya kopyalar (yönetici olarak çalışan LocalDNS
	// tarayıcıyı açarsa tarayıcı da yönetici olarak, ayrı bir pencerede açılır); FixNote sonra ne yapılacağını söyler
	FixURL  string `json:"fixUrl,omitempty"`
	FixNote string `json:"fixNote,omitempty"`
}

var (
	docMu  sync.Mutex
	docCur docReport
	docRun sync.Mutex // aynı anda tek sihirbaz
)

// phonePrivDNS: telefonun "Özel DNS" ayarında bir sunucu seçili mi (uygulama komutla bildirir)
var phonePrivDNS atomic.Bool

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

// discordSeen: Discord uygulaması (ya da tarayıcı) Discord adlarını LocalDNS'e sordu mu ya da proxy'den
// bağlandı mı (Windows normal modunda DNS yönlendirmesi yok, yalnızca proxy)
func discordSeen() bool {
	isDiscord := func(n string) bool {
		for _, d := range discordDomains {
			if n == d || strings.HasSuffix(n, "."+d) {
				return true
			}
		}
		return false
	}
	stats.mu.Lock()
	defer stats.mu.Unlock()
	for n := range stats.seenDNS {
		if isDiscord(n) {
			return true
		}
	}
	for n := range stats.seenTun {
		if isDiscord(n) {
			return true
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
	kind, summary, fix := "ok", "", ""
	var fixURL, fixNote string
	// advise: en kötü sonucun önerisi kalır; f: önerinin düğmesi
	advise := func(k, s string, f ...string) {
		rank := map[string]int{"ok": 0, "warn": 1, "bad": 2}
		if rank[k] > rank[kind] || summary == "" && k != "ok" {
			kind, summary, fix = k, s, ""
			if len(f) > 0 {
				fix = f[0]
			}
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
		docCur.Fix, docCur.FixLabel = fix, fixLabel(fix)
		docCur.FixURL, docCur.FixNote = "", ""
		if fix == "browserdoh" {
			docCur.FixURL, docCur.FixNote = fixURL, fixNote
		}
		docMu.Unlock()
		applog("[i] %s %s", tr("Discord sorun giderme:", "Discord troubleshooter:"), summary)
		update()
	}
	if !connected {
		docSet(0, "bad", tr("Bağlı değil.", "Not connected."))
		for i := 1; i < len(docHosts)+3; i++ {
			docSet(i, "info", tr("Bağlanınca denenir.", "Checked once connected."))
		}
		advise("bad", tr("LocalDNS bağlı değil. Bağlanıp yeniden denemek için aşağıdaki düğmeye bas.", "LocalDNS is not connected. Press the button below to connect and check again."), "connect")
		finish()
		return
	}
	docSet(0, "ok", tr("Bağlı.", "Connected."))
	// Uygulamanın sorgularına testin kendi sorgularından önce bakılır
	docSet(1, "run", "")
	update()
	// Tarayıcının kendi güvenli DNS'i açıksa tarayıcı adları LocalDNS'e sormaz: Discord tarayıcıda açılmaz
	if !phone {
		for _, h := range browserDoH() {
			if h.Policy {
				advise("warn", fmt.Sprintf(tr("%s tarayıcısında güvenli DNS, kuruluş ilkesiyle açık tutuluyor; Discord'u o tarayıcıda açmak yerine Discord uygulamasını ya da başka bir tarayıcıyı kullan.",
					"%s's secure DNS is forced on by an organisation policy; use the Discord app or another browser instead."), h.Browser))
				continue
			}
			advise("warn", fmt.Sprintf(tr("%s tarayıcısının kendi güvenli DNS ayarı açık: tarayıcı adresleri LocalDNS'e sormuyor, Discord ve engelli siteler tarayıcıda açılmayabilir. Aşağıdaki düğme ayarın sayfasını kopyalar.",
				"%s's own secure DNS is on: the browser doesn't ask LocalDNS, so Discord and blocked sites may not load in it. The button below copies the settings page."), h.Browser), "browserdoh")
			if fix == "browserdoh" && fixURL == "" {
				fixURL, fixNote = dohFixNote(h, tr("Yeniden dene", "Try again"))
			}
			break
		}
	}
	if discordSeen() {
		docSet(1, "ok", tr("Evet, Discord'un adresleri LocalDNS'ten soruluyor.", "Yes, Discord's addresses are resolved through LocalDNS."))
	} else if phone {
		docSet(1, "warn", tr("Henüz sorulmadı.", "Not yet."))
		if phonePrivDNS.Load() {
			advise("warn", tr("Telefonun \"Özel DNS\" ayarı açık: adresler LocalDNS'e sorulmuyor. Aşağıdaki düğme ağ ayarlarını açar; Özel DNS'i \"Kapalı\" yap, sonra Discord'u kapatıp yeniden aç.",
				"The phone's \"Private DNS\" is on, so addresses aren't asked through LocalDNS. The button below opens the network settings; set Private DNS to \"Off\", then close Discord and open it again."), "privatedns")
		} else {
			advise("warn", tr("Discord, LocalDNS bağlandıktan sonra yeniden açılmamış. Aşağıdaki düğme Discord'un uygulama sayfasını açar: \"Durmaya zorla\"ya bas, sonra Discord'u yeniden aç.",
				"Discord hasn't been restarted since LocalDNS connected. The button below opens Discord's app page: tap \"Force stop\", then open Discord again."), "discordinfo")
		}
	} else if canRestartDiscord() {
		docSet(1, "warn", tr("Henüz sorulmadı.", "Not yet."))
		advise("warn", tr("Discord, LocalDNS bağlandıktan sonra yeniden açılmamış. Aşağıdaki düğme Discord'u kapatıp yeniden açar.",
			"Discord hasn't been restarted since LocalDNS connected. The button below closes Discord and opens it again."), "discord")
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
			if dnsAutoOn() {
				advise("bad", tr("Güvenli DNS sunucusuna ulaşılamıyor. Ayarlar › DNS sunucusu'ndan elle başka bir sunucu seç ve yeniden dene.",
					"The secure DNS server can't be reached. Pick another server by hand in Settings › DNS server and try again."))
			} else {
				advise("bad", tr("Güvenli DNS sunucusuna ulaşılamıyor. Aşağıdaki düğme en hızlı çalışan sunucuyu kendisi seçer.",
					"The secure DNS server can't be reached. The button below picks the fastest working server for you."), "dnsauto")
			}
		case r.Kind == "ip":
			advise("bad", tr("Discord'un adresine hiç ulaşılamıyor: sağlayıcı IP adresini engelliyor ya da Discord'da kesinti var. Bu engeli LocalDNS aşamaz; Wi‑Fi ile mobil veri arasında geçip yeniden dene.",
				"Discord's address can't be reached at all: the provider blocks the IP or Discord has an outage. LocalDNS can't bypass this; switch between Wi‑Fi and mobile data and try again."))
		case r.Kind == "dpi":
			advise("bad", tr("Sağlayıcının filtresi LocalDNS'in yöntemlerini bu bağlantıda tanıyor. Aşağıdaki düğme öğrenilen yöntemleri silip hepsini baştan dener; olmazsa Wi‑Fi ile mobil veri arasında geçip yeniden dene ya da Loglar › Sorun raporu › GitHub'da bildir.",
				"The provider's filter recognises LocalDNS's methods on this connection. The button below forgets the learned methods and tries them all again; if that fails, switch between Wi‑Fi and mobile data or use Logs › Problem report › Report on GitHub."), "relearn")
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

// browserDoHUser: güvenli DNS'i açık ve kullanıcının kapatabileceği ilk tarayıcı
func browserDoHUser() (dohHit, bool) {
	for _, h := range browserDoH() {
		if !h.Policy {
			return h, true
		}
	}
	return dohHit{}, false
}

// dohFixNote: "browserdoh" düğmesinin kopyalayacağı adres ve sonra ne yapılacağı; again: yeniden deneme düğmesinin adı
func dohFixNote(h dohHit, again string) (url, note string) {
	return h.Settings, fmt.Sprintf(tr("Adres kopyalandı: %s\n%s tarayıcısının adres çubuğuna yapıştırıp Enter'a bas, \"Güvenli DNS kullan\" (DNS-over-HTTPS) ayarını kapat, sonra \"%s\" düğmesine bas.",
		"Address copied: %s\nPaste it into %s's address bar and press Enter, turn off \"Use secure DNS\" (DNS-over-HTTPS), then press \"%s\"."), h.Settings, h.Browser, again)
}

// fixLabel: düzeltme düğmesinin yazısı
func fixLabel(fix string) string {
	switch fix {
	case "connect":
		return tr("Bağlan ve yeniden dene", "Connect and check again")
	case "dnsauto":
		return tr("En hızlı DNS sunucusunu seç", "Pick the fastest DNS server")
	case "relearn":
		return tr("Yöntemleri baştan dene", "Try all methods again")
	case "discord":
		return tr("Discord'u yeniden başlat", "Restart Discord")
	case "privatedns":
		return tr("Ağ ayarlarını aç", "Open network settings")
	case "discordinfo":
		return tr("Discord'un uygulama sayfasını aç", "Open Discord's app page")
	case "browserdoh":
		return tr("Ayar sayfasının adresini kopyala", "Copy the settings address")
	}
	return ""
}

// applyDoctorFix: sihirbazın önerdiği düzeltmeyi uygular (bitince arayüz sihirbazı yeniden çalıştırır).
// Yalnızca son raporun önerdiği düzeltme kabul edilir.
func applyDoctorFix(fix string) error {
	docMu.Lock()
	want := docCur.Fix
	docMu.Unlock()
	if fix == "" || fix != want {
		return fmt.Errorf("%s", tr("Bu düzeltme şu an önerilmiyor.", "This fix isn't suggested right now."))
	}
	return applyFix(fix)
}

// docFixFailed: düzeltme uygulanamadı; telefonda sonuç rapor olarak gider
func docFixFailed(err error) {
	docMu.Lock()
	docCur.Running, docCur.Done, docCur.Kind, docCur.Summary = false, true, "bad", err.Error()
	docCur.Fix, docCur.FixLabel, docCur.FixURL, docCur.FixNote = "", "", "", ""
	docMu.Unlock()
}

// applyFix: tek düğmeyle uygulanan düzeltme (sorun giderici ve site testi ortak kullanır)
func applyFix(fix string) error {
	switch fix {
	case "browserdoh", "privatedns", "discordinfo": // arayüz yapar (adresi kopyalar / ayar sayfasını açar)
	case "connect":
		s := eng.snapshot()
		if s.State == "açık" {
			return nil
		}
		mode := s.Mode
		if !validMode(mode) {
			mode = "web"
		}
		eng.Start(mode)
		for i := 0; i < 60 && eng.snapshot().State == "başlıyor"; i++ {
			time.Sleep(250 * time.Millisecond)
		}
		if eng.snapshot().State != "açık" {
			return fmt.Errorf("%s", tr("Bağlanılamadı; Loglar sekmesine bak.", "Couldn't connect; see the Logs tab."))
		}
	case "dnsauto":
		cfgMu.Lock()
		cfg.DNSAuto = true
		cfgMu.Unlock()
		saveConfig()
		applog("%s", tr("[i] Sorun giderici: DNS sunucusu otomatik seçilecek.", "[i] Troubleshooter: DNS server will be picked automatically."))
		autoPickDNS()
	case "relearn":
		forgetLearned()
		applog("%s", tr("[i] Sorun giderici: öğrenilen yöntemler silindi, siteler yöntemleri baştan deneyecek.", "[i] Troubleshooter: learned methods cleared; sites will try every method again."))
	case "discord":
		if err := restartDiscord(); err != nil {
			return err
		}
		applog("%s", tr("[i] Sorun giderici: Discord yeniden başlatıldı.", "[i] Troubleshooter: Discord was restarted."))
		time.Sleep(6 * time.Second) // Discord açılıp adreslerini sorsun
	}
	return nil
}
