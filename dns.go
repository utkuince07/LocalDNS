// DNS: kullanıcının seçtiği DoH sunucularına (varsayılan Cloudflare) aynı anda soran, önbellekli, yalnızca
// 127.0.0.1'de dinleyen sunucu.
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type upstream struct {
	Name, URL   string
	Group       string // sağlayıcı adı (durum satırında tek satır)
	Kind        string // "DoH" ya da "DoT"
	Tier        int    // yedek yol katı (dnsfallback.go)
	client      *http.Client
	dot         *dotClient
	wins, fails atomic.Int64
	mu          sync.Mutex
	ms          float64
}

// Seçilebilir DoH sağlayıcıları. IP adresiyle bağlanılır: sunucunun adını çözmek gerekmez ve TLS'te ad (SNI)
// açıkta gönderilmez, filtre hangi DNS'in kullanıldığını addan anlayamaz. Sertifika yine de sağlayıcının
// adına (ya da IP'sine) göre doğrulanır.
type dnsProvider struct {
	ID, Name, TLSName string
	IPs               []string
	IP6               []string // yedek yol: IPv4 adresleri engellenirse
}

var dnsProviders = []dnsProvider{
	{"cloudflare", "Cloudflare", "cloudflare-dns.com", []string{"1.1.1.1", "1.0.0.1"}, []string{"2606:4700:4700::1111"}},
	{"google", "Google", "dns.google", []string{"8.8.8.8", "8.8.4.4"}, []string{"2001:4860:4860::8888"}},
	{"quad9", "Quad9", "dns.quad9.net", []string{"9.9.9.9", "149.112.112.112"}, []string{"2620:fe::fe"}},
	{"adguard", "AdGuard", "dns.adguard-dns.com", []string{"94.140.14.14", "94.140.15.15"}, []string{"2a10:50c0::ad1:ff"}},
}

const defaultDNS = "cloudflare"

func providerByID(id string) *dnsProvider {
	for i := range dnsProviders {
		if dnsProviders[i].ID == id {
			return &dnsProviders[i]
		}
	}
	return nil
}

func newTransport(tc *tls.Config) *http.Transport {
	return &http.Transport{
		Proxy:           nil, // sistem proxy'si kullanılmaz
		TLSClientConfig: tc,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialNet(ctx, network, addr, 5*time.Second)
		},
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   true,
	}
}

// dohRoots: güvenilen kök sertifikalar (nil = sistemin; testte değiştirilir)
var dohRoots *x509.CertPool

// ipClient: IP'ye bağlanır (SNI gönderilmez), sertifikayı sağlayıcı adına ya da IP'ye göre doğrular.
func ipClient(name, ip string) *http.Client {
	tc := verifyByName(name, ip)
	return &http.Client{Timeout: 3 * time.Second, Transport: newTransport(tc)}
}

// cleanDoHURL: kullanıcının yazdığı özel DoH adresi (yalnızca https)
func cleanDoHURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(s) > 300 {
		return "", errors.New("Özel DNS adresi https:// ile başlamalı (ör. https://dns.ornek.com/dns-query)")
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = "/dns-query"
	}
	u.RawQuery, u.Fragment = "", ""
	return u.String(), nil
}

var (
	upsMu     sync.RWMutex
	upstreams []*upstream
	dnsIDs    []string
	dnsCustom string
)

// setDNSServers: seçili sağlayıcılar ve isteğe bağlı özel adres. Hiçbiri seçilmezse Cloudflare kullanılır.
func setDNSServers(ids []string, custom string) ([]string, string, error) {
	cu, err := cleanDoHURL(custom)
	if err != nil {
		return nil, "", err
	}
	var got []string
	seen := map[string]bool{}
	for _, id := range ids {
		if providerByID(id) == nil || seen[id] {
			continue
		}
		seen[id] = true
		got = append(got, id)
	}
	if len(got) == 0 && cu == "" {
		return setDNSServers([]string{defaultDNS}, "")
	}
	list := buildTiers(got, cu)
	curTier.Store(0)
	upsMu.Lock()
	upstreams, dnsIDs, dnsCustom = list, got, cu
	upsMu.Unlock()
	flushCache()
	return got, cu, nil
}

