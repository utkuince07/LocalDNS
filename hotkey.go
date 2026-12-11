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

// SwitchMode: tepsi menüsünden mod değiştirme; bağlıysa yeni modla yeniden bağlanır
func (e *Engine) SwitchMode(m string) {
	if !validMode(m) {
		return
	}
	s := e.snapshot()
	if s.Mode == m {
		return
	}
	switch s.State {
	case "kapalı", "hata":
		e.setMode(m)
	case "açık":
		e.Stop()
		for i := 0; i < 100 && e.snapshot().State != "kapalı"; i++ {
			time.Sleep(100 * time.Millisecond)
		}
		e.Start(m)
	}
}
