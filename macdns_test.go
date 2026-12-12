package main

import (
	"strings"
	"testing"
)

// sahte networksetup: Wi-Fi'da elle verilmiş DNS var, Ethernet DHCP'den alıyor, Bluetooth kapalı
func fakeNetworksetup(t *testing.T) map[string][]string {
	state := map[string][]string{"Wi-Fi": {"192.0.2.53"}, "USB Ethernet": nil}
	old := macRun
	macRun = func(a ...string) (string, error) {
		switch a[0] {
		case "-listallnetworkservices":
			return "An asterisk (*) denotes that a network service is disabled.\nWi-Fi\nUSB Ethernet\n*Bluetooth PAN\n", nil
		case "-getdnsservers":
			if len(state[a[1]]) == 0 {
				return "There aren't any DNS Servers set on " + a[1] + ".\n", nil
			}
			return strings.Join(state[a[1]], "\n") + "\n", nil
		case "-setdnsservers":
			if a[2] == "Empty" {
				state[a[1]] = nil
			} else {
				state[a[1]] = a[2:]
			}
			return "", nil
		}
		t.Fatalf("beklenmeyen komut %v", a)
		return "", nil
	}
	t.Cleanup(func() { macRun = old })
	return state
}

func TestMacRouteRestore(t *testing.T) {
	dataDir = t.TempDir()
	st := fakeNetworksetup(t)
	if err := macRoute(); err != nil {
		t.Fatal(err)
	}
	if st["Wi-Fi"][0] != "127.0.0.1" || st["USB Ethernet"][0] != "127.0.0.1" || st["Bluetooth PAN"] != nil {
		t.Fatalf("yönlendirme: %v", st)
	}
	if !hasLeftovers() {
		t.Fatal("yedek yok")
	}
	if ips := macBackupDNS(); len(ips) != 1 || ips[0] != "192.0.2.53" {
		t.Fatalf("yedekteki sağlayıcı DNS'i: %v", ips)
	}
	if err := macRoute(); err != nil { // yeniden kurulum ilk yedeği bozmamalı
		t.Fatal(err)
	}
	if err := macRestore(); err != nil {
		t.Fatal(err)
	}
	if len(st["Wi-Fi"]) != 1 || st["Wi-Fi"][0] != "192.0.2.53" || st["USB Ethernet"] != nil {
		t.Fatalf("geri alma: %v", st)
	}
	if hasLeftovers() {
		t.Fatal("yedek silinmedi")
	}
}

func TestParseScutilDNS(t *testing.T) {
	out := "resolver #1\n  nameserver[0] : 192.168.1.1\n  nameserver[1] : 127.0.0.1\nresolver #2\n  nameserver[0] : 192.168.1.1\n  nameserver[0] : fe80::1%en0\n"
	if got := parseScutilDNS(out); len(got) != 1 || got[0] != "192.168.1.1" {
		t.Fatal(got)
	}
}
