// Ses aşma yöntemini otomatik deneme (Windows, Discord modu): yöntemler sırayla açılır, her biri 30 saniye
// denenir. LocalDNS Discord'un sesinin gelip gelmediğini kendisi duyamaz; kullanıcı ses gelince "Ses geliyor"a
// basar, o yöntem kaydedilir. Hiçbiri onaylanmazsa başlangıçtaki yönteme dönülür.
package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

const wizardStep = 30 * time.Second

var wiz struct {
	mu      sync.Mutex
	on      bool
	step    int // 1..3
	profile int
	until   time.Time
	result  string // "" | ok | none | hata
	cancel  context.CancelFunc
}

func zapretWizardSnapshot() map[string]any {
	wiz.mu.Lock()
	defer wiz.mu.Unlock()
	left := int64(0)
	if wiz.on {
		left = int64(time.Until(wiz.until).Seconds())
		if left < 0 {
			left = 0
		}
	}
	return map[string]any{"on": wiz.on, "step": wiz.step, "total": len(zapretProfiles), "profile": wiz.profile,
		"left": left, "result": wiz.result}
}

func stopZapretWizard() {
	wiz.mu.Lock()
	if wiz.cancel != nil {
		wiz.cancel()
		wiz.cancel = nil
	}
	wiz.on = false
	wiz.mu.Unlock()
}

// StartZapretWizard: Discord modunda bağlıyken yöntemleri sırayla dener
func (e *Engine) StartZapretWizard() error {
	s := e.snapshot()
	if s.State != "açık" || !hasDiscord(s.Mode) {
		return errors.New(tr("Önce Discord modunda bağlan, sonra Discord'da bir ses kanalına gir.",
			"Connect in Discord mode first, then join a voice channel in Discord."))
	}
	stopZapretWizard()
	if !zapretEnabled() {
		e.SetZapretEnabled(true)
	}
	orig := zapretProfile()
	order := []int{orig}
	for p := 1; p <= len(zapretProfiles); p++ {
		if p != orig {
			order = append(order, p)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	wiz.mu.Lock()
	wiz.on, wiz.step, wiz.profile, wiz.result, wiz.cancel = true, 0, orig, "", cancel
	wiz.until = time.Now().Add(wizardStep)
	wiz.mu.Unlock()
	applog("%s", tr("[i] Ses aşma yöntemleri sırayla deneniyor. Discord'da bir ses kanalına gir; ses gelince \"Ses geliyor\"a bas.",
		"[i] Trying the voice methods one by one. Join a voice channel in Discord; press \"Voice works\" when you hear it."))
	go func() {
		// zapret ilk açılışta indiriliyor olabilir: hazır olmasını bekle
		for i := 0; i < 120 && !zapretRunning(); i++ {
			if e.snapshot().ZapretState == "hata" || ctx.Err() != nil {
				break
			}
			if !sleepCtx(ctx, 500*time.Millisecond) {
				return
			}
		}
		if !zapretRunning() {
			wiz.mu.Lock()
			wiz.on, wiz.result = false, "hata"
			wiz.mu.Unlock()
			applog("%s", tr("[!] Ses aşması (zapret) başlatılamadı; yöntemler denenemedi.", "[!] Voice fix (zapret) couldn't start; methods weren't tried."))
			return
		}
		for i, p := range order {
			wiz.mu.Lock()
			wiz.step, wiz.profile, wiz.until = i+1, p, time.Now().Add(wizardStep)
			wiz.mu.Unlock()
			if p != zapretProfile() {
				e.SetZapretProfile(p)
			}
			applog(tr("[i] Yöntem %d deneniyor (%d/%d)…", "[i] Trying method %d (%d/%d)…"), p, i+1, len(order))
			if !sleepCtx(ctx, wizardStep) {
				return // onaylandı ya da durduruldu
			}
		}
		wiz.mu.Lock()
		wiz.on, wiz.result, wiz.cancel = false, "none", nil
		wiz.mu.Unlock()
		if zapretProfile() != orig {
			e.SetZapretProfile(orig)
		}
		applog(tr("[!] Hiçbir yöntem onaylanmadı; yöntem %d'e dönüldü. Discord'da Ayarlar > Ses ve Görüntü > \"Hizmet Kalitesi Yüksek Paket Önceliği\"ni kapatıp yeniden dene.",
			"[!] No method was confirmed; back to method %d. In Discord, turn off Settings > Voice & Video > \"Quality of Service High Packet Priority\" and try again."), orig)
	}()
	return nil
}

// ConfirmZapretWizard: kullanıcı sesi duydu; şu anki yöntemde kalınır
func (e *Engine) ConfirmZapretWizard() {
	wiz.mu.Lock()
	running := wiz.on
	p := wiz.profile
	if wiz.cancel != nil {
		wiz.cancel()
		wiz.cancel = nil
	}
	wiz.on = false
	if running {
		wiz.result = "ok"
	}
	wiz.mu.Unlock()
	if running {
		applog(tr("[OK] Ses aşma yöntemi %d çalışıyor; bu yöntemde kalınacak.", "[OK] Voice method %d works; it will be kept."), p)
	}
}

func sleepCtx(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}
