package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPackageManager(t *testing.T) {
	for p, w := range map[string]string{
		"/opt/homebrew/Cellar/localdns/2.0.28/bin/localdns":                                     "brew upgrade localdns",
		"/home/linuxbrew/.linuxbrew/Cellar/localdns/2.0.28/bin/localdns":                        "brew upgrade localdns",
		`C:\Users\a\AppData\Local\Microsoft\WinGet\Packages\utkuince07.LocalDNS_x\LocalDNS.exe`: "winget upgrade utkuince07.LocalDNS",
		`C:\Program Files\WindowsApps\LocalDNS_2.0.34.0_x64__abc\LocalDNS.exe`:                  storeUpdateHint,
		"/usr/local/bin/localdns":                    "",
		`C:\Users\a\Downloads\LocalDNS\LocalDNS.exe`: "",
	} {
		if g := packageManager(p); g != w {
			t.Errorf("%s: %q", p, g)
		}
	}
}

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"2.0.2", "2.0.1", true}, {"2.0.1", "2.0.1", false}, {"2.0.10", "2.0.9", true},
		{"2.1", "2.0.9", true}, {"2.0.0", "2.0", false}, {"1.9.9", "2.0.0", false},
		{"2.0.1", "dev", true}, {"v2.0.3", "2.0.2", true},
	}
	for _, c := range cases {
		if got := newer(c.a, c.b); got != c.want {
			t.Errorf("newer(%q,%q)=%v, beklenen %v", c.a, c.b, got, c.want)
		}
	}
}

func TestNotesFromBody(t *testing.T) {
	got := notesFromBody("## Yenilikler\r\n\r\n- Web modu düzeltildi\n* Güncelleme tuşu\n\n**Full Changelog**: x")
	if strings.Join(got, "|") != "Web modu düzeltildi|Güncelleme tuşu" {
		t.Fatalf("yanlış notlar: %q", got)
	}
}

