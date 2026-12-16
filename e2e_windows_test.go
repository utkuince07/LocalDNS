//go:build windows && e2e

// Uçtan uca deneme: gerçek bir Windows'ta (CI: windows-latest, yönetici) bağlanır, sistem ayarlarının
// kurulduğunu ve trafiğin LocalDNS'ten geçtiğini denetler, bağlantıyı keser ve her şeyin geri alındığını doğrular.
// Çalıştırma: go test -tags e2e -run E2E -v .
package main

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

// ourRules: LocalDNS'in NRPT kuralı sayısı
func ourRules(t *testing.T) int {
	t.Helper()
	base, err := registry.OpenKey(registry.LOCAL_MACHINE, nrptBase, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer base.Close()
	ids, _ := base.ReadSubKeyNames(0)
	n := 0
	for _, id := range ids {
		k, err := registry.OpenKey(base, id, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		c, _, _ := k.GetStringValue("Comment")
		srv, _, _ := k.GetStringValue("GenericDNSServers")
		k.Close()
		if c == nrptComment {
			if srv != "127.0.0.1" {
				t.Errorf("kural %s yanlış sunucuya gidiyor: %q", id, srv)
			}
			n++
		}
	}
	return n
}

type stateMsg struct{ State, Msg string }

func waitState(t *testing.T, want string, limit time.Duration) stateMsg {
	t.Helper()
	end := time.Now().Add(limit)
	for {
		s := eng.snapshot()
		if s.State == want || s.State == "hata" || time.Now().After(end) {
			return stateMsg{s.State, s.Msg}
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func lookupVia(server, name string) ([]string, error) {
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, server)
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return r.LookupHost(ctx, name)
}

// httpsOK: sistemin çözücüsüyle (NRPT → LocalDNS) bir HTTPS sitesine bağlanır; sertifika doğrulanır.
func httpsOK(url string) error {
	c := &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{Proxy: nil, TLSClientConfig: &tls.Config{}}}
	var err error
	for i := 0; i < 3; i++ {
		var resp *http.Response
		resp, err = c.Get(url)
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return err
}

func TestE2EConnectDisconnect(t *testing.T) {
	if !isElevated() {
		t.Skip("yönetici izni gerekli")
	}
	if n := ourRules(t); n != 0 {
		t.Fatalf("deneme başlamadan %d LocalDNS kuralı var", n)
	}
	pacFlags0, pacURL0, ok := pacGet()
	if !ok {
		t.Fatal("proxy ayarı okunamadı")
	}
	if err := boot(true); err != nil {
		t.Fatalf("açılış: %v", err)
	}
	defer eng.Shutdown()

	// --- Bağlan ---
	t0 := time.Now()
	eng.Start("discord")
	s := waitState(t, "açık", 90*time.Second)
	if s.State != "açık" {
		t.Fatalf("bağlanılamadı: durum=%s ileti=%q", s.State, s.Msg)
	}
	t.Logf("bağlandı: %d ms — %s", time.Since(t0).Milliseconds(), s.Msg)

	if n := ourRules(t); n == 0 {
		t.Error("bağlıyken NRPT kuralı yok")
	}
	if !nrptVerifyOpt(routeDomains(), 5*time.Second, false) {
		t.Error("Windows DNS soruları LocalDNS'e gelmiyor (NRPT doğrulanamadı)")
	}
	if f, u, ok := pacGet(); !ok || f&flagAutoProxyURL == 0 || !isOurPac(u) {
		// Bazı Windows'lar (CI'daki servis oturumu gibi) betik bayrağını kabul etmez. O zaman LocalDNS proxy'yi
		// kurulmuş saymamalı ve arayüz bunu söylemeli; DNS yönlendirmesi tarayıcılar için yine çalışır.
		t.Logf("Windows proxy betiği bayrağını kabul etmedi (bayrak=%d adres=%q)", f, u)
		pacDiag(t)
		if s.Msg == "" || !strings.Contains(s.Msg, "proxy") {
			t.Errorf("proxy kurulamadığı hâlde kullanıcıya söylenmedi: %q", s.Msg)
		}
	} else {
		resp, err := http.Get(u)
		if err != nil {
			t.Errorf("proxy betiği alınamadı: %v", err)
		} else {
			resp.Body.Close()
			if resp.StatusCode != 200 {
				t.Errorf("proxy betiği: HTTP %d", resp.StatusCode)
			}
		}
	}
	if _, err := os.Stat(nrptMarkPath()); err != nil {
		t.Errorf("NRPT işaret dosyası yok: %v", err)
	}
	for _, name := range []string{"discord.com", "gateway.discord.gg", "example.com"} {
		ips, err := lookupVia("127.0.0.1:53", name)
		if err != nil || len(ips) == 0 {
			t.Errorf("yerel DNS %s çözemedi: %v", name, err)
		} else {
			t.Logf("127.0.0.1:53 %s → %s", name, strings.Join(ips, ", "))
		}
	}
	for _, u := range []string{"https://discord.com/", "https://www.wikipedia.org/"} {
		if err := httpsOK(u); err != nil {
			t.Errorf("%s açılamadı: %v", u, err)
		}
	}

	// --- Kes ---
	eng.Stop()
	if s := waitState(t, "kapalı", 30*time.Second); s.State != "kapalı" {
		t.Fatalf("bağlantı kesilemedi: durum=%s ileti=%q", s.State, s.Msg)
	}
	checkClean(t, pacFlags0, pacURL0)
	if err := httpsOK("https://www.wikipedia.org/"); err != nil {
		t.Errorf("kesildikten sonra internet çalışmıyor: %v", err)
	}
}

// Program yarıda kapanmış gibi: kurallar ve proxy ayarı yazılır, sonra açılıştaki geri alma çağrılır.
func TestE2ERestoreAfterCrash(t *testing.T) {
	if !isElevated() {
		t.Skip("yönetici izni gerekli")
	}
	if dataDir == "" {
		initPaths()
		loadConfig()
	}
	pacFlags0, pacURL0, _ := pacGet()
	if err := nrptWrite([]string{"."}); err != nil {
		t.Fatalf("kural yazılamadı: %v", err)
	}
	if err := pacOnNative(); err != nil {
		t.Logf("proxy ayarı bu Windows'ta tutmadı (%v); yalnızca DNS kuralları ve yedek dosyası denenecek", err)
	}
	if ourRules(t) == 0 || !hasLeftovers() {
		t.Fatal("yarım kalmış oturum kurulamadı")
	}
	if !sysRestore() {
		t.Error("sysRestore başarısız")
	}
	checkClean(t, pacFlags0, pacURL0)
}

// pacDiag: proxy ayarının bütün kaynaklarını kayda yazar (Windows ayarı tutmazsa nedenini görmek için)
func pacDiag(t *testing.T) {
	t.Helper()
	for _, fo := range []uint32{optFlagsUI, optFlags} {
		opts := []inetOpt{{Option: fo}, {Option: optAutoConfigURL}}
		t.Logf("WinINet seçenek %d: ok=%v bayrak=%d", fo, inetCall(false, opts), uint32(opts[0].Value))
	}
	for _, kp := range []struct {
		root registry.Key
		path string
	}{{registry.LOCAL_MACHINE, `SOFTWARE\Policies\Microsoft\Windows\CurrentVersion\Internet Settings`},
		{registry.CURRENT_USER, `SOFTWARE\Policies\Microsoft\Windows\CurrentVersion\Internet Settings`},
		{registry.LOCAL_MACHINE, `SOFTWARE\Policies\Microsoft\Internet Explorer\Control Panel`},
		{registry.CURRENT_USER, inetSettings}} {
		k, err := registry.OpenKey(kp.root, kp.path, registry.QUERY_VALUE)
		if err != nil {
			t.Logf("%s: %v", kp.path, err)
			continue
		}
		names, _ := k.ReadValueNames(0)
		for _, n := range names {
			if v, _, err := k.GetIntegerValue(n); err == nil {
				t.Logf("%s\\%s = %d", kp.path, n, v)
			} else if v, _, err := k.GetStringValue(n); err == nil {
				t.Logf("%s\\%s = %q", kp.path, n, v)
			}
		}
		k.Close()
	}
	if k, err := registry.OpenKey(registry.CURRENT_USER, inetSettings+`\Connections`, registry.QUERY_VALUE); err == nil {
		if b, _, err := k.GetBinaryValue("DefaultConnectionSettings"); err == nil && len(b) > 8 {
			t.Logf("DefaultConnectionSettings bayrak baytı = %d", b[8])
		}
		k.Close()
	}
}

func checkClean(t *testing.T, pacFlags0 int, pacURL0 string) {
	t.Helper()
	if n := ourRules(t); n != 0 {
		t.Errorf("geri almadan sonra %d NRPT kuralı kaldı", n)
	}
	if hasLeftovers() {
		t.Error("geri almadan sonra yedek / işaret dosyası kaldı")
	}
	f, u, ok := pacGet()
	if !ok {
		t.Error("proxy ayarı okunamadı")
	} else if isOurPac(u) || u != pacURL0 || f&flagAutoProxyURL != pacFlags0&flagAutoProxyURL {
		t.Errorf("proxy ayarı geri alınmadı: önce bayrak=%d adres=%q, sonra bayrak=%d adres=%q", pacFlags0, pacURL0, f, u)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if _, err := net.DefaultResolver.LookupHost(ctx, "example.com"); err != nil {
		t.Errorf("geri almadan sonra sistem DNS'i çalışmıyor: %v", err)
	}
}
