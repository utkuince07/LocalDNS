// Oyun modu (Windows, macOS, Linux): oyun oynarken LocalDNS araya gecikme katmasın ve dikkat dağıtmasın.
//   - Adres cevapları beklemeden verilir: süresi yeni dolmuş kayıt hemen döner, tazesi arkada alınır;
//     sık sorulan adresler süreleri dolmadan önceden yenilenir (RFC 8767 "serve-stale" ile aynı fikir).
//   - LocalDNS'in işlemci önceliği bir kademe yükselir ve Windows onu "verimlilik" için yavaşlatmaz:
//     oyun işlemciyi doldurduğunda da DNS ve tünel cevapları gecikmez (LocalDNS çok az işlemci kullanır).
//   - Bildirim gösterilmez (tam ekran oyun küçülmesin); uyarılar yine Loglar'a yazılır.
//   - Reklam / zararlı site listelerinin güncellenmesi oyun modu kapanana kadar ertelenir.
//   - Bellek temizliği daha seyrek çalışır (kısa işlemci sıçramaları azalır).
//
// Ses ve oyun paketleri zaten LocalDNS'ten geçmez; oyun modu onlara dokunmaz.
package main

import (
	"runtime"
	"runtime/debug"
	"sync/atomic"
	"time"
)

var gameOn atomic.Bool

// gameSupported: oyun modu yalnızca masaüstünde (Android'de pil ve sistem kuralları farklı)
var gameSupported = runtime.GOOS != "android"

func gameMode() bool { return gameOn.Load() }

// gameStaleMax: oyun modunda süresi dolmuş bir kaydın beklemeden verilebileceği en uzun süre
const gameStaleMax = time.Hour

// adPending: oyun modundayken ertelenmiş liste güncellemesi
var adPending atomic.Bool

// procPerf: işlemci önceliği ve güç kısıtlaması (sisteme özgü dosyalarda)
var procPerf = setProcPerf

// setGameMode: oyun modunu açar / kapar. log: değişiklik Loglar'a yazılsın mı (açılışta yazılmaz)
func setGameMode(on, log bool) {
	was := gameOn.Swap(on)
	if on {
		debug.SetGCPercent(100)
	} else {
		tuneGC()
	}
	if err := procPerf(on); err != nil && log {
		applog(tr("[i] Oyun modu: işlemci önceliği değiştirilemedi (%v)", "[i] Game mode: couldn't change CPU priority (%v)"), err)
	}
	if log && was != on {
		applog(tr("[i] Oyun modu: %s", "[i] Game mode: %s"), onOff(on))
	}
	if !on && adPending.Swap(false) { // ertelenen liste güncellemesi şimdi yapılır
		go refreshLists()
	}
}

// prefetchDue: geçerli kaydın kalan süresi ilk süresinin onda birinin altına indiyse (oyun modunda) önceden yenilenir
func prefetchDue(e *cacheEntry, now time.Time) bool {
	return gameMode() && e.exp.Sub(now) < e.exp.Sub(e.t)/10
}

// serveStale: oyun modunda süresi dolmuş ama çok eskimemiş kayıt beklemeden verilebilir mi
func serveStale(e *cacheEntry, now time.Time) bool {
	return e != nil && gameMode() && now.Sub(e.exp) < gameStaleMax
}

// refreshAsync: adresi arkada yeniden sorar (aynı ad için zaten soruluyorsa bir şey yapmaz). Cevap önbelleğe yazılır.
func refreshAsync(query []byte, key string) {
	cacheMu.Lock()
	if inflight[key] != nil {
		cacheMu.Unlock()
		return
	}
	c := &call{done: make(chan struct{})}
	inflight[key] = c
	cacheMu.Unlock()
	q := append([]byte(nil), query...)
	go func() {
		c.body, c.u, c.err = race(q, key)
		cacheMu.Lock()
		delete(inflight, key)
		cacheMu.Unlock()
		close(c.done)
	}()
}
