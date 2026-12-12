package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"net"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// parseBlocklistRef: önceki (çok bellek harcayan) ayrıştırıcı; yenisinin aynı sonucu verdiğini denetlemek için
func parseBlocklistRef(data []byte) *blocklist {
	var names []string
	for _, l := range bytes.Split(data, []byte("\n")) {
		l = bytes.TrimSpace(l)
		if len(l) == 0 || l[0] == '#' || l[0] == '!' {
			continue
		}
		if f := bytes.Fields(l); len(f) == 2 && net.ParseIP(string(f[0])) != nil {
			l = f[1]
		}
		n := strings.Trim(strings.ToLower(string(l)), ".")
		if validDomain(n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	b := &blocklist{}
	prev := ""
	for _, n := range names {
		if n == prev {
			continue
		}
		prev = n
		b.offs = append(b.offs, uint32(len(b.blob)))
		b.blob = append(b.blob, n...)
	}
	return b
}

func synthList(n int) []byte {
	r := rand.New(rand.NewSource(1))
	var b strings.Builder
	b.WriteString("# baslik\n! yorum\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%s%d.%s.com\n", []string{"ads", "track", "pixel", "cdn-ad"}[r.Intn(4)], r.Intn(9999999), []string{"example", "metrics", "adsrv"}[r.Intn(3)])
	}
	return []byte(b.String())
}

func TestParseBlocklistSame(t *testing.T) {
	tricky := []byte("# yorum\n  Ads.Example.COM  \r\n0.0.0.0 tracker.net\n127.0.0.1\tpixel.io\r\n0.0.0.0 a.com b.com\n" +
		"..dot.example.org..\n1.2.3.4\n::1 v6.example\nbad name.com\nx.y\nok_under.example\n.\n\n" +
		"ads.example.com\nÜnicode.com\n" + strings.Repeat("a", 250) + ".com\nnodot\n!bang.com\n1.2.3.4.5\n10.0.0.1 ip-host.example")
	for _, in := range [][]byte{tricky, synthList(50000), nil, []byte("tek.example.com")} {
		a, b := parseBlocklist(in), parseBlocklistRef(in)
		if !bytes.Equal(a.blob, b.blob) || fmt.Sprint(a.offs) != fmt.Sprint(b.offs) {
			t.Fatalf("farklı sonuç:\nyeni %q %v\neski %q %v", a.blob, a.offs, b.blob, b.offs)
		}
	}
}

// Ayrıştırırken ayrılan geçici bellek girdinin birkaç katını geçmemeli (eskisi ~10 katıydı)
func TestParseBlocklistMemory(t *testing.T) {
	data := synthList(175000)
	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	b := parseBlocklist(data)
	runtime.ReadMemStats(&m1)
	alloc := m1.TotalAlloc - m0.TotalAlloc
	t.Logf("girdi %.1f MB, %d ad, ayrılan %.1f MB", float64(len(data))/1e6, b.len(), float64(alloc)/1e6)
	if alloc > uint64(len(data))*4 {
		t.Fatalf("ayrıştırma çok bellek ayırdı: %d bayt (girdi %d)", alloc, len(data))
	}
}
