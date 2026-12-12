package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBlockedBy(t *testing.T) {
	cases := []struct {
		safe, isp []string
		ok, want  bool
	}{
		{[]string{"66.254.114.41"}, []string{"195.175.254.2"}, true, true}, // engel sayfası
		{[]string{"66.254.114.41"}, nil, true, true},                       // sağlayıcı: ad yok
		{[]string{"1.2.3.4"}, []string{"1.2.3.4", "5.6.7.8"}, true, false}, // aynı adres
		{[]string{"1.2.3.4"}, []string{"1.2.3.99"}, true, false},           // aynı /24 (CDN)
		{[]string{"1.2.3.4"}, nil, false, false},                           // sağlayıcıya ulaşılamadı
		{nil, []string{"195.175.254.2"}, true, false},                      // güvenli DNS de bilmiyor
	}
	for i, c := range cases {
		if got := blockedBy(c.safe, c.isp, c.ok); got != c.want {
			t.Errorf("%d: %v != %v", i, got, c.want)
		}
	}
}

// Sahte sağlayıcı DNS'i: "engelli.test" için engel adresi, "yok.test" için NXDOMAIN döndürür
func fakeISP(t *testing.T) string {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pc.Close() })
	go func() {
		b := make([]byte, 1500)
		for {
			n, addr, err := pc.ReadFrom(b)
			if err != nil {
				return
			}
			q := parseQuestion(b[:n])
			out := append([]byte(nil), b[:q.end]...)
			out[2], out[3] = 0x81, 0x80
			switch q.name {
			case "engelli.test":
				binary.BigEndian.PutUint16(out[6:], 1)
				out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 195, 175, 254, 2)
			case "cdn.test", "ayni.test": // CDN: yakındaki sunucu (güvenli DNS'ten farklı) / aynı ağ
				ip := []byte{10, 9, 9, 9}
				if q.name == "ayni.test" {
					ip = []byte{66, 254, 114, 7}
				}
				binary.BigEndian.PutUint16(out[6:], 1)
				out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4)
				out = append(out, ip...)
			default:
				out[3] = 0x83
			}
			_, _ = pc.WriteTo(out, addr)
		}
	}()
	return pc.LocalAddr().String()
}

