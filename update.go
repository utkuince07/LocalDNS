// Uygulama güncellemesi: kullanıcı "Güncellemeleri denetle"ye basınca GitHub'daki sürümleri yenilikleriyle
// listeler. Hiçbir şey kendiliğinden indirilmez; kullanıcı istediği sürümü seçip kurar.
package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// appVersion derlemede verilir: -ldflags "-X main.appVersion=2.0.2". Elle derlenmişse "dev".
var appVersion = "dev"

const appRepo = "utkuince07/LocalDNS"

var (
	updateAPI   = "https://api.github.com/repos/" + appRepo // testte değiştirilebilir
	appDLPrefix = "https://github.com/" + appRepo + "/releases/download/"
	updMu       sync.Mutex
	updCache    []relInfo
	updTime     time.Time
	updState    string // "" | "indiriliyor" | "yeniden başlatılıyor" | "hata"
	updErr      string
	updTarget   string // kurulmakta olan sürüm
)

// relInfo: arayüzde listelenen bir sürüm
type relInfo struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Notes   []string `json:"notes"`
	Page    string   `json:"page"`
	Newer   bool     `json:"newer"`
	Current bool     `json:"current"`

	zipURL, zipDigest string
}

type updInfo struct {
	Current   string    `json:"current"`
	Available bool      `json:"available"` // kullanılandan yeni bir sürüm var mı
	Latest    string    `json:"latest"`
	Releases  []relInfo `json:"releases"`
	Checked   bool      `json:"checked"`
	Error     string    `json:"error,omitempty"`
	State     string    `json:"state"`
	StateErr  string    `json:"stateErr,omitempty"`
	Target    string    `json:"target,omitempty"`
	CanApply  bool      `json:"canApply"`          // bu cihazda tek tuşla kurulabilir mi
	Manager   string    `json:"manager,omitempty"` // paket yöneticisiyle kurulduysa güncelleme komutu
}

// packageManager: program bir paket yöneticisinin klasöründeyse onun güncelleme komutu (uygulama kendini
// değiştirmez; yoksa paket yöneticisi eski sürümü kurulu sanır)
const storeUpdateHint = "Microsoft Store › Kitaplık"

func packageManager(exe string) string {
	e := strings.ToLower(strings.ReplaceAll(exe, "\\", "/"))
	switch {
	case strings.Contains(e, "/cellar/localdns/"):
		return "brew upgrade localdns"
	case strings.Contains(e, "/microsoft/winget/packages/"):
		return "winget upgrade utkuince07.LocalDNS"
	case strings.Contains(e, "/windowsapps/"):
		return storeUpdateHint // Microsoft Store paketi: güncellemeyi Store yapar
	}
	return ""
}