// customUpstream: kullanıcının yazdığı DoH adresi (adı sistemin DNS'iyle çözülür, sertifika adla doğrulanır)
func customUpstream(cu string) *upstream {
	u, _ := url.Parse(cu)
	return &upstream{Name: "Özel (" + u.Host + ")", Group: u.Host, URL: cu, Kind: "DoH",
		client: &http.Client{Timeout: 3 * time.Second, Transport: newTransport(&tls.Config{MinVersion: tls.VersionTLS12})}}
}

func getUpstreams() []*upstream {
	upsMu.RLock()
	defer upsMu.RUnlock()
	return upstreams
}

// dnsLabel: kayıtlarda görünen kısa ad, ör. "Cloudflare + Google"
func dnsLabel() string {
	upsMu.RLock()
	defer upsMu.RUnlock()
	var n []string
	for _, id := range dnsIDs {
		n = append(n, providerByID(id).Name)
	}
	if dnsCustom != "" {
		u, _ := url.Parse(dnsCustom)
		n = append(n, u.Host)
	}
	return strings.Join(n, " + ")
}

func dnsSelection() (ids []string, custom string) {
	upsMu.RLock()
	defer upsMu.RUnlock()
	return append([]string(nil), dnsIDs...), dnsCustom
}

func init() { setDNSServers([]string{defaultDNS}, "") }

// dnsStatus: arayüz için sağlayıcı listesi, seçim ve her sunucunun ortalama yanıt süresi
func dnsStatus() map[string]any {
	ids, cu := dnsSelection()
	var provs []map[string]string
	for _, p := range dnsProviders {
		provs = append(provs, map[string]string{"id": p.ID, "name": p.Name, "ips": strings.Join(p.IPs, ", ")})
	}
	// Sağlayıcı başına: en hızlı adresin süresi; hiçbir adresi cevap vermediyse "ulaşılamıyor"
	var ups []map[string]any
	idx := map[string]int{}
	for _, u := range getUpstreams() {
		if u.Tier > 0 && u.wins.Load() == 0 {
			continue // yedek yollar yalnızca kullanıldıysa listelenir
		}
		u.mu.Lock()
		ms := int64(u.ms)
		u.mu.Unlock()
		i, ok := idx[u.Group]
		if !ok {
			i = len(ups)
			idx[u.Group] = i
			ups = append(ups, map[string]any{"name": u.Group, "ms": int64(0), "fails": int64(0), "wins": int64(0)})
		}
		g := ups[i]
		if ms > 0 && (g["ms"].(int64) == 0 || ms < g["ms"].(int64)) {
			g["ms"] = ms
		}
		g["fails"] = g["fails"].(int64) + u.fails.Load()
		g["wins"] = g["wins"].(int64) + u.wins.Load()
	}
	return map[string]any{"providers": provs, "selected": ids, "custom": cu, "upstreams": ups, "path": dnsPath()}
}

var dnsTypes = map[uint16]string{1: "A", 2: "NS", 5: "CNAME", 6: "SOA", 12: "PTR", 15: "MX", 16: "TXT", 28: "AAAA", 33: "SRV", 65: "HTTPS"}

func typeName(t uint16) string {
	if n, ok := dnsTypes[t]; ok {
		return n
	}
	return fmt.Sprint(t)
}

// ---------- İstatistik ----------
type recentItem struct {
	T    int64  `json:"t"`
	Name string `json:"name"`
	Type string `json:"type"`
	Src  string `json:"src"`
	Ms   int64  `json:"ms"`
}

var stats struct {
	total, hits, stale, errors, tunnels, failures, sumMs atomic.Int64
	mu                                                   sync.Mutex
	recent                                               []recentItem
	seenDNS                                              map[string]bool   // sorulan adlar (site testi için)
	seenTun                                              map[string]string // ad -> son tünel sonucu
}

