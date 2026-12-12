//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"gvisor.dev/gvisor/pkg/buffer"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/header"
	"gvisor.dev/gvisor/pkg/tcpip/link/channel"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv6"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
	"gvisor.dev/gvisor/pkg/tcpip/transport/udp"
)

func hostIP(t *testing.T) net.IP {
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && !n.IP.IsLoopback() {
			return n.IP.To4()
		}
	}
	t.Skip("ağ adresi yok")
	return nil
}

// phone: VPN'in öbür ucu gibi davranan ikinci yığın; paketleri motorun kanalına taşır
func phone(t *testing.T, ctx context.Context, eng *channel.Endpoint) *stack.Stack {
	p := stack.New(stack.Options{
		NetworkProtocols:   []stack.NetworkProtocolFactory{ipv4.NewProtocol, ipv6.NewProtocol},
		TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol, udp.NewProtocol},
	})
	pe := channel.New(2048, mobileMTU, "")
	if err := p.CreateNIC(1, pe); err != nil {
		t.Fatal(err)
	}
	p.AddProtocolAddress(1, tcpip.ProtocolAddress{Protocol: ipv4.ProtocolNumber,
		AddressWithPrefix: tcpip.AddrFrom4([4]byte{10, 111, 0, 1}).WithPrefix()}, stack.AddressProperties{})
	p.SetRouteTable([]tcpip.Route{{Destination: header.IPv4EmptySubnet, NIC: 1}})
	move := func(from, to *channel.Endpoint) {
		for {
			pkt := from.ReadContext(ctx)
			if pkt == nil {
				return
			}
			v := pkt.ToView()
			b := append([]byte(nil), v.AsSlice()...)
			v.Release()
			pkt.DecRef()
			np := stack.NewPacketBuffer(stack.PacketBufferOptions{Payload: bufferFrom(b)})
			to.InjectInbound(header.IPv4ProtocolNumber, np)
			np.DecRef()
		}
	}
	go move(pe, eng)
	go move(eng, pe)
	return p
}

func addr(ip net.IP, port int) tcpip.FullAddress {
	return tcpip.FullAddress{NIC: 1, Addr: tcpip.AddrFromSlice(ip.To4()), Port: uint16(port)}
}

func captureHello(t *testing.T, name string) []byte {
	a, b := net.Pipe()
	go func() { _ = tls.Client(a, &tls.Config{ServerName: name}).Handshake() }()
	_ = b.SetReadDeadline(time.Now().Add(2 * time.Second))
	h, err := readHello(b, nil)
	if err != nil {
		t.Fatal(err)
	}
	a.Close()
	b.Close()
	return h
}

