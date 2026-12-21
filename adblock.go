// Reklam engelleyici: reklam ve izleme adreslerinin DNS sorgularına "adres yok" (0.0.0.0) cevabı verilir.
// Liste Hagezi DNS engel listelerinden (github.com/hagezi/dns-blocklists) indirilir ve klasörde saklanır;
// açıkken haftada bir yenilenir. Liste ~200 bin ad içerir; bellekte tek bir sıralı bayt dizisi olarak tutulur
// (Go map'i yerine), böylece birkaç MB yer kaplar.
//
// DNS ile engelleme reklamı sunan adresi keser: sitelerin ve uygulamaların çoğundaki reklam ve izleyiciler gider.
// Reklamı içeriğin kendi adresinden gelen yerlerde (YouTube video reklamları, Instagram/Facebook akışı) etkisizdir.
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type adLevel struct {
	id, name string
	urls     []string
}

// Normal: reklam, izleme ve kötü amaçlı adresler (yanlış engel çok az). Güçlü: daha geniş; bazı siteleri de
// (ör. bazı yetişkin siteleri) engelleyebilir, bunlar "izin verilenler"e eklenebilir.
var adLevels = []adLevel{
	{"normal", "Normal", []string{
		"https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/multi-onlydomains.txt",
		"https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/multi-onlydomains.txt",
	}},
	{"pro", "Güçlü", []string{
		"https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/pro-onlydomains.txt",
		"https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/pro-onlydomains.txt",
	}},
}

func adLevelByID(id string) *adLevel { return adF.levelByID(id) }

// blocklist: sıralı adlar tek bayt dizisinde; offs[i] i. adın başı, son ad dizinin sonuna kadar.
type blocklist struct {
	blob []byte
	offs []uint32
}

func (b *blocklist) len() int { return len(b.offs) }

func (b *blocklist) at(i int) []byte {
	end := len(b.blob)
	if i+1 < len(b.offs) {
		end = int(b.offs[i+1])
	}
	return b.blob[b.offs[i]:end]
}

func (b *blocklist) has(name string) bool {
	k := []byte(name)
	i := sort.Search(len(b.offs), func(i int) bool { return bytes.Compare(b.at(i), k) >= 0 })
	return i < len(b.offs) && bytes.Equal(b.at(i), k)
}

// parseBlocklist: satır başına bir ad ("#" yorum). Geçersiz satırlar atlanır.
// Bellek: satırlar ayrı ayrı kopyalanmaz; adlar küçük harfe çevrilerek doğrudan tek bir bayt dizisine
// yazılır, sıralama bu dizideki konumlar üzerinde yapılır (eskiden girdinin ~10 katı geçici bellek gerekiyordu).
func parseBlocklist(data []byte) *blocklist {
	raw := make([]byte, 0, len(data))
	var spans []uint64 // başlangıç<<8 | uzunluk (ad en çok 253 bayt)
	for len(data) > 0 {
		var l []byte
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			l, data = data[:i], data[i+1:]
		} else {
			l, data = data, nil
		}
		l = bytes.TrimSpace(l)
		if len(l) == 0 || l[0] == '#' || l[0] == '!' {
			continue
		}
		// hosts biçimi de olabilir: "0.0.0.0 ad"
		if bytes.IndexAny(l, " \t\v\f\r") >= 0 {
			if f := bytes.Fields(l); len(f) == 2 && net.ParseIP(string(f[0])) != nil {
				l = f[1]
			}
		}
		for len(l) > 0 && l[0] == '.' {
			l = l[1:]
		}
		for len(l) > 0 && l[len(l)-1] == '.' {
			l = l[:len(l)-1]
		}
		start := len(raw)
		for _, c := range l {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			raw = append(raw, c)
		}
		if !validDomainBytes(raw[start:]) {
			raw = raw[:start]
			continue
		}
		spans = append(spans, uint64(start)<<8|uint64(len(raw)-start))
	}
	name := func(s uint64) []byte { st := s >> 8; return raw[st : st+s&0xff] }
	sort.Slice(spans, func(i, j int) bool { return bytes.Compare(name(spans[i]), name(spans[j])) < 0 })
	size := 0
	for _, sp := range spans {
		size += int(sp & 0xff)
	}
	b := &blocklist{offs: make([]uint32, 0, len(spans)), blob: make([]byte, 0, size)}
	var prev []byte
	for _, sp := range spans {
		n := name(sp)
		if prev != nil && bytes.Equal(n, prev) {
			continue
		}
		prev = n
		b.offs = append(b.offs, uint32(len(b.blob)))
		b.blob = append(b.blob, n...)
	}
	return b
}

