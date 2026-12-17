//go:build windows && e2e

// Uygulama içi güncellemenin uçtan uca denemesi: iki gerçek program derlenir (1.0.0 ve 1.0.1). Eski sürüm,
// sahte bir GitHub'dan (yerel sunucu) yenisini indirir, özeti denetler, kendi dosyasını değiştirir ve yeni sürümle
// yeniden açılır. Bozuk dosyanın kurulmadığı da denenir.
// Çalıştırma (bağlan / kes denemesiyle aynı süreçte olmaz; ikisi de 8053'ü kullanır):
//
//	go test -tags e2e -run Guncelleme -count=1 -v .
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var e2eClient = &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{Proxy: nil}}

func e2ePost(key, path string, body any) (map[string]any, error) {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest("POST", fmt.Sprintf("http://127.0.0.1:%d%s", 8053, path), bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-localdns", key)
	resp, err := e2eClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var m map[string]any
	return m, json.NewDecoder(resp.Body).Decode(&m)
}

func e2eAlive() bool {
	resp, err := e2eClient.Get("http://127.0.0.1:8053/api/ping")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}

func exeSum(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// e2eUpd: /api/update yanıtı; anahtar dosyası her açılışta yeniden yazılır, o yüzden her seferinde okunur
func e2eUpd(keyFile string, force bool) (map[string]any, error) {
	k, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, err
	}
	return e2ePost(string(k), "/api/update", map[string]bool{"force": force})
}

func until(limit time.Duration, f func() bool) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		if f() {
			return true
		}
	}
	return false
}

func TestGuncellemeUctanUca(t *testing.T) {
	if e2eAlive() {
		t.Fatal("8053'te başka bir LocalDNS çalışıyor")
	}
	dir := t.TempDir()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + ln.Addr().String()
	ldflags := func(v string) string {
		return fmt.Sprintf("-X main.appVersion=%s -X main.updateAPI=%s/api -X main.appDLPrefix=%s/dl/", v, base, base)
	}
	build := func(v, out string) {
		cmd := exec.Command("go", "build", "-tags", "e2e", "-ldflags", ldflags(v), "-o", out, ".")
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("derleme %s: %v\n%s", v, err, b)
		}
	}
	exe := filepath.Join(dir, "app", "LocalDNS.exe")
	newExe := filepath.Join(dir, "yeni.exe")
	build("1.0.0", exe)
	build("1.0.1", newExe)
	newData, _ := os.ReadFile(newExe)
	newSum := exeSum(t, newExe)
	oldSum := exeSum(t, exe)

	// Sahte GitHub: sürüm listesi ve indirme. İlk indirme bozuk gelir (özet tutmamalı).
	asset := pkgName("windows", runtime.GOARCH)
	var downloads atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/api/releases", func(w http.ResponseWriter, r *http.Request) {
		rel := func(tag string, assets []map[string]string) map[string]any {
			return map[string]any{"tag_name": tag, "body": "## Yenilikler\n- Deneme sürümü " + tag,
				"html_url": base + "/sayfa/" + tag, "published_at": "2026-12-17T10:00:00Z", "assets": assets}
		}
		_ = json.NewEncoder(w).Encode([]any{
			rel("v1.0.1", []map[string]string{{"name": asset, "browser_download_url": base + "/dl/v1.0.1/" + asset,
				"digest": "sha256:" + newSum}}),
			rel("v1.0.0", nil),
		})
	})
	mux.HandleFunc("/dl/v1.0.1/"+asset, func(w http.ResponseWriter, r *http.Request) {
		if downloads.Add(1) == 1 {
			bad := append([]byte(nil), newData...)
			bad[len(bad)/2] ^= 0xff
			_, _ = w.Write(bad)
			return
		}
		_, _ = w.Write(newData)
	})
	srv := &http.Server{Handler: mux}
	go srv.Serve(ln)
	defer srv.Close()

	keyFile := filepath.Join(dir, "key.txt")
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "LOCALAPPDATA="+filepath.Join(dir, "veri"), "LOCALDNS_E2E_KEYFILE="+keyFile)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if k, err := os.ReadFile(keyFile); err == nil {
			_, _ = e2ePost(string(k), "/api/quit", map[string]any{})
		}
		if !until(15*time.Second, func() bool { return !e2eAlive() }) {
			_ = exec.Command("taskkill", "/F", "/IM", "LocalDNS.exe").Run()
		}
		if b, err := os.ReadFile(filepath.Join(dir, "veri", "LocalDNS", "log.txt")); err == nil {
			t.Logf("--- kayıt ---\n%s", b)
		}
	})

	if !until(60*time.Second, func() bool { _, err := os.Stat(keyFile); return err == nil && e2eAlive() }) {
		t.Fatal("eski sürüm açılmadı")
	}
	u, err := e2eUpd(keyFile, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("denetim: current=%v available=%v canApply=%v manager=%v error=%v", u["current"], u["available"], u["canApply"], u["manager"], u["error"])
	if u["current"] != "1.0.0" || u["available"] != true || u["canApply"] != true {
		t.Fatalf("yeni sürüm görülmedi ya da kurulamaz: %v", u)
	}

	k, _ := os.ReadFile(keyFile)
	if r, err := e2ePost(string(k), "/api/update/apply", map[string]string{"version": "1.0.1"}); err != nil || r["error"] != nil {
		t.Fatalf("güncelleme başlamadı: %v %v", err, r)
	}
	var st map[string]any
	if !until(30*time.Second, func() bool {
		st, _ = e2eUpd(keyFile, false)
		return st != nil && st["state"] == "hata"
	}) {
		t.Fatalf("bozuk dosya reddedilmedi: %v", st)
	}
	if !strings.Contains(fmt.Sprint(st["stateErr"]), "özet") {
		t.Errorf("beklenen özet hatası değil: %v", st["stateErr"])
	}
	if exeSum(t, exe) != oldSum {
		t.Fatal("bozuk dosya programın yerine yazıldı")
	}
	t.Log("bozuk dosya reddedildi:", st["stateErr"])

	if r, err := e2ePost(string(k), "/api/update/apply", map[string]string{"version": "1.0.1"}); err != nil || r["error"] != nil {
		t.Fatalf("ikinci deneme başlamadı: %v %v", err, r)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	select { // eski süreç kendini kapatmalı (yeni sürüm onu bekler)
	case <-exited:
	case <-time.After(40 * time.Second):
		t.Fatal("eski sürüm güncellemeden sonra kapanmadı")
	}
	var cur any
	if !until(60*time.Second, func() bool {
		u, err := e2eUpd(keyFile, false)
		if err == nil {
			cur = u["current"]
		}
		return cur == "1.0.1"
	}) {
		t.Fatalf("yeni sürüm açılmadı (son görülen: %v)", cur)
	}
	if exeSum(t, exe) != newSum {
		t.Fatal("program dosyası yeni sürümle değiştirilmedi")
	}
	if !until(45*time.Second, func() bool {
		_, e1 := os.Stat(exe + ".old")
		_, e2 := os.Stat(exe + ".new")
		return os.IsNotExist(e1) && os.IsNotExist(e2)
	}) {
		t.Error("eski sürümün dosyası (.old / .new) silinmedi")
	}
	if n := downloads.Load(); n != 2 {
		t.Errorf("indirme sayısı %d, beklenen 2", n)
	}
	t.Log("1.0.0 → 1.0.1 güncellendi ve yeni sürüm açıldı")
}
