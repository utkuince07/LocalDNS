package main

import "runtime/debug"

// tuneGC: canlı bellek çoğunlukla engel listeleri (işaretçisiz büyük bayt dizileri, taraması ucuz).
// Çöp toplayıcı yığın canlı belleğin 2 katına değil 1,5 katına ulaşınca çalışır: RAM daha az, CPU farkı önemsiz.
func tuneGC() { debug.SetGCPercent(50) }
