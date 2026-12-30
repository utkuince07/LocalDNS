//go:build android || androidlinux

// Android giriş noktası. Uygulama (Java) bu ikiliyi çalıştırır, VPN'in TUN dosya tanıtıcısını
// soyut bir unix soketi üzerinden (SCM_RIGHTS) verir. Durum her saniye stdout'a tek satır JSON yazılır.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

var (
	sockFlag = flag.String("sock", "", "TUN tanıtıcısının alınacağı soyut unix soketi")
	modeFlag = flag.String("mode", "all", "all|apps (eski: discord)")
	tzFlag   = flag.Int("tz", 0, "yerel saat farkı (saniye); kayıt saatleri için")
	dnsFlag  = flag.String("dns", "", "DNS sağlayıcıları, virgülle (cloudflare,google,quad9,adguard)")
	dnsURL   = flag.String("dns-custom", "", "isteğe bağlı özel DoH adresi (https://…)")
	adFlag   = flag.String("adblock", "", "reklam engelleyici listesi (normal|pro), boşsa kapalı")
	adAllowF = flag.String("adallow", "", "reklam engelleyicide izin verilen siteler, virgülle")
	thrFlag  = flag.Bool("threat", false, "zararlı site koruması")
	autoDNS  = flag.Bool("dns-auto", false, "bağlanırken en hızlı DNS sunucularını seç")
	speedRun = flag.Bool("speedtest", false, "yalnızca DNS hız ölçümü yap, sonucu yaz ve çık")
	langFlag = flag.String("lang", "tr", "kayıt dili: tr|en")
	ispFlag  = flag.String("isp", "", "telefonun gerçek ağının (Wi‑Fi / mobil veri) DNS sunucuları, virgülle")
)

// setPhoneISP: engel algılama ve yakın (CDN) sunucu için sağlayıcının DNS sunucuları. Boşsa algılama kapalıdır:
// bütün adlar güvenli DNS'ten çözülür (eski davranış).
func setPhoneISP(list string) {
	var isp []string
	for _, a := range strings.Split(list, ",") {
		if ip := net.ParseIP(strings.TrimSpace(a)); ip != nil && ip.To4() != nil && !ip.IsLoopback() {
			isp = append(isp, ip.String())
		}
	}
	setISPDNS(isp)
	resetWebBlock()
	flushCache()
	webOn.Store(len(isp) > 0)
}

func emit(v any) {
	b, _ := json.Marshal(v)
	os.Stdout.Write(append(b, '\n'))
}

func receiveTun(name string) (*os.File, error) {
	c, err := net.Dial("unix", "@"+name)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	uc := c.(*net.UnixConn)
	// Soketin karşı ucu yalnızca kendi uygulamamız olabilir (başka uygulama VPN arayüzünü veremez/çalamaz)
	if err := checkPeerUID(uc); err != nil {
		return nil, err
	}
	_ = uc.SetDeadline(time.Now().Add(10 * time.Second))
	buf := make([]byte, 16)
	oob := make([]byte, syscall.CmsgSpace(4*4))
	_, oobn, _, _, err := uc.ReadMsgUnix(buf, oob)
	if err != nil {
		return nil, err
	}
	msgs, err := syscall.ParseSocketControlMessage(oob[:oobn])
	if err != nil {
		return nil, err
	}
	for _, m := range msgs {
		fds, err := syscall.ParseUnixRights(&m)
		if err == nil && len(fds) > 0 {
			_, _ = uc.Write([]byte{1}) // alındı
			syscall.CloseOnExec(fds[0])
			return os.NewFile(uintptr(fds[0]), "tun"), nil
		}
	}
	return nil, errors.New("TUN tanıtıcısı gelmedi")
}

