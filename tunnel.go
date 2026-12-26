// DPI aşma: TLS ClientHello'yu SNI'nın ortasından bölerek gönderen tüneller. TLS çözülmez.
//   - Yerel 443 dinleyicisi (Discord modu): DNS Discord adlarına 127.0.0.1 döndürür; dinleyici SNI'dan gerçek adı
//     okur, gerçek IP'yi DoH ile bulur ve ClientHello'yu parçalayarak iletir.
//   - CONNECT proxy (127.0.0.1:8153, Web modu): tarayıcı PAC dosyası sayesinde tüm siteler için kullanır.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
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

// mustSplit: bu ada bağlantı bölünerek (DPI'ı aşma yöntemleriyle) açılmalı mı? Discord ve engelli bulunan siteler
// evet. Diğerleri (engelsiz siteler: video, oyun, banka...) önce olduğu gibi denenir; DPI keserse yöntemlere geçilir.
func mustSplit(n string) bool {
	for _, d := range discordDomains {
		if n == d || strings.HasSuffix(n, "."+d) {
			return true
		}
	}
	return sniBlocked(n) || (webOn.Load() && webBlocked(n))
}

var overrideOn atomic.Bool // 443 dinleyicisi açıkken DNS yönlendirmesi yapılır

// routeDomains: tek NRPT kuralı "." : bilgisayarın bütün DNS sorguları LocalDNS'e (güvenli DNS) gelir.
// Discord adları ve engelli algılanan adlar yerel 443/80 dinleyicisine yönlenir; diğerleri gerçek adresleriyle çözülür.
func routeDomains() []string { return []string{"."} }

func isOverridden(n string) bool {
	if isDirect(n) {
		return false
	}
	for _, d := range discordDomains {
		if n == d || strings.HasSuffix(n, "."+d) {
			return true
		}
	}
	return webOn.Load() && (webBlocked(n) || sniBlocked(n))
}

// pac: tarayıcının proxy betiği (Web modu). Yerel ağ dışındaki tüm siteler LocalDNS proxy'sinden geçer
// (güvenli DNS + bölünmüş ClientHello). Proxy kapanırsa tarayıcı doğrudan bağlanır (DIRECT).
func pac() string {
	return fmt.Sprintf(`function FindProxyForURL(url, host) {
  host = host.toLowerCase();
  if (isPlainHostName(host) || host === "localhost" || dnsDomainIs(host, ".local") || dnsDomainIs(host, ".lan") ||
      dnsDomainIs(host, ".home.arpa") || host.indexOf(":") >= 0 || /^(127|10)\./.test(host) || /^192\.168\./.test(host) ||
      /^172\.(1[6-9]|2[0-9]|3[01])\./.test(host) || /^169\.254\./.test(host) || /^100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\./.test(host))
    return "DIRECT";
  return "PROXY 127.0.0.1:%d; DIRECT";
}`, *proxyPort)
}

// proxyTargets: proxy'nin bağlanabileceği adresler. Bu bilgisayarın kendisi (127.x, ::1, 0.0.0.0) ve bağlantı
// yerel adresler (169.254.x: bulut ve modem yönetim servisleri, fe80::) çıkarılır. Tarayıcı proxy kullanırken
// hedef IP'yi göremez ve "özel ağ erişimi" korumasını uygulayamaz: adı 127.0.0.1'e çözülen bir site, proxy
// üzerinden bilgisayardaki yerel servislere (LocalDNS'in kendi portları dahil) istek atabilirdi.
// allowLoopbackTargets: yalnızca testler (sahte sunucular 127.0.0.1'de çalışır)
var allowLoopbackTargets = false

func proxyTargets(ips []string) []string {
	out := ips[:0:0]
	for _, s := range ips {
		ip := net.ParseIP(s)
		if ip != nil && ip.IsLoopback() && allowLoopbackTargets {
			out = append(out, s)
			continue
		}
		if ip == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsMulticast() ||
			ip.IsInterfaceLocalMulticast() || ip.IsLinkLocalMulticast() {
			continue
		}
		out = append(out, s)
	}
	return out
}

