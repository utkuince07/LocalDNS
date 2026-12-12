package main

import (
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetDNSServers(t *testing.T) {
	defer setDNSServers([]string{defaultDNS}, "")
	ids, cu, err := setDNSServers([]string{"google", "quad9", "google", "yok"}, "")
	if err != nil || strings.Join(ids, ",") != "google,quad9" || cu != "" {
		t.Fatalf("seçim yanlış: %v %q %v", ids, cu, err)
	}
	if n := tier0Count(); n != 4 { // ilk katta her sağlayıcının iki DoH adresi
		t.Fatalf("%d sunucu", n)
	}
	if dnsLabel() != "Google + Quad9" {
		t.Fatalf("etiket: %q", dnsLabel())
	}
	// Hiçbiri seçilmezse Cloudflare
	ids, _, _ = setDNSServers(nil, "")
	if strings.Join(ids, ",") != "cloudflare" {
		t.Fatalf("varsayılan yok: %v", ids)
	}
	// Yalnızca özel adres
	ids, cu, err = setDNSServers(nil, "https://dns.ornek.com")
	if err != nil || len(ids) != 0 || cu != "https://dns.ornek.com/dns-query" || tier0Count() != 1 {
		t.Fatalf("özel adres: %v %q %v", ids, cu, err)
	}
	for _, bad := range []string{"http://dns.ornek.com", "dns.ornek.com", "https://", "https://a:b@x.com/"} {
		if _, _, err := setDNSServers([]string{"google"}, bad); err == nil {
			t.Fatalf("geçersiz adres kabul edildi: %s", bad)
		}
	}
}

func TestIPClientVerifiesName(t *testing.T) {
	ts := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer ts.Close()
	pool := x509.NewCertPool()
	pool.AddCert(ts.Certificate())
	dohRoots = pool
	defer func() { dohRoots = nil }()
	// httptest sertifikası example.com ve 127.0.0.1 için
	if _, err := ipClient("example.com", "10.9.9.9").Get(ts.URL); err != nil {
		t.Fatalf("doğru adla reddedildi: %v", err)
	}
	if _, err := ipClient("dns.google", "127.0.0.1").Get(ts.URL); err != nil {
		t.Fatalf("doğru IP ile reddedildi: %v", err)
	}
	if _, err := ipClient("dns.google", "10.9.9.9").Get(ts.URL); err == nil {
		t.Fatal("başka bir ada ait sertifika kabul edildi")
	}
	dohRoots = x509.NewCertPool() // güvenilmeyen kök
	if _, err := ipClient("example.com", "127.0.0.1").Get(ts.URL); err == nil {
		t.Fatal("güvenilmeyen sertifika kabul edildi")
	}
}

func tier0Count() int {
	n := 0
	for _, u := range getUpstreams() {
		if u.Tier == 0 {
			n++
		}
	}
	return n
}
