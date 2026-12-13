// Discord ses (UDP) aşması: zapret/winws.
// Bazı sağlayıcılar Discord uygulamasının UDP ses paketlerini (IP discovery) DPI ile engeller; tarayıcı (WebRTC)
// etkilenmez. winws yalnızca Discord ses portlarında ilk paketten önce sahte paket göndererek bunu aşar.
// Ses aşması açılınca winws yoksa resmi zapret sürümü GitHub'dan indirilir.
//
// Güvenlik: winws yönetici olarak çalışır. Bu yüzden dosyaları yalnızca yöneticilerin yazabildiği
// %ProgramData%\LocalDNS\zapret klasöründedir; kurulumda her dosyanın SHA-256 özeti kaydedilir ve her
// çalıştırmadan önce kontrol edilir. Değişmiş ya da fazladan bir dosya varsa zapret çalıştırılmaz, yeniden indirilir.
package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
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

// zapret paketi yalnızca bu adresten indirilir (testte değiştirilebilir)
var zapretDLPrefix = "https://github.com/"

// Discord ses sunucuları UDP 50000-50100 ve 19294-19344 aralığını kullanır. Yalnızca bu aralık yakalanır:
// WinDivert'in yakaladığı her paket winws'ten geçer, bu yüzden geniş aralık (ör. 50000-65535) oyunların
// (CS2 vb.) ve diğer uygulamaların UDP paketlerini de geciktirir, yoğun anlarda düşürebilir.
const zapretPorts = "19294-19344,50000-50100"

// zapretWidePorts: yalnızca 4. yöntem; ses dar aralıkta bağlanmazsa (eski Discord sunucuları)
const zapretWidePorts = "19294-19344,50000-65535"

// Ses aşma yöntemleri: sağlayıcıya göre biri çalışır; kullanıcı Ayarlar'dan sırayla dener.
// Sahte paketler yalnızca Discord / STUN paketlerine ya da bir akışın ilk birkaç paketine eklenir (cutoff):
// her ses paketine 6-11 sahte paket eklemek yükleme hattını doldurur ve oyunlarda ping sıçratır.
var zapretProfiles = [][]string{
	{"--filter-l7=discord,stun", "--dpi-desync=fake", "--dpi-desync-repeats=6"},                                   // 1 Standart
	{"--dpi-desync=fake,tamper", "--dpi-desync-any-protocol", "--dpi-desync-cutoff=n4", "--dpi-desync-repeats=6"}, // 2 Güçlü
	{"--dpi-desync=fake", "--dpi-desync-any-protocol", "--dpi-desync-cutoff=n4", "--dpi-desync-repeats=11"},       // 3 Alternatif
	{"--filter-l7=discord,stun", "--dpi-desync=fake", "--dpi-desync-repeats=6"},                                   // 4 Geniş aralık
}

func zapretArgsFor(p int) []string {
	if p < 1 || p > len(zapretProfiles) {
		p = 1
	}
	ports := zapretPorts
	if p == 4 {
		ports = zapretWidePorts
	}
	return append([]string{"--wf-udp=" + ports, "--filter-udp=" + ports}, zapretProfiles[p-1]...)
}

func zapretHome() string { return filepath.Join(secureDir(), "zapret") }

// Eski sürümlerin kullandığı, kullanıcının yazabildiği klasör (yalnızca temizlik için)
func oldZapretDir() string { return filepath.Join(dataDir, "zapret") }

func zapretDirs() []string { return []string{zapretHome()} }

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
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"` // "sha256:…" (GitHub doldurursa)
	} `json:"assets"`
}

var mainZip = regexp.MustCompile(`(?i)^zapret-v?[\d.]+\.zip$`)
var otherZip = regexp.MustCompile(`(?i)openwrt|embedded|android|linux|mac`)

func pickAsset(r ghRelease) (name, url, version, digest string, err error) {
	for _, a := range r.Assets {
		if mainZip.MatchString(a.Name) {
			return a.Name, a.URL, r.Tag, a.Digest, nil
		}
	}
	for _, a := range r.Assets {
		n := strings.ToLower(a.Name)
		if strings.HasPrefix(n, "zapret") && strings.HasSuffix(n, ".zip") && !otherZip.MatchString(n) {
			return a.Name, a.URL, r.Tag, a.Digest, nil
		}
	}
	return "", "", "", "", errors.New("uygun zapret paketi bulunamadı")
}

