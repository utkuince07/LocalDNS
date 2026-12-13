package main

import (
	"errors"
	"testing"
	"time"
)

func TestFamily(t *testing.T) {
	for in, want := range map[string]string{
		"ev-h.phncdn.com": "phncdn.com", "phncdn.com": "phncdn.com", "a.b.site.com.tr": "site.com.tr",
		"www.bbc.co.uk": "bbc.co.uk", "x.example.io": "example.io", "cdn.discordapp.com.": "discordapp.com", "co.tv": "co.tv",
	} {
		if got := family(in); got != want {
			t.Errorf("family(%q) = %q, beklenen %q", in, got, want)
		}
	}
}

func TestSNIBlockLearning(t *testing.T) {
	sniBlockMu.Lock()
	old := sniBlockFm
	sniBlockFm = map[string]time.Time{}
	sniBlockMu.Unlock()
	defer func() { sniBlockMu.Lock(); sniBlockFm = old; sniBlockMu.Unlock() }()

	if mustSplit("cv-h.phncdn.com") {
		t.Fatal("öğrenilmeden bölünmemeli")
	}
	if plainDropped([]attempt{{mode: "plain", dial: true, err: errors.New("x")}}) {
		t.Fatal("TCP kurulamadıysa DPI işareti sayılmaz")
	}
	if !plainDropped([]attempt{{mode: "record", err: errors.New("x")}, {mode: "plain", err: errors.New("zaman aşımı")}}) {
		t.Fatal("cevapsız kalan düz deneme DPI işaretidir")
	}
	markSNIBlocked("ev-h.phncdn.com")
	if !mustSplit("cv-h.phncdn.com") || !sniBlocked("phncdn.com") {
		t.Fatal("ailenin bütün adları bölünmeli")
	}
	webOn.Store(true)
	defer webOn.Store(false)
	if !isOverridden("di.phncdn.com") {
		t.Fatal("Web açıkken uygulamalar da tünele yönlenmeli")
	}
	if isOverridden("example.com") {
		t.Fatal("başka siteler etkilenmemeli")
	}
	sniBlockMu.Lock()
	sniBlockFm["phncdn.com"] = time.Now().Add(-sniBlockTTL - time.Minute)
	sniBlockMu.Unlock()
	if sniBlocked("phncdn.com") {
		t.Fatal("süresi dolan kayıt silinmeli")
	}
}
