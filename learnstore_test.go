package main

import (
	"os"
	"testing"
	"time"
)

func TestLearnedPersist(t *testing.T) {
	old := dataDir
	dataDir = t.TempDir()
	defer func() { dataDir = old; forgetLearned() }()
	forgetLearned()
	learnMu.Lock()
	noteLearned("discord.com", "oob")
	learnedAt["eski.com"], learned["eski.com"] = time.Now().Add(-8*24*time.Hour).Unix(), "record"
	learnMu.Unlock()
	markSNIBlocked("ev-h.phncdn.com")
	saveLearned()
	if _, err := os.Stat(learnFilePath()); err != nil {
		t.Fatal("dosya yazılmadı:", err)
	}
	// bellekten sil, dosyadan geri yükle
	learnMu.Lock()
	learned, learnedAt, stratWins = map[string]string{}, map[string]int64{}, map[string]int{}
	learnMu.Unlock()
	sniBlockMu.Lock()
	sniBlockFm = map[string]time.Time{}
	sniBlockMu.Unlock()
	loadLearned()
	learnMu.Lock()
	got, stale, w := learned["discord.com"], learned["eski.com"], stratWins["oob"]
	learnMu.Unlock()
	if got != "oob" || stale != "" || w != 1 {
		t.Fatalf("learned=%q eski=%q wins=%d", got, stale, w)
	}
	if !sniBlocked("di.phncdn.com") {
		t.Fatal("SNI engeli hatırlanmadı")
	}
	forgetLearned()
	if _, err := os.Stat(learnFilePath()); err == nil || sniBlocked("di.phncdn.com") {
		t.Fatal("forgetLearned dosyayı / belleği temizlemedi")
	}
}

// Ağa göre: her ağın öğrendikleri ayrı tutulur, ağ değişince geri gelir, dosyaya yazılıp okunur.
func TestLearnedPerNetwork(t *testing.T) {
	old := dataDir
	dataDir = t.TempDir()
	loadLearnedOnce.Do(func() {}) // dosya okuması bu testte elle yapılır
	defer func() {
		dataDir = old
		forgetLearned()
		learnMu.Lock()
		curNet = ""
		learnMu.Unlock()
	}()
	forgetLearned()
	learnMu.Lock()
	curNet = ""
	learnMu.Unlock()

	ev, mobil := netID([]string{"195.175.39.39", "195.175.39.40"}), netID([]string{"10.0.0.1"})
	if ev == "" || ev == mobil || netID([]string{"195.175.39.40", "195.175.39.39"}) != ev {
		t.Fatal("ağ kimliği sıraya bağlı ya da çakışıyor")
	}
	// önceden (ağsız) öğrenilenler ilk tanınan ağa kalır
	learnMu.Lock()
	noteLearned("discord.com", "oob")
	learnMu.Unlock()
	switchNet(ev)
	markSNIBlocked("cdn.ornek.com")

	switchNet(mobil)
	learnMu.Lock()
	got := learned["discord.com"]
	learnMu.Unlock()
	if got != "" || sniBlocked("cdn.ornek.com") {
		t.Fatal("başka ağın öğrendikleri yeni ağa taşındı")
	}
	learnMu.Lock()
	noteLearned("discord.com", "tcp")
	learnMu.Unlock()

	switchNet(ev)
	learnMu.Lock()
	got, wins := learned["discord.com"], stratWins["oob"]
	learnMu.Unlock()
	if got != "oob" || wins != 1 || !sniBlocked("cdn.ornek.com") {
		t.Fatalf("ev ağına dönünce: %q wins=%d sni=%v", got, wins, sniBlocked("cdn.ornek.com"))
	}

	// dosyaya yaz, belleği sil, geri oku: iki ağ da durmalı
	saveLearned()
	learnMu.Lock()
	learned, learnedAt, stratWins, netProfiles, curNet = map[string]string{}, map[string]int64{}, map[string]int{}, map[string]*netProfile{}, ""
	learnMu.Unlock()
	loadLearned()
	switchNet(mobil)
	learnMu.Lock()
	got = learned["discord.com"]
	learnMu.Unlock()
	if got != "tcp" {
		t.Fatalf("mobil ağın yöntemi dosyadan geri gelmedi: %q", got)
	}
}