func TestMobileEngine(t *testing.T) {
	initPaths()
	consoleLog = false
	ip := hostIP(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, ep, err := newMobileStack()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	p := phone(t, ctx, ep)

	// 1) UDP aktarma (ses gibi)
	uc, _ := net.ListenPacket("udp4", ip.String()+":0")
	defer uc.Close()
	go func() {
		b := make([]byte, 2000)
		for {
			n, a, err := uc.ReadFrom(b)
			if err != nil {
				return
			}
			uc.WriteTo(append([]byte("echo:"), b[:n]...), a)
		}
	}()
	u, err := gonet.DialUDP(p, nil, ptr(addr(ip, uc.LocalAddr().(*net.UDPAddr).Port)), ipv4.ProtocolNumber)
	if err != nil {
		t.Fatal(err)
	}
	u.Write([]byte("ses"))
	u.SetReadDeadline(time.Now().Add(3 * time.Second))
	b := make([]byte, 100)
	n, err := u.Read(b)
	if err != nil || string(b[:n]) != "echo:ses" {
		t.Fatalf("UDP aktarma: %q %v", b[:n], err)
	}
	t.Log("UDP aktarma tamam")

	// 2) DNS: AAAA boş döner, A sorusu (DoH yoksa SERVFAIL) aynı kimlikle cevaplanır
	d, err := gonet.DialUDP(p, nil, ptr(addr(net.IPv4(10, 111, 0, 2), 53)), ipv4.ProtocolNumber)
	if err != nil {
		t.Fatal(err)
	}
	for _, qt := range []uint16{28, 1} {
		q := buildQuery("discord.com")
		binary.BigEndian.PutUint16(q[0:], 0x4242+qt)
		binary.BigEndian.PutUint16(q[len(q)-4:], qt)
		d.Write(q)
		d.SetReadDeadline(time.Now().Add(6 * time.Second))
		n, err := d.Read(b)
		if err != nil || n < 12 || binary.BigEndian.Uint16(b) != 0x4242+qt {
			t.Fatalf("DNS tip %d: %v % x", qt, err, b[:n])
		}
		t.Logf("DNS tip %d cevap: rcode=%d cevap sayısı=%d", qt, b[3]&15, binary.BigEndian.Uint16(b[6:]))
		if qt == 28 && (b[3]&15 != 0 || binary.BigEndian.Uint16(b[6:]) != 0) {
			t.Fatal("AAAA boş NOERROR olmalı")
		}
	}

	// 3) HTTPS: ClientHello bölünerek gider, sunucu cevabı istemciye ulaşır
	l, err := net.Listen("tcp4", ip.String()+":443")
	if err != nil {
		t.Skip("443 dinlenemedi:", err)
	}
	defer l.Close()
	hello := captureHello(t, "gateway.discord.gg")
	got := make(chan [][]byte, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		var all []byte
		buf := make([]byte, 20000)
		for len(all) < len(hello)+5 { // bölünmede her parçaya 5 baytlık başlık eklenir
			c.SetReadDeadline(time.Now().Add(2 * time.Second))
			n, err := c.Read(buf)
			all = append(all, buf[:n]...)
			if err != nil {
				break
			}
		}
		var recs [][]byte
		for o := 0; o+5 <= len(all); {
			L := int(binary.BigEndian.Uint16(all[o+3:]))
			recs = append(recs, all[o+5:min(o+5+L, len(all))])
			o += 5 + L
		}
		got <- recs
		c.Write([]byte{0x16, 3, 3, 0, 2, 'o', 'k'})
		io.Copy(c, c)
	}()
	tc, err := gonet.DialTCP(p, addr(ip, 443), ipv4.ProtocolNumber)
	if err != nil {
		t.Fatal(err)
	}
	tc.Write(hello)
	recs := <-got
	if len(recs) < 2 || !bytes.Equal(bytes.Join(recs, nil), hello[5:]) {
		t.Fatalf("ClientHello bölünmedi ya da bozuldu: %d kayıt", len(recs))
	}
	t.Logf("ClientHello %d TLS kaydına bölündü, içerik birebir aynı", len(recs))
	tc.SetReadDeadline(time.Now().Add(3 * time.Second))
	n, err = tc.Read(b)
	if err != nil || !bytes.Equal(b[:n], []byte{0x16, 3, 3, 0, 2, 'o', 'k'}) {
		t.Fatalf("sunucu cevabı gelmedi: %v", err)
	}
	tc.Write([]byte("veri"))
	n, _ = io.ReadFull(tc, b[:4])
	if string(b[:n]) != "veri" {
		t.Fatalf("tünel iki yönlü değil: %q", b[:n])
	}
	t.Log("HTTPS tüneli tamam:", recentLog(3))
	tc.Close()

	// 4) Diğer TCP portları olduğu gibi aktarılır
	l2, _ := net.Listen("tcp4", ip.String()+":0")
	defer l2.Close()
	go func() {
		c, err := l2.Accept()
		if err == nil {
			io.Copy(c, c)
		}
	}()
	t2, err := gonet.DialTCP(p, addr(ip, l2.Addr().(*net.TCPAddr).Port), ipv4.ProtocolNumber)
	if err != nil {
		t.Fatal(err)
	}
	t2.Write([]byte("merhaba"))
	n, _ = io.ReadFull(t2, b[:7])
	if string(b[:n]) != "merhaba" {
		t.Fatal("TCP aktarma bozuk")
	}
	t.Log("TCP aktarma tamam")

	// 5) Düz HTTP (80): Host başlığı gizlenir ve istek iki parçada gider
	if l3, err := net.Listen("tcp4", ip.String()+":80"); err == nil {
		defer l3.Close()
		hgot := make(chan []byte, 1)
		go func() {
			c, err := l3.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			var all []byte
			for !bytes.Contains(all, []byte("\r\n\r\n")) {
				c.SetReadDeadline(time.Now().Add(2 * time.Second))
				n, err := c.Read(buf3[:])
				all = append(all, buf3[:n]...)
				if err != nil {
					break
				}
			}
			hgot <- all
		}()
		t3, err := gonet.DialTCP(p, addr(ip, 80), ipv4.ProtocolNumber)
		if err != nil {
			t.Fatal(err)
		}
		t3.Write([]byte("GET / HTTP/1.1\r\nHost: ornek.com\r\n\r\n"))
		req := <-hgot
		if !bytes.Contains(req, []byte("\r\nhoSt: ornek.com\r\n")) {
			t.Fatalf("HTTP Host başlığı gizlenmedi: %q", req)
		}
		t3.Close()
		t.Log("HTTP Host başlığı gizlendi")
	} else {
		t.Log("80 dinlenemedi, HTTP testi atlandı:", err)
	}

	// 6) Kapalı porta bağlantı hemen reddedilir (RST)
	t0 := time.Now()
	if _, err := gonet.DialTCP(p, addr(ip, 1), ipv4.ProtocolNumber); err == nil {
		t.Fatal("kapalı port bağlanmamalıydı")
	}
	t.Logf("kapalı port %v içinde reddedildi", time.Since(t0).Round(time.Millisecond))
}

var buf3 [4096]byte

func ptr[T any](v T) *T                 { return &v }
func bufferFrom(b []byte) buffer.Buffer { return buffer.MakeWithData(b) }

// Özel DNS açıkken uygulama IPv6 adresine bağlansa da tünel önce sitenin IPv4 adreslerini dener
func TestTunnelIPsPrefersIPv4(t *testing.T) {
	if got := tunnelIPs("example.com", net.ParseIP("93.184.216.34")); len(got) != 1 || got[0] != "93.184.216.34" {
		t.Fatalf("v4: %v", got)
	}
	got := tunnelIPs("192.0.2.7", net.ParseIP("2606:4700::1"))
	if len(got) != 2 || got[0] != "192.0.2.7" || got[1] != "2606:4700::1" {
		t.Fatalf("v6: %v", got)
	}
}

// Android QUIC: engelsiz sitenin adresine geçer; Discord'un ya da hiç görülmemiş adrese geçmez
func TestQUICAllowed(t *testing.T) {
	noteQUIC("video.kick.test", []string{"203.0.113.10", "203.0.113.20"})
	noteQUIC("cdn.discordapp.com", []string{"203.0.113.20"})
	if !quicAllowed("203.0.113.10") {
		t.Fatal("engelsiz sitenin QUIC'i geçmeli")
	}
	if quicAllowed("203.0.113.20") {
		t.Fatal("Discord'la paylaşılan adrese QUIC geçmemeli")
	}
	if quicAllowed("198.51.100.1") {
		t.Fatal("DNS'te görülmemiş adrese QUIC geçmemeli")
	}
}
