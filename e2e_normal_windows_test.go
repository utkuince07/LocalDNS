//go:build windows && e2e

// Normal mod (yönetici izni olmadan) uçtan uca denemesi. CI yönetici olarak çalışır; deneme kendini yönetici
// izinleri kısıtlanmış bir anahtarla (Yöneticiler grubu devre dışı, Orta bütünlük düzeyi) yeniden çalıştırır.
// Alt süreç bağlanır: yalnızca proxy betiği kurulmalı, DNS kuralı yazılmamalı, siteler proxy'den açılmalı;
// kesince proxy ayarı eski hâline dönmeli.
package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var normalChildOut = flag.String("e2e-normal-out", "", "(deneme) normal mod alt sürecinin sonuç dosyası")

var (
	advapi32               = windows.NewLazySystemDLL("advapi32.dll")
	pCreateRestrictedToken = advapi32.NewProc("CreateRestrictedToken")
)

// normalUserToken: bu sürecin anahtarından, UAC'nin izinsiz anahtarı gibi: Yöneticiler grubu yalnızca "reddet"
// olarak kalır, ayrıcalıklar çıkarılır (LUA_TOKEN), bütünlük düzeyi Orta'ya indirilir.
func normalUserToken() (windows.Token, error) {
	const disableMaxPrivilege, luaToken = 0x1, 0x4
	var self windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ALL_ACCESS, &self); err != nil {
		return 0, err
	}
	defer self.Close()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return 0, err
	}
	dis := windows.SIDAndAttributes{Sid: admins}
	var tok windows.Token
	if r, _, err := pCreateRestrictedToken.Call(uintptr(self), disableMaxPrivilege|luaToken, 1, uintptr(unsafe.Pointer(&dis)),
		0, 0, 0, 0, uintptr(unsafe.Pointer(&tok))); r == 0 {
		return 0, err
	}
	medium, err := windows.CreateWellKnownSid(windows.WinMediumLabelSid)
	if err != nil {
		tok.Close()
		return 0, err
	}
	tml := windows.Tokenmandatorylabel{Label: windows.SIDAndAttributes{Sid: medium, Attributes: windows.SE_GROUP_INTEGRITY}}
	if err := windows.SetTokenInformation(tok, windows.TokenIntegrityLevel, (*byte)(unsafe.Pointer(&tml)), tml.Size()); err != nil {
		tok.Close()
		return 0, err
	}
	return tok, nil
}

func TestE2ENormalMode(t *testing.T) {
	if *normalChildOut != "" {
		t.Skip("alt süreç")
	}
	if !isElevated() {
		t.Skip("deneme yönetici olarak başlatılmalı (kısıtlı alt süreç oluşturulur)")
	}
	if n := ourRules(t); n != 0 {
		t.Fatalf("deneme başlamadan %d LocalDNS kuralı var", n)
	}
	tok, err := normalUserToken()
	if err != nil {
		t.Fatalf("kısıtlı anahtar alınamadı: %v", err)
	}
	defer tok.Close()
	out := filepath.Join(t.TempDir(), "sonuc.txt")
	exe, _ := os.Executable()
	cmd := exec.Command(exe, "-test.run=^TestE2ENormalChild$", "-test.v", "-test.count=1",
		"-e2e-normal-out="+out, "-ui=18053", "-proxy=18153", "-port=10053", "-tls=10443")
	cmd.SysProcAttr = &syscall.SysProcAttr{Token: syscall.Token(tok)}
	b, err := cmd.CombinedOutput()
	t.Logf("alt süreç çıktısı:\n%s", b)
	res, rerr := os.ReadFile(out)
	if rerr != nil {
		t.Fatalf("alt süreç sonuç yazmadı (%v): %v", err, rerr)
	}
	r := strings.TrimSpace(string(res))
	switch {
	case r == "ok":
	case strings.HasPrefix(r, "skip"):
		t.Skipf("alt süreç: %s", r)
	default:
		t.Errorf("normal mod: %s", r)
	}
	if n := ourRules(t); n != 0 {
		t.Errorf("normal modda %d NRPT kuralı yazılmış", n)
	}
}

// TestE2ENormalChild: kısıtlı anahtarla çalışan alt süreç (yalnızca TestE2ENormalMode başlatır)
func TestE2ENormalChild(t *testing.T) {
	if *normalChildOut == "" {
		t.Skip("yalnızca alt süreç olarak çalışır")
	}
	var errs []string
	fail := func(f string, a ...any) { errs = append(errs, fmt.Sprintf(f, a...)) }
	defer func() {
		r := "ok"
		if len(errs) > 0 {
			r = strings.Join(errs, "; ")
		}
		_ = os.WriteFile(*normalChildOut, []byte(r), 0o644)
	}()
	if isElevated() {
		errs = []string{"skip: kısıtlı anahtar yine yönetici izinli"}
		return
	}
	pacFlags0, pacURL0, ok := pacGet()
	if !ok {
		fail("proxy ayarı okunamadı")
		return
	}
	if err := boot(false); err != nil {
		fail("açılış: %v", err)
		return
	}
	defer eng.Shutdown()
	if d := secureDir(); !strings.HasPrefix(strings.ToLower(d), strings.ToLower(dataDir)) {
		fail("normal modda yedek klasörü kullanıcı klasöründe değil: %s", d)
	}
	eng.Start("web")
	s := waitState(t, "açık", 90*time.Second)
	if s.State != "açık" {
		fail("bağlanılamadı: durum=%s ileti=%q", s.State, s.Msg)
		return
	}
	t.Logf("bağlandı: %s", s.Msg)
	if !strings.Contains(s.Msg, tr("Normal mod", "Normal mode")) {
		fail("ileti normal modu söylemiyor: %q", s.Msg)
	}
	f, u, ok := pacGet()
	if !ok || f&flagAutoProxyURL == 0 || !isOurPac(u) {
		fail("proxy betiği kurulmadı (bayrak=%d adres=%q)", f, u)
	}
	if _, err := os.Stat(pacBackupPath()); err != nil {
		fail("proxy yedeği yok: %v", err)
	}
	px, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", *proxyPort))
	c := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{Proxy: http.ProxyURL(px), TLSClientConfig: &tls.Config{}}}
	for _, site := range []string{"https://discord.com/", "https://www.wikipedia.org/"} {
		var err error
		for i := 0; i < 3; i++ {
			var resp *http.Response
			if resp, err = c.Get(site); err == nil {
				resp.Body.Close()
				break
			}
			time.Sleep(2 * time.Second)
		}
		if err != nil {
			fail("%s proxy'den açılamadı: %v", site, err)
		}
	}
	eng.Stop()
	if s := waitState(t, "kapalı", 30*time.Second); s.State != "kapalı" {
		fail("bağlantı kesilemedi: durum=%s ileti=%q", s.State, s.Msg)
	}
	f, u, ok = pacGet()
	if !ok || isOurPac(u) || u != pacURL0 || f&flagAutoProxyURL != pacFlags0&flagAutoProxyURL {
		fail("proxy ayarı geri alınmadı: önce bayrak=%d adres=%q, sonra bayrak=%d adres=%q", pacFlags0, pacURL0, f, u)
	}
	if hasLeftovers() {
		fail("kesince yedek dosyası kaldı")
	}
}
