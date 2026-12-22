package main

import (
	"bufio"
	"net"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
)

// Testlerdeki sahte sunucular 127.0.0.1'de: proxy'nin yerel adres yasağı testlerde kapalı.
func TestMain(m *testing.M) {
	allowLoopbackTargets = true
	os.Exit(m.Run())
}

func TestProxyTargetsDropsLocal(t *testing.T) {
	allowLoopbackTargets = false
	defer func() { allowLoopbackTargets = true }()
	in := []string{"127.0.0.1", "104.16.1.1", "0.0.0.0", "::1", "169.254.169.254", "fe80::1", "192.168.1.10", "2606:4700::1", "x"}
	got := proxyTargets(in)
	want := []string{"104.16.1.1", "192.168.1.10", "2606:4700::1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if in[0] != "127.0.0.1" {
		t.Fatal("girdi dizisi değiştirildi")
	}
}

func TestPublicTargetsDropsHomeNetwork(t *testing.T) {
	in := []string{"192.168.1.1", "10.0.0.5", "172.20.1.1", "100.100.1.1", "fd00::1", "104.16.1.1", "172.32.0.1", "2606:4700::1"}
	got := publicTargets(in)
	want := []string{"104.16.1.1", "172.32.0.1", "2606:4700::1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestProxyRefusesLoopbackConnect(t *testing.T) {
	allowLoopbackTargets = false
	defer func() { allowLoopbackTargets = true }()
	a, b := net.Pipe()
	defer a.Close()
	go handleConnect(b)
	_, _ = a.Write([]byte("CONNECT 127.0.0.1:8053 HTTP/1.1\r\nHost: 127.0.0.1:8053\r\n\r\n"))
	resp, err := http.ReadResponse(bufio.NewReader(a), nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 403 {
		t.Fatalf("kendi adresine CONNECT kabul edildi: %d", resp.StatusCode)
	}
}

func TestAPIKeyRequired(t *testing.T) {
	cases := []struct {
		method, path, key string
		want              int
	}{
		{"GET", "/api/stats", "", 401},
		{"GET", "/api/stats", "1", 401},
		{"GET", "/api/report", strings.Repeat("0", 64), 401},
		{"POST", "/api/dns", "1", 401},
		{"POST", "/api/quit", "", 401},
		{"GET", "/api/ping", "", 200},
	}
	for _, c := range cases {
		r, _ := http.NewRequest(c.method, "http://127.0.0.1:8053"+c.path, strings.NewReader("{}"))
		r.Host = "127.0.0.1:8053"
		if c.key != "" {
			r.Header.Set("x-localdns", c.key)
		}
		w := &recorder{h: http.Header{}}
		apiHandler(w, r)
		if w.code != c.want {
			t.Errorf("%s %s anahtar=%q: %d, beklenen %d", c.method, c.path, c.key, w.code, c.want)
		}
	}
	// doğru anahtarla geçer
	r, _ := http.NewRequest("GET", "http://127.0.0.1:8053/api/history", nil)
	r.Host = "127.0.0.1:8053"
	r.Header.Set("x-localdns", apiKey)
	w := &recorder{h: http.Header{}}
	setupDirs(t)
	apiHandler(w, r)
	if w.code != 200 {
		t.Fatalf("doğru anahtar reddedildi: %d", w.code)
	}
	if w.h.Get("x-frame-options") != "DENY" {
		t.Fatal("çerçeve koruması başlığı yok")
	}
}

func TestKeyFilePrivate(t *testing.T) {
	setupDirs(t)
	// eski dosya bağlantı (symlink) olarak bırakılmışsa hedefine yazılmamalı
	target := dataDir + "/hedef"
	_ = os.WriteFile(target, []byte("dokunma"), 0o644)
	_ = os.MkdirAll(secureDir(), 0o700)
	_ = os.Symlink(target, keyFile())
	writeKeyFile()
	if b, _ := os.ReadFile(target); string(b) != "dokunma" {
		t.Fatal("anahtar bağlantının hedefine yazıldı")
	}
	if readKeyFile() != apiKey {
		t.Fatal("anahtar okunamadı")
	}
	if fi, err := os.Stat(keyFile()); err != nil || fi.Mode().Perm()&0o077 != 0 {
		t.Fatalf("anahtar dosyası başkalarına açık: %v", fi.Mode())
	}
}

type recorder struct {
	h    http.Header
	code int
}

func (r *recorder) Header() http.Header { return r.h }
func (r *recorder) Write(b []byte) (int, error) {
	if r.code == 0 {
		r.code = 200
	}
	return len(b), nil
}
func (r *recorder) WriteHeader(c int) { r.code = c }
