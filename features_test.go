package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// Zararlı site listesi reklam listesinden önce bakılır; ikisi ayrı sayılır ve istatistiğe ayrı işlenir
func TestThreatFilter(t *testing.T) {
	initPaths()
	loadHistory()
	resetHistory()
	defer os.Remove(histFile())
	var ads, thr []byte
	for i := 0; i < 1200; i++ {
		ads = append(ads, []byte("ad"+itoa(i)+".net\n")...)
		thr = append(thr, []byte("kotu"+itoa(i)+".com\n")...)
	}
	thr = append(thr, []byte("ad5.net\n")...) // iki listede de olan ad: zararlı sayılır
	adF.list.Store(parseBlocklist(ads))
	thrF.list.Store(parseBlocklist(thr))
	adF.on.Store(true)
	thrF.on.Store(true)
	setAllow(nil)
	defer func() { adF.on.Store(false); thrF.on.Store(false); adF.list.Store(nil); thrF.list.Store(nil) }()
	a0, t0 := adF.blocks.Load(), thrF.blocks.Load()
	if listedBy("x.kotu7.com") != thrF || listedBy("ad9.net") != adF || listedBy("ad5.net") != thrF || listedBy("ornek.com") != nil {
		t.Fatal("liste eşleşmesi yanlış")
	}
	resolve(buildQuery("x.kotu7.com"))
	resolve(buildQuery("s.ad9.net"))
	if adF.blocks.Load()-a0 != 1 || thrF.blocks.Load()-t0 != 1 {
		t.Fatal("sayaçlar yanlış")
	}
	thrF.on.Store(false)
	if listedBy("kotu7.com") != nil || !filtersOn() {
		t.Fatal("kapalı liste engellememeli; reklam listesi açık")
	}
	v := historyView()
	if ta := v["topThreats"].([][2]any); len(ta) != 1 || ta[0][0] != "kotu7.com" {
		t.Fatalf("zararlı site istatistiği: %v", ta)
	}
	if ta := v["topAds"].([][2]any); len(ta) != 1 || ta[0][0] != "ad9.net" {
		t.Fatalf("reklam istatistiği: %v", ta)
	}
	days := v["days"].([]dayStat)
	if len(days) != 1 || days[0].Ads < 1 || days[0].Threats < 1 || days[0].Queries < 2 {
		t.Fatalf("gün kaydı: %+v", days)
	}
	saveHistory()
	b, err := os.ReadFile(histFile())
	if err != nil || !strings.Contains(string(b), "kotu7.com") {
		t.Fatalf("istatistik dosyası yazılmadı: %v %s", err, b)
	}
	// diskten okununca aynı
	loadHistory()
	if v := historyView(); len(v["topThreats"].([][2]any)) != 1 {
		t.Fatal("istatistik diskten okunmadı")
	}
	resetHistory()
	if v := historyView(); len(v["topAds"].([][2]any)) != 0 || len(v["days"].([]dayStat)) != 0 {
		t.Fatal("sıfırlanmadı")
	}
}

// En çok görülen adlar listesi sınırsız büyümez
func TestHistoryTopBounded(t *testing.T) {
	m := map[string]int64{}
	for i := 0; i < histTop*2+10; i++ {
		bump(m, "site"+itoa(i)+".com")
	}
	if len(m) > histTop*2 {
		t.Fatalf("liste büyüdü: %d", len(m))
	}
}

// Bağlantı denetimi: iki başarısız denetimde "koptu", sonra "geri geldi"; kural kaybolursa yeniden kurulur
func TestHealthLoop(t *testing.T) {
	initPaths()
	ok := true
	reach := make(chan bool, 1)
	dnsReachable = func() bool { r := <-reach; ok = r; return r }
	defer func() { dnsReachable = func() bool { return true } }()
	var got []alertInfo
	notifyFn = func(title, text string, bad bool) { got = append(got, alertInfo{Title: title, Bad: bad}) }
	defer func() { notifyFn = func(string, string, bool) {} }()
	routeOK := true
	routeCheck = func([]string) bool { return routeOK }
	defer func() { routeCheck = func([]string) bool { return true } }()
	rerouted := 0
	_ = ok
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// döngüyü hızlandırmak için adımları elle çalıştır
	step := healthStepper(ctx, nil, func() bool { rerouted++; routeOK = true; return true })
	// Trafik yok ya da son sorgu başarılı: ağa sorulmaz (reach boş; sorulursa test takılır)
	lastUpOK.Store(0)
	lastUpFail.Store(0)
	step()
	lastUpOK.Store(time.Now().UnixNano())
	step()
	if len(got) != 0 {
		t.Fatalf("boşta uyarı: %+v", got)
	}
	// Gerçek bir sorgu başarısız oldu: denetim başlar
	lastUpOK.Store(time.Now().Add(-time.Minute).UnixNano())
	lastUpFail.Store(time.Now().UnixNano())
	for _, r := range []bool{false, false, false, true} {
		reach <- r
		step()
	}
	if len(got) != 2 || !got[0].Bad || got[1].Bad {
		t.Fatalf("uyarılar: %+v", got)
	}
	routeOK = false
	reach <- true
	step()
	reach <- true
	step()
	if rerouted != 1 || len(got) != 3 {
		t.Fatalf("yeniden kurulmadı: %d %+v", rerouted, got)
	}
}

// Ayar dosyası: dışa aktarılan geri okunur; başka dosya reddedilir
func TestSettingsRoundTrip(t *testing.T) {
	initPaths()
	cfgMu.Lock()
	old := cfg
	cfg.AdBlock, cfg.AdLevel, cfg.Threat, cfg.DNS, cfg.Theme, cfg.Lang = true, "pro", true, []string{"google"}, "light", "en"
	cfgMu.Unlock()
	defer func() { cfgMu.Lock(); cfg = old; cfgMu.Unlock() }()
	b, _ := json.Marshal(exportSettings())
	s, err := parseSettings(b)
	if err != nil || !*s.AdBlock || s.AdLevel != "pro" || !*s.Threat || s.Theme != "light" || s.Lang != "en" || s.DNS[0] != "google" {
		t.Fatalf("geri okunamadı: %v %+v", err, s)
	}
	if _, err := parseSettings([]byte(`{"mode":"web"}`)); err == nil {
		t.Fatal("LocalDNS dosyası olmayan kabul edildi")
	}
	if _, err := parseSettings([]byte(`bozuk`)); err == nil {
		t.Fatal("bozuk dosya kabul edildi")
	}
	if tr("a", "b") != "b" {
		t.Fatal("dil seçimi")
	}
}

func TestLaunchMode(t *testing.T) {
	cfgMu.Lock()
	old := cfg
	cfg.Mode, cfg.AutoConnect = "web", false
	cfgMu.Unlock()
	defer func() { cfgMu.Lock(); cfg = old; cfgMu.Unlock() }()
	if launchMode() != "" {
		t.Fatal("açılınca bağlanmamalı")
	}
	cfgMu.Lock()
	cfg.AutoConnect = true
	cfgMu.Unlock()
	if launchMode() != "web" {
		t.Fatal("son modla bağlanmalı")
	}
}