// checkDigest: GitHub'ın bildirdiği SHA-256 özeti indirilen dosyayla uyuşuyor mu? Özet yoksa nil.
func checkDigest(data []byte, digest string) error {
	if digest == "" {
		return nil
	}
	want, ok := strings.CutPrefix(strings.ToLower(digest), "sha256:")
	if !ok {
		return nil // bilinmeyen özet türü: HTTPS'e güvenilir
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != want {
		return errors.New("indirilen dosyanın özeti GitHub'daki ile uyuşmuyor (dosya bozuk ya da değiştirilmiş)")
	}
	return nil
}

// ---------- Dosya özetleri (files.sha256) ----------
const manifestName = "files.sha256"

func isBinary(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".dll", ".sys":
		return true
	}
	return false
}

func fileSHA(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func writeManifest(dir string, files []string) error {
	var sb strings.Builder
	for _, f := range files {
		h, err := fileSHA(filepath.Join(dir, f))
		if err != nil {
			return err
		}
		fmt.Fprintf(&sb, "%s  %s\n", h, f)
	}
	return os.WriteFile(filepath.Join(dir, manifestName), []byte(sb.String()), 0o644)
}

// verifyManifest: kayıtlı her dosya aynı mı, klasörde kayıtsız bir .exe/.dll/.sys var mı?
func verifyManifest(dir string) error {
	b, err := os.ReadFile(filepath.Join(dir, manifestName))
	if err != nil {
		return errors.New("dosya özetleri bulunamadı")
	}
	want := map[string][2]string{} // küçük harfli ad -> {gerçek ad, özet}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && !strings.ContainsAny(f[1], `/\:`) && f[1] != ".." {
			want[strings.ToLower(f[1])] = [2]string{f[1], f[0]}
		}
	}
	if len(want) == 0 {
		return errors.New("dosya özetleri boş")
	}
	for _, w := range want {
		name, h := w[0], w[1]
		got, err := fileSHA(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("%s eksik", name)
		}
		if got != h {
			return fmt.Errorf("%s değiştirilmiş", name)
		}
	}
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if isBinary(e.Name()) {
			if _, ok := want[strings.ToLower(e.Name())]; !ok {
				return fmt.Errorf("tanınmayan dosya: %s", e.Name())
			}
		}
	}
	return nil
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
	name, url, ver, digest, err := pickAsset(rel)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(url, zapretDLPrefix) {
		return "", errors.New("beklenmeyen indirme adresi")
	}
	applog("[i] %s indiriliyor…", name)
	zipData, err := httpGet(url, cb)
	if err != nil {
		return "", err
	}
	if err := checkDigest(zipData, digest); err != nil {
		return "", err
	}
	if digest != "" {
		applog("[OK] Paket özeti doğrulandı (%s).", digest)
	}
	dest := zapretHome()
	// Geçici klasör zapret\ içinde: Defender istisnası açmayı da kapsasın.
	tmp := filepath.Join(dest, ".yeni")
	if err := lockDir(dest); err != nil {
		return "", fmt.Errorf("zapret klasörü korunamadı: %v", err)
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
	// verir. Dosyalar tek tek, gerekirse tekrar denenerek taşınır; eski dosyalar aşağıda temizlenir.
	killOrphanWinws()
	for _, f := range files {
		if err := moveWithRetry(filepath.Join(tmp, f), filepath.Join(dest, f), 15*time.Second); err != nil {
			_ = os.RemoveAll(tmp)
			return "", &lockedErr{f, err}
		}
	}
	_ = os.RemoveAll(tmp)
	// Bu pakette olmayan eski .exe/.dll/.sys dosyalarını kaldır, özetleri kaydet, izinleri yeniden uygula
	keep := map[string]bool{}
	for _, f := range files {
		keep[strings.ToLower(f)] = true
	}
	if ents, err := os.ReadDir(dest); err == nil {
		for _, e := range ents {
			if (isBinary(e.Name()) || strings.EqualFold(e.Name(), "args.txt")) && !keep[strings.ToLower(e.Name())] {
				_ = os.Remove(filepath.Join(dest, e.Name()))
			}
		}
	}
	if err := writeManifest(dest, files); err != nil {
		return "", err
	}
	_ = lockDir(dest)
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
	for _, d := range append(zapretDirs(), oldZapretDir()) {
		conds = append(conds, "$_.Path -like '"+strings.ReplaceAll(d, "'", "''")+"\\*'")
	}
	_ = psCommand("Get-Process winws -ErrorAction SilentlyContinue | Where-Object { " + strings.Join(conds, " -or ") + " } | Stop-Process -Force").Run()
	runHidden("sc", "stop", "WinDivert") // takılı kalmış sürücüyü bırak (yoksa zararsız)
	time.Sleep(500 * time.Millisecond)
}

func psQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// Kullanıcı isteğiyle: zapret klasörünü Windows Defender istisnalarına ekle. Yalnızca yöneticilerin yazabildiği
// klasör eklenir; böylece başka bir program bu istisnayı kendini gizlemek için kullanamaz.
func addDefenderExclusion() error {
	dir := zapretHome()
	if err := lockDir(dir); err != nil {
		return fmt.Errorf("zapret klasörü korunamadı: %v", err)
	}
	if !isWindows {
		applog("[test] Add-MpPreference -ExclusionPath %s", dir)
		return nil
	}
	out, err := psCommand("Add-MpPreference -ExclusionPath " + psQuote(dir)).CombinedOutput()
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
	eng.setZapret("indiriliyor", tr("İndiriliyor…", "Downloading…"))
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

// noZapret: zapret (winws) yalnızca Windows'ta var; Linux masaüstünde açılışta true olur
var noZapret bool

func startZapret() {
	zMu.Lock()
	running := winws != nil
	zMu.Unlock()
	if running {
		return
	}
	if noZapret {
		eng.setZapret("kapalı", tr("Bu sistemde yok", "Not available on this system"))
		return
	}
	if !zapretEnabled() {
		eng.setZapret("kapalı", tr("Ayarlardan kapatıldı", "Turned off in Settings"))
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
	// Çalıştırmadan hemen önce: klasörü kilitle (artık yalnızca yöneticiler yazabilir), sonra dosyaları doğrula
	if err := lockDir(zapretHome()); err != nil {
		applog("[!] zapret klasörü korunamadı, güvenlik için çalıştırılmadı: %v", err)
		eng.setZapret("hata", tr("zapret klasörü korunamadı; güvenlik için çalıştırılmadı.", "The zapret folder couldn't be protected; not started for safety."))
		return
	}
	if err := verifyManifest(filepath.Dir(found)); err != nil {
		applog("[!] zapret dosyaları doğrulanamadı (%v); güvenlik için yeniden indiriliyor.", err)
		if !downloadZapret() || !eng.isActive() {
			return
		}
		if found = findWinws(); found == "" || verifyManifest(filepath.Dir(found)) != nil {
			eng.setZapret("hata", tr("zapret dosyaları doğrulanamadı; güvenlik için çalıştırılmadı.", "zapret files couldn't be verified; not started for safety."))
			return
		}
	}
	prof := zapretProfile()
	args := zapretArgsFor(prof)
	desc := fmt.Sprintf("yöntem %d", prof)
	cmd := exec.Command(found, args...)
	cmd.Dir = filepath.Dir(found)
	hideWindow(cmd)
	aboveNormal(cmd)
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
			eng.setZapret("hata", tr("Beklenmedik şekilde kapandı.", "Closed unexpectedly."))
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
	_ = cmd.Process.Kill() // Windows'ta TerminateProcess: taskkill başlatmaktan çok daha hızlı
}

// migrateOldZapret: eski sürümler zapret'i kullanıcının yazabildiği %LOCALAPPDATA%\LocalDNS\zapret klasörüne
// kurup Defender istisnasına ekliyordu. O klasör ve istisnası kaldırılır; zapret gerekirse güvenli klasöre yeniden iner.
func migrateOldZapret() {
	old := oldZapretDir()
	if _, err := os.Stat(old); err != nil {
		return
	}
	applog("[i] Eski zapret klasörü güvenlik için kaldırılıyor: %s", old)
	killOrphanWinws()
	if isWindows {
		_ = psCommand("Remove-MpPreference -ExclusionPath " + psQuote(old) + " -ErrorAction SilentlyContinue").Run()
	}
	if err := os.RemoveAll(old); err != nil {
		applog("[!] Eski zapret klasörü silinemedi: %v", err)
	}
}

func zapretRunning() bool {
	zMu.Lock()
	defer zMu.Unlock()
	return winws != nil
}