// validDomainBytes: validDomain ile aynı kural, dizgi kopyası olmadan
func validDomainBytes(n []byte) bool {
	if len(n) < 3 || len(n) > 253 || bytes.IndexByte(n, '.') < 0 {
		return false
	}
	ipLike := true
	for _, c := range n {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_') {
			return false
		}
		if !(c >= '0' && c <= '9' || c == '.') {
			ipLike = false
		}
	}
	return !ipLike || net.ParseIP(string(n)) == nil
}

// freeMem: büyük bir liste yüklendikten sonra boşalan geçici belleği hemen işletim sistemine geri verir
// (Go bunu kendiliğinden ancak dakikalar içinde yapar). Liste yüklemek seyrek olduğundan maliyeti önemsiz.
var freeMem = func() { go debug.FreeOSMemory() }

func validDomain(n string) bool {
	if len(n) < 3 || len(n) > 253 || !strings.Contains(n, ".") || net.ParseIP(n) != nil {
		return false
	}
	for i := 0; i < len(n); i++ {
		c := n[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// ---------- Durum ----------
// filter: bir engel listesi (reklam ya da zararlı siteler) ve durumu.
type filter struct {
	key, label, src string // dosya adı, kayıtlardaki adı, sorgu kaydındaki sonuç
	levels          []adLevel
	list            atomic.Pointer[blocklist]
	on              atomic.Bool
	blocks          atomic.Int64 // engellenen sorgu sayısı (bu oturum)
	mu              sync.Mutex
	level           string
	state           string // "" | indiriliyor | hazır | hata
	err             string
	updated         time.Time // listenin indirildiği zaman
	loading         bool
}

// Zararlı site koruması: Hagezi "Threat Intelligence Feeds" (orta boy): dolandırıcılık, oltalama, kötü amaçlı
// yazılım ve kripto madenciliği adresleri. Tam liste ~1 milyon ad; telefonda da sığsın diye orta boy kullanılır.
var threatLevels = []adLevel{
	{"tif", "Zararlı siteler", []string{
		"https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/tif.medium-onlydomains.txt",
		"https://gitlab.com/hagezi/mirror/-/raw/main/dns-blocklists/wildcard/tif.medium-onlydomains.txt",
	}},
}

var (
	adF  = &filter{key: "reklam", label: "Reklam engelleyici", src: "reklam engellendi", levels: adLevels, level: "normal"}
	thrF = &filter{key: "tehdit", label: "Zararlı site koruması", src: "zararlı site engellendi", levels: threatLevels, level: "tif"}
	// Kullanıcının izin verdiği adlar (alt adlarıyla): iki listede de engellenmez
	allowMu sync.Mutex
	adAllow []string
)

func (f *filter) levelByID(id string) *adLevel {
	for i := range f.levels {
		if f.levels[i].id == id {
			return &f.levels[i]
		}
	}
	return nil
}

// filtersOn: reklam engelleyici ya da zararlı site koruması açık mı (bütün DNS sorguları LocalDNS'e gelmeli)
func filtersOn() bool { return adF.on.Load() || thrF.on.Load() }

// Engellenmeyecek adlar: LocalDNS'in kendi işi ve listeyi indirdiği yerler
var adNever = []string{"raw.githubusercontent.com", "gitlab.com", "github.com", "api.github.com",
	"objects.githubusercontent.com", "release-assets.githubusercontent.com"}

func suffixMatch(n string, list []string) bool {
	for _, d := range list {
		if n == d || strings.HasSuffix(n, "."+d) {
			return true
		}
	}
	return false
}

// has: ad (ya da üst adlarından biri) bu listede mi?
func (f *filter) has(n string) bool {
	if !f.on.Load() {
		return false
	}
	b := f.list.Load()
	if b == nil || b.len() == 0 {
		return false
	}
	for {
		if b.has(n) {
			return true
		}
		i := strings.IndexByte(n, '.')
		if i < 0 || !strings.Contains(n[i+1:], ".") {
			return false
		}
		n = n[i+1:]
	}
}

// listedBy: adı engelleyen liste (önce zararlı siteler), yoksa nil
func listedBy(n string) *filter {
	if !filtersOn() {
		return nil
	}
	n = strings.TrimSuffix(strings.ToLower(n), ".")
	if suffixMatch(n, discordDomains) || suffixMatch(n, adNever) {
		return nil
	}
	allowMu.Lock()
	allow := adAllow
	allowMu.Unlock()
	if suffixMatch(n, allow) {
		return nil
	}
	for _, f := range []*filter{thrF, adF} {
		if f.has(n) {
			return f
		}
	}
	return nil
}

func adBlocked(n string) bool { return listedBy(n) != nil }

// adAnswer: engellenen ad için cevap. A -> 0.0.0.0, AAAA -> ::, diğerleri -> kayıt yok.
func adAnswer(query []byte, q *question) []byte {
	out := make([]byte, 12, q.end+28)
	out = append(out, query[12:q.end]...)
	copy(out[0:2], query[0:2])
	out[2] = 0x80 | (query[2] & 0x79)
	out[3] = 0x80
	binary.BigEndian.PutUint16(out[4:], 1)
	switch q.qtype {
	case 1:
		out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 1, 0x2c, 0, 4, 0, 0, 0, 0)
		binary.BigEndian.PutUint16(out[6:], 1)
	case 28:
		out = append(out, 0xc0, 0x0c, 0, 28, 0, 1, 0, 0, 1, 0x2c, 0, 16)
		out = append(out, make([]byte, 16)...)
		binary.BigEndian.PutUint16(out[6:], 1)
	}
	return out
}

// normalizeAllow: "https://www.ornek.com/x, ornek2.com" -> ["www.ornek.com", "ornek2.com"]
func normalizeAllow(list []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, s := range list {
		for _, p := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == ';' }) {
			if h, err := normalizeHost(p); err == nil && !seen[h] {
				seen[h] = true
				out = append(out, h)
			}
		}
	}
	if len(out) > 200 {
		out = out[:200]
	}
	return out
}

