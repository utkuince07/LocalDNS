// Web modu: erişim engelli siteleri kendiliğinden bulur ve Discord modundaki gibi yerel tünelden geçirir.
//
// Her ad hem güvenli DNS'e (DoH) hem de internet sağlayıcısının DNS'ine sorulur. Sağlayıcı adı bulamazsa ya da
// güvenli DNS'ten tamamen farklı adresler (engel sayfası) verirse ad "engelli" sayılır: DNS 127.0.0.1 döndürür,
// tarayıcı 443 (ya da 80) ile yerel dinleyiciye gelir ve bağlantı bölünerek gerçek sunucuya iletilir.
// Böylece tarayıcının proxy ayarı kullanılmasa da çalışır; engelli olmayan adlara dokunulmaz.
package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	webOn    atomic.Bool
	ispBad   atomic.Int64 // sağlayıcı DNS'i cevap vermiyorsa bu zamana (unix) kadar sorma; her ad beklemesin
	ispMu    sync.RWMutex
	ispDNS   []string // sağlayıcının (ağ bağdaştırıcısının) DNS sunucuları
	blockMu  sync.Mutex
	blockMap = map[string]*blockVerdict{}
	httpPort = flag.Int("http", 80, "yerel 80 dinleyicisi (Web modu)")
)

type blockVerdict struct {
	done    chan struct{}
	blocked bool
	isp     []string // engelsiz adlar: sağlayıcının verdiği (doğrulanmış) adresler; CDN'lerde yakın sunucu
	exp     time.Time
}

func setISPDNS(list []string) {
	ispMu.Lock()
	ispDNS = list
	ispMu.Unlock()
	switchNet(netID(list)) // ağ değiştiyse o ağda öğrenilen yöntemlere geç
}

func getISPDNS() []string {
	ispMu.RLock()
	defer ispMu.RUnlock()
	return append([]string(nil), ispDNS...)
}

func resetWebBlock() {
	ispBad.Store(0)
	blockMu.Lock()
	blockMap = map[string]*blockVerdict{}
	blockMu.Unlock()
}

// Ad daha önce engelli bulundu mu? (yalnızca bakar, sormaz)
func webBlocked(n string) bool {
	blockMu.Lock()
	v := blockMap[n]
	blockMu.Unlock()
	if v == nil {
		return false
	}
	select {
	case <-v.done:
		return v.blocked
	default:
		return false
	}
}

// classify: ad engelli mi? Sonuç 10 dakika saklanır; aynı ad için aynı anda tek sorgu yapılır.
func classify(n string) bool {
	if n == "" || n == "." || !strings.Contains(n, ".") || isLocalName(n) {
		return false
	}
	blockMu.Lock()
	v := blockMap[n]
	if v != nil {
		select {
		case <-v.done:
			if time.Now().After(v.exp) {
				v = nil
			}
		default:
		}
	}
	if v != nil {
		blockMu.Unlock()
		<-v.done
		return v.blocked
	}
	v = &blockVerdict{done: make(chan struct{})}
	blockMap[n] = v
	blockMu.Unlock()

	v.blocked, v.isp = detectBlock(n)
	v.exp = time.Now().Add(10 * time.Minute)
	if !v.blocked && len(v.isp) > 0 {
		v.exp = time.Now().Add(3 * time.Minute) // CDN adresleri sık değişir
	}
	close(v.done)
	if v.blocked {
		applog("[i] Engelli site algılandı: %s → tünelden açılacak", n)
	}
	return v.blocked
}

// ispIPs: ad engelsiz bulunduysa sağlayıcının verdiği adresler (yalnızca bakar). Bunlar kullanılınca site,
// güvenli DNS'in uzaktaki sunucusu yerine sağlayıcının yakınındaki (CDN) sunucusundan açılır.
func ispIPs(n string) []string {
	blockMu.Lock()
	v := blockMap[n]
	blockMu.Unlock()
	if v == nil {
		return nil
	}
	select {
	case <-v.done:
		if v.blocked || time.Now().After(v.exp) {
			return nil
		}
		return v.isp
	default:
		return nil
	}
}

func isLocalName(n string) bool {
	for _, s := range []string{".local", ".lan", ".home", ".home.arpa", ".internal", ".localdomain", ".in-addr.arpa", ".ip6.arpa"} {
		if strings.HasSuffix(n, s) {
			return true
		}
	}
	return n == "localhost"
}

