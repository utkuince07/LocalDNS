//go:build linux

// Telefon (Android) motoru: VpnService'in TUN arayüzünden gelen IP paketleri gVisor netstack ile
// TCP/UDP bağlantılarına çevrilir. DNS (53) güvenli DNS ile cevaplanır, HTTPS (443) bağlantılarında
// ClientHello masaüstündeki uyarlanabilir yöntemle bölünür, diğer her şey (Discord sesi dahil) olduğu gibi aktarılır.
// Linux'ta da derlenir ki aynı kod test edilebilsin.
package main

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"gvisor.dev/gvisor/pkg/buffer"
	"gvisor.dev/gvisor/pkg/tcpip"
	"gvisor.dev/gvisor/pkg/tcpip/adapters/gonet"
	"gvisor.dev/gvisor/pkg/tcpip/header"
	"gvisor.dev/gvisor/pkg/tcpip/link/channel"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv4"
	"gvisor.dev/gvisor/pkg/tcpip/network/ipv6"
	"gvisor.dev/gvisor/pkg/tcpip/stack"
	"gvisor.dev/gvisor/pkg/tcpip/transport/icmp"
	"gvisor.dev/gvisor/pkg/tcpip/transport/tcp"
	"gvisor.dev/gvisor/pkg/tcpip/transport/udp"
	"gvisor.dev/gvisor/pkg/waiter"
)

const (
	mobileMTU  = 9000 // telefon içindeki arayüz: büyük paketler = daha az paket işleme (gerçek ağ etkilenmez)
	udpIdle    = 3 * time.Minute
	dnsUDPIdle = 20 * time.Second
)

var mstats struct {
	tcpOpen, udpOpen, tcpTotal, udpTotal atomic.Int64
	bytesIn, bytesOut                    atomic.Int64
}

// dialUp: motorun kendi (VPN dışı) bağlantıları. Testte değiştirilebilir.
var dialUp = func(network, addr string) (net.Conn, error) {
	return dialNet(context.Background(), network, addr, 5*time.Second)
}

// newMobileStack: TUN paketlerinin girip çıktığı kanal uç noktası ile yığını kurar.
func newMobileStack() (*stack.Stack, *channel.Endpoint, error) {
	s := stack.New(stack.Options{
		NetworkProtocols:   []stack.NetworkProtocolFactory{ipv4.NewProtocol, ipv6.NewProtocol},
		TransportProtocols: []stack.TransportProtocolFactory{tcp.NewProtocol, udp.NewProtocol, icmp.NewProtocol4, icmp.NewProtocol6},
	})
	ep := channel.New(2048, mobileMTU, "")
	if err := s.CreateNIC(1, ep); err != nil {
		return nil, nil, errString(err.String())
	}
	// Her adrese gelen paketi kabul et (gerçek hedef adına cevap veriyoruz)
	_ = s.SetPromiscuousMode(1, true)
	_ = s.SetSpoofing(1, true)
	s.SetRouteTable([]tcpip.Route{
		{Destination: header.IPv4EmptySubnet, NIC: 1},
		{Destination: header.IPv6EmptySubnet, NIC: 1},
	})
	sack := tcpip.TCPSACKEnabled(true)
	_ = s.SetTransportProtocolOption(tcp.ProtocolNumber, &sack)
	// Video gibi yüklü indirmeler için: cubic tıkanıklık denetimi, otomatik büyüyen alma tamponu, daha geniş tamponlar
	cc := tcpip.CongestionControlOption("cubic")
	_ = s.SetTransportProtocolOption(tcp.ProtocolNumber, &cc)
	mod := tcpip.TCPModerateReceiveBufferOption(true)
	_ = s.SetTransportProtocolOption(tcp.ProtocolNumber, &mod)
	snd := tcpip.TCPSendBufferSizeRangeOption{Min: 4 << 10, Default: 1 << 20, Max: 8 << 20}
	_ = s.SetTransportProtocolOption(tcp.ProtocolNumber, &snd)
	rcv := tcpip.TCPReceiveBufferSizeRangeOption{Min: 4 << 10, Default: 1 << 20, Max: 8 << 20}
	_ = s.SetTransportProtocolOption(tcp.ProtocolNumber, &rcv)
	tf := tcp.NewForwarder(s, 0, 4096, handleTCP)
	s.SetTransportProtocolHandler(tcp.ProtocolNumber, tf.HandlePacket)
	uf := udp.NewForwarder(s, handleUDP)
	s.SetTransportProtocolHandler(udp.ProtocolNumber, uf.HandlePacket)
	return s, ep, nil
}

