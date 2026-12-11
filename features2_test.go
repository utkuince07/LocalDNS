package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// Son engellenenler: her ad bir kez, en yenisi başta, sayısı artar; izin verilince alt adlarıyla birlikte çıkar
func TestRecentBlocked(t *testing.T) {
	blockedMu.Lock()
	blockedRec = nil
	blockedMu.Unlock()
	noteRecentBlock("ads.ornek.com", false)
	noteRecentBlock("kotu.site", true)
	noteRecentBlock("ads.ornek.com", false)
	r := recentBlocked()
	if len(r) != 2 || r[0].Name != "ads.ornek.com" || r[0].Count != 2 || !r[1].Threat {
		t.Fatalf("liste yanlış: %+v", r)
	}
	for i := 0; i < 50; i++ {
		noteRecentBlock("x"+itoa(i)+".net", false)
	}
	if n := len(recentBlocked()); n != blockedKeep {
		t.Fatalf("liste sınırı: %d", n)
	}
	noteRecentBlock("a.b.ornek.com", false)
	forgetBlocked("ornek.com")
	for _, b := range recentBlocked() {
		if strings.HasSuffix(b.Name, "ornek.com") {
			t.Fatalf("izin verilen ad listede kaldı: %s", b.Name)
		}
	}
}

func TestAllowList(t *testing.T) {
	l, h, err := allowList([]string{"a.com"}, "https://Www.B.com/yol")
	if err != nil || h == "" || len(l) != 2 {
		t.Fatalf("eklenmedi: %v %q %v", l, h, err)
	}
	l2, _, _ := allowList(l, h)
	if len(l2) != 2 {
		t.Fatalf("aynı ad iki kez eklendi: %v", l2)
	}
	if _, _, err := allowList(nil, "boşluk var"); err == nil {
		t.Fatal("geçersiz ad kabul edildi")
	}
}

// Ses gecikmesi: 3 denemenin en kısası; hiçbiri bağlanamazsa 0
func TestMeasureVoice(t *testing.T) {
	old := voiceDial
	defer func() { voiceDial = old }()
	n := 0
	voiceDial = func(addr string, _ time.Duration) (time.Duration, error) {
		if addr != "203.0.113.5:443" {
			t.Fatalf("yanlış adres: %s", addr)
		}
		n++
		return []time.Duration{40 * time.Millisecond, 25 * time.Millisecond, 31 * time.Millisecond}[n-1], nil
	}
	if ms := measureVoice("203.0.113.5"); ms != 25 {
		t.Fatalf("en kısa süre 25 olmalıydı: %d", ms)
	}
	voiceDial = func(string, time.Duration) (time.Duration, error) { return 0, errors.New("yok") }
	if ms := measureVoice("203.0.113.5"); ms != 0 {
		t.Fatalf("ölçülemeyince 0 olmalıydı: %d", ms)
	}
}

// Rapor: özel DNS adresi ve izin verilen site adları rapora girmez
func TestReportPrivacy(t *testing.T) {
	initPaths()
	cfgMu.Lock()
	oldAllow := cfg.AdAllow
	cfg.AdAllow = []string{"gizli-site.com"}
	cfgMu.Unlock()
	defer func() { cfgMu.Lock(); cfg.AdAllow = oldAllow; cfgMu.Unlock() }()
	_, _, _ = setDNSServers([]string{"cloudflare"}, "https://gizli.example/dns-query?token=abc")
	defer func() { _, _, _ = setDNSServers([]string{"cloudflare"}, "") }()
	setAllow([]string{"gizli-site.com"})
	defer setAllow(nil)
	applog("[i] DNS sunucusu: %s", dnsLabel())
	applog("[OK] İzin verildi: gizli-site.com")
	r := reportText()
	if strings.Contains(r, "gizli-site.com") || strings.Contains(r, "token=abc") || strings.Contains(r, "gizli.example") {
		t.Fatalf("raporda kişisel bilgi var:\n%s", r)
	}
	if !strings.Contains(r, appVersion) || !strings.Contains(r, "DNS") {
		t.Fatalf("rapor eksik:\n%s", r)
	}
}

// Mod değiştirme: kapalıyken yalnızca seçili mod değişir
func TestSwitchModeOff(t *testing.T) {
	eng.mu.Lock()
	oldS, oldM := eng.State, eng.Mode
	eng.State, eng.Mode = "kapalı", "discord"
	eng.mu.Unlock()
	defer func() { eng.mu.Lock(); eng.State, eng.Mode = oldS, oldM; eng.mu.Unlock() }()
	eng.SwitchMode("web")
	if s := eng.snapshot(); s.Mode != "web" || s.State != "kapalı" {
		t.Fatalf("mod değişmedi: %s %s", s.Mode, s.State)
	}
	eng.SwitchMode("olmayan")
	if eng.snapshot().Mode != "web" {
		t.Fatal("geçersiz mod kabul edildi")
	}
}
