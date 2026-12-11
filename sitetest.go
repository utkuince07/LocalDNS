package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Site testi: bir sitenin neden açılmadığını adım adım bulur. Sağlayıcının DNS'i ile güvenli DNS karşılaştırılır,
// sitenin adresine TCP ile bağlanılır, ClientHello her yöntemle ayrı ayrı gönderilir ve son olarak hiçbir yöntem
// kullanmadan doğrudan TLS bağlantısı denenir. Sonuç kayda da yazılır (kullanıcı kopyalayıp paylaşabilir).

type stratResult struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Res  string `json:"res"`
	Ms   int64  `json:"ms"`
}

type siteReport struct {
	Host        string        `json:"host"`
	ISPServers  []string      `json:"ispServers"`
	ISP         []string      `json:"isp"`
	ISPAnswered bool          `json:"ispAnswered"`
	DoH         []string      `json:"doh"`
	DNSBlocked  bool          `json:"dnsBlocked"`
	IP          string        `json:"ip"`
	TCP         string        `json:"tcp"`
	TCPOK       bool          `json:"tcpOk"`
	Direct      string        `json:"direct"`
	DirectOK    bool          `json:"directOk"`
	Strats      []stratResult `json:"strats"`
	Kind        string        `json:"kind"` // ok | dns | sni | dpi | ip | nodns
	Verdict     string        `json:"verdict"`
	Error       string        `json:"error,omitempty"`
	PhoneDNS    *bool         `json:"phoneDns,omitempty"`    // telefon: tarayıcı bu adı LocalDNS'e sordu mu
	PhoneTunnel string        `json:"phoneTunnel,omitempty"` // telefon: son tünel sonucu
}

// works: işe yarayan yöntemlerin adları
func (r siteReport) works() []string {
	var out []string
	for _, s := range r.Strats {
		if s.OK {
			out = append(out, s.Name)
		}
	}
	return out
}

var (
	siteTestMu   sync.Mutex
	siteTestPort = 443              // testlerde değiştirilir
	siteISPDNS   = systemDNSServers // testlerde değiştirilir
)

// normalizeHost: "https://www.ornek.com/yol" gibi yazılanlardan ad çıkarır.
func normalizeHost(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if i := strings.LastIndexByte(s, '@'); i >= 0 {
		s = s[i+1:]
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		s = h
	}
	s = strings.Trim(s, ".")
	bad := len(s) == 0 || len(s) > 253 || !strings.Contains(s, ".") || net.ParseIP(s) != nil
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			bad = true
		}
	}
	if bad {
		return "", errors.New("geçerli bir site adresi yaz (ör. ornek.com)")
	}
	return s, nil
}

// makeHello: ad için gerçek bir TLS ClientHello üretir (Go'nun TLS istemcisiyle, tarayıcıdaki gibi h2 isteyerek).
func makeHello(host string) ([]byte, error) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	go func() {
		_ = tls.Client(a, &tls.Config{ServerName: host, NextProtos: []string{"h2", "http/1.1"}, InsecureSkipVerify: true}).Handshake()
	}()
	_ = b.SetReadDeadline(time.Now().Add(3 * time.Second))
	return readHello(b, nil)
}

