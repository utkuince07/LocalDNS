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