func logQuery(name, typ, src string, ms int64) {
	stats.mu.Lock()
	// En yeni başta; 40 kayıt yerinde kaydırılır (her sorguda yeni dizi ayrılmaz)
	if len(stats.recent) < 40 {
		stats.recent = append(stats.recent, recentItem{})
	}
	copy(stats.recent[1:], stats.recent[:len(stats.recent)-1])
	stats.recent[0] = recentItem{time.Now().UnixMilli(), name, typ, src, ms}
	if typ == "TÜNEL" {
		if h, _, err := net.SplitHostPort(name); err == nil {
			if stats.seenTun == nil || len(stats.seenTun) > 4000 {
				stats.seenTun = map[string]string{}
			}
			stats.seenTun[h] = src
		}
	} else if typ != "HTTP" {
		if stats.seenDNS == nil || len(stats.seenDNS) > 4000 {
			stats.seenDNS = map[string]bool{}
		}
		stats.seenDNS[name] = true
	}
	stats.mu.Unlock()
}

// seenHost: bu ad (ya da www. hali) için DNS sorusu geldi mi, son tünel sonucu ne?
func seenHost(host string) (dns bool, tunnel string) {
	stats.mu.Lock()
	defer stats.mu.Unlock()
	for _, n := range []string{host, "www." + host} {
		if stats.seenDNS[n] {
			dns = true
		}
		if t, ok := stats.seenTun[n]; ok && tunnel == "" {
			tunnel = t
		}
	}
	return
}

// ---------- DNS paket yardımcıları ----------
func skipName(b []byte, o int) int {
	for {
		if o >= len(b) {
			return -1
		}
		l := int(b[o])
		if l == 0 {
			return o + 1
		}
		if l&0xc0 == 0xc0 {
			return o + 2
		}
		o += l + 1
	}
}

type question struct {
	name  string
	qtype uint16
	end   int
	key   string
}

// parseQuestion: sorunun adı (küçük harf), türü ve önbellek anahtarı. Her sorguda çalışır: ad tek bir yığın
// tamponunda kurulur, anahtar ("ad|tür|sınıf") tek seferde ayrılır ve ad onun başından alınır (2 ayırma).
func parseQuestion(b []byte) *question {
	if len(b) < 17 || binary.BigEndian.Uint16(b[4:]) != 1 {
		return nil
	}
	var arr [300]byte
	buf := arr[:0]
	o := 12
	for o < len(b) && b[o] != 0 {
		l := int(b[o])
		if l&0xc0 != 0 || o+1+l > len(b) || len(buf)+l+1 > 255 {
			return nil
		}
		if len(buf) > 0 {
			buf = append(buf, '.')
		}
		for _, c := range b[o+1 : o+1+l] {
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			buf = append(buf, c)
		}
		o += l + 1
	}
	if o+5 > len(b) {
		return nil
	}
	t, c := binary.BigEndian.Uint16(b[o+1:]), binary.BigEndian.Uint16(b[o+3:])
	if len(buf) == 0 {
		buf = append(buf, '.')
	}
	n := len(buf)
	buf = append(buf, '|')
	buf = strconv.AppendUint(buf, uint64(t), 10)
	buf = append(buf, '|')
	buf = strconv.AppendUint(buf, uint64(c), 10)
	key := string(buf)
	return &question{name: key[:n], qtype: t, end: o + 5, key: key}
}

func ttlOffsets(b []byte) []int {
	var offs []int
	o := 12
	for i := binary.BigEndian.Uint16(b[4:]); i > 0; i-- {
		if o = skipName(b, o); o < 0 {
			return offs
		}
		o += 4
	}
	n := int(binary.BigEndian.Uint16(b[6:])) + int(binary.BigEndian.Uint16(b[8:])) + int(binary.BigEndian.Uint16(b[10:]))
	for i := 0; i < n; i++ {
		if o = skipName(b, o); o < 0 || o+10 > len(b) {
			break
		}
		if binary.BigEndian.Uint16(b[o:]) != 41 { // OPT hariç
			offs = append(offs, o+4)
		}
		o += 10 + int(binary.BigEndian.Uint16(b[o+8:]))
	}
	return offs
}

func servfail(query []byte, q *question) []byte {
	b := make([]byte, 12)
	if q != nil {
		b = append(b, query[12:q.end]...)
		binary.BigEndian.PutUint16(b[4:], 1)
	}
	copy(b[0:2], query[0:2])
	b[2] = 0x80 | (query[2] & 1)
	b[3] = 0x82
	return b
}