// detectBlock: ad engelli mi; engelsizse kullanılabilecek sağlayıcı adresleri de döner.
func detectBlock(n string) (bool, []string) {
	servers := getISPDNS()
	if len(servers) == 0 || time.Now().Unix() < ispBad.Load() {
		return false, nil
	}
	type res struct {
		ips []string
		ok  bool // cevap geldi (NXDOMAIN dahil)
	}
	ispc := make(chan res, 1)
	go func() {
		ips, ok := plainLookup(servers, n)
		ispc <- res{ips, ok}
	}()
	safe := lookupIPs(n)
	isp := <-ispc
	if !isp.ok {
		ispBad.Store(time.Now().Add(time.Minute).Unix())
		return false, nil
	}
	if len(safe) == 0 {
		return false, nil
	}
	if !blockedBy(safe, isp.ips, isp.ok) {
		return false, isp.ips
	}
	// Adresler tamamen farklı: ya engel (sağlayıcı engel sayfasına yönlendiriyor) ya da CDN (güvenli DNS uzaktaki,
	// sağlayıcı yakındaki sunucuyu vermiş). Sağlayıcının adresi bu site için geçerli bir sertifika sunuyorsa engel
	// değildir; engel sayfası bu sitenin sertifikasını gösteremez, SNI'ya bakan DPI da bağlantıyı keser.
	if len(isp.ips) > 0 && tlsCheck(isp.ips[0], n) {
		return false, isp.ips
	}
	noteBlockPage(n, isp.ips)
	return true, nil
}

// tlsCheck: adresteki sunucu bu ad için geçerli bir TLS sertifikası sunuyor mu (kısa süre içinde)
var tlsCheck = func(ip, name string) bool {
	d := &net.Dialer{Timeout: 1200 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, "443"))
	if err != nil {
		return false
	}
	defer c.Close()
	tc := tls.Client(c, &tls.Config{ServerName: name, MinVersion: tls.VersionTLS12})
	return tc.HandshakeContext(ctx) == nil
}

// blockedBy: güvenli DNS adres verdi, sağlayıcı ise hiç adres vermedi ya da tamamen farklı adresler verdi.
// Sağlayıcıya ulaşılamadıysa (ok=false) engel sayılmaz.
func blockedBy(safe, isp []string, ok bool) bool {
	if len(safe) == 0 || !ok {
		return false
	}
	if len(isp) == 0 {
		return true
	}
	same := map[string]bool{}
	for _, ip := range safe {
		same[ip] = true
	}
	for _, ip := range isp {
		if same[ip] {
			return false
		}
		// Aynı /24 ağındaki adresler (CDN'ler farklı sunucu verebilir) engel sayılmaz
		for s := range same {
			if i := strings.LastIndexByte(ip, '.'); i > 0 && strings.HasPrefix(s, ip[:i+1]) {
				return false
			}
		}
	}
	return true
}

// plainLookup: sağlayıcının DNS'ine şifresiz A sorgusu (UDP). ok=false: hiçbir sunucu cevap vermedi.
func plainLookup(servers []string, n string) ([]string, bool) {
	q := buildQuery(n)
	for _, s := range servers {
		addr := s
		if _, _, err := net.SplitHostPort(s); err != nil {
			addr = net.JoinHostPort(s, "53")
		}
		c, err := net.DialTimeout("udp", addr, time.Second)
		if err != nil {
			continue
		}
		_ = c.SetDeadline(time.Now().Add(1500 * time.Millisecond))
		if _, err = c.Write(q); err != nil {
			c.Close()
			continue
		}
		b := make([]byte, 1500)
		k, err := c.Read(b)
		c.Close()
		if err != nil || k < 12 || b[0] != q[0] || b[1] != q[1] {
			continue
		}
		rcode := b[3] & 0x0f
		if rcode != 0 && rcode != 3 { // SERVFAIL/REFUSED: bilgi yok
			continue
		}
		return parseA(b[:k]), true
	}
	return nil, false
}

// ---------- Yerel 80 dinleyicisi (Web modu: engelli sitelerin http:// adresleri) ----------
var (
	httpMu sync.Mutex
	httpLn net.Listener
)

func startHTTP80() bool {
	httpMu.Lock()
	defer httpMu.Unlock()
	if httpLn != nil {
		return true
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *httpPort))
	if err != nil {
		applog("[!] %v. Engelli sitelerin http:// adresleri açılmayabilir (https:// çalışır).", portErr("HTTP", *httpPort, err))
		return false
	}
	httpLn = ln
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handleHTTP80(c)
		}
	}()
	return true
}

func stopHTTP80() {
	httpMu.Lock()
	defer httpMu.Unlock()
	if httpLn != nil {
		httpLn.Close()
		httpLn = nil
	}
}

func handleHTTP80(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(15 * time.Second))
	br := bufio.NewReader(c)
	req, err := http.ReadRequest(br)
	if err != nil {
		c.Close()
		return
	}
	host := strings.ToLower(req.Host)
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if !isOverridden(host) { // yalnızca yönlendirilen adlar
		c.Close()
		return
	}
	forwardHTTP(c, br, req)
}

// blockedNames: şimdiye kadar engelli bulunan adlar (arayüz için, en fazla 50)
func blockedNames() []string {
	blockMu.Lock()
	defer blockMu.Unlock()
	out := []string{}
	for n, v := range blockMap {
		select {
		case <-v.done:
			if v.blocked && len(out) < 50 {
				out = append(out, n)
			}
		default:
		}
	}
	sort.Strings(out)
	return out
}
