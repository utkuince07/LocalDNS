// Yedek DNS yolları: seçili sunuculara şifreli DNS (DoH, 443) ulaşamazsa sırayla başka yollar denenir.
//
//  0. kat: seçili sağlayıcılar, DoH, IPv4 (+ özel adres)
//  1. kat: aynı sağlayıcılar DoT (853) ile ve IPv6 adresleri üzerinden DoH
//  2. kat: diğer yerleşik sağlayıcılar (DoH ve DoT, IPv4 ve IPv6) — seçilenlerin hepsi engellendiyse
//  3. kat (son çare): sağlayıcının kendi DNS'i, şifresiz. Şifreli yolların hiçbiri çalışmıyorsa internet
//     tamamen gitmesin diye kullanılır; kullanıcı uyarılır, cevaplar önbelleğe alınmaz ve şifreli yol açılınca
//     (iki dakikada bir denenir) geri dönülür. Engelli siteler bu sırada açılmaz.
//
// Çalışan kat hatırlanır (her soruda baştan beklenmez); iki dakikada bir arka planda ilk kat yeniden
// denenir, açıldıysa geri dönülür. Hiçbir yolda sunucu adı (SNI) açıkta gönderilmez.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	dnsTiers = 4 // arayüzdeki yol adları için
	encTiers = 3 // şifreli katlar (0, 1, 2)
	ispTier  = 3 // son çare: sağlayıcının DNS'i
)

var (
	curTier   atomic.Int32 // en son çalışan kat
	tierProbe atomic.Int64 // ilk katın en son denendiği an (unix nano)
)

// tierNames: arayüzde ve kayıtlarda görünen yol adı
var tierNames = [dnsTiers]string{"DoH", "DoT / IPv6", "yedek sunucular", "sağlayıcının DNS'i (şifresiz)"}

// dotClient: DNS-over-TLS (RFC 7858). Az sayıda açık bağlantı yeniden kullanılır.
type dotClient struct {
	addr string
	tc   *tls.Config
	idle chan *tls.Conn
}

func newDoT(name, ip string) *dotClient {
	return &dotClient{addr: net.JoinHostPort(ip, "853"), tc: verifyByName(name, ip), idle: make(chan *tls.Conn, 4)}
}

// verifyByName: SNI göndermeden bağlanır, sertifikayı sağlayıcı adına (ya da IP'ye) göre doğrular.
func verifyByName(name, ip string) *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, // varsayılan doğrulama yerine aşağıdaki (adla) doğrulama yapılır
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("sertifika yok")
			}
			inter := x509.NewCertPool()
			for _, c := range cs.PeerCertificates[1:] {
				inter.AddCert(c)
			}
			leaf := cs.PeerCertificates[0]
			_, err := leaf.Verify(x509.VerifyOptions{DNSName: name, Intermediates: inter, Roots: dohRoots})
			if err != nil {
				if _, err2 := leaf.Verify(x509.VerifyOptions{DNSName: ip, Intermediates: inter, Roots: dohRoots}); err2 == nil {
					return nil
				}
			}
			return err
		},
	}
}

func (d *dotClient) conn(ctx context.Context) (*tls.Conn, bool, error) {
	select {
	case c := <-d.idle:
		return c, true, nil
	default:
	}
	raw, err := dialNet(ctx, "tcp", d.addr, 3*time.Second)
	if err != nil {
		return nil, false, err
	}
	c := tls.Client(raw, d.tc)
	if dl, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(dl)
	}
	if err := c.HandshakeContext(ctx); err != nil {
		raw.Close()
		return nil, false, err
	}
	return c, false, nil
}

func (d *dotClient) exchange(ctx context.Context, query []byte) ([]byte, error) {
	for try := 0; try < 2; try++ {
		c, reused, err := d.conn(ctx)
		if err != nil {
			return nil, err
		}
		b, err := dotRoundTrip(ctx, c, query)
		if err == nil {
			_ = c.SetDeadline(time.Time{})
			select {
			case d.idle <- c:
			default:
				c.Close()
			}
			return b, nil
		}
		c.Close()
		if !reused || ctx.Err() != nil { // eski bağlantı sunucu tarafından kapatılmış olabilir: bir kez yenisiyle dene
			return nil, err
		}
	}
	return nil, errors.New("DoT bağlantısı kurulamadı")
}