// Uçtan uca: sağlayıcı engel adresi döndürürse DNS 127.0.0.1 verir; engelsiz ada gerçek adres döner
func TestWebModeDetectsBlocked(t *testing.T) {
	isp := fakeISP(t)
	doh := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		pq := parseQuestion(q)
		out := append([]byte(nil), q[:pq.end]...)
		out[2], out[3] = 0x81, 0x80
		if pq.qtype == 1 {
			binary.BigEndian.PutUint16(out[6:], 1)
			out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 66, 254, 114, 41)
		}
		w.Header().Set("content-type", "application/dns-message")
		w.Write(out)
	}))
	defer doh.Close()
	upsMu.Lock()
	old := upstreams
	upstreams = []*upstream{{Name: "test", Group: "test", URL: doh.URL + "/dns-query", client: doh.Client()}}
	upsMu.Unlock()
	defer func() { upsMu.Lock(); upstreams = old; upsMu.Unlock(); flushCache() }()
	flushCache()
	resetWebBlock()
	defer resetWebBlock()
	setISPDNS([]string{isp})
	defer setISPDNS(nil)
	webOn.Store(true)
	overrideOn.Store(true)
	defer func() { webOn.Store(false); overrideOn.Store(false) }()
	// Sertifika denetimi: yalnızca CDN'in yakın sunucusu (10.9.9.9) bu ad için geçerli sertifika sunar
	oldTLS := tlsCheck
	tlsCheck = func(ip, name string) bool { return ip == "10.9.9.9" && name == "cdn.test" }
	defer func() { tlsCheck = oldTLS }()

	if ips, ok := plainLookup([]string{isp}, "engelli.test"); !ok || len(ips) != 1 || ips[0] != "195.175.254.2" {
		t.Fatalf("sağlayıcı cevabı okunamadı: %v %v", ips, ok)
	}
	if ips, ok := plainLookup([]string{isp}, "yok.test"); !ok || len(ips) != 0 {
		t.Fatalf("NXDOMAIN cevabı okunamadı: %v %v", ips, ok)
	}
	if got := parseA(answer(buildQuery("engelli.test"))); len(got) != 1 || got[0] != "127.0.0.1" {
		t.Fatalf("engelli ad tünele verilmeliydi: %v", got)
	}
	if !isOverridden("engelli.test") {
		t.Fatal("443 dinleyicisi engelli adı kabul etmeli")
	}
	// Sağlayıcı ad yok diyor ama güvenli DNS biliyor: engelli
	if got := parseA(answer(buildQuery("yok.test"))); len(got) != 1 || got[0] != "127.0.0.1" {
		t.Fatalf("NXDOMAIN ile engellenen ad tünele verilmeliydi: %v", got)
	}
	// CDN: adresler farklı ama sağlayıcının sunucusu geçerli sertifika sunuyor → engel değil, yakın sunucu verilir
	if got := parseA(answer(buildQuery("cdn.test"))); len(got) != 1 || got[0] != "10.9.9.9" {
		t.Fatalf("CDN adı sağlayıcının yakın sunucusuyla dönmeli: %v", got)
	}
	if isOverridden("cdn.test") || mustSplit("cdn.test") {
		t.Fatal("CDN adı tünele alınmamalı")
	}
	q6 := buildQuery("cdn.test")
	q6[len(q6)-3] = 28 // AAAA
	if out := answer(q6); len(out) < 12 || binary.BigEndian.Uint16(out[6:]) != 0 {
		t.Fatal("yakın sunucu kullanılan adda AAAA boş dönmeli (IPv4'e gitsin)")
	}
	if got := connectIPs("cdn.test"); len(got) != 1 || got[0] != "10.9.9.9" {
		t.Fatalf("proxy de yakın sunucuya bağlanmalı: %v", got)
	}
	// Aynı /24: sertifika denetimine gerek kalmadan engel değil
	if got := parseA(answer(buildQuery("ayni.test"))); len(got) != 1 || got[0] != "66.254.114.7" {
		t.Fatalf("aynı ağdaki sağlayıcı adresi kullanılmalı: %v", got)
	}
	if !mustSplit("engelli.test") || !mustSplit("cdn.discordapp.com") {
		t.Fatal("engelli ad ve Discord bölünerek açılmalı")
	}
	// Sağlayıcıya ulaşılamıyorsa engel sayılmaz, gerçek adres döner
	setISPDNS([]string{"127.0.0.1:1"})
	if got := parseA(answer(buildQuery("baska.test"))); len(got) != 1 || got[0] != "66.254.114.41" {
		t.Fatalf("engelsiz ad gerçek adresle dönmeli: %v", got)
	}
	if isOverridden("baska.test") {
		t.Fatal("engelsiz ad yönlendirilmemeli")
	}
}

// Engelli bulunan bir adın http:// isteği yerel 80 dinleyicisinden iletilir; diğer adlar reddedilir
func TestHTTP80ForwardsBlockedOnly(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "ok %s", r.URL.Path)
	}))
	defer ts.Close()
	host := strings.TrimPrefix(ts.URL, "http://") // 127.0.0.1:port
	webOn.Store(true)
	defer webOn.Store(false)
	defer resetWebBlock()
	blockMu.Lock()
	v := &blockVerdict{done: make(chan struct{}), blocked: true, exp: time.Now().Add(time.Minute)}
	close(v.done)
	blockMap["127.0.0.1"] = v
	blockMu.Unlock()

	ln, _ := net.Listen("tcp4", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go handleHTTP80(c)
		}
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	fmt.Fprintf(c, "GET /sayfa HTTP/1.1\r\nHost: %s\r\n\r\n", host)
	resp, err := http.ReadResponse(bufio.NewReader(c), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	if string(b) != "ok /sayfa" {
		t.Fatalf("yanlış cevap: %q", b)
	}

	c2, _ := net.Dial("tcp", ln.Addr().String())
	defer c2.Close()
	fmt.Fprintf(c2, "GET / HTTP/1.1\r\nHost: engelsiz.test\r\n\r\n")
	_ = c2.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := http.ReadResponse(bufio.NewReader(c2), nil); err == nil {
		t.Fatal("engelli olmayan ad iletilmemeliydi")
	}
}
