package main

import (
	"net/netip"
	"reflect"
	"testing"
)

func tc(pid uint32, lport uint16, remote string) tcpConn {
	return tcpConn{PID: pid, Local: netip.AddrPortFrom(netip.MustParseAddr("192.168.1.5"), lport), Remote: netip.MustParseAddrPort(remote)}
}

func TestBypassTracker(t *testing.T) {
	old := blockPages
	blockPages = map[netip.Addr]map[string]bool{}
	defer func() { blockPages = old }()
	noteBlockPage("discord.com", []string{"195.175.254.2", "127.0.0.1"})
	page := netip.MustParseAddr("195.175.254.2")
	if isBlockPage(page) {
		t.Error("tek ad engel sayfası için yetmemeli")
	}
	noteBlockPage("discord.gg", []string{"195.175.254.2", "127.0.0.1"})
	if !isBlockPage(page) || isBlockPage(netip.MustParseAddr("127.0.0.1")) {
		t.Error("engel sayfası yanlış tanındı")
	}

	exes := map[uint32]string{1: "self", 2: "chrome", 3: "steam", 4: "oyun", 5: "eski", 6: "tek", 7: "yerel", 8: "discord"}
	base := []tcpConn{tc(5, 1, "1.1.1.1:443"), tc(5, 2, "8.8.8.8:443")}
	tr := newBypassTracker(8153, 1, func(p uint32) string { return exes[p] }, base)
	got := tr.step(append(base,
		tc(1, 10, "1.1.1.1:443"), tc(1, 11, "8.8.8.8:443"), // LocalDNS'in kendisi
		tc(2, 20, "127.0.0.1:8153"), tc(2, 21, "1.1.1.1:443"), tc(2, 22, "8.8.8.8:443"), // proxy'yi kullanıyor
		tc(3, 30, "1.1.1.1:443"), tc(3, 31, "[2606:4700::1111]:443"),
		tc(4, 40, "195.175.254.2:443"),
		tc(6, 60, "1.1.1.1:443"),                                                             // tek bağlantı
		tc(7, 70, "192.168.1.1:443"), tc(7, 71, "100.64.0.1:80"), tc(7, 72, "1.1.1.1:27015"), // yerel ağ, oyun portu
		tc(8, 80, "127.0.0.1:8153"), tc(8, 81, "195.175.254.2:443"), // proxy'yi kullanıyor ama güncelleyicisi atlıyor
		tc(99, 90, "195.175.254.2:443"), // bilinmeyen program
	))
	if !reflect.DeepEqual(got, []string{"oyun", "discord"}) {
		t.Errorf("engele takılanlar = %v", got)
	}
	if got = tr.step([]tcpConn{tc(4, 41, "195.175.254.2:443"), tc(6, 60, "1.1.1.1:443")}); len(got) != 0 {
		t.Errorf("aynı program ikinci kez bildirildi: %v", got)
	}
	want := []bypassApp{{"discord", true}, {"oyun", true}, {"steam", false}}
	if a := tr.apps(func(e string) string { return e }); !reflect.DeepEqual(a, want) {
		t.Errorf("liste = %v, beklenen %v", a, want)
	}
}
