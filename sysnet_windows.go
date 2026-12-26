//go:build windows

package main

import (
	"context"
	"errors"
	"net"
	"os"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// NRPT (Name Resolution Policy Table) kuralları Windows'un DNS istemcisinin okuduğu bu anahtarda durur.
// Add-DnsClientNrptRule de yerel kuralları buraya yazar; Tailscale gibi programlar da doğrudan yazar.
const (
	nrptBase     = `SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`
	inetSettings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
)

var (
	dnsapi                 = windows.NewLazySystemDLL("dnsapi.dll")
	pDnsFlushResolverCache = dnsapi.NewProc("DnsFlushResolverCache")
	wininet                = windows.NewLazySystemDLL("wininet.dll")
	pInternetSetOptionW    = wininet.NewProc("InternetSetOptionW")
	pInternetQueryOptionW  = wininet.NewProc("InternetQueryOptionW")
	kernel32               = windows.NewLazySystemDLL("kernel32.dll")
	pGlobalFree            = kernel32.NewProc("GlobalFree")
)

// flushSystemDNS: Windows DNS önbelleğini temizler (ipconfig /flushdns ile aynı, program başlatmadan).
func flushSystemDNS() {
	if pDnsFlushResolverCache.Find() == nil {
		_, _, _ = pDnsFlushResolverCache.Call()
		return
	}
	runHidden("ipconfig", "/flushdns")
}

// nudgeDnscache: DNS istemcisi hizmetine "ayarların değişti" der (sc control dnscache paramchange).
func nudgeDnscache() {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return
	}
	defer windows.CloseServiceHandle(m)
	name, _ := windows.UTF16PtrFromString("Dnscache")
	s, err := windows.OpenService(m, name, windows.SERVICE_PAUSE_CONTINUE)
	if err != nil {
		return
	}
	defer windows.CloseServiceHandle(s)
	var st windows.SERVICE_STATUS
	_ = windows.ControlService(s, windows.SERVICE_CONTROL_PARAMCHANGE, &st)
}

