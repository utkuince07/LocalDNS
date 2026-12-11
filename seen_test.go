package main

import "testing"

// Site testi telefonda "tarayıcı bu adı LocalDNS'e sordu mu" sorusunu kayıttan cevaplar
func TestSeenHost(t *testing.T) {
	logQuery("www.ornek-gorulen.com", "A", "cloudflare", 3)
	logQuery("ornek-gorulen.com:443", "TÜNEL", "BAŞARISIZ: 8 yöntem denendi", 900)
	dns, tun := seenHost("ornek-gorulen.com")
	if !dns || tun != "BAŞARISIZ: 8 yöntem denendi" {
		t.Fatalf("görülmeliydi: %v %q", dns, tun)
	}
	if dns, tun := seenHost("hic-sorulmayan.com"); dns || tun != "" {
		t.Fatalf("görülmemeliydi: %v %q", dns, tun)
	}
}
