package main

import (
	"strconv"
	"strings"
	"testing"
)

// portsIn: "a-b,c" listesinde port var mı
func portsIn(list string, port int) bool {
	for _, r := range strings.Split(list, ",") {
		lo, hi, _ := strings.Cut(r, "-")
		a, _ := strconv.Atoi(lo)
		b := a
		if hi != "" {
			b, _ = strconv.Atoi(hi)
		}
		if port >= a && port <= b {
			return true
		}
	}
	return false
}

// Oyun paketleri (CS2 / Steam 27000-27100, Windows'un geçici portlarının çoğu) zapret'e takılmamalı;
// her pakete sahte paket ekleyen yöntemler akışın ilk paketlerinde durmalı.
func TestZapretArgsSpareGames(t *testing.T) {
	for p := 1; p <= len(zapretProfiles); p++ {
		args := strings.Join(zapretArgsFor(p), " ")
		var wf string
		for _, a := range zapretArgsFor(p) {
			if v, ok := strings.CutPrefix(a, "--wf-udp="); ok {
				wf = v
			}
		}
		if wf == "" {
			t.Fatalf("yöntem %d: --wf-udp yok", p)
		}
		for _, port := range []int{27015, 27050, 27100, 3478} {
			if portsIn(wf, port) {
				t.Errorf("yöntem %d: %d portu yakalanıyor", p, port)
			}
		}
		if !portsIn(wf, 50001) || !portsIn(wf, 19300) {
			t.Errorf("yöntem %d: Discord ses portları yok: %s", p, wf)
		}
		if p != 4 && (portsIn(wf, 50101) || portsIn(wf, 60000)) {
			t.Errorf("yöntem %d: geniş aralık: %s", p, wf)
		}
		if strings.Contains(args, "--dpi-desync-any-protocol") && !strings.Contains(args, "--dpi-desync-cutoff=") {
			t.Errorf("yöntem %d: her pakete sahte paket (cutoff yok): %s", p, args)
		}
		if !strings.Contains(args, "--dpi-desync-any-protocol") && !strings.Contains(args, "--filter-l7=") {
			t.Errorf("yöntem %d: protokol sınırı yok", p)
		}
	}
	if zapretArgsFor(99)[0] != zapretArgsFor(1)[0] {
		t.Error("geçersiz yöntem 1'e düşmeli")
	}
}