func (f *filter) file(level string) string { return filepath.Join(dataDir, f.key+"-"+level+".txt") }

func adFile(level string) string { return adF.file(level) }

func setAllow(allow []string) {
	allowMu.Lock()
	adAllow = normalizeAllow(allow)
	allowMu.Unlock()
}

// set: açık/kapalı ve liste seviyesi; açıksa listeyi diskten yükler, yoksa ya da eskiyse indirir (arka planda).
func (f *filter) set(on bool, level string) {
	if f.levelByID(level) == nil {
		level = f.levels[0].id
	}
	f.mu.Lock()
	changed := level != f.level
	f.level = level
	f.mu.Unlock()
	if changed {
		f.list.Store(nil)
	}
	f.on.Store(on)
	if on {
		go f.load(false)
	}
}

func setAdblock(on bool, level string, allow []string) {
	setAllow(allow)
	adF.set(on, level)
}

func setThreat(on bool) { thrF.set(on, "tif") }

const adMaxAge = 7 * 24 * time.Hour

func loadAdList(force bool) { adF.load(force) }

// load: diskteki listeyi yükler; yoksa, eskiyse ya da force ile indirir.
func (f *filter) load(force bool) {
	f.mu.Lock()
	if f.loading {
		f.mu.Unlock()
		return
	}
	f.loading = true
	level := f.level
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.loading = false; f.mu.Unlock() }()
	lv := f.levelByID(level)

	path := f.file(level)
	st, statErr := os.Stat(path)
	if f.list.Load() == nil && statErr == nil {
		if data, err := os.ReadFile(path); err == nil {
			if b := parseBlocklist(data); b.len() > 1000 {
				f.list.Store(b)
				f.mu.Lock()
				f.state, f.err, f.updated = "hazır", "", st.ModTime()
				f.mu.Unlock()
				freeMem()
				applog("[OK] %s: %d adres (%s).", f.label, b.len(), lv.name)
			}
		}
	}
	if !force && statErr == nil && time.Since(st.ModTime()) < adMaxAge && f.list.Load() != nil {
		return
	}
	f.mu.Lock()
	if f.list.Load() == nil {
		f.state = "indiriliyor"
	}
	f.mu.Unlock()
	data, err := downloadAdList(lv)
	if err == nil {
		b := parseBlocklist(data)
		if b.len() < 1000 {
			err = errors.New("liste bozuk ya da boş geldi")
		} else {
			_ = os.WriteFile(path+".tmp", data, 0o644)
			_ = os.Rename(path+".tmp", path)
			f.mu.Lock()
			same := f.level == level
			if same {
				f.state, f.err, f.updated = "hazır", "", time.Now()
			}
			f.mu.Unlock()
			if same {
				f.list.Store(b)
				freeMem()
				applog("[OK] %s listesi indirildi: %d adres (%s).", f.label, b.len(), lv.name)
			}
			return
		}
	}
	applog("[!] %s listesi indirilemedi: %v", f.label, err)
	f.mu.Lock()
	if f.list.Load() == nil {
		f.state = "hata"
	}
	f.err = "Liste indirilemedi: " + err.Error()
	f.mu.Unlock()
}