func TestFetchReleases(t *testing.T) {
	old := appVersion
	defer func() { appVersion = old; updCache, updTime = nil, time.Time{} }()
	appVersion = "2.0.1"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			json.NewEncoder(w).Encode([]map[string]any{
				{"tag_name": "v2.0.1", "body": "", "published_at": "2026-12-10T16:00:00Z"},
				{"tag_name": "v2.02", "body": "bozuk etiket"},
				{"tag_name": "v2.1.0", "body": "taslak", "draft": true},
				{"tag_name": "v2.0.3", "body": "## Yenilikler\n- DNS seçimi", "published_at": "2026-12-11T10:00:00Z",
					"assets": []map[string]string{
						{"name": "LocalDNS.apk", "browser_download_url": "https://github.com/x/LocalDNS.apk", "digest": "sha256:cd"},
						{"name": pkgName(runtime.GOOS, runtime.GOARCH), "browser_download_url": "https://github.com/x/pkg", "digest": "sha256:ab"}}},
				{"tag_name": "v2.0.0", "body": "- ilk sürüm"},
			})
		case strings.Contains(r.URL.Path, "/compare/v2.0.0...v2.0.1"):
			json.NewEncoder(w).Encode(map[string]any{"commits": []map[string]any{
				{"commit": map[string]string{"message": "Güvenlik sıkılaştırması\n\nayrıntı"}},
				{"commit": map[string]string{"message": "Merge pull request #1"}},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	updateAPI = ts.URL
	u := checkUpdate(false)
	if u.Checked || len(u.Releases) != 0 {
		t.Fatal("denetle'ye basılmadan GitHub'a soruldu")
	}
	u = checkUpdate(true)
	var got []string
	for _, r := range u.Releases {
		got = append(got, r.Version)
	}
	if strings.Join(got, ",") != "2.0.3,2.0.1,2.0.0" {
		t.Fatalf("sürüm listesi yanlış: %v", got)
	}
	r0, r1, r2 := u.Releases[0], u.Releases[1], u.Releases[2]
	if !r0.Newer || r0.Current || r0.zipDigest != "sha256:ab" || strings.Join(r0.Notes, "|") != "DNS seçimi" || r0.Date != "2026-12-11" {
		t.Fatalf("2.0.3 yanlış: %+v", r0)
	}
	if !r1.Current || r1.Newer || strings.Join(r1.Notes, "|") != "Güvenlik sıkılaştırması" {
		t.Fatalf("2.0.1 yanlış: %+v", r1)
	}
	if r2.Newer || r2.Current {
		t.Fatalf("2.0.0 yanlış: %+v", r2)
	}
	if !u.Available || u.Latest != "2.0.3" {
		t.Fatalf("özet yanlış: %+v", u)
	}
	if _, ok := findRelease("2.0.3"); !ok {
		t.Fatal("seçilen sürüm bulunamadı")
	}
	if _, ok := findRelease("2.02"); ok {
		t.Fatal("bozuk etiket kurulabilir göründü")
	}
}

func TestExeFromZip(t *testing.T) {
	mk := func(name, body string) []byte {
		var b bytes.Buffer
		z := zip.NewWriter(&b)
		w, _ := z.Create(name)
		w.Write([]byte(body))
		z.Close()
		return b.Bytes()
	}
	if b, err := exeFromZip(mk("LocalDNS.exe", "MZyeni")); err != nil || string(b) != "MZyeni" {
		t.Fatalf("exe çıkarılamadı: %v", err)
	}
	if _, err := exeFromZip(mk("LocalDNS.exe", "<html>")); err == nil {
		t.Fatal("geçersiz exe kabul edildi")
	}
	if _, err := exeFromZip(mk("baska.exe", "MZ")); err == nil {
		t.Fatal("yanlış dosya kabul edildi")
	}
}

// Linux'un tek dosyası (packaging/mkrun.go biçimi): güncelleyici doğru işlemcinin programını çıkarır, bozuğu reddeder
func TestBinFromRun(t *testing.T) {
	a := append([]byte("\x7fELF"), bytes.Repeat([]byte{1}, 100)...)
	b := append([]byte("\x7fELF"), bytes.Repeat([]byte{2}, 50)...)
	sa, sb := sha256.Sum256(a), sha256.Sum256(b)
	h := fmt.Sprintf("#!/bin/sh\n# x\n# LOCALDNS-RUN 1 9.9.9 amd64 %d %x arm64 %d %x\nexit 1\n", len(a), sa, len(b), sb)
	h += strings.Repeat("#", 4096-len(h))
	run := append(append([]byte(h), a...), b...)
	if got, err := binFromRun(run, "amd64"); err != nil || !bytes.Equal(got, a) {
		t.Fatalf("amd64: %v", err)
	}
	if got, err := binFromRun(run, "arm64"); err != nil || !bytes.Equal(got, b) {
		t.Fatalf("arm64: %v", err)
	}
	if _, err := binFromRun(run, "386"); err == nil {
		t.Fatal("bilinmeyen işlemci kabul edildi")
	}
	bad := append([]byte(nil), run...)
	bad[4096+10] ^= 0xff
	if _, err := binFromRun(bad, "amd64"); err == nil {
		t.Fatal("bozuk program kabul edildi")
	}
	if _, err := binFromRun(run[:len(run)-1], "arm64"); err == nil {
		t.Fatal("eksik dosya kabul edildi")
	}
	if pkgName("linux", "arm64") != "LocalDNS-linux.run" || pkgName("darwin", "amd64") != "LocalDNS-macos.tar.gz" {
		t.Fatal("paket adı")
	}
}

// macOS'un tek paketi: içindeki evrensel program (cafebabe) kabul edilir, başka biçim reddedilir
func TestBinFromMacTarGz(t *testing.T) {
	pack := func(b []byte) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		_ = tw.WriteHeader(&tar.Header{Name: "LocalDNS/localdns", Mode: 0o755, Size: int64(len(b)), Typeflag: tar.TypeReg})
		_, _ = tw.Write(b)
		_ = tw.Close()
		_ = gz.Close()
		return buf.Bytes()
	}
	for _, m := range [][]byte{{0xca, 0xfe, 0xba, 0xbe}, {0xcf, 0xfa, 0xed, 0xfe}} {
		b := append(append([]byte(nil), m...), make([]byte, 2<<20)...)
		if got, err := binFromMacTarGz(pack(b)); err != nil || !bytes.Equal(got, b) {
			t.Fatalf("%x: %v", m, err)
		}
	}
	if _, err := binFromMacTarGz(pack(append([]byte("\x7fELF"), make([]byte, 2<<20)...))); err == nil {
		t.Fatal("ELF kabul edildi")
	}
}
