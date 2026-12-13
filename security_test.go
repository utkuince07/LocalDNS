package main

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupDirs(t *testing.T) {
	t.Helper()
	dataDir = t.TempDir()
}

func TestPSInvocationNoFileAndPinnedModules(t *testing.T) {
	t.Setenv("PSModulePath", `C:\Users\kurban\Documents\WindowsPowerShell\Modules`)
	t.Setenv("LOCALDNS_PS1", "eski")
	args, env := psInvocation(psRunScript, "LOCALDNS_PS1=betik", "LOCALDNS_ACTION=nrpt")
	joined := strings.Join(args, " ")
	if strings.Contains(joined, ".ps1") || strings.Contains(joined, "-File") {
		t.Fatalf("betik dosyadan çalıştırılmamalı: %s", joined)
	}
	if !strings.Contains(joined, "$env:PSModulePath = $PSHOME") {
		t.Fatal("modül yolu sabitlenmemiş")
	}
	n := 0
	for _, kv := range env {
		if strings.Contains(kv, "kurban") {
			t.Fatalf("kullanıcının modül yolu sızdı: %s", kv)
		}
		if strings.HasPrefix(kv, "LOCALDNS_PS1=") {
			n++
			if kv != "LOCALDNS_PS1=betik" {
				t.Fatalf("üst süreçten gelen değer kullanıldı: %s", kv)
			}
		}
	}
	if n != 1 {
		t.Fatalf("LOCALDNS_PS1 %d kez", n)
	}
}

func TestCheckDigest(t *testing.T) {
	data := []byte("paket")
	sum := sha256.Sum256(data)
	if err := checkDigest(data, "sha256:"+hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	if checkDigest(data, "sha256:"+strings.Repeat("0", 64)) == nil {
		t.Fatal("yanlış özet kabul edildi")
	}
	if checkDigest(data, "") != nil {
		t.Fatal("özet yoksa hata vermemeli")
	}
}

func TestRemoveOldZapret(t *testing.T) {
	setupDirs(t)
	for _, d := range []string{oldZapretDir(), zapretHome()} {
		os.MkdirAll(filepath.Join(d, "bin"), 0o755)
		os.WriteFile(filepath.Join(d, "bin", "winws.exe"), []byte("x"), 0o755)
	}
	removeOldZapret()
	for _, d := range []string{oldZapretDir(), zapretHome()} {
		if _, err := os.Stat(d); err == nil {
			t.Fatalf("zapret klasörü silinmedi: %s", d)
		}
	}
	removeOldZapret() // klasör yokken sessiz
}