func truncateResp(b []byte) []byte {
	t := append([]byte(nil), b[:12]...)
	t[2] |= 0x02
	for i := 4; i < 12; i++ {
		t[i] = 0
	}
	return t
}

// ---------- Önbellek ----------
type cacheEntry struct {
	buf  []byte
	offs []int
	ttls []uint32
	t    time.Time
	exp  time.Time
}

var (
	cacheMu  sync.Mutex
	cache    = map[string]*cacheEntry{}
	inflight = map[string]*call{}
)

type call struct {
	done chan struct{}
	body []byte
	u    *upstream
	err  error
}

func cacheStore(key string, buf []byte) {
	rcode := buf[3] & 15
	if rcode != 0 && rcode != 3 { // yalnızca NOERROR ve NXDOMAIN
		return
	}
	offs := ttlOffsets(buf)
	ttls := make([]uint32, len(offs))
	minT := uint32(60)
	for i, o := range offs {
		ttls[i] = binary.BigEndian.Uint32(buf[o:])
		if i == 0 || ttls[i] < minT {
			minT = ttls[i]
		}
	}
	ttl := min(max(minT, 30), 3600)
	now := time.Now()
	cacheMu.Lock()
	if len(cache) > 20000 {
		for k := range cache { // basit taşma koruması
			delete(cache, k)
			if len(cache) < 15000 {
				break
			}
		}
	}
	cache[key] = &cacheEntry{buf: buf, offs: offs, ttls: ttls, t: now, exp: now.Add(time.Duration(ttl) * time.Second)}
	cacheMu.Unlock()
}

func fromCache(e *cacheEntry, id []byte, stale bool) []byte {
	out := append([]byte(nil), e.buf...)
	age := uint32(time.Since(e.t).Seconds())
	for i, o := range e.offs {
		v := uint32(30)
		if !stale {
			v = 1
			if e.ttls[i] > age+1 {
				v = e.ttls[i] - age
			}
		}
		binary.BigEndian.PutUint32(out[o:], v)
	}
	copy(out[0:2], id)
	return out
}

func flushCache() {
	cacheMu.Lock()
	cache = map[string]*cacheEntry{}
	cacheMu.Unlock()
}

func cacheSize() int {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	return len(cache)
}

// ---------- DoH ----------
func doh(ctx context.Context, u *upstream, query []byte) ([]byte, error) {
	t0 := time.Now()
	req, err := http.NewRequestWithContext(ctx, "POST", u.URL, bytes.NewReader(query))
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/dns-message")
	req.Header.Set("accept", "application/dns-message")
	resp, err := u.client.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			u.fails.Add(1)
		}
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65535))
	if err != nil || resp.StatusCode != 200 || len(body) < 12 {
		u.fails.Add(1)
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	u.note(float64(time.Since(t0).Milliseconds()))
	return body, nil
}

func resolve(query []byte) []byte { return resolveQ(query, parseQuestion(query)) }

