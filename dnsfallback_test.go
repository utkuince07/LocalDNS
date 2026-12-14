package main

import (
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestBuildTiers(t *testing.T) {
	ups := buildTiers([]string{"cloudflare"}, "")
	n := [dnsTiers]int{}
	dot := 0
	for _, u := range ups {
		n[u.Tier]++
		if u.Kind == "DoT" {
			dot++
			if u.Tier == 0 {
				t.Fatal("DoT ilk katta olmamalı")
			}
		}
		if u.Tier == 2 && u.Group == "Cloudflare" {
			t.Fatal("seçili sağlayıcı yedek katta tekrar edilmemeli")
		}
	}
	if n[0] != 2 || n[1] != 3 || n[2] != 15 || dot != 8 {
		t.Fatalf("katlar %v, DoT %d", n, dot)
	}
	for _, u := range ups {
		if u.Kind == "DoH" && strings.Contains(u.URL, "::") && !strings.Contains(u.URL, "[") {
			t.Fatalf("IPv6 adresi köşeli parantezsiz: %s", u.URL)
		}
	}
}

// DoH çalışmıyorsa DoT'a geçilir, çalışan yol hatırlanır
func TestRaceFallsBackToDoT(t *testing.T) {
	var dohHits atomic.Int32
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dohHits.Add(1)
		w.WriteHeader(503)
	}))
	defer bad.Close()

	ts := httptest.NewUnstartedServer(http.NotFoundHandler())
	ts.StartTLS() // yalnızca sertifikası için
	defer ts.Close()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: ts.TLS.Certificates})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var dotQ atomic.Int32
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				for {
					var l [2]byte
					if _, err := io.ReadFull(c, l[:]); err != nil {
						return
					}
					q := make([]byte, binary.BigEndian.Uint16(l[:]))
					if _, err := io.ReadFull(c, q); err != nil {
						return
					}
					dotQ.Add(1)
					q[2] |= 0x80
					c.Write(append([]byte{l[0], l[1]}, q...))
				}
			}(c)
		}
	}()
	pool := ts.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	dohRoots = pool
	defer func() { dohRoots = nil }()

	d := newDoT("example.com", "127.0.0.1")
	d.addr = ln.Addr().String()
	upsMu.Lock()
	old := upstreams
	upstreams = []*upstream{
		{Name: "bozuk", Group: "x", Kind: "DoH", URL: bad.URL, client: bad.Client()},
		{Name: "dot", Group: "x", Kind: "DoT", Tier: 1, dot: d},
	}
	upsMu.Unlock()
	defer func() {
		upsMu.Lock()
		upstreams = old
		upsMu.Unlock()
		curTier.Store(0)
	}()
	curTier.Store(0)

	if _, u, err := race(buildQuery("a.example"), "\x00t1"); err != nil || u.Kind != "DoT" {
		t.Fatalf("yedek yol kullanılmadı: %v %v", u, err)
	}
	if curTier.Load() != 1 {
		t.Fatal("çalışan kat hatırlanmadı")
	}
	h := dohHits.Load()
	if _, u, err := race(buildQuery("b.example"), "\x00t2"); err != nil || u.Kind != "DoT" {
		t.Fatalf("ikinci soru: %v %v", u, err)
	}
	if dohHits.Load() != h {
		t.Fatal("hatırlanan yol varken bozuk DoH yeniden beklenmemeli")
	}
	if dotQ.Load() != 2 {
		t.Fatalf("DoT soru sayısı %d", dotQ.Load())
	}
	if p := dnsPath(); p["tier"] != 1 {
		t.Fatalf("yol %v", p)
	}
}

// Sertifika adı tutmayan DoT sunucusu reddedilir
func TestDoTVerifiesName(t *testing.T) {
	ts := httptest.NewUnstartedServer(http.NotFoundHandler())
	ts.StartTLS()
	defer ts.Close()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: ts.TLS.Certificates})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(io.Discard, c); c.Close() }()
		}
	}()
	dohRoots = ts.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	defer func() { dohRoots = nil }()
	d := newDoT("dns.google", "10.9.9.9")
	d.addr = ln.Addr().String()
	u := &upstream{Kind: "DoT", dot: d}
	if _, err := ask(t.Context(), u, buildQuery("x.example")); err == nil {
		t.Fatal("yanlış adlı sertifika kabul edildi")
	}
}

// Şifreli yolların hepsi düşerse son çare olarak sağlayıcının DNS'i kullanılır; cevap önbelleğe alınmaz.
func TestISPLastResortTier(t *testing.T) {
	upsMu.Lock()
	old := upstreams
	upstreams = nil // hiçbir şifreli sunucu yok: hepsi "ulaşılamıyor"
	upsMu.Unlock()
	oldX := ispExchange
	defer func() {
		upsMu.Lock()
		upstreams = old
		upsMu.Unlock()
		ispExchange = oldX
		curTier.Store(0)
	}()
	curTier.Store(0)
	called := 0
	ispExchange = func(q []byte) []byte { called++; return append([]byte(nil), q...) }
	b, u, err := race(buildQuery("isp.example"), "\x00isp")
	if err != nil || b == nil || u != nil || called != 1 {
		t.Fatalf("son çare kullanılmadı: err=%v u=%v called=%d", err, u, called)
	}
	if curTier.Load() != ispTier {
		t.Fatalf("kat %d, beklenen %d", curTier.Load(), ispTier)
	}
	cacheMu.Lock()
	_, cached := cache["\x00isp"]
	cacheMu.Unlock()
	if cached {
		t.Fatal("sağlayıcı cevabı önbelleğe alındı")
	}
	ispExchange = func([]byte) []byte { return nil }
	if _, _, err := race(buildQuery("yok.example"), "\x00yok"); err == nil {
		t.Fatal("hiçbir yol yokken hata dönmeli")
	}
}