func nrptWrite(domains []string) error {
	names := nrptNames(domains)
	if len(names) == 0 {
		return errors.New("yönlendirilecek alan adı yok")
	}
	if _, err := nrptClear(); err != nil {
		return err
	}
	if err := os.MkdirAll(secureDir(), 0o755); err != nil {
		return err
	}
	// İşaret kurallardan önce yazılır: program yarıda kapanırsa açılışta kurallar temizlenir.
	if err := os.WriteFile(nrptMarkPath(), []byte(nrptMarkerPrefix+"\n"+strings.Join(domains, ",")), 0o644); err != nil {
		return err
	}
	for _, chunk := range chunkNames(names, nrptMaxPerRule) {
		g, err := windows.GenerateGUID()
		if err != nil {
			return err
		}
		k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, nrptBase+`\`+g.String(), registry.SET_VALUE)
		if err != nil {
			return err
		}
		err = writeRule(k, chunk)
		k.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// Ad listesi en son yazılır: DNS istemcisi kuralı yarım okursa adsız kuralı yok sayar.
func writeRule(k registry.Key, names []string) error {
	if err := k.SetStringValue("Comment", nrptComment); err != nil {
		return err
	}
	if err := k.SetDWordValue("Version", 1); err != nil {
		return err
	}
	if err := k.SetStringValue("GenericDNSServers", "127.0.0.1"); err != nil {
		return err
	}
	if err := k.SetDWordValue("ConfigOptions", 0x8); err != nil { // 8 = bu DNS sunucularını kullan
		return err
	}
	return k.SetStringsValue("Name", names)
}

// nrptClear: LocalDNS'in kurallarını (açıklaması "LocalDNS" olanlar) siler.
func nrptClear() (int, error) {
	base, err := registry.OpenKey(registry.LOCAL_MACHINE, nrptBase, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return 0, nil
		}
		return 0, err
	}
	defer base.Close()
	ids, err := base.ReadSubKeyNames(0)
	if err != nil {
		return 0, err
	}
	n := 0
	var firstErr error
	for _, id := range ids {
		k, err := registry.OpenKey(base, id, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		c, _, _ := k.GetStringValue("Comment")
		k.Close()
		if c != nrptComment {
			continue
		}
		if err := registry.DeleteKey(base, id); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		n++
	}
	return n, firstErr
}

// nrptVerify: Windows'a rastgele bir ad sorar; soru bizim DNS sunucumuza ulaşırsa yönlendirme çalışıyor demektir.
func nrptVerify(domains []string, limit time.Duration) bool {
	return nrptVerifyOpt(domains, limit, true)
}

// nrptVerifyOpt: nudge false ise DNS istemcisi hizmetine dokunulmaz ve sistemin DNS önbelleği boşaltılmaz
// (bağlıyken 20 saniyede bir yapılan denetim: önbellek boşaltma oyunlarda ve uygulamalarda anlık takılmaya yol açar).
func nrptVerifyOpt(domains []string, limit time.Duration, nudge bool) bool {
	defer checkName.Store("")
	start := time.Now()
	nudged := !nudge
	for time.Since(start) < limit {
		if !nudged && time.Since(start) > 1200*time.Millisecond {
			nudged = true // DNS istemcisi kuralı hâlâ görmediyse hizmete haber ver
			nudgeDnscache()
			flushSystemDNS()
		}
		name := newCheckName(domains)
		hits := checkHits.Load()
		ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
		ips, _ := net.DefaultResolver.LookupHost(ctx, name)
		cancel()
		if checkHits.Load() != hits {
			return true
		}
		for _, ip := range ips {
			if ip == "127.0.0.2" {
				return true
			}
		}
		time.Sleep(120 * time.Millisecond)
	}
	return false
}

// routeOn: DNS yönlendirmesini kurar (Discord adları ya da Web modunda bütün adlar → 127.0.0.1).
// Kurallar doğrudan kayıt defterine yazılır ve gerçekten çalıştıkları denetlenir; Windows uygulamazsa
// PowerShell ile kurulur ve bu bilgisayar için bir dahaki sefere doğrudan o yol kullanılır.
func routeOn(domains []string) bool {
	t0 := time.Now()
	cfgMu.Lock()
	usePS := cfg.NrptPS
	cfgMu.Unlock()
	if !usePS {
		err := nrptWrite(domains)
		if err == nil {
			flushSystemDNS()
			if nrptVerify(domains, 4*time.Second) {
				applog("[i] DNS yönlendirmesi kuruldu (%d ms).", time.Since(t0).Milliseconds())
				return true
			}
			applog("[!] Windows DNS yönlendirmesini uygulamadı; PowerShell ile yeniden deneniyor…")
		} else {
			applog("[!] DNS yönlendirmesi yazılamadı (%v); PowerShell ile deneniyor…", err)
		}
		_, _ = nrptClear()
	}
	if !ps("nrpt", domains) {
		return false
	}
	if !usePS {
		if nrptVerify(domains, 1500*time.Millisecond) {
			applog("[i] Bu bilgisayarda DNS yönlendirmesi bundan sonra PowerShell ile kurulacak.")
			cfgMu.Lock()
			cfg.NrptPS = true
			cfgMu.Unlock()
			saveConfig()
		} else {
			applog("[!] DNS yönlendirmesi doğrulanamadı: başka bir program (VPN, güvenlik yazılımı, şirket ilkesi) Windows DNS ayarlarını yönetiyor olabilir.")
		}
	}
	return true
}

// ---------- Tarayıcı proxy betiği (WinINet) ----------
// Chrome, Edge, Opera, Brave ve Windows Ayarlar sayfası bu bağlantı ayarını okur.

// INTERNET_PER_CONN_OPTIONW: değer bir birlik (DWORD / LPWSTR / FILETIME), 8 bayt. uint64, C'deki
// hizalamayı her iki mimaride de verir (amd64: 8. bayt, 386: 4. bayt); işaretçi ilk baytlarda durur.
type inetOpt struct {
	Option uint32
	Value  uint64
}

// INTERNET_PER_CONN_OPTION_LISTW
type inetOptList struct {
	Size  uint32
	Conn  *uint16
	Count uint32
	Error uint32
	Opts  *inetOpt
}

const (
	inetPerConnOption   = 75
	inetSettingsChanged = 39
	inetRefresh         = 37
	optFlags            = 1
	optAutoConfigURL    = 4
	optFlagsUI          = 10
	flagDirect          = 1
	flagAutoProxyURL    = 4
)

func inetCall(set bool, opts []inetOpt) bool {
	l := inetOptList{Count: uint32(len(opts)), Opts: &opts[0]}
	l.Size = uint32(unsafe.Sizeof(l))
	n := l.Size
	var r uintptr
	if set {
		r, _, _ = pInternetSetOptionW.Call(0, inetPerConnOption, uintptr(unsafe.Pointer(&l)), uintptr(n))
	} else {
		r, _, _ = pInternetQueryOptionW.Call(0, inetPerConnOption, uintptr(unsafe.Pointer(&l)), uintptr(unsafe.Pointer(&n)))
	}
	runtime.KeepAlive(opts)
	return r != 0
}

// pacGet: şimdiki bayraklar (1 doğrudan, 2 elle proxy, 4 betik, 8 otomatik algıla) ve betik adresi
func pacGet() (int, string, bool) {
	if wininet.Load() != nil {
		return 0, "", false
	}
	for _, fo := range []uint32{optFlagsUI, optFlags} {
		opts := []inetOpt{{Option: fo}, {Option: optAutoConfigURL}}
		if !inetCall(false, opts) {
			continue
		}
		url := ""
		if p := *(**uint16)(unsafe.Pointer(&opts[1].Value)); p != nil {
			url = windows.UTF16PtrToString(p)
			_, _, _ = pGlobalFree.Call(uintptr(opts[1].Value))
		}
		return int(uint32(opts[0].Value)), url, true
	}
	return 0, "", false
}

// pacHolds: betik adresi ve "betik kullan" bayrağı geri okununca görünüyor mu (asıl ya da UI bayraklarından biri
// yeter; okunamıyorsa denetlenemez, tuttu sayılır)
func pacHolds(url string) bool {
	read := false
	for _, fo := range []uint32{optFlags, optFlagsUI} {
		opts := []inetOpt{{Option: fo}, {Option: optAutoConfigURL}}
		if !inetCall(false, opts) {
			continue
		}
		read = true
		cur := ""
		if p := *(**uint16)(unsafe.Pointer(&opts[1].Value)); p != nil {
			cur = windows.UTF16PtrToString(p)
			_, _, _ = pGlobalFree.Call(uintptr(opts[1].Value))
		}
		if uint32(opts[0].Value)&flagAutoProxyURL != 0 && cur == url {
			return true
		}
	}
	return !read
}

func pacSet(flags int, url string) bool {
	if wininet.Load() != nil {
		return false
	}
	var u *uint16
	if url != "" {
		u, _ = windows.UTF16PtrFromString(url)
	}
	// Bayraklar iki yerde tutulur: asıl bayraklar (1) ve Ayarlar sayfasının / ayarı okuyan programların baktığı
	// "UI" bayrakları (10). Yalnızca birincisi yazılınca Windows 10/11 ikincisini eski hâlinde bırakabiliyor:
	// tarayıcı betiği kullansa da ayar "tutmadı" görünüyordu. İkisi birlikte yazılır; eski sistemler 10'u
	// tanımazsa yalnızca 1 yazılır.
	ok := false
	for _, fo := range [][]uint32{{optFlagsUI, optFlags}, {optFlags}} {
		opts := make([]inetOpt, 0, 3)
		for _, o := range fo {
			opts = append(opts, inetOpt{Option: o, Value: uint64(uint32(flags))})
		}
		opts = append(opts, inetOpt{Option: optAutoConfigURL})
		if u != nil {
			*(**uint16)(unsafe.Pointer(&opts[len(opts)-1].Value)) = u
		}
		if ok = inetCall(true, opts); ok {
			break
		}
	}
	runtime.KeepAlive(u)
	if ok {
		_, _, _ = pInternetSetOptionW.Call(0, inetSettingsChanged, 0, 0)
		_, _, _ = pInternetSetOptionW.Call(0, inetRefresh, 0, 0)
	}
	return ok
}

// Eski sürümler yalnızca AutoConfigURL değerini yazıyordu; bize aitse kaldırılır.
func removeLegacyPac() {
	k, err := registry.OpenKey(registry.CURRENT_USER, inetSettings, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if v, _, err := k.GetStringValue("AutoConfigURL"); err == nil && isOurPac(v) {
		_ = k.DeleteValue("AutoConfigURL")
	}
}

// pacOn: tarayıcılara proxy betiğini verir (Web modu). Eski ayar bir kez yedeklenir.
func pacOn() bool {
	if err := pacOnNative(); err != nil {
		applog("[!] Tarayıcı proxy ayarı doğrudan yazılamadı (%v); PowerShell ile deneniyor…", err)
		return ps("pac", nil)
	}
	return true
}

func pacOnNative() error {
	if _, err := os.Stat(pacBackupPath()); err != nil {
		flags, old, ok := pacGet()
		if !ok {
			return errors.New("şimdiki proxy ayarı okunamadı")
		}
		if isOurPac(old) {
			old, flags = "", flags&^flagAutoProxyURL
		}
		if err := writePacBackup(pacBackup{Value: old, Flags: &flags}); err != nil {
			return err
		}
	}
	url := pacURL(time.Now().Unix()) // her seferinde farklı adres: tarayıcı betiği önbellekten almaz
	// Eski sürümlerin bıraktığı AutoConfigURL değeri YAZMADAN ÖNCE silinir. Yeni Windows'lar yazılan betik adresini
	// bu değere de kopyalar; sonradan silmek yeni ayarın "betik kullan" bayrağını da kaldırıyordu ("Tarayıcı proxy
	// ayarı yapılamadı" uyarısının nedeni buydu).
	removeLegacyPac()
	// 1 = doğrudan, 4 = betik kullan. "Otomatik algıla" (8) geçici kapatılır: önce onu denemek tarayıcıyı yavaşlatır.
	if !pacSet(flagDirect|flagAutoProxyURL, url) {
		return errors.New("proxy ayarı yazılamadı")
	}
	if !pacHolds(url) {
		f, cur, _ := pacGet()
		applog("[!] Windows proxy ayarını geri okuyunca betik görünmüyor (bayraklar=%d, adres=%q)", f, cur)
		return errors.New("Windows proxy ayarı tutmadı")
	}
	applog("[i] Tarayıcı proxy betiği ayarlandı.")
	return nil
}

// pacRestore: proxy ayarını LocalDNS'ten önceki hâline getirir.
func pacRestore() bool {
	adoptUserPacBackup()
	b, err := readPacBackup()
	if err != nil {
		if os.IsNotExist(err) {
			return true
		}
		applog("[!] Proxy yedeği okunamadı: %v", err)
		return false
	}
	var ok bool
	if b.Flags != nil {
		f := *b.Flags
		if f == 0 {
			f = flagDirect
		}
		ok = pacSet(f, b.Value)
	} else { // eski sürümün yedeği: yalnızca betik adresi geri konur ya da kaldırılır
		cur, _, _ := pacGet()
		if b.Value != "" {
			ok = pacSet(cur|flagAutoProxyURL, b.Value)
		} else {
			ok = pacSet(cur&^flagAutoProxyURL|flagDirect, "")
		}
		removeLegacyPac()
		if b.Value != "" {
			if k, err := registry.OpenKey(registry.CURRENT_USER, inetSettings, registry.SET_VALUE); err == nil {
				_ = k.SetStringValue("AutoConfigURL", b.Value)
				k.Close()
			}
		}
	}
	removeLegacyPac()
	if !ok {
		applog("[!] Proxy ayarı geri alınamadı.")
		return false
	}
	_ = os.Remove(pacBackupPath())
	applog("[i] Proxy ayarı geri alındı.")
	return true
}

// sysRestore: DNS yönlendirmesini ve proxy ayarını geri alır. PowerShell ile kurulmuş kurallar (eski sürümler ya da
// yedek yol) önce yine PowerShell ile kaldırılır: Windows'un DNS istemcisi bu yoldan haberdar edilir.
func sysRestore() bool {
	if !isElevated() { // normal mod: yalnızca proxy ayarı kurulmuştu (DNS kuralları yönetici izni ister)
		ok := pacRestore()
		if ok {
			_ = os.Remove(nrptMarkPath())
		}
		return ok
	}
	ranPS, ok := false, true
	if legacyRules() {
		ranPS, ok = true, ps("restore", nil)
	}
	n, err := nrptClear()
	if err != nil {
		applog("[!] DNS yönlendirme kuralları silinemedi: %v", err)
		ok = false
	} else if n > 0 {
		applog("[i] DNS yönlendirme kuralları kaldırıldı.")
		nudgeDnscache()
	}
	if !pacRestore() {
		ok = false
	}
	if !ok && !ranPS {
		ok = ps("restore", nil)
	}
	if ok {
		_ = os.Remove(nrptMarkPath())
	}
	flushSystemDNS()
	return ok
}

// Bağlıyken yönlendirme kuralı hâlâ çalışıyor mu (bağlantı denetimi için)
func init() {
	// Sağlık denetimi: önbellek boşaltmadan, sabırlı. Kural gerçekten kaybolduysa iki denetim sonra yeniden kurulur.
	routeCheck = func(domains []string) bool { return nrptVerifyOpt(domains, 3*time.Second, false) }
}