func siteTest(host string) siteReport {
	r := siteReport{Host: host}
	applog("--- Site testi: %s ---", host)

	// 1) DNS: sağlayıcı ile güvenli DNS aynı adresi mi veriyor?
	r.ISPServers = siteISPDNS()
	r.ISP, r.ISPAnswered = plainLookup(r.ISPServers, host)
	r.DoH = lookupIPs(host)
	sort.Strings(r.ISP)
	sort.Strings(r.DoH)
	r.DNSBlocked = blockedBy(r.DoH, r.ISP, r.ISPAnswered)
	switch {
	case len(r.ISPServers) == 0:
		applog("    Sağlayıcı DNS'i: bulunamadı")
	case !r.ISPAnswered:
		applog("    Sağlayıcı DNS'i (%s): cevap vermedi", strings.Join(r.ISPServers, ", "))
	case len(r.ISP) == 0:
		applog("    Sağlayıcı DNS'i (%s): adres yok (ad engellenmiş olabilir)", strings.Join(r.ISPServers, ", "))
	default:
		applog("    Sağlayıcı DNS'i (%s): %s", strings.Join(r.ISPServers, ", "), strings.Join(r.ISP, ", "))
	}
	applog("    Güvenli DNS (%s): %s", dnsLabel(), orNone(r.DoH))
	ips := r.DoH
	if len(ips) == 0 {
		ips = lookupIP6(host)
	}
	if len(ips) == 0 {
		r.Kind = "nodns"
		r.Verdict = "Güvenli DNS bu adı çözemedi. Adresi doğru yazdığından emin ol; Ayarlar'dan başka bir DNS sunucusu seçip yeniden dene."
		applog("    Sonuç: %s", r.Verdict)
		return r
	}

	// 2) Sitenin adresine TCP bağlantısı (IP engeli var mı?)
	d := &dialer{ips: ips, port: siteTestPort}
	t0 := time.Now()
	c, err := d.dial()
	if err != nil && net.ParseIP(ips[0]).To4() != nil {
		if v6 := lookupIP6(host); len(v6) > 0 {
			d = &dialer{ips: v6, port: siteTestPort}
			if c2, err2 := d.dial(); err2 == nil {
				c, err = c2, nil
				applog("    IPv4 adresine bağlanılamadı, IPv6 çalışıyor")
			}
		}
	}
	if err != nil {
		r.TCP = err.Error()
		r.Kind = "ip"
		r.Verdict = "Sitenin adresine hiç bağlanılamıyor: sağlayıcın sitenin IP adresini engelliyor ya da site şu an kapalı. " +
			"Bu engel ad gizleme yöntemleriyle aşılamaz; LocalDNS bu siteyi bu bağlantıda açamaz."
		applog("    TCP bağlantısı (%s:443): %s", strings.Join(ips, ", "), r.TCP)
		applog("    Sonuç: %s", r.Verdict)
		return r
	}
	c.Close()
	r.TCPOK, r.IP = true, d.good
	r.TCP = fmt.Sprintf("bağlandı (%d ms)", time.Since(t0).Milliseconds())
	applog("    TCP bağlantısı (%s:443): %s", r.IP, r.TCP)

	// 3) Her yöntem ayrı bağlantıda (aynı anda): sunucu ServerHello ile cevap veriyor mu?
	hello, err := makeHello(host)
	if err != nil {
		r.Error = "ClientHello üretilemedi: " + err.Error()
		return r
	}
	for _, st := range strategies {
		if st.id != "plain" {
			r.Strats = append(r.Strats, stratResult{ID: st.id, Name: st.tr})
		}
	}
	var wg sync.WaitGroup
	for i := range r.Strats {
		wg.Add(1)
		go func(sr *stratResult) {
			defer wg.Done()
			t0 := time.Now()
			up, err := d.dial()
			if err == nil {
				_, err = tryHello(up, hello, sr.ID, 4*time.Second)
				up.Close()
			}
			sr.Ms = time.Since(t0).Milliseconds()
			if err != nil {
				sr.Res = err.Error()
			} else {
				sr.OK, sr.Res = true, "açıldı"
			}
		}(&r.Strats[i])
		time.Sleep(40 * time.Millisecond) // aynı anda onlarca bağlantı açılmasın
	}
	wg.Wait()
	var works []string
	for _, s := range r.Strats {
		applog("    Yöntem %-8s %-28s %s (%d ms)", s.ID, s.Name, s.Res, s.Ms)
		if s.OK {
			works = append(works, s.Name)
		}
	}

	// 4) Hiçbir yöntem kullanmadan doğrudan TLS (en son: bazı DPI'lar engelledikten sonra adresi bir süre keser)
	t0 = time.Now()
	r.DirectOK, r.Direct = directTLS(r.IP, host)
	applog("    Doğrudan bağlantı (yöntemsiz): %s (%d ms)", r.Direct, time.Since(t0).Milliseconds())

	switch {
	case r.DirectOK && r.DNSBlocked:
		r.Kind = "dns"
		r.Verdict = "Site yalnızca DNS ile engellenmiş. Web modu bu siteyi açar; açılmıyorsa tarayıcıyı tamamen kapatıp yeniden aç, tarayıcının VPN'i ve \"güvenli DNS\" ayarı kapalı olsun."
	case r.DirectOK:
		r.Kind = "ok"
		r.Verdict = "Bu bilgisayardan siteye engelsiz bağlanılıyor. Tarayıcıda açılmıyorsa tarayıcının VPN'ini ve \"güvenli DNS\" ayarını kapatıp tarayıcıyı yeniden aç."
	case len(works) > 0:
		r.Kind = "sni"
		r.Verdict = "Site, adına (SNI) bakılarak engelleniyor. LocalDNS şu yöntemlerle açabiliyor: " + strings.Join(works, ", ") + ". Web modunda tarayıcı bu siteye tünelden bağlanır."
	default:
		r.Kind = "dpi"
		r.Verdict = "Site engelli ve LocalDNS'in yöntemlerinin hiçbiri bu bağlantıda işe yaramadı (sağlayıcının DPI'ı bu yöntemleri tanıyor)."
	}
	applog("    Sonuç: %s", r.Verdict)
	return r
}

// directTLS: hiçbir yöntem kullanmadan tam TLS bağlantısı (sertifika denetimiyle)
func directTLS(ip, host string) (bool, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	td := &tls.Dialer{NetDialer: &net.Dialer{Timeout: 4 * time.Second}, Config: &tls.Config{ServerName: host, NextProtos: []string{"h2", "http/1.1"}}}
	c, err := td.DialContext(ctx, "tcp", net.JoinHostPort(ip, strconv.Itoa(siteTestPort)))
	if err == nil {
		c.Close()
		return true, "açıldı"
	}
	var cv *tls.CertificateVerificationError
	var ui x509.UnknownAuthorityError
	var hn x509.HostnameError
	if errors.As(err, &cv) || errors.As(err, &ui) || errors.As(err, &hn) {
		return true, "sunucuya ulaşıldı (sertifika: " + err.Error() + ")"
	}
	var ne net.Error
	if (errors.As(err, &ne) && ne.Timeout()) || errors.Is(err, context.DeadlineExceeded) {
		return false, "zaman aşımı (bağlantı yolda düşürülüyor)"
	}
	s := err.Error()
	if strings.Contains(s, "reset") || strings.Contains(s, "EOF") || strings.Contains(s, "forcibly closed") {
		return false, "bağlantı kesildi (engel)"
	}
	return false, s
}

func orNone(l []string) string {
	if len(l) == 0 {
		return "adres yok"
	}
	return strings.Join(l, ", ")
}
