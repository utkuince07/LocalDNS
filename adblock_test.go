package main

import (
	"encoding/binary"
	"os"
	"testing"
	"time"
)

func TestAdblock(t *testing.T) {
	initPaths()
	b := parseBlocklist([]byte("# yorum\ndoubleclick.net\nads.ornek.com\n0.0.0.0 izci.com\nBOZUK SATIR\ndoubleclick.net\nxn--bcher-kva.example\n"))
	if b.len() != 4 {
		t.Fatalf("4 ad bekleniyordu, %d", b.len())
	}
	adF.list.Store(b)
	adF.on.Store(true)
	allowMu.Lock()
	adAllow = normalizeAllow([]string{"https://www.izci.com/x, ornek2.com"})
	allowMu.Unlock()
	defer func() { adF.on.Store(false); adF.list.Store(nil) }()
	for n, want := range map[string]bool{
		"doubleclick.net": true, "stats.g.doubleclick.net": true, "ADS.ornek.com.": true, "x.ads.ornek.com": true,
		"ornek.com": false, "notdoubleclick.net": false, "net": false,
		"izci.com": true, "www.izci.com": false, "a.www.izci.com": false, // izin verilen
		"discord.com": false, "raw.githubusercontent.com": false,
	} {
		if got := adBlocked(n); got != want {
			t.Errorf("%s: %v, beklenen %v", n, got, want)
		}
	}
	// resolve: A -> 0.0.0.0, AAAA -> ::, aynı kimlik; lookupIPs boş döner
	q := buildQuery("stats.g.doubleclick.net")
	out := resolve(q)
	if binary.BigEndian.Uint16(out) != 0x1234 || out[3]&15 != 0 || binary.BigEndian.Uint16(out[6:]) != 1 {
		t.Fatalf("engel cevabı bozuk: % x", out)
	}
	if ips := lookupIPs("doubleclick.net"); len(ips) != 0 {
		t.Fatalf("engelli ad adres vermemeli: %v", ips)
	}
	q[len(q)-3] = 28
	out = resolve(q)
	if binary.BigEndian.Uint16(out[6:]) != 1 || len(out) != len(q)+28 {
		t.Fatalf("AAAA cevabı bozuk: % x", out)
	}
	if adF.blocks.Load() < 3 {
		t.Fatal("sayaç artmadı")
	}
	adF.on.Store(false)
	if adBlocked("doubleclick.net") {
		t.Fatal("kapalıyken engellememeli")
	}
}

// Gerçek liste dosyası varsa (ADLIST=yol): ayrıştırma ve bellek
func TestAdblockRealList(t *testing.T) {
	p := os.Getenv("ADLIST")
	if p == "" {
		t.Skip("ADLIST verilmedi")
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	b := parseBlocklist(data)
	t.Logf("%d ad, %d KB blob, %d KB dizin", b.len(), len(b.blob)/1024, len(b.offs)*4/1024)
	adF.list.Store(b)
	adF.on.Store(true)
	defer func() { adF.on.Store(false); adF.list.Store(nil) }()
	for _, n := range []string{"googleadservices.net", "x.google-analytics.com"} {
		if !adBlocked(n) {
			t.Errorf("%s engellenmeliydi", n)
		}
	}
	for _, n := range []string{"google.com", "www.youtube.com", "discord.com", "github.com", "wikipedia.org"} {
		if adBlocked(n) {
			t.Errorf("%s engellenmemeliydi", n)
		}
	}
}

// Diskte güncel bir liste varsa indirmeden yüklenir
func TestAdblockFromDisk(t *testing.T) {
	initPaths()
	f := adFile("normal")
	var sb []byte
	for i := 0; i < 1500; i++ {
		sb = append(sb, []byte("reklam"+string(rune('a'+i%26))+itoa(i)+".com\n")...)
	}
	if err := os.WriteFile(f, sb, 0o644); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f)
	adF.list.Store(nil)
	setAdblock(true, "normal", nil)
	defer func() { adF.on.Store(false); adF.list.Store(nil) }()
	loadAdList(false)
	s := adSnapshot()
	for i := 0; i < 50 && s.Count == 0; i++ { // setAdblock arka planda da yükler
		time.Sleep(40 * time.Millisecond)
		s = adSnapshot()
	}
	if s.Count != 1500 || s.State != "hazır" || !adBlocked("x.reklamb1.com") {
		t.Fatalf("diskten yüklenmedi: %+v", s)
	}
}
