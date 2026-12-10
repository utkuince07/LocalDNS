// DPI aşma yöntemleri: ClientHello'nun nasıl parçalanıp gönderileceği.
//
// Yöntemlerin bir kısmı SpoofDPI'den (github.com/xvzc/SpoofDPI, Apache-2.0) uyarlanmıştır: SNI'yı bayt bayt bölme
// ve "sıra bozma" (disorder: bazı parçalar TTL=1 ile gönderilir, ilk yönlendiricide düşer ve işletim sistemi onları
// sonra yeniden gönderir; DPI parçaları karışık sırada görür). Ham paket gerektirmezler, Windows'ta sürücüsüz çalışır.
//
// "Acil veri" (OOB) yöntemleri ByeDPI'deki (github.com/hufrea/byedpi) --oob seçeneğinin karşılığıdır: ilk parçaya
// fazladan bir bayt eklenir ve parça TCP acil verisi olarak gönderilir. Sunucunun işletim sistemi bu baytı akıştan
// çıkarır; DPI çıkarmaz ve ClientHello'yu bozuk görür.
//
// Her alan adı ailesi için çalışan yöntem öğrenilir; yeni adlarda önce başka sitelerde en çok işe yarayan denenir.
package main

import (
	"encoding/binary"
	"errors"
	"net"
	"sort"
	"time"
)

type segment struct {
	b    []byte
	lazy bool // TTL=1 ile gönder (sıra bozma)
	oob  bool // acil veri olarak gönder; son bayt fazladandır, sunucuya ulaşmaz
}

var errOOB = errors.New("acil veri gönderilemedi")

const oobByte = 'a'

type strategy struct {
	id, tr string
	plan   func(hello []byte) []segment
}

var strategies = []strategy{
	{"record", "TLS kaydı bölündü", planRecord},
	{"tcp", "TCP bölündü", planTCP},
	{"disorder", "sıra bozuldu", planDisorder},
	{"sni", "SNI bayt bayt bölündü", planSNI},
	{"recsni", "TLS kaydı + SNI bayt bayt", planRecordSNI},
	{"oob", "acil veri (ilk bayt)", planOOB},
	{"oobsni", "acil veri (ad içinde)", planOOBSNI},
	{"plain", "bölünmeden", func(b []byte) []segment { return []segment{{b: b}} }},
}

var stratTR = func() map[string]string {
	m := map[string]string{}
	for _, s := range strategies {
		m[s.id] = s.tr
	}
	return m
}()

var stratWins = map[string]int{} // learnMu ile korunur: yöntem -> başarı sayısı

// strats: denenecek sıra. Önce bu ailede çalışan, sonra genel olarak en çok başarılı olan yöntemler.
func strats(known string) []string {
	base := []string{}
	switch *fragFlag {
	case "tcp":
		base = []string{"tcp", "record", "disorder", "sni", "recsni", "oob", "oobsni", "plain"}
	case "none":
		base = []string{"plain", "tcp", "record", "disorder", "sni", "recsni", "oob", "oobsni"}
	default:
		for _, s := range strategies {
			base = append(base, s.id)
		}
	}
	learnMu.Lock()
	wins := map[string]int{}
	for k, v := range stratWins {
		wins[k] = v
	}
	learnMu.Unlock()
	sort.SliceStable(base, func(i, j int) bool { return wins[base[i]] > wins[base[j]] })
	if known == "" {
		return base
	}
	out := []string{known}
	for _, s := range base {
		if s != known {
			out = append(out, s)
		}
	}
	return out
}

// sniRange: ClientHello içinde ad baytlarının başı ve sonu
func sniRange(b []byte) (start, end int, ok bool) {
	s, n, ok := sniPos(b)
	return s, s + n, ok
}

func recordLen(b []byte) int {
	if len(b) < 5 {
		return 0
	}
	return int(binary.BigEndian.Uint16(b[3:]))
}

// İki TLS kaydına böl: p, kayıt yükü içindeki kesim noktası
func splitRecord(b []byte, p int) [][]byte {
	L := recordLen(b)
	if p <= 0 || p >= L || len(b) < 5+L {
		return nil
	}
	rec := func(a, z int) []byte {
		h := append([]byte(nil), b[:5]...)
		binary.BigEndian.PutUint16(h[3:], uint16(z-a))
		return append(h, b[5+a:5+z]...)
	}
	out := [][]byte{rec(0, p), rec(p, L)}
	if len(b) > 5+L {
		out = append(out, b[5+L:])
	}
	return out
}

