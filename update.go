// Uygulama güncellemesi: GitHub'daki son sürümü denetler, yenilikleri listeler; Windows'ta tek tuşla günceller.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

// appVersion derlemede verilir: -ldflags "-X main.appVersion=2.0.2". Elle derlenmişse "dev".
var appVersion = "dev"

const appRepo = "utkuince07/LocalDNS"

var (
	updateAPI    = "https://api.github.com/repos/" + appRepo // testte değiştirilebilir
	appDLPrefix  = "https://github.com/" + appRepo + "/releases/download/"
	updMu        sync.Mutex
	updCache     *updInfo
	updCacheTime time.Time
	updState     string // "" | "indiriliyor" | "yeniden başlatılıyor" | "hata"
	updErr       string
)

type updInfo struct {
	Current   string   `json:"current"`
	Latest    string   `json:"latest"`
	Available bool     `json:"available"`
	Notes     []string `json:"notes"`
	Page      string   `json:"page"`
	Error     string   `json:"error,omitempty"`
	State     string   `json:"state"`
	StateErr  string   `json:"stateErr,omitempty"`
	CanApply  bool     `json:"canApply"`

	zipURL, zipDigest string
}

type appRelease struct {
	Tag    string `json:"tag_name"`
	Body   string `json:"body"`
	Page   string `json:"html_url"`
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

// verParts: "v2.0.10" -> [2 0 10]; sayı olmayan kısım 0 sayılır
func verParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(strings.TrimFunc(p, func(r rune) bool { return r < '0' || r > '9' }))
		out = append(out, n)
	}
	return out
}

// newer: a, b'den yeni mi? "dev" her zaman eski sayılır.
func newer(a, b string) bool {
	if b == "dev" || b == "" {
		return a != ""
	}
	pa, pb := verParts(a), verParts(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		x, y := 0, 0
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			return x > y
		}
	}
	return false
}

// notesFromBody: sürüm açıklamasından madde satırları
func notesFromBody(body string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r", ""), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "#") { // başlık ("## Yenilikler")
			continue
		}
		l = strings.TrimSpace(strings.TrimLeft(l, "-*•"))
		if l == "" || strings.HasPrefix(l, "**Full Changelog**") || strings.HasPrefix(l, "Full Changelog") {
			continue
		}
		out = append(out, l)
	}
	return out
}

// notesFromCompare: iki sürüm arasındaki değişikliklerin başlıkları (en yenisi önce)
func notesFromCompare(data []byte) []string {
	var c struct {
		Commits []struct {
			Commit struct {
				Message string `json:"message"`
			} `json:"commit"`
		} `json:"commits"`
	}
	if json.Unmarshal(data, &c) != nil {
		return nil
	}
	var out []string
	for i := len(c.Commits) - 1; i >= 0; i-- {
		t := strings.TrimSpace(strings.SplitN(c.Commits[i].Commit.Message, "\n", 2)[0])
		if t == "" || strings.HasPrefix(t, "Merge ") {
			continue
		}
		out = append(out, t)
	}
	return out
}

func fetchUpdate() (*updInfo, error) {
	b, err := httpGet(updateAPI+"/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	var r appRelease
	if err := json.Unmarshal(b, &r); err != nil || r.Tag == "" {
		return nil, errNoRelease
	}
	u := &updInfo{Current: appVersion, Latest: strings.TrimPrefix(r.Tag, "v"), Page: r.Page}
	u.Available = newer(u.Latest, appVersion)
	for _, a := range r.Assets {
		if strings.EqualFold(a.Name, "LocalDNS.zip") {
			u.zipURL, u.zipDigest = a.URL, a.Digest
		}
	}
	if u.Available && appVersion != "dev" {
		// Kullanıcının sürümünden bu yana yapılan her şey (birkaç sürüm atlanmış olabilir)
		if cb, err := httpGet(updateAPI+"/compare/v"+appVersion+"..."+r.Tag, nil); err == nil {
			u.Notes = notesFromCompare(cb)
		}
	}
	if len(u.Notes) == 0 {
		u.Notes = notesFromBody(r.Body)
	}
	if len(u.Notes) > 40 {
		u.Notes = u.Notes[:40]
	}
	return u, nil
}

type updError string

func (e updError) Error() string { return string(e) }

const errNoRelease = updError("GitHub'da yayımlanmış sürüm bulunamadı")

// checkUpdate: sonucu 10 dakika saklar (GitHub saatte 60 istek sınırı koyar)
func checkUpdate(force bool) updInfo {
	updMu.Lock()
	c, t := updCache, updCacheTime
	updMu.Unlock()
	if c == nil || force || time.Since(t) > 10*time.Minute {
		if n, err := fetchUpdate(); err != nil {
			c = &updInfo{Current: appVersion, Error: "Güncelleme denetlenemedi: " + err.Error()}
		} else {
			c = n
			updMu.Lock()
			updCache, updCacheTime = n, time.Now()
			updMu.Unlock()
		}
	}
	out := *c
	updMu.Lock()
	out.State, out.StateErr = updState, updErr
	updMu.Unlock()
	out.CanApply = canSelfUpdate && out.Available && out.zipURL != ""
	return out
}

func setUpdState(s, e string) {
	updMu.Lock()
	updState, updErr = s, e
	updMu.Unlock()
}

func exeFromZip(data []byte) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if strings.EqualFold(path.Base(f.Name), "LocalDNS.exe") {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()
			b, err := io.ReadAll(io.LimitReader(rc, 100<<20))
			if err != nil {
				return nil, err
			}
			if len(b) < 2 || b[0] != 'M' || b[1] != 'Z' {
				return nil, errors.New("pakette geçerli bir LocalDNS.exe yok")
			}
			return b, nil
		}
	}
	return nil, errors.New("pakette LocalDNS.exe yok")
}
