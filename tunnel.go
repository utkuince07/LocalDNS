// DPI aşma: TLS ClientHello'yu SNI'nın ortasından bölerek gönderen tüneller.
//   - CONNECT proxy (127.0.0.1:8153): Web modunda tarayıcı PAC dosyası sayesinde yalnızca seçili adresler için kullanır.
//   - Yerel 443 dinleyicisi: Discord / Oyun modunda DNS seçili adlara 127.0.0.1 döndürür; dinleyici SNI'dan
//     gerçek adı okur, gerçek IP'yi DoH ile bulur ve ClientHello'yu parçalayarak iletir. TLS çözülmez.
package main

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// ---------- Alan adı listeleri ----------
var discordDomains = []string{"discord.com", "discord.gg", "discord.media", "discordapp.com", "discordapp.net", "discordcdn.com",
	"discord.gift", "discord.new", "discordstatus.com", "discordsays.com", "dis.gd"}

// Ses sunucuları: güvenli DNS (DoH) ile GERÇEK adresleri döndürülür, tünele alınmaz.
// Discord uygulamasının ses motoru UDP ses paketlerini bu adlara gönderir; 127.0.0.1
// döndürülürse ses "RTC Bağlanıyor"da kalır (tarayıcı WebRTC ile etkilenmez).
var directDomains = []string{"discord.media"}

func isDirect(n string) bool {
	for _, d := range directDomains {
		if n == d || strings.HasSuffix(n, "."+d) {
			return true
		}
	}
	return false
}

var (
	domMu       sync.RWMutex
	userDomains []string
	activeMode  = "discord"
	activeList  = append([]string(nil), discordDomains...)
	overrideOn  atomic.Bool // 443 dinleyicisi açıkken DNS yönlendirmesi yapılır
)

func domainsFor(m string) []string {
	domMu.RLock()
	defer domMu.RUnlock()
	switch m {
	case "discord":
		return append([]string(nil), discordDomains...)
	case "oyun":
		return append([]string(nil), userDomains...)
	}
	return append(append([]string(nil), discordDomains...), userDomains...)
}

func setActive(m string) {
	l := domainsFor(m)
	domMu.Lock()
	activeMode, activeList = m, l
	domMu.Unlock()
}

func isOverridden(n string) bool {
	if isDirect(n) {
		return false
	}
	domMu.RLock()
	defer domMu.RUnlock()
	for _, d := range activeList {
		if n == d || strings.HasSuffix(n, "."+d) {
			return true
		}
	}
	return false
}

func cleanDomain(d string) string {
	d = strings.ToLower(strings.TrimSpace(d))
	if i := strings.Index(d, "://"); i >= 0 {
		d = d[i+3:]
	}
	if i := strings.IndexAny(d, "/:?#"); i >= 0 {
		d = d[:i]
	}
	d = strings.TrimPrefix(strings.TrimPrefix(d, "*."), ".")
	d = strings.TrimPrefix(d, "www.")
	if len(d) < 3 || len(d) > 253 || !strings.Contains(d, ".") {
		return ""
	}
	parts := strings.Split(d, ".")
	for i, p := range parts {
		if p == "" || len(p) > 63 || p[0] == '-' || p[len(p)-1] == '-' {
			return ""
		}
		for _, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return ""
			}
		}
		if i == len(parts)-1 && (len(p) < 2 || strings.Trim(p, "abcdefghijklmnopqrstuvwxyz") != "") {
			return ""
		}
	}
	return d
}

func isDiscord(d string) bool {
	for _, x := range discordDomains {
		if x == d {
			return true
		}
	}
	return false
}

func setDomains(list []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, d := range list {
		if d = cleanDomain(d); d != "" && !seen[d] && !isDiscord(d) && len(out) < 100 {
			seen[d] = true
			out = append(out, d)
		}
	}
	domMu.Lock()
	userDomains = out
	m := activeMode
	domMu.Unlock()
	setActive(m)
	return append([]string(nil), out...)
}

func getUserDomains() []string {
	domMu.RLock()
	defer domMu.RUnlock()
	return append([]string{}, userDomains...)
}

