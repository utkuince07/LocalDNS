// Kısayol tuşuyla bağlan / kes: sonuç bildirimle gösterilir (pencere kapalı olabilir).
package main

import "time"

func hotkeyToggle() {
	s := eng.snapshot()
	switch s.State {
	case "açık":
		eng.Stop()
		notifyFn("LocalDNS", tr("Bağlantı kesildi.", "Disconnected."), false)
	case "kapalı", "hata":
		eng.Start(s.Mode)
		for i := 0; i < 600 && eng.snapshot().State == "başlıyor"; i++ {
			time.Sleep(100 * time.Millisecond)
		}
		n := eng.snapshot()
		if n.State == "açık" {
			notifyFn("LocalDNS", tr("Bağlandı · ", "Connected · ")+modeNames[n.Mode], false)
		} else {
			notifyFn(tr("LocalDNS bağlanamadı", "LocalDNS couldn't connect"), n.Msg, true)
		}
	}
}
