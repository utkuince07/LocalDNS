// DNS: DoH (1.1.1.1 / 1.0.0.1) üzerinden çözen, önbellekli, yalnızca 127.0.0.1'de dinleyen sunucu.
package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type upstream struct {
	Name, Host  string
	wins, fails atomic.Int64
	mu          sync.Mutex
	ms          float64
}

var upstreams = []*upstream{
	{Name: "Cloudflare 1.1.1.1", Host: "1.1.1.1"},
	{Name: "Cloudflare 1.0.0.1", Host: "1.0.0.1"}, // aynı servisin ikincil adresi
}

// IP ile bağlanıldığı için DoH sunucusunun adını çözmek gerekmez; sistem proxy'si kullanılmaz.
var dohClient = &http.Client{
	Timeout: 3 * time.Second,
	Transport: &http.Transport{
		Proxy:               nil,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     90 * time.Second,
		ForceAttemptHTTP2:   true,
	},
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
}

func logQuery(name, typ, src string, ms int64) {
	stats.mu.Lock()
	stats.recent = append([]recentItem{{time.Now().UnixMilli(), name, typ, src, ms}}, stats.recent...)
	if len(stats.recent) > 40 {
		stats.recent = stats.recent[:40]
	}
	stats.mu.Unlock()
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

func parseQuestion(b []byte) *question {
	if len(b) < 17 || binary.BigEndian.Uint16(b[4:]) != 1 {
		return nil
	}
	o := 12
	var labels []string
	for o < len(b) && b[o] != 0 {
		l := int(b[o])
		if l&0xc0 != 0 || o+1+l > len(b) {
			return nil
		}
		labels = append(labels, strings.ToLower(string(b[o+1:o+1+l])))
		o += l + 1
	}
	if o+5 > len(b) {
		return nil
	}
	t, c := binary.BigEndian.Uint16(b[o+1:]), binary.BigEndian.Uint16(b[o+3:])
	name := strings.Join(labels, ".")
	if name == "" {
		name = "."
	}
	return &question{name: name, qtype: t, end: o + 5, key: fmt.Sprintf("%s|%d|%d", name, t, c)}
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
	req, _ := http.NewRequestWithContext(ctx, "POST", "https://"+u.Host+"/dns-query", bytes.NewReader(query))
	req.Header.Set("content-type", "application/dns-message")
	req.Header.Set("accept", "application/dns-message")
	resp, err := dohClient.Do(req)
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
	ms := float64(time.Since(t0).Milliseconds())
	u.mu.Lock()
	if u.ms == 0 {
		u.ms = ms
	} else {
		u.ms = u.ms*0.8 + ms*0.2
	}
	u.mu.Unlock()
	return body, nil
}

// Hepsine aynı anda sor, ilk geçerli cevabı kullan.
func race(query []byte, key string) ([]byte, *upstream, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3500*time.Millisecond)
	defer cancel()
	type res struct {
		b []byte
		u *upstream
	}
	ch := make(chan res, len(upstreams))
	for _, u := range upstreams {
		go func(u *upstream) {
			b, err := doh(ctx, u, query)
			if err != nil {
				b = nil
			}
			ch <- res{b, u}
		}(u)
	}
	for range upstreams {
		r := <-ch
		if r.b != nil {
			cancel()
			r.u.wins.Add(1)
			cacheStore(key, r.b)
			return r.b, r.u, nil
		}
	}
	return nil, nil, errors.New("DoH sunucularına ulaşılamadı")
}

func resolve(query []byte) []byte {
	t0 := time.Now()
	q := parseQuestion(query)
	if q == nil {
		return servfail(query, nil)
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
		case c.err == nil:
			out = append([]byte(nil), c.body...)
			copy(out[0:2], id)
			src = c.u.Name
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
	if !overrideOn.Load() {
		return resolve(query)
	}
	q := parseQuestion(query)
	if q == nil || !isOverridden(q.name) {
		return resolve(query)
	}
	isA := q.qtype == 1
	out := make([]byte, 12, q.end+16)
	out = append(out, query[12:q.end]...)
	if isA {
		out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 30, 0, 4, 127, 0, 0, 1)
	}
	copy(out[0:2], query[0:2])
	out[2] = 0x80 | (query[2] & 0x79)
	out[3] = 0x80
	binary.BigEndian.PutUint16(out[4:], 1)
	if isA {
		binary.BigEndian.PutUint16(out[6:], 1)
	}
	stats.total.Add(1)
	logQuery(q.name, typeName(q.qtype), "yerel → tünel", 0)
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
