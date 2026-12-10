// Discord ses (UDP) aşması: zapret/winws.
// Bazı sağlayıcılar Discord uygulamasının UDP ses paketlerini (IP discovery) DPI ile engeller; tarayıcı (WebRTC)
// etkilenmez. winws yalnızca Discord ses portlarında ilk paketten önce sahte paket göndererek bunu aşar.
// Discord modunda winws yoksa resmi zapret sürümü GitHub'dan indirilir (%LOCALAPPDATA%\LocalDNS\zapret).
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

var zapretAPI = func() string {
	if v := os.Getenv("LOCALDNS_ZAPRET_API"); v != "" {
		return v
	}
	return "https://api.github.com/repos/bol-van/zapret/releases/latest"
}()

// Discord ses sunucuları UDP 50000-65535 (ve 19294-19344) kullanır.
const zapretPorts = "19294-19344,50000-65535"

// Ses aşma yöntemleri: sağlayıcıya göre biri çalışır; kullanıcı Ayarlar'dan sırayla dener.
var zapretProfiles = [][]string{
	{"--filter-l7=discord,stun", "--dpi-desync=fake", "--dpi-desync-repeats=6"},                             // 1 Standart
	{"--dpi-desync=fake,tamper", "--dpi-desync-any-protocol", "--dpi-desync-repeats=6"},                     // 2 Güçlü
	{"--dpi-desync=fake", "--dpi-desync-any-protocol", "--dpi-desync-cutoff=n4", "--dpi-desync-repeats=11"}, // 3 Alternatif
}

func zapretArgsFor(p int) []string {
	if p < 1 || p > len(zapretProfiles) {
		p = 1
	}
	return append([]string{"--wf-udp=" + zapretPorts, "--filter-udp=" + zapretPorts}, zapretProfiles[p-1]...)
}

func zapretHome() string { return filepath.Join(dataDir, "zapret") }

func zapretDirs() []string {
	exe, _ := os.Executable()
	return []string{filepath.Join(filepath.Dir(exe), "zapret"), zapretHome()}
}

func findWinws() string {
	for _, d := range zapretDirs() {
		for _, r := range []string{"winws.exe", "bin/winws.exe", "binaries/win64/winws.exe", "binaries/windows-x86_64/winws.exe", "zapret-winws/winws.exe"} {
			f := filepath.Join(d, filepath.FromSlash(r))
			if _, err := os.Stat(f); err == nil {
				return f
			}
		}
	}
	return ""
}

func zapretVersion() string {
	f := findWinws()
	if f == "" {
		return ""
	}
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(f), "version.txt")); err == nil {
		return strings.TrimSpace(string(b))
	}
	return "elle kurulmuş"
}

// ---------- İndirme ----------
var dlClient = &http.Client{Timeout: 3 * time.Minute} // sistem proxy ayarlarına uyar

type progressReader struct {
	r     io.Reader
	n, of int64
	cb    func(float64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.n += int64(n)
	if p.cb != nil && p.of > 0 {
		p.cb(float64(p.n) / float64(p.of))
	}
	return n, err
}

func httpGet(link string, cb func(float64)) ([]byte, error) {
	req, _ := http.NewRequest("GET", link, nil)
	req.Header.Set("User-Agent", "LocalDNS")
	req.Header.Set("Accept", "application/vnd.github+json, */*")
	resp, err := dlClient.Do(req) // yönlendirmeleri kendisi izler
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // "Get https://...:" önekini at
		}
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		extra := ""
		if resp.StatusCode == 403 {
			extra = " (GitHub erişimi engellendi ya da istek sınırı doldu)"
		}
		return nil, fmt.Errorf("HTTP %d%s", resp.StatusCode, extra)
	}
	const max = 150 << 20
	b, err := io.ReadAll(io.LimitReader(&progressReader{r: resp.Body, of: resp.ContentLength, cb: cb}, max+1))
	if len(b) > max {
		return nil, errors.New("dosya çok büyük")
	}
	return b, err
}

type ghRelease struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

var mainZip = regexp.MustCompile(`(?i)^zapret-v?[\d.]+\.zip$`)
var otherZip = regexp.MustCompile(`(?i)openwrt|embedded|android|linux|mac`)