func checkPeerUID(uc *net.UnixConn) error {
	rc, err := uc.SyscallConn()
	if err != nil {
		return err
	}
	var cred *syscall.Ucred
	var serr error
	if err := rc.Control(func(fd uintptr) {
		cred, serr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return err
	}
	if serr != nil {
		return serr
	}
	if int(cred.Uid) != os.Getuid() {
		return fmt.Errorf("soket başka bir uygulamaya ait (uid %d)", cred.Uid)
	}
	return nil
}

func main() {
	flag.Parse()
	tuneGC()
	consoleLog = false
	time.Local = time.FixedZone("yerel", *tzFlag)
	initPaths()
	if validLang(*langFlag) {
		cfg.Lang = *langFlag
	}
	if *speedRun { // VPN olmadan: uygulamanın kendi ağından ölçülür
		emit(map[string]any{"speed": dnsSpeedTest(*dnsURL)})
		return
	}
	modeName := map[string]string{"discord": tr("Discord uygulaması", "Discord app"), "all": tr("Tüm uygulamalar", "All apps"),
		"apps": tr("Seçili uygulamalar", "Selected apps")}[*modeFlag]
	if modeName == "" {
		modeName = *modeFlag
	}
	var ids []string
	for _, id := range strings.Split(*dnsFlag, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	if _, _, err := setDNSServers(ids, *dnsURL); err != nil {
		applog("[!] %v", err)
		_, _, _ = setDNSServers(ids, "")
	}
	setAllow([]string{*adAllowF})
	if *adFlag != "" {
		setAdblock(true, *adFlag, []string{*adAllowF})
	}
	if *thrFlag {
		setThreat(true)
	}
	setPhoneISP(*ispFlag)
	loadHistory()
	tun, err := receiveTun(*sockFlag)
	if err != nil {
		emit(map[string]any{"fatal": "VPN arayüzü alınamadı: " + err.Error()})
		os.Exit(2)
	}
	if *autoDNS {
		cfg.DNSAuto = true
		autoPickDNS()
	}
	applog("[OK] LocalDNS telefon motoru başladı (%s). Güvenli DNS: %s", modeName, dnsLabel())
	if *adFlag != "" {
		applog("[i] Reklam engelleyici açık (%s liste).", adLevelByID(*adFlag).name)
	}
	if *thrFlag {
		applog("%s", tr("[i] Zararlı site koruması açık.", "[i] Malicious site protection is on."))
	}
	applog("[i] Discord açıksa tamamen kapatıp yeniden açın; eski bağlantılar ancak böyle yenilenir.")

	ctx, cancel := context.WithCancel(context.Background())
	// Uygulama kapanırsa (stdin kapanır) ya da sinyal gelirse çık
	// Uygulama komutları da buradan gelir (satır satır), ör. "test ornek.com 192.168.1.1,8.8.8.8"
	go func() {
		r := bufio.NewReader(os.Stdin)
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				cancel()
				return
			}
			command(strings.TrimSpace(line))
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	go func() { <-sig; cancel() }()

	start := time.Now()
	go func() {
		// Durum satırı: uygulama açıkken saniyede bir; arka plandayken 5 saniyede bir kısa durum (bildirim için);
		// ekran kapalıyken dakikada bir (uyarılar ayrıca hemen gider). Telefon boşuna uyanmasın.
		tm := time.NewTimer(time.Second)
		defer tm.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tm.C:
			case <-uiKick:
			}
			wait := time.Second
			switch {
			case screenOff.Load():
				wait = time.Minute
			case !uiShown.Load():
				wait = 5 * time.Second
			}
			tm.Reset(wait)
			if wait > time.Second {
				emit(map[string]any{"slim": true, "dns": stats.total.Load(), "voice": voiceSnapshot(),
					"adblock": adSnapshot(), "threat": threatSnapshot(), "alert": alertSnapshot()})
				continue
			}
			markUI()
			n := stats.total.Load()
			var avg int64
			if n > 0 {
				avg = stats.sumMs.Load() / n
			}
			stats.mu.Lock()
			recent := append([]recentItem{}, stats.recent[:min(20, len(stats.recent))]...)
			stats.mu.Unlock()
			emit(map[string]any{
				"up": int64(time.Since(start).Seconds()), "dns": n, "hits": stats.hits.Load(), "errors": stats.errors.Load(),
				"tunnels": stats.tunnels.Load(), "failures": stats.failures.Load(), "avgMs": avg,
				"tcp": mstats.tcpOpen.Load(), "udp": mstats.udpOpen.Load(),
				"in": mstats.bytesIn.Load(), "out": mstats.bytesOut.Load(),
				"voice": voiceSnapshot(), "recent": recent, "log": recentLog(80), "adblock": adSnapshot(),
				"threat": threatSnapshot(), "alert": alertSnapshot(), "dnsLabel": dnsLabel(), "dnsPath": int(curTier.Load()), "speed": speedSnapshot(),
				"blocked": recentBlocked(),
			})
		}
	}()

	go adRefresher(ctx)
	go historyLoop(ctx)
	go voicePingLoop(ctx)
	go healthLoop(ctx, nil, nil)
	errc := make(chan error, 1)
	go func() { errc <- runMobile(ctx, tun) }()
	select {
	case <-ctx.Done():
	case err := <-errc:
		if err != nil {
			applog("[!] VPN arayüzü kapandı: %v", err)
		}
	}
	tun.Close()
	saveHistory()
	applog("[OK] Motor durdu.")
}