// pac: tarayıcının proxy betiği. Varsayılan: yerel ağ dışındaki tüm siteler LocalDNS proxy'sinden geçer
// (güvenli DNS + bölünmüş ClientHello). Ayarlardan yalnızca Discord ve oyun adreslerine daraltılabilir.
func pac() string {
	if webAllEnabled() {
		return fmt.Sprintf(`function FindProxyForURL(url, host) {
  host = host.toLowerCase();
  if (isPlainHostName(host) || host === "localhost" || dnsDomainIs(host, ".local") || dnsDomainIs(host, ".lan") ||
      dnsDomainIs(host, ".home.arpa") || host.indexOf(":") >= 0 || /^(127|10)\./.test(host) || /^192\.168\./.test(host) ||
      /^172\.(1[6-9]|2[0-9]|3[01])\./.test(host) || /^169\.254\./.test(host) || /^100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\./.test(host))
    return "DIRECT";
  return "PROXY 127.0.0.1:%d; DIRECT";
}`, *proxyPort)
	}
	domMu.RLock()
	b, _ := json.Marshal(activeList)
	domMu.RUnlock()
	return fmt.Sprintf(`function FindProxyForURL(url, host) {
  var d = %s;
  host = host.toLowerCase();
  for (var i = 0; i < d.length; i++) {
    if (host === d[i] || dnsDomainIs(host, "." + d[i])) return "PROXY 127.0.0.1:%d; DIRECT";
  }
  return "DIRECT";
}`, b, *proxyPort)
}

// ---------- Düz HTTP (http://) istekleri ----------
// Tarayıcı http:// sayfaları için proxy'ye "GET http://…" gönderir. Adres güvenli DNS ile çözülür ve istek iletilir.
var httpFwd = &http.Transport{
	Proxy: nil,
	DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		h, p, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		port, _ := strconv.Atoi(p)
		ips := lookupIPs(strings.Trim(h, "[]"))
		if len(ips) == 0 {
			return nil, errors.New("adres çözülemedi")
		}
		return connectAny(ips, port)
	},
	MaxIdleConnsPerHost:   4,
	IdleConnTimeout:       60 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	DisableCompression:    true,
}

// Web teşhisi: tarayıcı proxy betiğini aldı mı, proxy'ye kaç bağlantı geldi?
var (
	pacFetches   atomic.Int64
	browserConns atomic.Int64
)

