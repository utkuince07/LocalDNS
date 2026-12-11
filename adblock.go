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

func adLevelByID(id string) *adLevel {
	for i := range adLevels {
		if adLevels[i].id == id {
			return &adLevels[i]
		}
	}
	return nil
}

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
func parseBlocklist(data []byte) *blocklist {
	var names []string
	for _, l := range bytes.Split(data, []byte("\n")) {
		l = bytes.TrimSpace(l)
		if len(l) == 0 || l[0] == '#' || l[0] == '!' {
			continue
		}
		// hosts biçimi de olabilir: "0.0.0.0 ad"
		if f := bytes.Fields(l); len(f) == 2 && net.ParseIP(string(f[0])) != nil {
			l = f[1]
		}
		n := strings.Trim(strings.ToLower(string(l)), ".")
		if validDomain(n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	b := &blocklist{offs: make([]uint32, 0, len(names))}
	size := 0
	for _, n := range names {
		size += len(n)
	}
	b.blob = make([]byte, 0, size)
	prev := ""
	for _, n := range names {
		if n == prev {
			continue
		}
		prev = n
		b.offs = append(b.offs, uint32(len(b.blob)))
		b.blob = append(b.blob, n...)
	}
	return b
}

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
var (
	adList    atomic.Pointer[blocklist]
	adOn      atomic.Bool
	adBlocks  atomic.Int64 // engellenen sorgu sayısı (bu oturum)
	adMu      sync.Mutex
	adAllow   []string // kullanıcının izin verdiği adlar (alt adlarıyla)
	adLevelID = "normal"
	adState   string // "" | indiriliyor | hazır | hata
	adErr     string
	adUpdated time.Time // listenin indirildiği zaman
	adLoading bool
)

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

// adBlocked: ad (ya da üst adlarından biri) listede mi?
func adBlocked(n string) bool {
	if !adOn.Load() {
		return false
	}
	b := adList.Load()
	if b == nil || b.len() == 0 {
		return false
	}
	n = strings.TrimSuffix(strings.ToLower(n), ".")
	if suffixMatch(n, discordDomains) || suffixMatch(n, adNever) {
		return false
	}
	adMu.Lock()
	allow := adAllow
	adMu.Unlock()
	if suffixMatch(n, allow) {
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

func adFile(level string) string { return filepath.Join(dataDir, "reklam-"+level+".txt") }

// setAdblock: ayarları uygular; açıksa listeyi diskten yükler, yoksa ya da eskiyse indirir (arka planda).
func setAdblock(on bool, level string, allow []string) {
	if adLevelByID(level) == nil {
		level = "normal"
	}
	adMu.Lock()
	changed := level != adLevelID
	adLevelID, adAllow = level, normalizeAllow(allow)
	adMu.Unlock()
	if changed {
		adList.Store(nil)
	}
	adOn.Store(on)
	if on {
		go loadAdList(false)
	}
}

const adMaxAge = 7 * 24 * time.Hour

// loadAdList: diskteki listeyi yükler; yoksa, eskiyse ya da force ile indirir.
func loadAdList(force bool) {
	adMu.Lock()
	if adLoading {
		adMu.Unlock()
		return
	}
	adLoading = true
	level := adLevelID
	adMu.Unlock()
	defer func() { adMu.Lock(); adLoading = false; adMu.Unlock() }()

	f := adFile(level)
	st, statErr := os.Stat(f)
	if adList.Load() == nil && statErr == nil {
		if data, err := os.ReadFile(f); err == nil {
			if b := parseBlocklist(data); b.len() > 1000 {
				adList.Store(b)
				adMu.Lock()
				adState, adErr, adUpdated = "hazır", "", st.ModTime()
				adMu.Unlock()
				applog("[OK] Reklam engelleyici: %d adres (%s liste).", b.len(), adLevelByID(level).name)
			}
		}
	}
	if !force && statErr == nil && time.Since(st.ModTime()) < adMaxAge && adList.Load() != nil {
		return
	}
	adMu.Lock()
	if adList.Load() == nil {
		adState = "indiriliyor"
	}
	adMu.Unlock()
	data, err := downloadAdList(adLevelByID(level))
	if err == nil {
		b := parseBlocklist(data)
		if b.len() < 1000 {
			err = errors.New("liste bozuk ya da boş geldi")
		} else {
			_ = os.WriteFile(f+".tmp", data, 0o644)
			_ = os.Rename(f+".tmp", f)
			adMu.Lock()
			same := adLevelID == level
			if same {
				adState, adErr, adUpdated = "hazır", "", time.Now()
			}
			adMu.Unlock()
			if same {
				adList.Store(b)
				applog("[OK] Reklam engel listesi indirildi: %d adres (%s).", b.len(), adLevelByID(level).name)
			}
			return
		}
	}
	applog("[!] Reklam engel listesi indirilemedi: %v", err)
	adMu.Lock()
	if adList.Load() == nil {
		adState = "hata"
	}
	adErr = "Liste indirilemedi: " + err.Error()
	adMu.Unlock()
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
		b, err := io.ReadAll(io.LimitReader(resp.Body, 40<<20))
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

// adRefresher: açıkken günde bir listenin yaşına bakar, bir haftadan eskiyse yeniler.
func adRefresher(ctx context.Context) {
	t := time.NewTicker(24 * time.Hour)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if adOn.Load() {
				loadAdList(false)
			}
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

func adSnapshot() adStatus {
	adMu.Lock()
	defer adMu.Unlock()
	s := adStatus{On: adOn.Load(), Level: adLevelID, Allow: append([]string{}, adAllow...), State: adState, Err: adErr,
		Blocked: adBlocks.Load()}
	if b := adList.Load(); b != nil {
		s.Count = b.len()
	}
	if !adUpdated.IsZero() {
		s.Updated = adUpdated.Format("2006-01-02")
	}
	return s
}