func midCut(b []byte) int {
	_, mid, ok := sniInfo(b)
	if !ok || mid <= 5 || mid >= len(b) {
		return 1
	}
	return mid
}

func planRecord(b []byte) []segment {
	_, mid, _ := sniInfo(b)
	parts := splitRecord(b, mid-5)
	if parts == nil {
		return planTCP(b)
	}
	segs := make([]segment, len(parts))
	for i, p := range parts {
		segs[i] = segment{b: p}
	}
	return segs
}

func planTCP(b []byte) []segment {
	c := midCut(b)
	return []segment{{b: b[:c]}, {b: b[c:]}}
}

// İlk bayt TTL=1 ile (yolda düşer, sonra yeniden gönderilir), ardından adın ortasına kadar, ardından kalan
func planDisorder(b []byte) []segment {
	c := midCut(b)
	if c <= 1 {
		return []segment{{b: b[:1], lazy: true}, {b: b[1:]}}
	}
	return []segment{{b: b[:1], lazy: true}, {b: b[1:c]}, {b: b[c:]}}
}

// Adın her baytı ayrı TCP parçası (SpoofDPI "sni" modu)
func planSNI(b []byte) []segment {
	s, e, ok := sniRange(b)
	if !ok {
		return planTCP(b)
	}
	segs := []segment{{b: b[:s]}}
	for i := s; i < e; i++ {
		segs = append(segs, segment{b: b[i : i+1]})
	}
	return append(segs, segment{b: b[e:]})
}

// Önce TLS kaydını adın başında böl, sonra adı bayt bayt gönder
func planRecordSNI(b []byte) []segment {
	s, e, ok := sniRange(b)
	if !ok {
		return planRecord(b)
	}
	parts := splitRecord(b, s-5)
	if parts == nil {
		return planSNI(b)
	}
	// parts[1] yeni bir kayıt başlığı (5 bayt) + ad + geri kalan
	n := e - s
	second := parts[1]
	segs := []segment{{b: parts[0]}, {b: second[:5]}}
	for i := 0; i < n && 5+i < len(second); i++ {
		segs = append(segs, segment{b: second[5+i : 6+i]})
	}
	if 5+n < len(second) {
		segs = append(segs, segment{b: second[5+n:]})
	}
	for _, p := range parts[2:] {
		segs = append(segs, segment{b: p})
	}
	return segs
}

// İlk p bayt + fazladan bir bayt acil veri olarak, ardından kalan
func oobAt(b []byte, p int) []segment {
	if p <= 0 || p >= len(b) {
		p = 1
	}
	first := append(append(make([]byte, 0, p+1), b[:p]...), oobByte)
	return []segment{{b: first, oob: true}, {b: b[p:]}}
}

// Kayıt başlığının ilk baytından sonra: DPI daha ilk baytta TLS'i tanıyamaz
func planOOB(b []byte) []segment { return oobAt(b, 1) }

// Adın ilk baytından sonra
func planOOBSNI(b []byte) []segment {
	s, _, ok := sniRange(b)
	if !ok {
		return oobAt(b, 1)
	}
	return oobAt(b, s+1)
}

func planFor(mode string) func([]byte) []segment {
	for _, s := range strategies {
		if s.id == mode {
			return s.plan
		}
	}
	return planRecord
}

// sendHello: ClientHello'yu seçilen yönteme göre parçalar ve gönderir
func sendHello(up net.Conn, b []byte, mode string) error {
	segs := planFor(mode)(b)
	defTTL := -1
	for i, sg := range segs {
		if len(sg.b) == 0 {
			continue
		}
		if sg.lazy {
			if defTTL < 0 {
				defTTL = getTTL(up)
			}
			if defTTL > 0 {
				setTTL(up, 1)
			}
		}
		var err error
		if sg.oob {
			err = sendOOB(up, sg.b)
		} else {
			_, err = up.Write(sg.b)
		}
		if sg.lazy && defTTL > 0 {
			setTTL(up, defTTL)
		}
		if err != nil {
			return err
		}
		if i < len(segs)-1 {
			time.Sleep(time.Duration(*delayMs) * time.Millisecond)
		}
	}
	return nil
}