func forwardHTTP(c net.Conn, br *bufio.Reader, req *http.Request) {
	defer c.Close()
	browserConns.Add(1)
	for {
		t0 := time.Now()
		if req.URL == nil || req.URL.Scheme != "http" || req.URL.Host == "" {
			_, _ = io.WriteString(c, "HTTP/1.1 400 Bad Request\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			return
		}
		req.RequestURI = ""
		req.Header.Del("Proxy-Connection")
		req.Header.Del("Proxy-Authorization")
		_ = c.SetDeadline(time.Time{})
		resp, err := httpFwd.RoundTrip(req)
		if err != nil {
			_, _ = io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			return
		}
		logQuery(req.URL.Host, "HTTP", "geçti", time.Since(t0).Milliseconds())
		err = resp.Write(c)
		resp.Body.Close()
		if err != nil || req.Close || resp.Close {
			return
		}
		_ = c.SetReadDeadline(time.Now().Add(60 * time.Second))
		if req, err = http.ReadRequest(br); err != nil {
			return
		}
	}
}

// ---------- DNS yardımcıları ----------
func buildQuery(host string) []byte {
	b := []byte{0x12, 0x34, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, l := range strings.Split(strings.TrimSuffix(host, "."), ".") {
		b = append(b, byte(len(l)))
		b = append(b, l...)
	}
	return append(b, 0, 0, 1, 0, 1)
}

func parseA(b []byte) []string {
	var ips []string
	if len(b) < 12 {
		return nil
	}
	o := 12
	for i := binary.BigEndian.Uint16(b[4:]); i > 0; i-- {
		if o = skipName(b, o); o < 0 {
			return ips
		}
		o += 4
	}
	for i := binary.BigEndian.Uint16(b[6:]); i > 0; i-- {
		if o = skipName(b, o); o < 0 || o+10 > len(b) {
			break
		}
		l := int(binary.BigEndian.Uint16(b[o+8:]))
		if binary.BigEndian.Uint16(b[o:]) == 1 && l == 4 && o+14 <= len(b) {
			ips = append(ips, net.IP(b[o+10:o+14]).String())
		}
		o += 10 + l
	}
	rand.Shuffle(len(ips), func(i, j int) { ips[i], ips[j] = ips[j], ips[i] })
	return ips
}

func lookupIPs(host string) []string {
	if net.ParseIP(host) != nil {
		return []string{host}
	}
	return parseA(resolve(buildQuery(host)))
}

// ---------- ClientHello ----------
// SNI adı ve adın ortasının konumu
func sniInfo(b []byte) (name string, mid int, ok bool) {
	defer func() {
		if recover() != nil {
			name, mid, ok = "", -1, false
		}
	}()
	o := 5 + 4 + 2 + 32
	o += 1 + int(b[o])                                 // session id
	o += 2 + int(binary.BigEndian.Uint16(b[o:]))       // cipher suites
	o += 1 + int(b[o])                                 // compression
	end := o + 2 + int(binary.BigEndian.Uint16(b[o:])) // extensions
	o += 2
	for o+4 <= end {
		typ, l := binary.BigEndian.Uint16(b[o:]), int(binary.BigEndian.Uint16(b[o+2:]))
		if typ == 0 {
			n := int(binary.BigEndian.Uint16(b[o+7:]))
			return strings.ToLower(string(b[o+9 : o+9+n])), o + 9 + n/2, true
		}
		o += 4 + l
	}
	return "", -1, false
}

var stratTR = map[string]string{"record": "TLS kaydı bölündü", "tcp": "TCP bölündü", "plain": "bölünmeden"}

// Stratejiler: record = TLS kaydını SNI'nın ortasından böl (+ ayrı TCP paketleri) | tcp = yalnızca TCP'yi böl | plain = bölme
func sendHello(up net.Conn, b []byte, mode string) error {
	if mode == "plain" {
		_, err := up.Write(b)
		return err
	}
	L := int(binary.BigEndian.Uint16(b[3:]))
	_, mid, _ := sniInfo(b)
	p := mid - 5 // kayıt yükü içinde SNI'nın ortası
	var pieces [][]byte
	if mode == "record" && p > 0 && p < L && len(b) >= 5+L {
		rec := func(a, z int) []byte {
			h := append([]byte(nil), b[:5]...)
			binary.BigEndian.PutUint16(h[3:], uint16(z-a))
			return append(h, b[5+a:5+z]...)
		}
		pieces = [][]byte{rec(0, p), rec(p, L)}
		if len(b) > 5+L {
			pieces = append(pieces, b[5+L:])
		}
	} else {
		cut := 1
		if p > 0 && p+5 < len(b) {
			cut = p + 5
		}
		pieces = [][]byte{b[:cut], b[cut:]}
	}
	for i, pc := range pieces {
		if _, err := up.Write(pc); err != nil {
			return err
		}
		if i < len(pieces)-1 {
			time.Sleep(time.Duration(*delayMs) * time.Millisecond)
		}
	}
	return nil
}

func connectAny(ips []string, port int) (net.Conn, error) {
	for _, ip := range ips {
		c, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), 4*time.Second)
		if err == nil {
			if tc, ok := c.(*net.TCPConn); ok {
				_ = tc.SetNoDelay(true)
			}
			return c, nil
		}
	}
	return nil, errors.New("TCP bağlantısı kurulamadı")
}

// Hello gönder, sunucunun ServerHello (0x16) ile cevap verip vermediğine bak
func tryHello(up net.Conn, hello []byte, mode string) ([]byte, error) {
	if err := sendHello(up, hello, mode); err != nil {
		return nil, err
	}
	_ = up.SetReadDeadline(time.Now().Add(*helloTimeout))
	buf := make([]byte, 16384)
	n, err := up.Read(buf)
	_ = up.SetReadDeadline(time.Time{})
	if n > 0 {
		switch buf[0] {
		case 0x16:
			return buf[:n], nil
		case 0x15:
			return nil, errors.New("TLS uyarısı (alert)")
		}
		return nil, errors.New("beklenmeyen yanıt")
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return nil, errors.New("zaman aşımı")
	}
	return nil, errors.New("sunucu bağlantıyı kapattı")
}