func dotRoundTrip(ctx context.Context, c *tls.Conn, query []byte) ([]byte, error) {
	dl, ok := ctx.Deadline()
	if !ok {
		dl = time.Now().Add(3 * time.Second)
	}
	_ = c.SetDeadline(dl)
	msg := make([]byte, 2+len(query))
	binary.BigEndian.PutUint16(msg, uint16(len(query)))
	copy(msg[2:], query)
	if _, err := c.Write(msg); err != nil {
		return nil, err
	}
	for {
		var l [2]byte
		if _, err := io.ReadFull(c, l[:]); err != nil {
			return nil, err
		}
		b := make([]byte, binary.BigEndian.Uint16(l[:]))
		if _, err := io.ReadFull(c, b); err != nil {
			return nil, err
		}
		if len(b) < 12 {
			return nil, errors.New("kısa DoT cevabı")
		}
		if b[0] == query[0] && b[1] == query[1] {
			return b, nil
		}
		// başka (eski, zaman aşımına uğramış) soruya ait cevap: atla
	}
}

// ask: upstream'in türüne göre DoH ya da DoT ile sorar
func ask(ctx context.Context, u *upstream, query []byte) ([]byte, error) {
	if u.dot == nil {
		return doh(ctx, u, query)
	}
	t0 := time.Now()
	b, err := u.dot.exchange(ctx, query)
	if err != nil {
		if ctx.Err() == nil {
			u.fails.Add(1)
		}
		return nil, err
	}
	u.note(float64(time.Since(t0).Milliseconds()))
	return b, nil
}

func (u *upstream) note(ms float64) {
	u.mu.Lock()
	if u.ms == 0 {
		u.ms = ms
	} else {
		u.ms = u.ms*0.8 + ms*0.2
	}
	u.mu.Unlock()
}

// buildTiers: seçili sağlayıcılar ve özel adresten üç katlı sunucu listesi
func buildTiers(ids []string, cu string) []*upstream {
	var list []*upstream
	sel := map[string]bool{}
	add := func(p *dnsProvider, tier int, dot bool, ips []string) {
		for _, ip := range ips {
			u := &upstream{Group: p.Name, Tier: tier}
			host := ip
			if strings.Contains(ip, ":") {
				host = "[" + ip + "]"
			}
			if dot {
				u.Name, u.Kind, u.dot = p.Name+" "+ip+" (DoT)", "DoT", newDoT(p.TLSName, ip)
			} else {
				u.Name, u.Kind, u.URL, u.client = p.Name+" "+ip, "DoH", "https://"+host+"/dns-query", ipClient(p.TLSName, ip)
			}
			list = append(list, u)
		}
	}
	for _, id := range ids {
		if p := providerByID(id); p != nil {
			sel[id] = true
			add(p, 0, false, p.IPs)
		}
	}
	if cu != "" {
		list = append(list, customUpstream(cu))
	}
	for _, id := range ids {
		if p := providerByID(id); p != nil {
			add(p, 1, true, p.IPs)
			add(p, 1, false, p.IP6)
		}
	}
	for i := range dnsProviders {
		p := &dnsProviders[i]
		if sel[p.ID] {
			continue
		}
		add(p, 2, false, p.IPs)
		add(p, 2, true, p.IPs)
		add(p, 2, false, p.IP6)
	}
	return list
}

