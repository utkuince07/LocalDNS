package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Düz http:// isteği proxy üzerinden iletilir (önceden 405 dönüyordu)
func TestProxyForwardsPlainHTTP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "merhaba %s", r.URL.Path)
	}))
	defer ts.Close()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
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
			go handleConnect(c)
		}
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	for _, p := range []string{"/a", "/b"} { // aynı bağlantıda iki istek (keep-alive)
		fmt.Fprintf(c, "GET %s%s HTTP/1.1\r\nHost: %s\r\nProxy-Connection: keep-alive\r\n\r\n", ts.URL, p, strings.TrimPrefix(ts.URL, "http://"))
		resp, err := http.ReadResponse(br, nil)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if string(b) != "merhaba "+p {
			t.Fatalf("yanlış cevap: %q", b)
		}
	}
}

func TestPAC(t *testing.T) {
	p := pac()
	if !strings.Contains(p, "192\\.168") || !strings.Contains(p, "PROXY 127.0.0.1:") {
		t.Fatalf("tüm siteler betiği bekleniyordu: %s", p)
	}
}