// ---------- Uyarlanabilir tünel ----------
// Bazı sunucular (ör. Discord ses sunucuları) bölünmüş TLS kaydını reddedebilir. Başarısız olursa aynı istemci
// bağlantısı için yeni upstream açılır ve ClientHello sıradaki stratejiyle yeniden gönderilir (istemciye görünmez).
var (
	learnMu sync.Mutex
	learned = map[string]string{} // alan adı ailesi -> çalışan strateji
)

func strats() []string {
	switch *fragFlag {
	case "tcp":
		return []string{"tcp", "record", "plain"}
	case "none":
		return []string{"plain", "tcp", "record"}
	}
	return []string{"record", "tcp", "plain"}
}

func family(h string) string {
	p := strings.Split(h, ".")
	if len(p) <= 2 {
		return h
	}
	return strings.Join(p[len(p)-2:], ".")
}

type voiceInfo struct {
	OK    *bool  `json:"ok"`
	Host  string `json:"host"`
	Strat string `json:"strat"`
	Err   string `json:"err"`
	T     int64  `json:"t"`
}

var (
	voiceMu   sync.Mutex
	voice     voiceInfo
	voiceHint bool
)

func resetVoice() {
	voiceMu.Lock()
	voice, voiceHint = voiceInfo{}, false
	voiceMu.Unlock()
}

func noteVoice(name string, ok bool, strat, errS string) {
	if !strings.HasSuffix(name, "discord.media") {
		return
	}
	voiceMu.Lock()
	voice = voiceInfo{OK: &ok, Host: name, Strat: strat, Err: errS, T: time.Now().UnixMilli()}
	first := ok && !voiceHint
	if first {
		voiceHint = true
	}
	voiceMu.Unlock()
	if first {
		applog("[OK] Ses sunucusuna bağlanıldı (%s, %s).", name, stratTR[strat])
	} else if !ok {
		applog("[!] Ses sunucusuna bağlanılamadı (%s): %s", name, errS)
	}
}

func pipe(a, b net.Conn) {
	done := make(chan struct{}, 2)
	cp := func(dst, src net.Conn) { _, _ = io.Copy(dst, src); done <- struct{}{} }
	go cp(a, b)
	go cp(b, a)
	<-done
	a.Close()
	b.Close()
}

func openTunnel(client net.Conn, name string, port int, hello []byte, ips []string) {
	t0 := time.Now()
	fam := family(name)
	learnMu.Lock()
	known := learned[fam]
	learnMu.Unlock()
	order := strats()
	if known != "" {
		o := []string{known}
		for _, s := range order {
			if s != known {
				o = append(o, s)
			}
		}
		order = o
	}
	lastErr := "bağlantı yok"
	for _, mode := range order {
		up, err := connectAny(ips, port)
		if err != nil { // IP'ye hiç ulaşılamıyor: diğer stratejiler de işe yaramaz
			lastErr = err.Error()
			break
		}
		first, err := tryHello(up, hello, mode)
		if err == nil {
			learnMu.Lock()
			learned[fam] = mode
			learnMu.Unlock()
			stats.tunnels.Add(1)
			logQuery(fmt.Sprintf("%s:%d", name, port), "TÜNEL", stratTR[mode], time.Since(t0).Milliseconds())
			noteVoice(name, true, mode, "")
			if _, err := client.Write(first); err != nil {
				up.Close()
				client.Close()
				return
			}
			pipe(client, up)
			return
		}
		up.Close()
		lastErr = err.Error()
		learnMu.Lock()
		if learned[fam] == mode {
			delete(learned, fam)
		}
		learnMu.Unlock()
	}
	stats.failures.Add(1)
	logQuery(fmt.Sprintf("%s:%d", name, port), "TÜNEL", "BAŞARISIZ: "+lastErr, time.Since(t0).Milliseconds())
	noteVoice(name, false, "", lastErr)
	client.Close()
}

// İstemciden TLS kaydının tamamını oku (en fazla ~17 KB)
func readHello(r io.Reader, buf []byte) ([]byte, error) {
	tmp := make([]byte, 17000)
	for {
		if len(buf) >= 5 && buf[0] == 0x16 {
			need := 5 + int(binary.BigEndian.Uint16(buf[3:]))
			if len(buf) >= need || need >= 17000 {
				return buf, nil
			}
		} else if len(buf) >= 5 {
			return buf, nil // TLS değil
		}
		n, err := r.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			if len(buf) > 0 {
				return buf, nil
			}
			return nil, err
		}
	}
}