// raceTier: bir kattaki bütün sunuculara aynı anda sorar, ilk geçerli cevabı döndürür
func raceTier(ups []*upstream, tier int, query []byte, timeout time.Duration) ([]byte, *upstream) {
	var cand []*upstream
	for _, u := range ups {
		if u.Tier == tier {
			cand = append(cand, u)
		}
	}
	if len(cand) == 0 {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	type res struct {
		b []byte
		u *upstream
	}
	ch := make(chan res, len(cand))
	for _, u := range cand {
		go func(u *upstream) {
			b, err := ask(ctx, u, query)
			if err != nil {
				b = nil
			}
			ch <- res{b, u}
		}(u)
	}
	for range cand {
		if r := <-ch; r.b != nil {
			return r.b, r.u
		}
	}
	return nil, nil
}

var tierLogMu sync.Mutex

// setTier: çalışan kat değiştiyse kayda bir satır yazılır; son çare katına girilir ya da çıkılırsa uyarı verilir
func setTier(t int) {
	old := int(curTier.Swap(int32(t)))
	if old == t {
		return
	}
	tierLogMu.Lock()
	defer tierLogMu.Unlock()
	if t > 0 {
		tierProbe.Store(time.Now().UnixNano()) // ilk kat iki dakika sonra yeniden denenir
	}
	if t == 0 {
		logQuery("DNS", "YOL", "şifreli DNS (DoH) yeniden açıldı", 0)
	} else {
		logQuery("DNS", "YOL", "DoH'a ulaşılamadı, yedek yol: "+tierNames[t], 0)
	}
	switch {
	case t == ispTier:
		go alert(tr("Şifreli DNS'e ulaşılamıyor.", "Encrypted DNS can't be reached."),
			tr("İnternetin kesilmesin diye geçici olarak sağlayıcının DNS'i kullanılıyor; bu sırada engelli siteler açılmaz. Şifreli DNS açılınca LocalDNS kendiliğinden geri döner.",
				"To keep your internet working, your provider's DNS is used for now; blocked sites won't open meanwhile. LocalDNS switches back by itself when encrypted DNS is reachable."), true)
	case old == ispTier:
		flushCache() // sağlayıcının verdiği (engel sayfası olabilecek) adresler kalmasın
		go alert(tr("Şifreli DNS geri geldi.", "Encrypted DNS is back."),
			tr("LocalDNS yeniden şifreli DNS kullanıyor; engelli siteler açılıyor.", "LocalDNS uses encrypted DNS again; blocked sites open."), false)
	}
}

// ispExchange: son çare: soruyu olduğu gibi sağlayıcının DNS sunucularına (UDP 53) iletir. Bu bilgisayarın kendi
// adresleri atlanır (LocalDNS'in kendisine sormamak için).
var ispExchange = func(query []byte) []byte {
	for _, s := range getISPDNS() {
		host := s
		if h, _, err := net.SplitHostPort(s); err == nil {
			host = h
		}
		if ip := net.ParseIP(host); ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
			continue
		}
		addr := s
		if _, _, err := net.SplitHostPort(s); err != nil {
			addr = net.JoinHostPort(s, "53")
		}
		c, err := net.DialTimeout("udp", addr, time.Second)
		if err != nil {
			continue
		}
		_ = c.SetDeadline(time.Now().Add(2 * time.Second))
		if _, err = c.Write(query); err != nil {
			c.Close()
			continue
		}
		b := make([]byte, 4096)
		k, err := c.Read(b)
		c.Close()
		if err != nil || k < 12 || b[0] != query[0] || b[1] != query[1] {
			continue
		}
		if rc := b[3] & 0x0f; rc != 0 && rc != 3 { // SERVFAIL / REFUSED: sonraki sunucu
			continue
		}
		return b[:k]
	}
	return nil
}

// tryTier: bir kattan cevap ister. Son çare katının cevabı önbelleğe alınmaz.
func tryTier(ups []*upstream, t int, query []byte, key string) ([]byte, *upstream) {
	if t == ispTier {
		return ispExchange(query), nil
	}
	b, u := raceTier(ups, t, query, tierTimeout)
	if b != nil {
		cacheStore(key, b)
	}
	return b, u
}

var tierTimeout = 2500 * time.Millisecond

// race: önce en son çalışan kattan başlar, cevap gelmezse sonraki katlara geçer.
func race(query []byte, key string) ([]byte, *upstream, error) {
	ups := getUpstreams()
	start := int(curTier.Load())
	if start > 0 {
		maybeProbeTier0(ups)
	}
	for t := start; t < dnsTiers; t++ {
		if b, u := tryTier(ups, t, query, key); b != nil {
			if u != nil {
				u.wins.Add(1)
			}
			setTier(t)
			lastUpOK.Store(time.Now().UnixNano())
			return b, u, nil
		}
	}
	// Daha önce yedek kat çalışıyordu ama artık cevap vermiyorsa üst katlar bir kez daha denenir
	for t := 0; t < start; t++ {
		if b, u := tryTier(ups, t, query, key); b != nil {
			if u != nil {
				u.wins.Add(1)
			}
			setTier(t)
			lastUpOK.Store(time.Now().UnixNano())
			return b, u, nil
		}
	}
	lastUpFail.Store(time.Now().UnixNano())
	return nil, nil, errors.New("seçili DNS sunucularına ulaşılamadı")
}

// maybeProbeTier0: yedek yoldayken iki dakikada bir arka planda ilk katı dener
func maybeProbeTier0(ups []*upstream) {
	now := time.Now().UnixNano()
	last := tierProbe.Load()
	if now-last < int64(2*time.Minute) || !tierProbe.CompareAndSwap(last, now) {
		return
	}
	go func() {
		if b, _ := raceTier(ups, 0, buildQuery("example.com"), 4*time.Second); b != nil {
			setTier(0)
			return
		}
		// Son çare katındaysak diğer şifreli yollar da denenir: hangisi açıldıysa ona dönülür
		if int(curTier.Load()) == ispTier {
			for t := 1; t < encTiers; t++ {
				if b, _ := raceTier(ups, t, buildQuery("example.com"), 4*time.Second); b != nil {
					setTier(t)
					return
				}
			}
		}
	}()
}

// dnsPath: arayüz için şu anki yol
func dnsPath() map[string]any {
	t := int(curTier.Load())
	return map[string]any{"tier": t, "name": tierNames[t]}
}
