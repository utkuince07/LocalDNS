package main

import (
	"runtime/debug"
	"sync"
	"time"
)

// tuneGC: canlı bellek çoğunlukla engel listeleri (işaretçisiz büyük bayt dizileri, taraması ucuz).
// Çöp toplayıcı yığın canlı belleğin 2 katına değil 1,5 katına ulaşınca çalışır: RAM daha az, CPU farkı önemsiz.
func tuneGC() {
	debug.SetGCPercent(50)
	trimSoon() // açılış bitince
}

// trimWS: işletim sisteminin bellek kırpması (Windows'ta çalışma kümesi; diğerlerinde boş)
var trimWS = func() {}

var (
	trimMu    sync.Mutex
	trimTimer *time.Timer
)

// trimSoon: yoğun bir işten (açılış, bağlanma, liste güncelleme) 30 sn sonra kullanılmayan belleği işletim
// sistemine geri verir. Program arka planda beklerken o işin geçici belleğini tutmaz; arka arkaya gelen
// çağrılar tek kırpmada birleşir.
func trimSoon() {
	trimMu.Lock()
	defer trimMu.Unlock()
	if trimTimer != nil {
		trimTimer.Reset(30 * time.Second)
		return
	}
	trimTimer = time.AfterFunc(30*time.Second, func() {
		debug.FreeOSMemory()
		trimWS()
	})
}
