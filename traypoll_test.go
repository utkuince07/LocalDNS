package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func trayGet(t *testing.T, h string, key string) (map[string]any, int, time.Duration) {
	t.Helper()
	r := httptest.NewRequest("GET", "http://127.0.0.1:8053/api/tray?h="+h, nil)
	r.Host = "127.0.0.1:8053"
	r.Header.Set("x-localdns", key)
	w := httptest.NewRecorder()
	t0 := time.Now()
	apiHandler(w, r)
	var m map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return m, w.Code, time.Since(t0)
}

// Tepsinin uzun yoklaması: ilk istek hemen döner; durum değişmezse bekletilir, değişince hemen döner;
// anahtarsız istek reddedilir.
func TestTrayLongPoll(t *testing.T) {
	setupDirs(t)
	oldW, oldT := trayWait, trayTick
	trayWait, trayTick = 600*time.Millisecond, 10*time.Millisecond
	defer func() { trayWait, trayTick = oldW, oldT }()

	if _, code, _ := trayGet(t, "", "yanlis"); code != http.StatusUnauthorized {
		t.Fatalf("anahtarsız: %d", code)
	}
	m, code, d := trayGet(t, "", apiKey)
	if code != 200 || d > 200*time.Millisecond {
		t.Fatalf("ilk istek: %d %v", code, d)
	}
	h, _ := m["h"].(string)
	if h == "" || m["state"] == nil || m["prefs"] == nil {
		t.Fatalf("eksik alan: %v", m)
	}
	// değişiklik yok: bekletilir, süre dolunca aynı özetle döner
	m2, _, d := trayGet(t, h, apiKey)
	if d < 500*time.Millisecond || m2["h"] != h {
		t.Fatalf("beklemedi (%v) ya da özet değişti", d)
	}
	// "öne gel" isteği: bekleyen cevap hemen döner
	go func() { time.Sleep(100 * time.Millisecond); showReq.Add(1) }()
	m3, _, d := trayGet(t, h, apiKey)
	if d > 400*time.Millisecond || m3["h"] == h {
		t.Fatalf("değişiklik gecikti: %v", d)
	}
}
