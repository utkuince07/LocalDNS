package main

import (
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestNormalizeHost(t *testing.T) {
	ok := map[string]string{
		"pornhub.com":                      "pornhub.com",
		"  https://www.Stripchat.com/x?y ": "www.stripchat.com",
		"http://user@ornek.com:8080/":      "ornek.com",
		"ornek.com.":                       "ornek.com",
	}
	for in, want := range ok {
		if got, err := normalizeHost(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "localhost", "1.2.3.4", "a b.com", "ornek.com/<script>", "xn--..com\x00"} {
		if got, err := normalizeHost(in); err == nil && strings.ContainsAny(got, " <>\x00") || in == "" && err == nil || in == "localhost" && err == nil || in == "1.2.3.4" && err == nil {
			t.Errorf("%q kabul edilmemeliydi: %q", in, got)
		}
	}
}

// Uçtan uca: güvenli DNS adresi verir, sunucu her yöntemle cevap verir, doğrudan bağlantı da açılır.
// Kapalı portta ise sonuç "IP engeli" olmalı.
func TestSiteTest(t *testing.T) {
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") }))
	defer ts.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(ts.URL, "https://"))
	doh := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		pq := parseQuestion(q)
		out := append([]byte(nil), q[:pq.end]...)
		out[2], out[3] = 0x81, 0x80
		if pq.qtype == 1 {
			binary.BigEndian.PutUint16(out[6:], 1)
			out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 127, 0, 0, 1)
		}
		w.Header().Set("content-type", "application/dns-message")
		w.Write(out)
	}))
	defer doh.Close()
	upsMu.Lock()
	oldUps := upstreams
	upstreams = []*upstream{{Name: "test", Group: "test", URL: doh.URL + "/dns-query", client: doh.Client()}}
	upsMu.Unlock()
	defer func() { upsMu.Lock(); upstreams = oldUps; upsMu.Unlock(); flushCache() }()
	flushCache()
	oldPort, oldISP := siteTestPort, siteISPDNS
	defer func() { siteTestPort, siteISPDNS = oldPort, oldISP }()
	siteISPDNS = func() []string { return nil }

	siteTestPort, _ = strconv.Atoi(port)
	r := siteTest("site.test")
	if !r.TCPOK || r.IP != "127.0.0.1" || !r.DirectOK || r.Kind != "ok" {
		t.Fatalf("rapor: %+v", r)
	}
	if len(r.Strats) != len(strategies)-1 {
		t.Fatalf("%d yöntem denendi", len(r.Strats))
	}
	for _, s := range r.Strats {
		if !s.OK {
			t.Errorf("%s başarısız: %s", s.ID, s.Res)
		}
	}

	c, _ := net.Listen("tcp4", "127.0.0.1:0")
	_, cport, _ := net.SplitHostPort(c.Addr().String())
	c.Close()
	siteTestPort, _ = strconv.Atoi(cport)
	if r := siteTest("site.test"); r.TCPOK || r.Kind != "ip" || len(r.Strats) != 0 {
		t.Fatalf("kapalı port: %+v", r)
	}
}