type appRelease struct {
	Tag        string `json:"tag_name"`
	Body       string `json:"body"`
	Page       string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Published  string `json:"published_at"`
	Assets     []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

var validTag = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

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

// fetchReleases: son 20 sürüm (en yenisi önce). Açıklaması boş olanların yenilikleri bir önceki sürümle
// karşılaştırılarak bulunur.
func fetchReleases() ([]relInfo, error) {
	b, err := httpGet(updateAPI+"/releases?per_page=20", nil)
	if err != nil {
		return nil, err
	}
	var rs []appRelease
	if err := json.Unmarshal(b, &rs); err != nil {
		return nil, err
	}
	var out []relInfo
	var tags []string
	for _, r := range rs {
		if r.Draft || r.Prerelease || !validTag.MatchString(r.Tag) {
			continue // biçimi bozuk etiketler (ör. v2.02) listelenmez
		}
		v := strings.TrimPrefix(r.Tag, "v")
		ri := relInfo{Version: v, Page: r.Page, Notes: notesFromBody(r.Body),
			Newer: newer(v, appVersion), Current: v == appVersion}
		if len(r.Published) >= 10 {
			ri.Date = r.Published[:10]
		}
		for _, a := range r.Assets {
			if strings.EqualFold(a.Name, pkgName(runtime.GOOS, runtime.GOARCH)) {
				ri.zipURL, ri.zipDigest = a.URL, a.Digest
			}
		}
		out = append(out, ri)
		tags = append(tags, r.Tag)
	}
	sort.SliceStable(out, func(i, j int) bool { return newer(out[i].Version, out[j].Version) })
	for i := range out {
		tags[i] = "v" + out[i].Version
	}
	compares := 0
	for i := range out {
		if len(out[i].Notes) == 0 && i+1 < len(out) && compares < 6 {
			compares++
			if cb, err := httpGet(updateAPI+"/compare/"+tags[i+1]+"..."+tags[i], nil); err == nil {
				out[i].Notes = notesFromCompare(cb)
			}
		}
		if len(out[i].Notes) > 40 {
			out[i].Notes = out[i].Notes[:40]
		}
	}
	return out, nil
}

type updError string

func (e updError) Error() string { return string(e) }

const errNoRelease = updError("GitHub'da yayımlanmış sürüm bulunamadı")

// checkUpdate: force ise GitHub'a sorar (en çok dakikada bir); değilse son sonucu döndürür.
// Sonuç 30 dakika saklanır (GitHub saatte 60 istek sınırı koyar).
func checkUpdate(force bool) updInfo {
	updMu.Lock()
	list, t := updCache, updTime
	updMu.Unlock()
	var errMsg string
	if force && time.Since(t) > time.Minute || list == nil && force {
		if l, err := fetchReleases(); err != nil {
			errMsg = "Güncellemeler denetlenemedi: " + err.Error()
		} else if len(l) == 0 {
			errMsg = string(errNoRelease)
		} else {
			list = l
			updMu.Lock()
			updCache, updTime = l, time.Now()
			updMu.Unlock()
		}
	}
	u := updInfo{Current: appVersion, Releases: list, Checked: list != nil, Error: errMsg, CanApply: canSelfUpdate}
	if exe, err := os.Executable(); err == nil && canSelfUpdate {
		if u.Manager = packageManager(exe); u.Manager == "" && storePackaged() {
			u.Manager = storeUpdateHint
		}
		if u.Manager != "" {
			u.CanApply = false
		}
	}
	for _, r := range list {
		if r.Newer {
			u.Available = true
		}
	}
	if len(list) > 0 {
		u.Latest = list[0].Version
	}
	updMu.Lock()
	u.State, u.StateErr, u.Target = updState, updErr, updTarget
	updMu.Unlock()
	return u
}

// findRelease: listedeki bir sürüm (önce denetlenmiş olmalı)
func findRelease(v string) (relInfo, bool) {
	updMu.Lock()
	defer updMu.Unlock()
	for _, r := range updCache {
		if r.Version == v {
			return r, true
		}
	}
	return relInfo{}, false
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

// pkgName: sürümdeki bu sistemin paketi
func pkgName(goos, arch string) string {
	switch goos {
	case "linux": // tek dosya: x86_64 ve ARM64 birlikte (bkz. binFromRun)
		return "LocalDNS-linux.run"
	case "darwin": // tek paket: Apple Silicon ve Intel birlikte (evrensel program)
		return "LocalDNS-macos.tar.gz"
	}
	// Windows: kurulum dosyası, imzalı programın kendisidir (eski sürümler LocalDNS.zip indiriyordu)
	if arch == "arm64" { // Windows on ARM (Snapdragon dizüstüler); x64 sürümü öykünmeyle çalışır ama yavaştır
		return "LocalDNS-Setup-arm64.exe"
	}
	return "LocalDNS-Setup.exe"
}

// binFromRun: Linux'un tek dosyasından (LocalDNS-linux.run, bkz. packaging/mkrun.go) bu işlemcinin programı.
// İlk 4096 bayt betiktir; "# LOCALDNS-RUN 1 <sürüm> amd64 <uzunluk> <sha256> arm64 <uzunluk> <sha256>" satırı
// programların yerini ve özetini verir. Programlar 4096. bayttan başlar, önce amd64.
func binFromRun(data []byte, arch string) ([]byte, error) {
	const head = 4096
	if len(data) < head || !bytes.HasPrefix(data, []byte("#!/bin/sh\n")) {
		return nil, errors.New("geçerli bir LocalDNS-linux.run değil")
	}
	var f []string
	for _, l := range strings.Split(string(data[:head]), "\n") {
		if strings.HasPrefix(l, "# LOCALDNS-RUN 1 ") {
			f = strings.Fields(l)
			break
		}
	}
	// # LOCALDNS-RUN 1 V amd64 LA SA arm64 LB SB
	if len(f) != 10 || f[4] != "amd64" || f[7] != "arm64" {
		return nil, errors.New("LocalDNS-linux.run içindekiler okunamadı")
	}
	la, err1 := strconv.Atoi(f[5])
	lb, err2 := strconv.Atoi(f[8])
	if err1 != nil || err2 != nil || la <= 0 || lb <= 0 || head+la+lb != len(data) {
		return nil, errors.New("LocalDNS-linux.run eksik ya da bozuk")
	}
	off, n, want := head, la, f[6]
	switch arch {
	case "amd64":
	case "arm64":
		off, n, want = head+la, lb, f[9]
	default:
		return nil, errors.New("bu işlemci için program yok: " + arch)
	}
	b := data[off : off+n]
	if sum := sha256.Sum256(b); hex.EncodeToString(sum[:]) != want || !bytes.HasPrefix(b, []byte("\x7fELF")) {
		return nil, errors.New("LocalDNS-linux.run içindeki program doğrulanamadı")
	}
	return b, nil
}

// binFromMacTarGz: macOS paketinden program: evrensel (Apple Silicon + Intel) ya da tek mimarili 64 bit Mach-O
func binFromMacTarGz(data []byte) ([]byte, error) {
	b, err := binFromTarGz(data, nil)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(b, []byte{0xca, 0xfe, 0xba, 0xbe}) && !bytes.HasPrefix(b, []byte{0xcf, 0xfa, 0xed, 0xfe}) {
		return nil, errors.New("pakette geçerli bir macOS programı yok")
	}
	return b, nil
}

// binFromTarGz: Linux / macOS paketinden (LocalDNS/localdns) program dosyası; magic dosyanın başı olmalı
func binFromTarGz(data, magic []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer gz.Close()
	tarR := tar.NewReader(gz)
	for {
		h, err := tarR.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag != tar.TypeReg || path.Base(h.Name) != "localdns" {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(tarR, 100<<20))
		if err != nil {
			return nil, err
		}
		if len(b) < 1<<20 || !bytes.HasPrefix(b, magic) {
			return nil, errors.New("pakette geçerli bir localdns programı yok")
		}
		return b, nil
	}
	return nil, errors.New("pakette localdns programı yok")
}