// adClient: adları güvenli DNS'ten çözerek bağlanır (sağlayıcının DNS'i ya da telefonda sistem DNS'i gerekmez).
var adClient = &http.Client{
	Timeout: 90 * time.Second,
	Transport: &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips := lookupIPs(host)
			if len(ips) == 0 {
				return nil, fmt.Errorf("%s çözülemedi", host)
			}
			var last error
			d := net.Dialer{Timeout: 8 * time.Second}
			for _, ip := range ips {
				c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, port))
				if err == nil {
					return c, nil
				}
				last = err
			}
			return nil, last
		},
		TLSHandshakeTimeout: 15 * time.Second,
	},
}

func downloadAdList(l *adLevel) ([]byte, error) {
	var last error
	for _, u := range l.urls {
		req, _ := http.NewRequest("GET", u, nil)
		req.Header.Set("User-Agent", "LocalDNS")
		resp, err := adClient.Do(req)
		if err != nil {
			last = err
			continue
		}
		// boyut biliniyorsa tampon baştan o kadar ayrılır (büyüdükçe kopyalanmasın)
		var buf bytes.Buffer
		if n := resp.ContentLength; n > 0 && n <= 40<<20 {
			buf.Grow(int(n) + 512)
		}
		_, err = buf.ReadFrom(io.LimitReader(resp.Body, 40<<20))
		b := buf.Bytes()
		resp.Body.Close()
		if resp.StatusCode != 200 {
			last = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}
		if err != nil {
			last = err
			continue
		}
		return b, nil
	}
	if last == nil {
		last = errors.New("adres yok")
	}
	return nil, last
}

// adRefresher: açıkken günde bir listelerin yaşına bakar, bir haftadan eskiyse yeniler.
func adRefresher(ctx context.Context) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if gameMode() { // oyun sırasında indirme yapılmaz; oyun modu kapanınca yapılır
				adPending.Store(true)
				continue
			}
			refreshLists()
		}
	}
}

// refreshLists: açık listelerin yaşına bakar, eskiyse yeniler
func refreshLists() {
	for _, f := range []*filter{adF, thrF} {
		if f.on.Load() {
			f.load(false)
		}
	}
}

type adStatus struct {
	On      bool     `json:"on"`
	Level   string   `json:"level"`
	Allow   []string `json:"allow"`
	State   string   `json:"state"`
	Err     string   `json:"err,omitempty"`
	Count   int      `json:"count"`
	Blocked int64    `json:"blocked"`
	Updated string   `json:"updated,omitempty"`
}

func (f *filter) snapshot() adStatus {
	f.mu.Lock()
	defer f.mu.Unlock()
	allowMu.Lock()
	allow := append([]string{}, adAllow...)
	allowMu.Unlock()
	s := adStatus{On: f.on.Load(), Level: f.level, Allow: allow, State: f.state, Err: f.err, Blocked: f.blocks.Load()}
	if b := f.list.Load(); b != nil {
		s.Count = b.len()
	}
	if !f.updated.IsZero() {
		s.Updated = f.updated.Format("2006-01-02")
	}
	return s
}

func adSnapshot() adStatus     { return adF.snapshot() }
func threatSnapshot() adStatus { return thrF.snapshot() }