func pickAsset(r ghRelease) (name, url, version string, err error) {
	for _, a := range r.Assets {
		if mainZip.MatchString(a.Name) {
			return a.Name, a.URL, r.Tag, nil
		}
	}
	for _, a := range r.Assets {
		n := strings.ToLower(a.Name)
		if strings.HasPrefix(n, "zapret") && strings.HasSuffix(n, ".zip") && !otherZip.MatchString(n) {
			return a.Name, a.URL, r.Tag, nil
		}
	}
	return "", "", "", errors.New("uygun zapret paketi bulunamadı")
}

// zip içinden Windows x64 winws klasörünü bul ve .exe/.dll/.sys dosyalarını dest'e yaz
func extractWinws(data []byte, dest string) ([]string, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, errors.New("zip bozuk")
	}
	score := func(n string) int {
		s := 0
		ln := strings.ToLower(n)
		if strings.Contains(ln, "x86_64") || strings.Contains(ln, "win64") || strings.Contains(ln, "x64") {
			s += 2
		}
		if strings.Contains(ln, "win32") || strings.Contains(ln, "x86/") || strings.Contains(ln, "arm") {
			s -= 3
		}
		return s
	}
	var cands []string
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, `\`, "/")
		if strings.EqualFold(path.Base(n), "winws.exe") && strings.Contains(strings.ToLower(n), "win") {
			cands = append(cands, n)
		}
	}
	if len(cands) == 0 {
		return nil, errors.New("paket içinde winws.exe yok")
	}
	sort.SliceStable(cands, func(i, j int) bool { return score(cands[i]) > score(cands[j]) })
	dir := path.Dir(cands[0]) + "/"
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return nil, err
	}
	var out []string
	for _, f := range z.File {
		n := strings.ReplaceAll(f.Name, `\`, "/")
		rest := strings.TrimPrefix(n, dir)
		if !strings.HasPrefix(n, dir) || rest == "" || strings.Contains(rest, "/") {
			continue
		}
		ext := strings.ToLower(path.Ext(rest))
		if ext != ".exe" && ext != ".dll" && ext != ".sys" {
			continue
		}
		base := path.Base(rest) // yalnızca dosya adı: "../" gibi yollar dışarı yazamaz
		if base == "" || strings.HasPrefix(base, ".") || strings.ContainsAny(base, `/\:`) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(rc, 50<<20))
		rc.Close()
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dest, base), b, 0o755); err != nil {
			return nil, err
		}
		out = append(out, base)
	}
	for _, n := range out {
		if strings.EqualFold(n, "winws.exe") {
			return out, nil
		}
	}
	return nil, errors.New("winws.exe çıkarılamadı")
}

func installZapret(cb func(float64)) (string, error) {
	applog("[i] zapret sürüm bilgisi alınıyor…")
	b, err := httpGet(zapretAPI, nil)
	if err != nil {
		return "", err
	}
	var rel ghRelease
	if err := json.Unmarshal(b, &rel); err != nil {
		return "", errors.New("geçersiz yanıt")
	}
	name, url, ver, err := pickAsset(rel)
	if err != nil {
		return "", err
	}
	applog("[i] %s indiriliyor…", name)
	zipData, err := httpGet(url, cb)
	if err != nil {
		return "", err
	}
	dest := zapretHome()
	// Geçici klasör zapret\ içinde: Defender istisnası açmayı da kapsasın.
	tmp := filepath.Join(dest, ".yeni")
	_ = os.RemoveAll(dest + ".yeni") // eski sürümlerden kalan
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return "", err
	}
	_ = os.RemoveAll(tmp)
	files, err := extractWinws(zipData, tmp)
	if err != nil {
		_ = os.RemoveAll(tmp)
		return "", err
	}
	_ = os.WriteFile(filepath.Join(tmp, "version.txt"), []byte(ver), 0o644)
	files = append(files, "version.txt")
	// Klasör adı değiştirilmez: Windows'ta antivirüs taze dosyaları tararken klasör taşıma "Erişim engellendi"
	// verir. Dosyalar tek tek, gerekirse tekrar denenerek taşınır; args.txt gibi kullanıcı dosyaları yerinde kalır.
	killOrphanWinws()
	for _, f := range files {
		if err := moveWithRetry(filepath.Join(tmp, f), filepath.Join(dest, f), 15*time.Second); err != nil {
			_ = os.RemoveAll(tmp)
			return "", &lockedErr{f, err}
		}
	}
	_ = os.RemoveAll(tmp)
	// Antivirüs dosyaları hemen karantinaya alabilir: kısa süre sonra hâlâ yerinde mi?
	time.Sleep(installCheckDelay)
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f))
		if ext != ".exe" && ext != ".sys" {
			continue
		}
		if _, err := os.Stat(filepath.Join(dest, f)); err != nil {
			return "", &avErr{f}
		}
	}
	applog("[OK] zapret %s kuruldu: %s", ver, strings.Join(files, ", "))
	return ver, nil
}

var installCheckDelay = 2 * time.Second

type lockedErr struct {
	file string
	err  error
}

func (e *lockedErr) Error() string { return e.file + " yerine konamadı: " + e.err.Error() }

func (e *lockedErr) isDriver() bool { return strings.EqualFold(filepath.Ext(e.file), ".sys") }

type avErr struct{ file string }

func (e *avErr) Error() string {
	return e.file + " kurulumdan hemen sonra silindi (antivirüs karantinası)"
}

// src'yi dst'ye taşı; dosya kilitliyse (antivirüs taraması, eski winws) bir süre tekrar dene,
// olmazsa kopyalamayı dene.
func moveWithRetry(src, dst string, wait time.Duration) error {
	// Hedef zaten aynıysa dokunma (yüklü WinDivert sürücüsü .sys dosyasını kilitli tutar)
	if a, err := os.ReadFile(src); err == nil {
		if b, err := os.ReadFile(dst); err == nil && bytes.Equal(a, b) {
			_ = os.Remove(src)
			return nil
		}
	}
	deadline := time.Now().Add(wait)
	var err error
	for {
		if err = os.Rename(src, dst); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	b, rerr := os.ReadFile(src)
	if rerr != nil {
		return err
	}
	if werr := os.WriteFile(dst, b, 0o755); werr != nil {
		return err
	}
	_ = os.Remove(src)
	return nil
}

// Önceki bir çökmeden kalan, bizim klasörlerimizden çalışan winws süreçlerini kapat (dosyaları kilitler).
func killOrphanWinws() {
	if !isWindows {
		return
	}
	var conds []string
	for _, d := range zapretDirs() {
		conds = append(conds, "$_.Path -like '"+strings.ReplaceAll(d, "'", "''")+"\\*'")
	}
	runHidden("powershell", "-NoProfile", "-Command",
		"Get-Process winws -ErrorAction SilentlyContinue | Where-Object { "+strings.Join(conds, " -or ")+" } | Stop-Process -Force")
	runHidden("sc", "stop", "WinDivert") // takılı kalmış sürücüyü bırak (yoksa zararsız)
	time.Sleep(500 * time.Millisecond)
}

// Kullanıcı isteğiyle: zapret klasörünü Windows Defender istisnalarına ekle.
func addDefenderExclusion() error {
	dirs := []string{zapretHome()}
	if d := zapretDirs()[0]; d != dirs[0] {
		if _, err := os.Stat(d); err == nil {
			dirs = append(dirs, d)
		}
	}
	dir := strings.Join(dirs, ", ")
	if !isWindows {
		applog("[test] Add-MpPreference -ExclusionPath %s", dir)
		return nil
	}
	var q []string
	for _, d := range dirs {
		q = append(q, "'"+strings.ReplaceAll(d, "'", "''")+"'")
	}
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"Add-MpPreference -ExclusionPath "+strings.Join(q, ","))
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	applog("[OK] Defender istisnası eklendi: %s", dir)
	return nil
}

// ---------- Çalıştırma ----------
var (
	zMu    sync.Mutex
	winws  *exec.Cmd
	zJob   chan struct{}
	zJobOK bool
)

const avPrefix = "Antivirüs"

func avHint() string {
	return avPrefix + " (çoğunlukla Windows Defender) zapret'in WinDivert dosyalarını engelledi. Aşağıdaki \"Defender istisnası ekle\" düğmesine bas."
}

// Kullanıcıya gösterilecek kısa hata; ayrıntı LOGLAR'da.
func shortZapretErr(err error) string {
	var le *lockedErr
	var ae *avErr
	switch {
	case errors.As(err, &ae):
		return avHint()
	case errors.As(err, &le) && le.isDriver():
		return avPrefix + " (büyük ihtimalle Windows Defender) WinDivert sürücüsünü (" + le.file + ") engelledi. \"Defender istisnası ekle ve yeniden indir\" düğmesine bas."
	case errors.As(err, &le):
		return avPrefix + " dosyaları kilitledi, kurulamadı. \"Defender istisnası ekle\" düğmesine bas ya da tekrar dene."
	}
	return "İndirilemedi: " + err.Error()
}

// Aynı anda tek indirme; sonuç başarılıysa true
func downloadZapret() bool {
	zMu.Lock()
	if zJob != nil {
		ch := zJob
		zMu.Unlock()
		<-ch
		return zJobOK
	}
	ch := make(chan struct{})
	zJob = ch
	zMu.Unlock()
	stopZapret() // çalışan winws dosyaları kilitlemesin
	eng.setZapret("indiriliyor", "İndiriliyor…")
	ver, err := installZapret(func(r float64) { eng.setZapretMsg(fmt.Sprintf("İndiriliyor… %%%d", int(r*100))) })
	ok := err == nil
	if ok {
		eng.setZapretVersion(ver)
	} else {
		applog("[!] zapret indirilemedi: %v", err)
		eng.setZapretVersion(zapretVersion())
		eng.setZapret("hata", shortZapretErr(err))
	}
	zMu.Lock()
	zJobOK, zJob = ok, nil
	zMu.Unlock()
	close(ch)
	return ok
}

func startZapret() {
	zMu.Lock()
	running := winws != nil
	zMu.Unlock()
	if running {
		return
	}
	if !zapretEnabled() {
		eng.setZapret("kapalı", "Ayarlardan kapatıldı")
		return
	}
	found := findWinws()
	if found == "" {
		if !downloadZapret() {
			return
		}
		if !eng.isActive() { // indirme sürerken bağlantı kesildi
			return
		}
		if found = findWinws(); found == "" {
			eng.setZapret("hata", avHint())
			return
		}
	}
	prof := zapretProfile()
	args := zapretArgsFor(prof)
	desc := fmt.Sprintf("yöntem %d", prof)
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(found), "args.txt")); err == nil { // istenirse özel parametreler
		if f := strings.Fields(string(b)); len(f) > 0 {
			args = f
			desc = "args.txt"
		}
	}
	cmd := exec.Command(found, args...)
	cmd.Dir = filepath.Dir(found)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		applog("[!] winws başlatılamadı: %v", err)
		msg := "Başlatılamadı: " + err.Error()
		if os.IsNotExist(err) || strings.Contains(err.Error(), "virus") {
			msg = avHint()
		}
		eng.setZapret("hata", msg)
		return
	}
	t0 := time.Now()
	zMu.Lock()
	winws = cmd
	zMu.Unlock()
	eng.setZapret("açık", "")
	applog("[OK] Ses (UDP) aşması açık (%s): %s %s", desc, found, strings.Join(args, " "))
	go func() {
		err := cmd.Wait()
		zMu.Lock()
		mine := winws == cmd
		if mine {
			winws = nil
		}
		zMu.Unlock()
		if !mine {
			return
		}
		applog("[!] winws kapandı (%v). Ses (UDP) aşması devre dışı.", err)
		if time.Since(t0) < 4*time.Second {
			eng.setZapret("hata", avHint())
		} else {
			eng.setZapret("hata", "Beklenmedik şekilde kapandı.")
		}
	}()
}

func stopZapret() {
	zMu.Lock()
	cmd := winws
	winws = nil
	zMu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return
	}
	if isWindows {
		runHidden("taskkill", "/F", "/T", "/PID", fmt.Sprint(cmd.Process.Pid))
	} else {
		_ = cmd.Process.Kill()
	}
}

func zapretRunning() bool {
	zMu.Lock()
	defer zMu.Unlock()
	return winws != nil
}