func isTLS(b []byte) bool { return len(b) >= 5 && b[0] == 0x16 && b[1] == 3 }

// bufio.Reader'dan okunmuş baytları kaybetmeden net.Conn olarak kullanmak için
type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// ---------- CONNECT proxy (her zaman açık) ----------
var proxyLn net.Listener

func startProxy() error {
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *proxyPort))
	if err != nil {
		return portErr("DPI proxy", *proxyPort, err)
	}
	proxyLn = ln
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handleConnect(c)
		}
	}()
	return nil
}

func handleConnect(c net.Conn) {
	t0 := time.Now()
	_ = c.SetDeadline(time.Now().Add(15 * time.Second))
	br := bufio.NewReader(c)
	req, err := http.ReadRequest(br)
	if err != nil {
		c.Close()
		return
	}
	if req.Method != "CONNECT" {
		forwardHTTP(c, br, req)
		return
	}
	host, portS, err := net.SplitHostPort(req.Host)
	if err != nil {
		host, portS = req.Host, "443"
	}
	port, _ := strconv.Atoi(portS)
	if port == 0 {
		port = 443
	}
	ips := lookupIPs(strings.Trim(host, "[]"))
	browserConns.Add(1)
	if len(ips) == 0 {
		logQuery(fmt.Sprintf("%s:%d", host, port), "TÜNEL", "BAŞARISIZ: ad çözülemedi (güvenli DNS)", time.Since(t0).Milliseconds())
		_, _ = io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\n\r\n")
		c.Close()
		return
	}
	_, _ = io.WriteString(c, "HTTP/1.1 200 Connection Established\r\n\r\n")
	_ = c.SetDeadline(time.Time{})
	client := &bufConn{c, br}
	buf, err := readHello(client, nil)
	if err != nil {
		c.Close()
		return
	}
	if isTLS(buf) {
		name := host
		if n, _, ok := sniInfo(buf); ok {
			name = n
		}
		openTunnel(client, name, port, buf, ips)
		return
	}
	up, err := connectAny(ips, port)
	if err != nil {
		c.Close()
		return
	}
	_, _ = up.Write(buf)
	stats.tunnels.Add(1)
	logQuery(fmt.Sprintf("%s:%d", host, port), "TÜNEL", "geçti", time.Since(t0).Milliseconds())
	pipe(client, up)
}

// ---------- Yerel 443 dinleyicisi (Discord / Oyun modu) ----------
var (
	sniMu sync.Mutex
	sniLn net.Listener
)

func startSNI() bool {
	sniMu.Lock()
	defer sniMu.Unlock()
	if sniLn != nil {
		return true
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *tlsPort))
	if err != nil {
		applog("[!] %v. Uygulama yönlendirmesi kapalı.", portErr("Yönlendirme", *tlsPort, err))
		return false
	}
	sniLn = ln
	overrideOn.Store(true)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handleSNI(c)
		}
	}()
	applog("[OK] Uygulama yönlendirmesi açık: 127.0.0.1:%d", *tlsPort)
	return true
}

func stopSNI() {
	sniMu.Lock()
	defer sniMu.Unlock()
	overrideOn.Store(false)
	if sniLn != nil {
		sniLn.Close()
		sniLn = nil
	}
}

func handleSNI(c net.Conn) {
	t0 := time.Now()
	_ = c.SetReadDeadline(time.Now().Add(15 * time.Second))
	buf, err := readHello(c, nil)
	_ = c.SetReadDeadline(time.Time{})
	if err != nil || !isTLS(buf) {
		c.Close()
		return
	}
	name, _, ok := sniInfo(buf)
	if !ok || !isOverridden(name) { // listede olmayan ad: kapat
		c.Close()
		return
	}
	ips := lookupIPs(name)
	if len(ips) == 0 {
		stats.failures.Add(1)
		logQuery(name+":443", "TÜNEL", "BAŞARISIZ: ad çözülemedi", time.Since(t0).Milliseconds())
		noteVoice(name, false, "", "ad çözülemedi")
		c.Close()
		return
	}
	openTunnel(c, name, 443, buf, ips)
}