// publicTargets: yalnızca genel internet adresleri. Ev ağı adresleri (192.168.x, 10.x, 172.16–31.x, 100.64/10,
// fc00::/7) çıkarılır. Bir site adını modemin adresine çözdürürse ("DNS rebinding"), tarayıcı proxy kullanırken
// hedef IP'yi göremediği için "özel ağ erişimi" korumasını uygulayamaz ve site modemin (ya da ağdaki başka bir
// cihazın) yönetim sayfasına kendi adıyla istek atıp cevabı okuyabilirdi. Şifresiz trafikte (http://, ws://)
// ev ağı adresleri bu yüzden reddedilir. Şifreli (TLS) bağlantılar ev ağı adreslerine gidebilir: saldırgan sitenin
// sertifikası o cihazda olmadığı için oradaki cevabı okuyamaz; Plex gibi yerel adrese çözülen hizmetler çalışır.
func publicTargets(ips []string) []string {
	out := ips[:0:0]
	for _, s := range ips {
		ip := net.ParseIP(s)
		if ip == nil || ip.IsPrivate() || cgnat.Contains(ip) {
			continue
		}
		out = append(out, s)
	}
	return out
}

var cgnat = &net.IPNet{IP: net.IP{100, 64, 0, 0}, Mask: net.CIDRMask(10, 32)}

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
		all := proxyTargets(lookupIPs(strings.Trim(h, "[]")))
		if len(all) == 0 {
			return nil, errors.New("adres çözülemedi")
		}
		ips := all
		if !allowLoopbackTargets {
			ips = publicTargets(all)
		}
		if len(ips) == 0 {
			return nil, errors.New("ev ağındaki bir adrese yönlendiriyor (şifresiz bağlantıda izin verilmez)")
		}
		c, err := connectAny(ips, port)
		if err != nil {
			return nil, err
		}
		return httpSplitConn{c}, nil
	},
	MaxIdleConnsPerHost:   4,
	IdleConnTimeout:       60 * time.Second,
	ResponseHeaderTimeout: 30 * time.Second,
	DisableCompression:    true,
}

// httpSplitConn: düz HTTP isteğinde Host başlığı DPI'dan gizlenir (GoodbyeDPI'daki gibi): başlık adı "hoSt"
// yazılır (sunucular büyük/küçük harfe bakmaz) ve istek adın ortasından iki TCP parçasına bölünür.
type httpSplitConn struct{ net.Conn }

