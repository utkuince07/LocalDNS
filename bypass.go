// Windows normal modunda (yönetici izni yok) LocalDNS yalnızca Windows'un proxy ayarını kullanan programlara yetişir.
// Bu dosya, proxy'yi atlayıp internete doğrudan çıkan programları bulur. İki düzey vardır:
//   - Blocked: program sağlayıcının engel sayfasına bağlandı; yani engelli bir siteyi açamadı (bildirim gösterilir)
//   - diğerleri: doğrudan bağlanıyor ama sorun yaşadığı bilinmiyor (yalnızca ana sayfada adı yazar)
//
// Yalnızca bağlantı tablosuna bakılır (adres, port, program); trafiğin içeriği okunmaz, hiçbir yere gönderilmez.
package main

import (
	"context"
	"fmt"
	"net/netip"
	"sort"
	"sync"
	"time"
)

type tcpConn struct {
	PID           uint32
	Local, Remote netip.AddrPort
}

type bypassApp struct {
	Name    string `json:"name"`
	Blocked bool   `json:"blocked"`
}

// ---------- Sağlayıcının engel sayfası ----------

// blockPages: engelli adlar için sağlayıcının verdiği adres -> bu adresi alan adlar. Tek ad yetmez: engel sanılan
// bir CDN adresi olabilir. Aynı adres iki ayrı engelli ad için geldiyse engel sayfasıdır.
var (
	blockPageMu sync.Mutex
	blockPages  = map[netip.Addr]map[string]bool{}
)

func noteBlockPage(name string, ips []string) {
	blockPageMu.Lock()
	defer blockPageMu.Unlock()
	for _, s := range ips {
		a, err := netip.ParseAddr(s)
		if err != nil || a.IsLoopback() || a.IsUnspecified() {
			continue
		}
		if blockPages[a] == nil {
			if len(blockPages) >= 200 {
				return
			}
			blockPages[a] = map[string]bool{}
		}
		if len(blockPages[a]) < 2 {
			blockPages[a][name] = true
		}
	}
}

func isBlockPage(a netip.Addr) bool {
	blockPageMu.Lock()
	defer blockPageMu.Unlock()
	return len(blockPages[a]) >= 2
}

// ---------- İzleyici ----------

type bypassSeen struct {
	conns   map[netip.AddrPort]bool // ayrı yerel uçlar = ayrı bağlantılar
	blocked bool
}

type bypassTracker struct {
	proxy    uint16
	self     uint32
	exeOf    func(pid uint32) string // "" = bilinmiyor ya da sayılmaz (Windows'un kendi programları)
	base     map[tcpConn]bool        // bağlanmadan önce açık olanlar: proxy ayarını görmüş olamazlar
	viaProxy map[string]bool
	direct   map[string]*bypassSeen
}

func newBypassTracker(proxy uint16, self uint32, exeOf func(uint32) string, open []tcpConn) *bypassTracker {
	t := &bypassTracker{proxy: proxy, self: self, exeOf: exeOf, base: map[tcpConn]bool{},
		viaProxy: map[string]bool{}, direct: map[string]*bypassSeen{}}
	for _, c := range open {
		t.base[c] = true
	}
	return t
}

var cgnatNet = netip.MustParsePrefix("100.64.0.0/10")

func publicAddr(a netip.Addr) bool {
	return a.IsGlobalUnicast() && !a.IsPrivate() && !cgnatNet.Contains(a)
}

// step: tablonun o anki hâlini işler; ilk kez engel sayfasına bağlandığı görülen programları döner
func (t *bypassTracker) step(open []tcpConn) (blocked []string) {
	for _, c := range open {
		if c.PID == 0 || c.PID == t.self || t.base[c] {
			continue
		}
		ip, port := c.Remote.Addr().Unmap(), c.Remote.Port()
		if ip.IsLoopback() {
			if port == t.proxy {
				if exe := t.exeOf(c.PID); exe != "" {
					t.viaProxy[exe] = true
				}
			}
			continue
		}
		if port != 443 && port != 80 { // oyun sunucusu gibi diğer portlar: site engeliyle ilgisi yok
			continue
		}
		page := isBlockPage(ip)
		if !page && !publicAddr(ip) {
			continue
		}
		exe := t.exeOf(c.PID)
		if exe == "" {
			continue
		}
		s := t.direct[exe]
		if s == nil {
			s = &bypassSeen{conns: map[netip.AddrPort]bool{}}
			t.direct[exe] = s
		}
		if len(s.conns) < 8 {
			s.conns[c.Local] = true
		}
		if page && !s.blocked {
			s.blocked = true
			blocked = append(blocked, exe)
		}
	}
	return blocked
}

// apps: gösterilecek programlar. Proxy'yi kullandığı da görülen bir program (tarayıcı, Discord) yalnızca engel
// sayfasına düştüyse yazılır; diğerleri en az iki ayrı doğrudan bağlantıdan sonra.
func (t *bypassTracker) apps(name func(exe string) string) []bypassApp {
	m := map[string]bool{}
	for exe, s := range t.direct {
		if s.blocked || len(s.conns) >= 2 && !t.viaProxy[exe] {
			n := name(exe)
			m[n] = m[n] || s.blocked
		}
	}
	out := make([]bypassApp, 0, len(m))
	for n, b := range m {
		out = append(out, bypassApp{n, b})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Blocked != out[j].Blocked {
			return out[i].Blocked
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > 20 {
		out = out[:20]
	}
	return out
}

var (
	bypassMu  sync.Mutex
	bypassCur []bypassApp
)

func bypassSnapshot() []bypassApp {
	bypassMu.Lock()
	defer bypassMu.Unlock()
	return bypassCur
}

func setBypass(l []bypassApp) {
	bypassMu.Lock()
	bypassCur = l
	bypassMu.Unlock()
}

const bypassEvery = 3 * time.Second

// bypassLoop: normal modda bağlıyken çalışır
func bypassLoop(ctx context.Context) {
	open, err := listTCP()
	if err != nil {
		applog("[!] Bağlantı tablosu okunamadı (%v): proxy'yi kullanmayan programlar gösterilemeyecek.", err)
		return
	}
	defer setBypass(nil)
	x := newExeCache()
	t := newBypassTracker(uint16(*proxyPort), selfPID(), x.path, open)
	go func() { // engel sayfasının adresi baştan öğrenilsin
		for _, n := range []string{"discord.com", "discordapp.com", "discord.gg"} {
			classify(n)
		}
	}()
	tick := time.NewTicker(bypassEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if open, err = listTCP(); err != nil {
			continue
		}
		x.keep(open)
		blocked := t.step(open)
		if ctx.Err() != nil {
			return
		}
		setBypass(t.apps(x.name))
		for _, exe := range blocked {
			alert(fmt.Sprintf(tr("%s engelli bir siteye ulaşamadı.", "%s couldn't reach a blocked site."), x.name(exe)),
				tr("Bu program Windows proxy ayarını kullanmıyor. LocalDNS'te \"Tam moda geç\"e basarsan o da çalışır.",
					"This program doesn't use the Windows proxy setting. Press \"Switch to Full mode\" in LocalDNS to make it work."), true)
		}
	}
}