type errString string

func (e errString) Error() string { return string(e) }

// pumpTun: TUN dosyası <-> yığın arasında paket taşır. ctx bitince ya da TUN kapanınca döner.
func pumpTun(ctx context.Context, f io.ReadWriter, ep *channel.Endpoint) error {
	go func() {
		for {
			pkt := ep.ReadContext(ctx)
			if pkt == nil {
				return
			}
			v := pkt.ToView()
			_, err := f.Write(v.AsSlice())
			v.Release()
			pkt.DecRef()
			if err != nil {
				return
			}
		}
	}()
	buf := make([]byte, 65535)
	for {
		n, err := f.Read(buf)
		if err != nil {
			return err
		}
		if n < 1 {
			continue
		}
		var proto tcpip.NetworkProtocolNumber
		switch buf[0] >> 4 {
		case 4:
			proto = header.IPv4ProtocolNumber
		case 6:
			proto = header.IPv6ProtocolNumber
		default:
			continue
		}
		pkt := stack.NewPacketBuffer(stack.PacketBufferOptions{Payload: buffer.MakeWithData(buf[:n])})
		ep.InjectInbound(proto, pkt)
		pkt.DecRef()
	}
}

// ---------- TCP ----------
func acceptTCP(r *tcp.ForwarderRequest) net.Conn {
	var wq waiter.Queue
	ep, err := r.CreateEndpoint(&wq)
	if err != nil {
		r.Complete(true)
		return nil
	}
	r.Complete(false)
	ep.SocketOptions().SetKeepAlive(true)
	return gonet.NewTCPConn(&wq, ep)
}

type countConn struct {
	net.Conn
}

func (c countConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	mstats.bytesIn.Add(int64(n))
	return n, err
}

func (c countConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	mstats.bytesOut.Add(int64(n))
	return n, err
}

func handleTCP(r *tcp.ForwarderRequest) {
	id := r.ID()
	dst := net.IP(id.LocalAddress.AsSlice())
	port := int(id.LocalPort)
	addr := net.JoinHostPort(dst.String(), strconv.Itoa(port))
	mstats.tcpTotal.Add(1)
	mstats.tcpOpen.Add(1)
	defer mstats.tcpOpen.Add(-1)

	if port == 53 { // DNS (TCP)
		if c := acceptTCP(r); c != nil {
			dnsTCPMobile(c)
		}
		return
	}
	if dst.Equal(mobileDNSIP) {
		// Bizim DNS adresimize başka bağlantı (ör. Özel DNS "Otomatik"in 853 denemesi): hemen reddet,
		// Android beklemeden düz DNS'e (motora) döner
		r.Complete(true)
		return
	}
	if port != 443 {
		up, err := dialUp("tcp", addr)
		if err != nil {
			r.Complete(true)
			return
		}
		c := acceptTCP(r)
		if c == nil {
			up.Close()
			return
		}
		if port == 80 {
			// Düz HTTP: Host başlığı DPI'dan gizlenir (masaüstündeki gibi), yoksa sağlayıcı engel sayfasına yönlendirir
			pipe(countConn{c}, httpSplitConn{up})
			return
		}
		pipe(countConn{c}, up)
		return
	}
	// HTTPS: önce ClientHello'yu al, SNI'yı oku, sonra masaüstündeki uyarlanabilir tünelle aç
	c := acceptTCP(r)
	if c == nil {
		return
	}
	_ = c.SetReadDeadline(time.Now().Add(15 * time.Second))
	hello, err := readHello(c, nil)
	_ = c.SetReadDeadline(time.Time{})
	if err != nil || len(hello) == 0 {
		c.Close()
		return
	}
	name, _, ok := sniInfo(hello)
	if !ok || !isTLS(hello) {
		name = ""
	}
	if name != "" && tunnelFor(name) {
		openTunnel(countConn{c}, name, port, hello, tunnelIPs(name, dst))
		return
	}
	up, err := dialUp("tcp", addr)
	if err != nil && dst.To4() == nil && name != "" {
		// IPv6 yolu yok: aynı siteye IPv4 ile bağlan
		for _, ip := range lookupIPs(name) {
			if up, err = dialUp("tcp", net.JoinHostPort(ip, strconv.Itoa(port))); err == nil {
				break
			}
		}
	}
	if err != nil {
		c.Close()
		return
	}
	if _, err := up.Write(hello); err != nil {
		up.Close()
		c.Close()
		return
	}
	pipe(countConn{c}, up)
}

