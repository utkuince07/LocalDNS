package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupDirs(t *testing.T) {
	t.Helper()
	dataDir = t.TempDir()
	installCheckDelay = 0
}

func TestZapretOnlyInSecureDir(t *testing.T) {
	setupDirs(t)
	exe, _ := os.Executable()
	for _, d := range zapretDirs() {
		if !strings.HasPrefix(d, secureDir()) {
			t.Fatalf("zapret güvenli klasör dışında: %s", d)
		}
		if strings.HasPrefix(d, filepath.Dir(exe)) || d == oldZapretDir() {
			t.Fatalf("zapret kullanıcı klasöründe: %s", d)
		}
	}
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

func fakeZapret(t *testing.T, digest func([]byte) string) (*httptest.Server, []byte) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for name, body := range map[string]string{
		"zapret-v70/binaries/windows-x86_64/winws.exe":       "WINWS",
		"zapret-v70/binaries/windows-x86_64/cygwin1.dll":     "CYG",
		"zapret-v70/binaries/windows-x86_64/WinDivert64.sys": "SYS",
		"zapret-v70/binaries/windows-x86/winws.exe":          "WINWS32",
	} {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	zipData := buf.Bytes()
	var ts *httptest.Server
	ts = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zip" {
			w.Write(zipData)
			return
		}
		rel := map[string]any{"tag_name": "v70", "assets": []map[string]string{
			{"name": "zapret-v70.zip", "browser_download_url": ts.URL + "/zip", "digest": digest(zipData)}}}
		json.NewEncoder(w).Encode(rel)
	}))
	zapretAPI, zapretDLPrefix, dlClient = ts.URL+"/api", ts.URL+"/", ts.Client()
	return ts, zipData
}

func TestInstallVerifyAndTamper(t *testing.T) {
	setupDirs(t)
	ts, _ := fakeZapret(t, func(b []byte) string { s := sha256.Sum256(b); return "sha256:" + hex.EncodeToString(s[:]) })
	defer ts.Close()
	if _, err := installZapret(nil); err != nil {
		t.Fatal(err)
	}
	dir := zapretHome()
	if err := verifyManifest(dir); err != nil {
		t.Fatalf("yeni kurulum doğrulanamadı: %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "winws.exe")); string(b) != "WINWS" {
		t.Fatalf("yanlış winws seçildi: %q", b)
	}
	// Kötü amaçlı değişiklik: winws.exe değiştirildi
	os.WriteFile(filepath.Join(dir, "winws.exe"), []byte("KÖTÜ"), 0o755)
	if err := verifyManifest(dir); err == nil || !strings.Contains(err.Error(), "değiştirilmiş") {
		t.Fatalf("değişiklik yakalanmadı: %v", err)
	}
	// Yeniden kurulum düzeltir; sonra fazladan bir DLL eklenirse yakalanır
	if _, err := installZapret(nil); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "version.dll"), []byte("KÖTÜ"), 0o755)
	if err := verifyManifest(dir); err == nil || !strings.Contains(err.Error(), "tanınmayan") {
		t.Fatalf("fazladan DLL yakalanmadı: %v", err)
	}
	// Yeniden kurulum kayıtsız dosyayı siler
	if _, err := installZapret(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "version.dll")); err == nil {
		t.Fatal("kayıtsız DLL silinmedi")
	}
	if err := verifyManifest(dir); err != nil {
		t.Fatal(err)
	}
}

func TestInstallRejectsBadDigest(t *testing.T) {
	setupDirs(t)
	ts, _ := fakeZapret(t, func([]byte) string { return "sha256:" + strings.Repeat("ab", 32) })
	defer ts.Close()
	if _, err := installZapret(nil); err == nil || !strings.Contains(err.Error(), "özeti") {
		t.Fatalf("yanlış özetli paket kuruldu: %v", err)
	}
	if _, err := os.Stat(filepath.Join(zapretHome(), "winws.exe")); err == nil {
		t.Fatal("winws.exe yazılmamalıydı")
	}
}

func TestInstallRejectsForeignHost(t *testing.T) {
	setupDirs(t)
	ts, _ := fakeZapret(t, func([]byte) string { return "" })
	defer ts.Close()
	zapretDLPrefix = "https://github.com/"
	if _, err := installZapret(nil); err == nil {
		t.Fatal("github dışı adresten indirildi")
	}
}

func TestMigrateOldZapret(t *testing.T) {
	setupDirs(t)
	old := oldZapretDir()
	os.MkdirAll(old, 0o755)
	os.WriteFile(filepath.Join(old, "winws.exe"), []byte("x"), 0o755)
	migrateOldZapret()
	if _, err := os.Stat(old); err == nil {
		t.Fatal("eski klasör silinmedi")
	}
}