// Uygulama ekranda mı ("ui 1" / "ui 0"), ekran kapalı mı ("screen 0" / "screen 1"); değilse motor az veri
// üretir ve seyrek uyanır
var (
	uiShown   atomic.Bool
	screenOff atomic.Bool
	uiKick    = make(chan struct{}, 1)
)

func kickUI() {
	select {
	case uiKick <- struct{}{}: // durum hemen gönderilsin
	default:
	}
}

func init() {
	uiShown.Store(true)
	// Telefonda bekleyen bağlantılara 15 saniyede bir yoklama gönderilmez (radyo boşuna uyanmasın);
	// uygulamaların kendi canlı tutma mesajları yeter
	upKeepAlive = -1
	// Uyarı (bağlantı koptu / geri geldi) ekran kapalıyken de hemen bildirime gitsin
	notifyFn = func(string, string, bool) { kickUI() }
}

// command: uygulamadan gelen tek satırlık komut
func command(line string) {
	f := strings.Fields(line)
	if len(f) == 2 && f[0] == "ui" {
		uiShown.Store(f[1] == "1")
		if f[1] == "1" {
			kickUI()
		}
		return
	}
	if len(f) == 2 && f[0] == "screen" {
		screenOff.Store(f[1] == "0")
		if f[1] == "1" {
			kickUI()
		}
		return
	}
	// isp a,b: ağ değişti (Wi‑Fi <-> mobil veri), sağlayıcının DNS sunucuları
	if len(f) >= 1 && f[0] == "isp" {
		list := ""
		if len(f) > 1 {
			list = f[1]
		}
		setPhoneISP(list)
		return
	}
	if len(f) == 1 && f[0] == "histreset" {
		resetHistory()
		return
	}
	// allow a.com,b.com: izin verilenler listesi (uygulama kaydeder), yeniden bağlanmadan uygulanır
	if len(f) >= 1 && f[0] == "allow" {
		list := ""
		if len(f) > 1 {
			list = f[1]
		}
		allow := normalizeAllow([]string{list})
		allowMu.Lock()
		old := map[string]bool{}
		for _, h := range adAllow {
			old[h] = true
		}
		allowMu.Unlock()
		setAllow(allow)
		var added []string
		for _, h := range allow {
			forgetBlocked(h)
			if !old[h] {
				added = append(added, h)
			}
		}
		flushCache()
		if len(added) > 0 {
			applog("[OK] %s", tr("İzin verildi: ", "Allowed: ")+strings.Join(added, ", "))
		}
		return
	}
	// doctor <isp> <özel dns 0|1> [düzeltme]: sihirbaz; düzeltme verilirse önce o uygulanır
	if len(f) >= 1 && f[0] == "doctor" {
		isp := phoneArgs(f[1:])
		send := func() { emit(map[string]any{"doctor": doctorView()}) }
		go func() {
			if len(f) > 3 {
				if err := applyDoctorFix(f[3]); err != nil {
					docFixFailed(err)
					send()
					return
				}
			}
			siteISPDNS = func() []string { return isp }
			if !startDoctor(true, true, send) {
				send()
			}
		}()
		return
	}
	// test <site> <isp> <özel dns 0|1> [düzeltme]
	if len(f) < 2 || f[0] != "test" {
		return
	}
	fail := func(h, msg string) {
		emit(map[string]any{"sitetest": siteReport{Host: h, Error: msg, At: time.Now().UnixMilli()}})
	}
	host, err := normalizeHost(f[1])
	if err != nil {
		fail(f[1], err.Error())
		return
	}
	isp := phoneArgs(f[2:])
	if !siteTestMu.TryLock() {
		fail(host, tr("Başka bir test sürüyor, biraz bekle.", "Another test is running, wait a moment."))
		return
	}
	go func() {
		defer siteTestMu.Unlock()
		if len(f) > 4 {
			if err := applySiteFix(f[4]); err != nil {
				fail(host, err.Error())
				return
			}
		}
		emit(map[string]any{"sitetest": phoneSiteTest(host, isp)})
	}()
}