// mobileDNSIP: VPN'de telefona verilen DNS adresi (LocalVpnService.addDnsServer)
var mobileDNSIP = net.ParseIP("10.111.0.2")

// tunnelIPs: tünelin bağlanacağı adresler. Telefonun "Özel DNS" ayarı (ör. dns.adguard.com) açıkken sorgular
// motora gelmez ve uygulamalar IPv6 adresiyle bağlanabilir; çoğu ağda IPv6 yolu olmadığından ya da engellendiğinden
// önce sitenin IPv4 adresleri (motorun kendi şifreli DNS'iyle) denenir, IPv6 adresi en sona kalır.
func tunnelIPs(name string, dst net.IP) []string {
	if dst.To4() != nil {
		return []string{dst.String()}
	}
	ips := lookupIPs(name)
	return append(ips, dst.String())
}

// ---------- DNS ----------
// IPv6 cevapları boş döner: telefonların çoğunda IPv6 yolu ya yok ya engelleniyor; uygulamalar IPv4'e (tünele) gelsin.
func mobileAnswer(query []byte) []byte {
	q := parseQuestion(query)
	if q != nil && q.qtype == 28 {
		out := make([]byte, 12, q.end)
		out = append(out, query[12:q.end]...)
		copy(out[0:2], query[0:2])
		out[2] = 0x80 | (query[2] & 0x79)
		out[3] = 0x80
		binary.BigEndian.PutUint16(out[4:], 1)
		stats.total.Add(1)
		return out
	}
	if q != nil && q.qtype == 1 {
		if webOn.Load() && !adBlocked(q.name) && !isLocalName(q.name) {
			classify(q.name)
			if !mustSplit(q.name) {
				if out := ispAnswer(query, q); out != nil {
					noteQUIC(q.name, ispIPs(q.name))
					return out
				}
			}
		}
		out := resolveQ(query, q)
		noteQUIC(q.name, parseA(out))
		return out
	}
	return resolveQ(query, q)
}

// QUIC (UDP 443) yalnızca engelsiz sitelerin adreslerine doğrudan geçer: video ve büyük siteler daha hızlı açılır.
// Discord ve engelli sitelerin adreslerine giden QUIC reddedilir (bölünemez); uygulama beklemeden TCP'ye (tünele)
// geçer. Hiç DNS cevabı görülmemiş adresler de (ör. telefonun Özel DNS'i açıkken) reddedilir.
var (
	quicOK    sync.Map // ip -> son görülme (unix)
	quicSplit sync.Map
)

func noteQUIC(name string, ips []string) {
	m := &quicOK
	if mustSplit(name) {
		m = &quicSplit
	}
	now := time.Now().Unix()
	for _, ip := range ips {
		m.Store(ip, now)
	}
	if now-quicPruned.Load() > 600 { // eski adresleri arada bir temizle
		quicPruned.Store(now)
		quicOK.Range(func(k, v any) bool {
			if now-v.(int64) > 3600 {
				quicOK.Delete(k)
			}
			return true
		})
	}
}

var quicPruned atomic.Int64

func quicAllowed(ip string) bool {
	if _, bad := quicSplit.Load(ip); bad {
		return false
	}
	t, ok := quicOK.Load(ip)
	return ok && time.Now().Unix()-t.(int64) < 3600
}