func (c httpSplitConn) Write(b []byte) (int, error) {
	i := bytes.Index(b, []byte("\r\nHost: "))
	if i < 0 {
		return c.Conn.Write(b)
	}
	out := append([]byte(nil), b...)
	copy(out[i+2:], "hoSt")
	hs := i + 8
	cut := hs + 1
	if he := bytes.Index(out[hs:], []byte("\r\n")); he > 1 {
		cut = hs + he/2
	}
	n, err := c.Conn.Write(out[:cut])
	if err != nil {
		return n, err
	}
	time.Sleep(time.Duration(*delayMs) * time.Millisecond)
	m, err := c.Conn.Write(out[cut:])
	return n + m, err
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
		if req.URL != nil && req.URL.Host == "" && req.Host != "" { // yerel 80 dinleyicisi: "GET /yol" + Host başlığı
			req.URL.Scheme, req.URL.Host = "http", req.Host
		}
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

func parseA(b []byte) []string { return parseAddrs(b, 1, 4) }

// parseAddrs: cevaptaki typ türündeki (A: 1/4 bayt, AAAA: 28/16 bayt) adresler, karışık sırada
func parseAddrs(b []byte, typ uint16, size int) []string {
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
		if binary.BigEndian.Uint16(b[o:]) == typ && l == size && o+10+size <= len(b) {
			if ip := net.IP(b[o+10 : o+10+size]); !ip.IsUnspecified() { // 0.0.0.0: engellenmiş ad
				ips = append(ips, ip.String())
			}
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

// lookupIP6: IPv6 adresleri (IPv4 adresine ulaşılamadığında denenir)
func lookupIP6(host string) []string {
	if net.ParseIP(host) != nil {
		return nil
	}
	q := buildQuery(host)
	q[len(q)-3] = 28 // AAAA
	return parseAddrs(resolve(q), 28, 16)
}

// ---------- ClientHello ----------
// SNI adı ve adın ortasının konumu
func sniInfo(b []byte) (name string, mid int, ok bool) {
	s, n, ok := sniPos(b)
	if !ok {
		return "", -1, false
	}
	return strings.ToLower(string(b[s : s+n])), s + n/2, true
}

// sniPos: ClientHello içinde adın başladığı yer ve uzunluğu
func sniPos(b []byte) (start, n int, ok bool) {
	defer func() {
		if recover() != nil {
			start, n, ok = 0, 0, false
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
			if n == 0 || o+9+n > len(b) {
				return 0, 0, false
			}
			return o + 9, n, true
		}
		o += 4 + l
	}
	return 0, 0, false
}

func connectAny(ips []string, port int) (net.Conn, error) {
	return (&dialer{ips: ips, port: port}).dial()
}

// dialer: bir sitenin adreslerine bağlanır; ulaşılabilen adres hatırlanır, sonraki denemeler önce ona gider.
type dialer struct {
	mu   sync.Mutex
	ips  []string
	port int
	good string
}

func (d *dialer) dial() (net.Conn, error) {
	d.mu.Lock()
	list := d.ips
	if d.good != "" {
		list = []string{d.good}
		for _, ip := range d.ips {
			if ip != d.good {
				list = append(list, ip)
			}
		}
	}
	d.mu.Unlock()
	var last error
	for _, ip := range list {
		c, err := dialNet(context.Background(), "tcp", net.JoinHostPort(ip, strconv.Itoa(d.port)), 4*time.Second)
		if err == nil {
			if tc, ok := c.(*net.TCPConn); ok {
				_ = tc.SetNoDelay(true)
			}
			d.mu.Lock()
			d.good = ip
			d.mu.Unlock()
			return c, nil
		}
		last = err
	}
	return nil, dialErr(last)
}

func (d *dialer) reachable() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.good != ""
}

func dialErr(err error) error {
	var ne net.Error
	switch {
	case err == nil:
		return errors.New("TCP bağlantısı kurulamadı")
	case errors.As(err, &ne) && ne.Timeout():
		return errors.New("TCP bağlantısı zaman aşımına uğradı")
	case strings.Contains(err.Error(), "refused"):
		return errors.New("TCP bağlantısı reddedildi")
	case strings.Contains(err.Error(), "unreachable"):
		return errors.New("adrese ağ yolu yok")
	}
	return errors.New("TCP bağlantısı kurulamadı")
}

// Hello gönder, sunucunun ServerHello (0x16) ile cevap verip vermediğine bak
func tryHello(up net.Conn, hello []byte, mode string, wait time.Duration) ([]byte, error) {
	if err := sendHello(up, hello, mode); err != nil {
		return nil, err
	}
	_ = up.SetReadDeadline(time.Now().Add(wait))
	bp := copyBufs.Get().(*[]byte)
	defer copyBufs.Put(bp)
	buf := (*bp)[:16384]
	n, err := up.Read(buf)
	_ = up.SetReadDeadline(time.Time{})
	if n > 0 {
		switch buf[0] {
		case 0x16:
			return append([]byte(nil), buf[:n]...), nil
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

func family(h string) string {
	p := strings.Split(strings.TrimSuffix(h, "."), ".")
	if len(p) <= 2 {
		return strings.Join(p, ".")
	}
	n := 2
	if len(p[len(p)-1]) == 2 && secondLevel[p[len(p)-2]] { // ör. site.com.tr, site.co.uk
		n = 3
	}
	return strings.Join(p[len(p)-n:], ".")
}

// secondLevel: ülke uzantılarının altında kayıt yapılan ortak adlar (com.tr, co.uk, gov.tr...)
var secondLevel = map[string]bool{"com": true, "co": true, "net": true, "org": true, "gov": true, "edu": true, "ac": true,
	"gen": true, "bel": true, "k12": true, "av": true, "web": true, "biz": true, "info": true, "tv": true, "pol": true,
	"tsk": true, "dr": true, "bbs": true, "name": true, "tel": true, "ne": true, "or": true, "go": true, "gob": true}

type voiceInfo struct {
	OK    *bool  `json:"ok"`
	Host  string `json:"host"`
	Strat string `json:"strat"`
	Err   string `json:"err"`
	T     int64  `json:"t"`
	Ms    int64  `json:"ms,omitempty"` // ses sunucusuna gidiş-dönüş süresi (TCP el sıkışması), ölçülebildiyse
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
	ms := int64(0)
	if voice.Host == name {
		ms = voice.Ms // aynı sunucu: son ölçüm korunur
	}
	voice = voiceInfo{OK: &ok, Host: name, Strat: strat, Err: errS, T: time.Now().UnixMilli(), Ms: ms}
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

// Tünelden geçen veri (arayüzdeki canlı hız göstergesi için): in = sunucudan gelen, out = giden
var tunIn, tunOut atomic.Int64

// countReader: okunan baytları sayar (sayaç bağlantı sürerken artar, kapanmasını beklemez)
type countReader struct {
	r io.Reader
	n *atomic.Int64
}

func (c countReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		c.n.Add(int64(n))
	}
	return n, err
}

// copyBufs: tünel aktarma tamponları yeniden kullanılır. io.Copy her bağlantıda her yön için 32 KB ayırır
// (sayaçlı okuyucu yüzünden işletim sisteminin doğrudan aktarması da kullanılamaz); tarayıcılar onlarca bağlantı
// açtığından bu sürekli çöp ve bellek dalgalanması demekti.
var copyBufs = sync.Pool{New: func() any { b := make([]byte, 32<<10); return &b }}

// writerOnly: hedefin ReadFrom'u gizlenir; yoksa io.CopyBuffer verilen tamponu yok sayıp kendisi ayırır
type writerOnly struct{ io.Writer }

func pooledCopy(dst io.Writer, src io.Reader) {
	bp := copyBufs.Get().(*[]byte)
	_, _ = io.CopyBuffer(writerOnly{dst}, src, *bp)
	copyBufs.Put(bp)
}

// pipe: a = istemci (uygulama/tarayıcı), b = gerçek sunucu
func pipe(a, b net.Conn) {
	done := make(chan struct{}, 2)
	cp := func(dst net.Conn, src io.Reader) { pooledCopy(dst, src); done <- struct{}{} }
	go cp(a, countReader{b, &tunIn})
	go cp(b, countReader{a, &tunOut})
	<-done
	a.Close()
	b.Close()
}

var helloFn = tryHello // testlerde değiştirilir

type attempt struct {
	mode  string
	up    net.Conn
	first []byte
	err   error
	dial  bool // TCP bağlantısı hiç kurulamadı
}

// raceHello: yöntemler sırayla başlatılır. Bir deneme hemen reddedilirse sıradaki başlar; kısa sürede cevap
// gelmezse sıradaki ona paralel başlar (kademeli yarış). İlk ServerHello alan kazanır, diğerleri kapatılır.
// Sitenin adresine hiç bağlanılamıyorsa yöntem denemek boşunadır.
func raceHello(d *dialer, hello []byte, order []string, stagger time.Duration) (attempt, []attempt) {
	res := make(chan attempt, len(order))
	next, pending := 0, 0
	launch := func() {
		mode, wait := order[next], *helloTimeout
		if next > 0 && wait > 3*time.Second { // ilk deneme tutmadıysa sonrakiler daha kısa bekler
			wait = 3 * time.Second
		}
		next++
		pending++
		go func() {
			up, err := d.dial()
			if err != nil {
				res <- attempt{mode: mode, err: err, dial: true}
				return
			}
			first, err := helloFn(up, hello, mode, wait)
			if err != nil {
				up.Close()
				up = nil
			}
			res <- attempt{mode: mode, up: up, first: first, err: err}
		}()
	}
	launch()
	tick := time.NewTicker(stagger)
	defer tick.Stop()
	var failed []attempt
	stop := false
	for pending > 0 {
		select {
		case a := <-res:
			pending--
			if a.err == nil {
				if pending > 0 {
					go func(n int) { // geç gelen cevapları kapat
						for i := 0; i < n; i++ {
							if x := <-res; x.up != nil {
								x.up.Close()
							}
						}
					}(pending)
				}
				return a, failed
			}
			failed = append(failed, a)
			if a.dial {
				stop = true
			}
			if !stop && next < len(order) {
				launch()
			}
		case <-tick.C:
			if !stop && next < len(order) && d.reachable() {
				launch()
			}
		}
	}
	return attempt{}, failed
}

// failSummary: başarısız denemelerin kısa özeti (kayıt için)
func failSummary(failed []attempt) string {
	for _, a := range failed {
		if a.dial {
			return "siteye bağlanılamadı (" + a.err.Error() + "); site IP adresiyle engellenmiş olabilir"
		}
	}
	count := map[string]int{}
	var keys []string
	for _, a := range failed {
		e := a.err.Error()
		if count[e] == 0 {
			keys = append(keys, e)
		}
		count[e]++
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s ×%d", k, count[k])
	}
	return fmt.Sprintf("%d yöntem denendi: %s", len(failed), strings.Join(parts, ", "))
}

func openTunnel(client net.Conn, name string, port int, hello []byte, ips []string) {
	t0 := time.Now()
	fam := family(name)
	learnMu.Lock()
	known := learned[fam]
	learnMu.Unlock()
	split := mustSplit(name)
	order := strats(known)
	stagger := 700 * time.Millisecond
	if known != "" {
		stagger = 1500 * time.Millisecond // bu sitede çalışan yöntem belli: ona daha çok süre tanı
	}
	if !split {
		// DNS'i temiz site: önce TLS kaydı bölünerek açılır (olduğu kadar hızlı; sunucular bunu kabul eder), olmazsa
		// olduğu gibi. Önce "olduğu gibi" denenmez: DNS'i temiz ama adına (SNI) bakılarak kesilen sitelerde DPI
		// paketi düşürür ve o adrese bir süre bütün bağlantıları keser; video oynatıcıları bu yüzden açılmaz.
		first := known
		if first == "" || first == "plain" {
			first = "record"
		}
		order = append([]string{first, "plain"}, without(without(order, first), "plain")...)
		stagger = 600 * time.Millisecond
	}
	d := &dialer{ips: ips, port: port}
	a, failed := raceHello(d, hello, order, stagger)
	if a.up == nil && !d.reachable() && len(ips) > 0 && net.ParseIP(ips[0]).To4() != nil {
		// IPv4 adresine hiç ulaşılamadı: IPv6 adresi varsa onu dene (engeller çoğu zaman yalnızca IPv4'te)
		if v6 := lookupIP6(name); len(v6) > 0 {
			var f2 []attempt
			a, f2 = raceHello(&dialer{ips: v6, port: port}, hello, order, stagger)
			failed = append(failed, f2...)
		}
	}
	if !split && plainDropped(failed) {
		// DNS'i temiz ama adına bakılarak kesiliyor: ailenin sonraki bağlantıları baştan bölünsün
		markSNIBlocked(name)
	}
	if a.up == nil {
		learnMu.Lock()
		if _, ok := learned[fam]; ok {
			delete(learned, fam)
			delete(learnedAt, fam)
			learnDirty = true
		}
		learnMu.Unlock()
		stats.failures.Add(1)
		why := failSummary(failed)
		logQuery(fmt.Sprintf("%s:%d", name, port), "TÜNEL", "BAŞARISIZ: "+why, time.Since(t0).Milliseconds())
		noteVoice(name, false, "", why)
		client.Close()
		return
	}
	if split || sniBlocked(name) || (a.mode != "plain" && a.mode != "record") {
		// engelsiz sitelerin başarıları Discord'un ve engelli sitelerin yöntem sırasını bozmasın
		learnMu.Lock()
		noteLearned(fam, a.mode)
		learnMu.Unlock()
		touchSNI(name)
	}
	stats.tunnels.Add(1)
	noteTunnel(name)
	logQuery(fmt.Sprintf("%s:%d", name, port), "TÜNEL", stratTR[a.mode], time.Since(t0).Milliseconds())
	noteVoice(name, true, a.mode, "")
	if _, err := client.Write(a.first); err != nil {
		a.up.Close()
		client.Close()
		return
	}
	pipe(client, a.up)
}

func without(list []string, x string) []string {
	out := make([]string, 0, len(list))
	for _, s := range list {
		if s != x {
			out = append(out, s)
		}
	}
	return out
}

// İstemciden TLS kaydının tamamını oku (en fazla ~17 KB)
func readHello(r io.Reader, buf []byte) ([]byte, error) {
	bp := copyBufs.Get().(*[]byte)
	defer copyBufs.Put(bp)
	tmp := (*bp)[:17000]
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

type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// bufio.Reader'dan okunmuş baytları kaybetmeden net.Conn olarak kullanmak için

// ---------- CONNECT proxy (Web modunda tarayıcılar kullanır; her zaman dinler) ----------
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

// connectIPs: proxy'den gelen bir sitenin bağlanılacak adresleri. Engelsiz sitelerde sağlayıcının verdiği yakın
// (CDN) sunucu, engellilerde güvenli DNS'in adresi.
func connectIPs(host string) []string {
	if net.ParseIP(host) != nil {
		return []string{host}
	}
	if webOn.Load() && !isLocalName(host) {
		classify(host)
		if ips := ispIPs(host); len(ips) > 0 {
			return ips
		}
	}
	return lookupIPs(host)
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
	ips := connectIPs(strings.Trim(host, "[]"))
	if len(ips) == 0 {
		ips = lookupIP6(host)
	}
	if len(ips) > 0 {
		if ips = proxyTargets(ips); len(ips) == 0 {
			logQuery(fmt.Sprintf("%s:%d", host, port), "TÜNEL", "REDDEDİLDİ: bu bilgisayarın kendi adresine yönlendiriyor", time.Since(t0).Milliseconds())
			_, _ = io.WriteString(c, "HTTP/1.1 403 Forbidden\r\n\r\n")
			c.Close()
			return
		}
	}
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
	if !allowLoopbackTargets {
		if ips = publicTargets(ips); len(ips) == 0 { // şifresiz trafik (ör. ws://) ev ağına gitmez, bkz. publicTargets
			logQuery(fmt.Sprintf("%s:%d", host, port), "TÜNEL", "REDDEDİLDİ: şifresiz bağlantı ev ağındaki bir adrese yönlendiriyor", time.Since(t0).Milliseconds())
			c.Close()
			return
		}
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

// ---------- Yerel 443 dinleyicisi ----------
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
		ips = lookupIP6(name)
	}
	ips = proxyTargets(ips) // kendine dönen (127.x) adres: döngü ve yerel servislere erişim olmasın
	if len(ips) == 0 {
		stats.failures.Add(1)
		logQuery(name+":443", "TÜNEL", "BAŞARISIZ: ad çözülemedi", time.Since(t0).Milliseconds())
		noteVoice(name, false, "", "ad çözülemedi")
		c.Close()
		return
	}
	openTunnel(c, name, 443, buf, ips)
}