// phoneArgs: "<isp dns listesi> <özel dns 0|1>": listeyi döner, Özel DNS bilgisini saklar
func phoneArgs(f []string) (isp []string) {
	if len(f) > 0 {
		for _, a := range strings.Split(f[0], ",") {
			if ip := net.ParseIP(a); ip != nil && ip.To4() != nil && !ip.IsLoopback() {
				isp = append(isp, ip.String())
			}
		}
	}
	phonePrivDNS.Store(len(f) > 1 && f[1] == "1")
	return isp
}

// phoneSiteTest: masaüstündeki site testi + telefona özgü sonuçlar (tarayıcı bu siteyi LocalDNS'e sordu mu?)
func phoneSiteTest(host string, isp []string) siteReport {
	siteISPDNS = func() []string { return isp }
	dns, tun := seenHost(host) // testin kendi sorguları sayılmasın diye önce bak
	r := siteTest(host)
	r.PhoneDNS, r.PhoneTunnel = &dns, tun
	switch r.Kind {
	case "nodns":
		r.Verdict = tr("Güvenli DNS bu adı çözemedi. Adresi doğru yazdığından emin ol; Ana sayfadaki DNS sunucusu bölümünden başka bir sunucu seçip yeniden dene.",
			"Secure DNS couldn't resolve this name. Check the address, or pick another server under DNS server and try again.")
	case "dns":
		r.Verdict = tr("Site yalnızca DNS ile engellenmiş. \"Tüm uygulamalar\" modu bunu aşar.",
			"The site is blocked only by DNS; LocalDNS opens it while connected.")
	case "ok":
		r.Verdict = tr("Bu telefondan siteye engelsiz bağlanılıyor.",
			"This phone reaches the site without a block.")
	case "sni":
		r.Verdict = tr("Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: ", "The site is blocked by its name (SNI). LocalDNS can open it with: ") + strings.Join(localNames(r.works()), ", ") + "."
	case "dpi":
		r.Verdict = tr("Site engelli ve LocalDNS'in yöntemlerinin hiçbiri bu bağlantıda işe yaramadı. Wi‑Fi ile mobil veri arasında geçip yeniden dene; sağlayıcıya göre sonuç değişebilir.",
			"The site is blocked and none of LocalDNS's methods worked on this connection. Switch between Wi‑Fi and mobile data and try again; results differ by provider.")
	case "ip":
		r.Verdict = tr("Sitenin adresine hiç bağlanılamıyor: sağlayıcı sitenin IP adresini engelliyor ya da site kapalı. "+
			"Bu engeli LocalDNS aşamaz (trafiği yurt dışındaki bir sunucudan geçiren bir VPN gerekir). Wi‑Fi ile mobil veri arasında geçip yeniden dene.",
			"The site's address can't be reached at all: the provider blocks its IP or the site is down. LocalDNS can't bypass this. Switch between Wi‑Fi and mobile data and try again.")
	}
	if r.Kind == "dns" || r.Kind == "ok" || r.Kind == "sni" {
		switch {
		case !dns:
			r.Verdict += tr(" Ama telefon bu adı LocalDNS'e hiç sormadı: tarayıcı başka bir DNS kullanıyor. Telefonun Ayarlar › Ağ › Özel DNS seçeneğini \"Kapalı\" yap, Chrome'da Ayarlar › Gizlilik › \"Güvenli DNS kullan\" seçeneğini kapat, sonra Chrome'u tamamen kapatıp aç.",
				" But the phone never asked LocalDNS for this name: the browser uses another DNS. Set the phone's Settings › Network › Private DNS to \"Off\", turn off Chrome's Settings › Privacy › \"Use secure DNS\", then fully close and reopen Chrome.")
		case strings.HasPrefix(tun, "BAŞARISIZ"):
			r.Verdict += tr(" Tarayıcının son denemesi başarısız oldu; sayfayı yenile.", " The browser's last attempt failed; reload the page.")
		}
	}
	phoneSiteFix(&r, dns)
	r.At = time.Now().UnixMilli()
	seen := "hiç sormadı"
	if dns {
		seen = "sordu"
	}
	if tun != "" {
		seen += ", son tünel: " + tun
	}
	applog("    Telefon: tarayıcı bu adı LocalDNS'e %s", seen)
	return r
}