func dnsTCPMobile(c net.Conn) {
	defer c.Close()
	for {
		_ = c.SetDeadline(time.Now().Add(15 * time.Second))
		var l [2]byte
		if _, err := io.ReadFull(c, l[:]); err != nil {
			return
		}
		msg := make([]byte, binary.BigEndian.Uint16(l[:]))
		if _, err := io.ReadFull(c, msg); err != nil {
			return
		}
		if len(msg) < 12 {
			continue
		}
		out := mobileAnswer(msg)
		if _, err := c.Write(append([]byte{byte(len(out) >> 8), byte(len(out))}, out...)); err != nil {
			return
		}
	}
}

// ---------- UDP ----------
func handleUDP(r *udp.ForwarderRequest) bool {
	id := r.ID()
	port := int(id.LocalPort)
	if port == 443 && !quicAllowed(net.IP(id.LocalAddress.AsSlice()).String()) {
		// QUIC bölünemez: reddedilir (ICMP "port kapalı"), uygulama hemen TCP'ye (bölünen tünele) geçer
		return false
	}
	var wq waiter.Queue
	ep, err := r.CreateEndpoint(&wq)
	if err != nil {
		return false
	}
	c := gonet.NewUDPConn(&wq, ep)
	mstats.udpTotal.Add(1)
	if port == 53 {
		go dnsUDPMobile(c)
		return true
	}
	dst := net.IP(id.LocalAddress.AsSlice())
	go relayUDP(c, net.JoinHostPort(dst.String(), strconv.Itoa(port)))
	return true
}

func dnsUDPMobile(c *gonet.UDPConn) {
	mstats.udpOpen.Add(1)
	defer mstats.udpOpen.Add(-1)
	defer c.Close()
	buf := make([]byte, 4096)
	for {
		_ = c.SetReadDeadline(time.Now().Add(dnsUDPIdle))
		n, err := c.Read(buf)
		if err != nil {
			return
		}
		if n < 12 {
			continue
		}
		msg := append([]byte(nil), buf[:n]...)
		go func() {
			out := mobileAnswer(msg)
			if len(out) > 1232 {
				out = truncateResp(out)
			}
			_, _ = c.Write(out)
		}()
	}
}

// udpBufs: UDP aktarma tamponları yeniden kullanılır (her akışta 2×64 KB ayırıp çöp üretmesin)
var udpBufs = sync.Pool{New: func() any { b := make([]byte, 65535); return &b }}

// relayUDP: ses (ve diğer UDP) trafiği doğrudan, değiştirilmeden gerçek sunucuya gider.
func relayUDP(c *gonet.UDPConn, addr string) {
	mstats.udpOpen.Add(1)
	defer mstats.udpOpen.Add(-1)
	defer c.Close()
	up, err := dialUp("udp", addr)
	if err != nil {
		return
	}
	defer up.Close()
	var last atomic.Int64
	last.Store(time.Now().UnixNano())
	done := make(chan struct{}, 2)
	cp := func(dst, src net.Conn, counter *atomic.Int64) {
		bp := udpBufs.Get().(*[]byte)
		defer udpBufs.Put(bp)
		buf := *bp
		for {
			_ = src.SetReadDeadline(time.Now().Add(30 * time.Second))
			n, err := src.Read(buf)
			if n > 0 {
				last.Store(time.Now().UnixNano())
				counter.Add(int64(n))
				if _, werr := dst.Write(buf[:n]); werr != nil {
					break
				}
			}
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() && time.Since(time.Unix(0, last.Load())) < udpIdle {
					continue
				}
				break
			}
		}
		done <- struct{}{}
	}
	go cp(up, c, &mstats.bytesOut)
	go cp(c, up, &mstats.bytesIn)
	<-done
}

// runMobile: TUN dosyası üzerinde motoru çalıştırır (TUN kapanınca döner).
func runMobile(ctx context.Context, tun *os.File) error {
	s, ep, err := newMobileStack()
	if err != nil {
		return err
	}
	defer s.Close()
	defer ep.Close()
	return pumpTun(ctx, tun, ep)
}

func voiceSnapshot() voiceInfo {
	voiceMu.Lock()
	defer voiceMu.Unlock()
	return voice
}

// tunnelFor: telefonda VPN'den geçen bütün bağlantılar bölünerek (tünelden) aktarılır.
func tunnelFor(string) bool { return true }