// resolveQ: soru önceden ayrıştırıldıysa yeniden ayrıştırılmaz (q nil olabilir: bozuk soru)
func resolveQ(query []byte, q *question) []byte {
	t0 := time.Now()
	if q == nil {
		return servfail(query, nil)
	}
	if f := listedBy(q.name); f != nil {
		f.blocks.Add(1)
		stats.total.Add(1)
		logQuery(q.name, typeName(q.qtype), f.src, 0)
		noteBlocked(f, q.name)
		noteRecentBlock(q.name, f == thrF)
		return adAnswer(query, q)
	}
	if isDirect(q.name) && q.name != "discord.media" {
		noteVoiceHost(q.name) // ses sunucusunun adı: gecikmesi ölçülebilsin
	}
	id := query[0:2]
	var out []byte
	var src string
	cacheMu.Lock()
	e := cache[q.key]
	cacheMu.Unlock()
	if e != nil && e.exp.After(t0) {
		out, src = fromCache(e, id, false), "cache"
		stats.hits.Add(1)
	} else {
		cacheMu.Lock()
		c := inflight[q.key]
		if c == nil {
			c = &call{done: make(chan struct{})}
			inflight[q.key] = c
			cacheMu.Unlock()
			go func() {
				c.body, c.u, c.err = race(query, q.key)
				cacheMu.Lock()
				delete(inflight, q.key)
				cacheMu.Unlock()
				close(c.done)
			}()
		} else {
			cacheMu.Unlock()
		}
		<-c.done
		switch {
		case c.err == nil && c.u == nil && e != nil:
			// Son çare (sağlayıcının DNS'i): eski ama şifreli yoldan gelmiş kayıt, engel sayfası olabilecek
			// sağlayıcı cevabından iyidir
			out, src = fromCache(e, id, true), "stale"
			stats.stale.Add(1)
		case c.err == nil:
			out = append([]byte(nil), c.body...)
			copy(out[0:2], id)
			src = "sağlayıcı DNS'i"
			if c.u != nil {
				src = c.u.Name
			}
		case e != nil: // internet yoksa eski kaydı kullan
			out, src = fromCache(e, id, true), "stale"
			stats.stale.Add(1)
		default:
			out, src = servfail(query, q), "error"
			stats.errors.Add(1)
		}
	}
	ms := time.Since(t0).Milliseconds()
	stats.total.Add(1)
	stats.sumMs.Add(ms)
	logQuery(q.name, typeName(q.qtype), src, ms)
	return out
}

// Yönlendirilen adlar için yerel cevap: A -> 127.0.0.1, diğer tipler -> kayıt yok (gerçek IP sızmasın)
func answer(query []byte) []byte {
	q := parseQuestion(query)
	if n, _ := checkName.Load().(string); n != "" { // DNS yönlendirmesinin öz-denetimi
		if q != nil && q.name == n {
			checkHits.Add(1)
			return localAnswer(query, q, 2)
		}
	}
	if !overrideOn.Load() {
		return resolveQ(query, q)
	}
	if q != nil && adBlocked(q.name) { // reklam ya da zararlı site adresi: engel cevabı (tünele de alınmaz)
		return resolveQ(query, q)
	}
	if q != nil && webOn.Load() && (q.qtype == 1 || q.qtype == 28 || q.qtype == 65) {
		classify(q.name) // Web modu: engelli mi? (sağlayıcı DNS'i ile karşılaştırılır)
	}
	if q == nil || !isOverridden(q.name) {
		if q != nil && webOn.Load() {
			if out := ispAnswer(query, q); out != nil {
				return out
			}
		}
		return resolveQ(query, q)
	}
	stats.total.Add(1)
	logQuery(q.name, typeName(q.qtype), "yerel → tünel", 0)
	return localAnswer(query, q, 1)
}

// ispAnswer: engelsiz bulunan ad için sağlayıcının verdiği (doğrulanmış) adreslerle cevap. Video ve büyük siteler
// CDN'lerden gelir; güvenli DNS'in verdiği adres çoğu zaman yurt dışındaki bir sunucudur, sağlayıcınınki ise
// yakındaki. A sorusu bu adreslerle, AAAA boş cevaplanır (uygulama yakındaki IPv4 sunucusuna gitsin). Diğer
// türler ve sağlayıcı adresi olmayan adlar güvenli DNS'e gider.
func ispAnswer(query []byte, q *question) []byte {
	if q.qtype != 1 && q.qtype != 28 {
		return nil
	}
	ips := ispIPs(q.name)
	if len(ips) == 0 {
		return nil
	}
	stats.total.Add(1)
	logQuery(q.name, typeName(q.qtype), tr("sağlayıcı (yakın sunucu)", "ISP (nearby server)"), 0)
	return ipAnswer(query, q, ips, 60)
}

