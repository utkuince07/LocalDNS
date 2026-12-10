package main

import (
	"bytes"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Her yöntemle parçalanan ClientHello'yu gerçek bir TLS sunucusu kabul etmeli ve sayfa açılmalı
func TestStrategiesHandshake(t *testing.T) {
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "merhaba")
	}))
	defer ts.Close()
	srv := strings.TrimPrefix(ts.URL, "https://")
	for _, st := range strategies {
		t.Run(st.id, func(t *testing.T) {
			ln, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			var segs int
			go func() { // aradaki tünel: ClientHello'yu bu yöntemle gönderir
				c, err := ln.Accept()
				if err != nil {
					return
				}
				hello, err := readHello(c, nil)
				if err != nil {
					c.Close()
					return
				}
				segs = len(planFor(st.id)(hello))
				up, err := net.Dial("tcp4", srv)
				if err != nil {
					c.Close()
					return
				}
				if err := sendHello(up, hello, st.id); err != nil {
					c.Close()
					up.Close()
					return
				}
				pipe(c, up)
			}()
			tr := &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "cok-uzun-bir-alan-adi.example.com"},
				DialTLSContext:  nil,
				Dial:            func(_, _ string) (net.Conn, error) { return net.Dial("tcp4", ln.Addr().String()) },
			}
			defer tr.CloseIdleConnections()
			resp, err := (&http.Client{Transport: tr}).Get("https://cok-uzun-bir-alan-adi.example.com/")
			if err != nil {
				t.Fatalf("%s: %v", st.id, err)
			}
			b, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if string(b) != "merhaba" {
				t.Fatalf("%s: yanlış cevap %q", st.id, b)
			}
			t.Logf("%s: %d parça", st.id, segs)
		})
	}
}

func helloFor(t *testing.T, name string) []byte {
	a, b := net.Pipe()
	go func() { _ = tls.Client(a, &tls.Config{ServerName: name, InsecureSkipVerify: true}).Handshake() }()
	h, err := readHello(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.Close()
	b.Close()
	return h
}

func TestPlans(t *testing.T) {
	h := helloFor(t, "discord.com")
	s, e, ok := sniRange(h)
	if !ok || string(h[s:e]) != "discord.com" {
		t.Fatalf("sniRange yanlış: %v %q", ok, h[s:e])
	}
	for _, id := range []string{"tcp", "disorder", "sni", "plain"} { // bölme: birleşince aynı veri
		var all []byte
		for _, sg := range planFor(id)(h) {
			all = append(all, sg.b...)
		}
		if !bytes.Equal(all, h) {
			t.Fatalf("%s: parçalar birleşince ClientHello'yu vermiyor", id)
		}
	}
	if n := len(planSNI(h)); n != len("discord.com")+2 {
		t.Fatalf("sni: %d parça", n)
	}
	if p := planDisorder(h); !p[0].lazy || len(p[0].b) != 1 {
		t.Fatal("disorder: ilk bayt TTL=1 ile gitmeli")
	}
	// recsni: kayıtlar birleşince (başlıklar atılınca) aynı yük
	var payload []byte
	raw := []byte{}
	for _, sg := range planRecordSNI(h) {
		raw = append(raw, sg.b...)
	}
	for o := 0; o+5 <= len(raw); {
		l := int(raw[o+3])<<8 | int(raw[o+4])
		payload = append(payload, raw[o+5:o+5+l]...)
		o += 5 + l
	}
	if !bytes.Equal(payload, h[5:]) {
		t.Fatal("recsni: kayıt yükü bozuk")
	}
}

// Sıra bozmada TTL bir parça için 1 yapılır, sonra eski değerine döner
func TestTTLRestored(t *testing.T) {
	ln, _ := net.Listen("tcp4", "127.0.0.1:0")
	defer ln.Close()
	go func() {
		c, err := ln.Accept()
		if err == nil {
			io.Copy(io.Discard, c)
		}
	}()
	c, err := net.Dial("tcp4", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	before := getTTL(c)
	if before <= 1 {
		t.Fatalf("TTL okunamadı: %d", before)
	}
	if err := sendHello(c, helloFor(t, "example.com"), "disorder"); err != nil {
		t.Fatal(err)
	}
	if after := getTTL(c); after != before {
		t.Fatalf("TTL geri alınmadı: %d -> %d", before, after)
	}
}

func TestStratsOrder(t *testing.T) {
	learnMu.Lock()
	old := stratWins
	stratWins = map[string]int{"sni": 5, "tcp": 2}
	learnMu.Unlock()
	defer func() { learnMu.Lock(); stratWins = old; learnMu.Unlock() }()
	o := strats("")
	if o[0] != "sni" || o[1] != "tcp" || len(o) != len(strategies) {
		t.Fatalf("genel başarıya göre sıralanmalı: %v", o)
	}
	if o := strats("disorder"); o[0] != "disorder" || o[1] != "sni" {
		t.Fatalf("bu ailede çalışan önce gelmeli: %v", o)
	}
}
