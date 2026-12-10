package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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

func TestFetchUpdate(t *testing.T) {
	old := appVersion
	defer func() { appVersion = old }()
	appVersion = "2.0.1"
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/latest"):
			json.NewEncoder(w).Encode(map[string]any{"tag_name": "v2.0.3", "body": "## Yenilikler\n- sadece son sürüm",
				"assets": []map[string]string{{"name": "LocalDNS.zip", "browser_download_url": "https://github.com/x/LocalDNS.zip", "digest": "sha256:ab"}}})
		case strings.Contains(r.URL.Path, "/compare/v2.0.1...v2.0.3"):
			json.NewEncoder(w).Encode(map[string]any{"commits": []map[string]any{
				{"commit": map[string]string{"message": "Web modu düzeltildi\n\nayrıntı"}},
				{"commit": map[string]string{"message": "Merge pull request #1"}},
				{"commit": map[string]string{"message": "Güncelleme tuşu eklendi\n\nCo-Authored-By: x"}},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()
	updateAPI = ts.URL
	u, err := fetchUpdate()
	if err != nil {
		t.Fatal(err)
	}
	if !u.Available || u.Latest != "2.0.3" || u.zipDigest != "sha256:ab" {
		t.Fatalf("yanlış bilgi: %+v", u)
	}
	// Atlanan sürümler dahil, en yeni önce, birleştirmeler ve ayrıntılar hariç
	if strings.Join(u.Notes, "|") != "Güncelleme tuşu eklendi|Web modu düzeltildi" {
		t.Fatalf("yanlış notlar: %q", u.Notes)
	}
	appVersion = "2.0.3"
	if u, _ = fetchUpdate(); u.Available {
		t.Fatal("aynı sürümde güncelleme gösterildi")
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
