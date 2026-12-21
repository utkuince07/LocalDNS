package main

import (
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// answerIP: cevaptaki ilk A kaydı
func answerIP(t *testing.T, b []byte) (string, uint32) {
	t.Helper()
	if len(b) < 16 {
		t.Fatalf("kısa cevap")
	}
	ip := net.IP(b[len(b)-4:]).String()
	ttl := binary.BigEndian.Uint32(b[len(b)-10:])
	return ip, ttl
}

// Oyun modu: süresi dolmuş kayıt beklemeden verilir, tazesi arkada alınır; kapalıyken beklenir;
// çok eski kayıt verilmez; süresi dolmak üzere olan kayıt önceden yenilenir.
func TestGameModeDNS(t *testing.T) {
	var n atomic.Int32
	doh := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := n.Add(1)
		time.Sleep(250 * time.Millisecond) // yavaş sunucu: beklenip beklenmediği ölçülebilsin
		q, _ := io.ReadAll(r.Body)
		pq := parseQuestion(q)
		out := append([]byte(nil), q[:pq.end]...)
		out[2], out[3] = 0x81, 0x80
		binary.BigEndian.PutUint16(out[6:], 1)
		out = append(out, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 10, 0, 0, byte(k))
		w.Header().Set("content-type", "application/dns-message")
		w.Write(out)
	}))
	defer doh.Close()
	upsMu.Lock()
	oldUps := upstreams
	upstreams = []*upstream{{Name: "test", Group: "test", URL: doh.URL + "/dns-query", client: doh.Client()}}
	upsMu.Unlock()
	oldPerf := procPerf
	procPerf = func(bool) error { return nil }
	defer func() {
		upsMu.Lock()
		upstreams = oldUps
		upsMu.Unlock()
		flushCache()
		procPerf = oldPerf
		setGameMode(false, false)
	}()
	flushCache()
	q := buildQuery("oyun.test")
	key := parseQuestion(q).key
	age := func(expAgo, life time.Duration) {
		cacheMu.Lock()
		e := cache[key]
		e.exp = time.Now().Add(-expAgo)
		e.t = e.exp.Add(-life)
		cacheMu.Unlock()
	}
	timed := func() ([]byte, time.Duration) { t0 := time.Now(); b := resolve(q); return b, time.Since(t0) }
	waitN := func(want int32) {
		for i := 0; i < 100 && n.Load() < want; i++ {
			time.Sleep(20 * time.Millisecond)
		}
		time.Sleep(350 * time.Millisecond) // cevap önbelleğe yazılsın
	}

	setGameMode(false, false)
	if b, d := timed(); d < 200*time.Millisecond {
		t.Fatalf("ilk soru sunucuyu beklemeliydi (%v)", d)
	} else if ip, _ := answerIP(t, b); ip != "10.0.0.1" {
		t.Fatalf("ilk cevap %s", ip)
	}

	// oyun modu: süresi 10 sn önce dolmuş kayıt hemen gelir, sunucuya arkada sorulur
	setGameMode(true, false)
	age(10*time.Second, time.Minute)
	b, d := timed()
	if d > 100*time.Millisecond {
		t.Fatalf("oyun modunda beklenmemeliydi (%v)", d)
	}
	if ip, ttl := answerIP(t, b); ip != "10.0.0.1" || ttl != 30 {
		t.Fatalf("eski kayıt bekleniyordu: %s ttl %d", ip, ttl)
	}
	waitN(2)
	if b, d := timed(); d > 100*time.Millisecond {
		t.Fatalf("tazelenen kayıt önbellekten gelmeliydi (%v)", d)
	} else if ip, _ := answerIP(t, b); ip != "10.0.0.2" {
		t.Fatalf("arkada tazelenmedi: %s", ip)
	}

	// önceden yenileme: ömrünün son onda birindeki kayıt verilir ve arkada yenilenir
	cacheMu.Lock()
	e := cache[key]
	e.t = time.Now().Add(-55 * time.Second)
	e.exp = e.t.Add(time.Minute)
	cacheMu.Unlock()
	if b, _ := timed(); func() string { ip, _ := answerIP(t, b); return ip }() != "10.0.0.2" {
		t.Fatal("geçerli kayıt verilmeliydi")
	}
	waitN(3)
	if n.Load() != 3 {
		t.Fatalf("önceden yenilenmedi (%d soru)", n.Load())
	}

	// bir saatten eski kayıt oyun modunda da verilmez
	age(2*time.Hour, time.Minute)
	if _, d := timed(); d < 200*time.Millisecond {
		t.Fatalf("çok eski kayıt verilmemeliydi (%v)", d)
	}

	// oyun modu kapalı: süresi dolan kayıt için beklenir
	setGameMode(false, false)
	age(10*time.Second, time.Minute)
	if _, d := timed(); d < 200*time.Millisecond {
		t.Fatalf("oyun modu kapalıyken beklenmeliydi (%v)", d)
	}
}

func TestGameModeQuiet(t *testing.T) {
	oldPerf := procPerf
	var calls []bool
	procPerf = func(on bool) error { calls = append(calls, on); return nil }
	defer func() { procPerf = oldPerf; setGameMode(false, false) }()
	cfgMu.Lock()
	oldNo := cfg.NoNotify
	cfg.NoNotify = false
	cfgMu.Unlock()
	defer func() { cfgMu.Lock(); cfg.NoNotify = oldNo; cfgMu.Unlock() }()

	setGameMode(true, false)
	if notifyOn() {
		t.Fatal("oyun modunda bildirim gösterilmemeli")
	}
	adPending.Store(true)
	setGameMode(false, false)
	if !notifyOn() || adPending.Load() {
		t.Fatal("kapanınca bildirim dönmeli, ertelenen güncelleme başlamalı")
	}
	if len(calls) != 2 || !calls[0] || calls[1] {
		t.Fatalf("öncelik çağrıları: %v", calls)
	}
}