// ipAnswer: A sorusuna verilen IPv4 adresleriyle, diğer türlere boş cevap
func ipAnswer(query []byte, q *question, ips []string, ttl uint32) []byte {
	out := make([]byte, 12, q.end+16*len(ips))
	out = append(out, query[12:q.end]...)
	n := 0
	if q.qtype == 1 {
		for _, s := range ips {
			ip := net.ParseIP(s).To4()
			if ip == nil {
				continue
			}
			out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, byte(ttl>>24), byte(ttl>>16), byte(ttl>>8), byte(ttl), 0, 4)
			out = append(out, ip...)
			n++
		}
	}
	copy(out[0:2], query[0:2])
	out[2] = 0x80 | (query[2] & 0x79)
	out[3] = 0x80
	binary.BigEndian.PutUint16(out[4:], 1)
	binary.BigEndian.PutUint16(out[6:], uint16(n))
	return out
}

// localAnswer: A sorusuna 127.0.0.<last> ile, diğer türlere boş cevapla döner.
func localAnswer(query []byte, q *question, last byte) []byte {
	isA := q.qtype == 1
	out := make([]byte, 12, q.end+16)
	out = append(out, query[12:q.end]...)
	if isA {
		out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 30, 0, 4, 127, 0, 0, last)
	}
	copy(out[0:2], query[0:2])
	out[2] = 0x80 | (query[2] & 0x79)
	out[3] = 0x80
	binary.BigEndian.PutUint16(out[4:], 1)
	if isA {
		binary.BigEndian.PutUint16(out[6:], 1)
	}
	return out
}

// ---------- DNS sunucusu (UDP + TCP, yalnızca 127.0.0.1) ----------
var (
	dnsMu  sync.Mutex
	dnsUDP net.PacketConn
	dnsTCP net.Listener
)

func startDNS() error {
	dnsMu.Lock()
	defer dnsMu.Unlock()
	if dnsUDP != nil {
		return nil
	}
	addr := fmt.Sprintf("127.0.0.1:%d", *dnsPort)
	u, err := net.ListenPacket("udp4", addr)
	if err != nil {
		return portErr("DNS", *dnsPort, err)
	}
	t, err := net.Listen("tcp4", addr)
	if err != nil {
		u.Close()
		return portErr("DNS", *dnsPort, err)
	}
	dnsUDP, dnsTCP = u, t
	go func() {
		buf := make([]byte, 4096)
		for {
			n, raddr, err := u.ReadFrom(buf)
			if err != nil {
				return
			}
			if n < 12 {
				continue
			}
			msg := append([]byte(nil), buf[:n]...)
			go func() {
				out := answer(msg)
				if len(out) > 1232 {
					out = truncateResp(out)
				}
				_, _ = u.WriteTo(out, raddr)
			}()
		}
	}()
	go func() {
		for {
			c, err := t.Accept()
			if err != nil {
				return
			}
			go dnsTCPConn(c)
		}
	}()
	applog("[OK] DNS sunucusu %s (UDP+TCP)", addr)
	return nil
}

func dnsTCPConn(c net.Conn) {
	defer c.Close()
	for {
		_ = c.SetDeadline(time.Now().Add(10 * time.Second))
		var l [2]byte
		if _, err := io.ReadFull(c, l[:]); err != nil {
			return
		}
		msg := make([]byte, binary.BigEndian.Uint16(l[:]))
		if _, err := io.ReadFull(c, msg); err != nil {
			return
		}
		if len(msg) < 12 {
			continue
		}
		out := answer(msg)
		h := []byte{byte(len(out) >> 8), byte(len(out))}
		if _, err := c.Write(append(h, out...)); err != nil {
			return
		}
	}
}

func stopDNS() {
	dnsMu.Lock()
	defer dnsMu.Unlock()
	if dnsUDP != nil {
		dnsUDP.Close()
		dnsUDP = nil
	}
	if dnsTCP != nil {
		dnsTCP.Close()
		dnsTCP = nil
	}
}

func portErr(what string, port int, err error) error {
	s := err.Error()
	switch {
	case strings.Contains(s, "address already in use") || strings.Contains(s, "Only one usage"):
		s = "portu başka bir program kullanıyor"
	case strings.Contains(s, "permission denied") || strings.Contains(s, "access permissions"):
		s = "izin yok"
	}
	return fmt.Errorf("%s (%d. port) açılamadı: %s", what, port, s)
}

// DoH sunucularına ulaşılabiliyor mu?
func probe() bool {
	q := buildQuery("example.com")
	r := resolve(q)
	return r[3]&15 == 0
}
