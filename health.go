// Bağlantı denetimi: bağlıyken DNS sunucularına ulaşılıp ulaşılamadığına bakar. Bağlantı koparsa ve geri gelirse
// uyarı verir (Windows'ta bildirim, telefonda bildirim). Windows'ta DNS yönlendirme kuralı başka bir program
// tarafından silinmişse kendiliğinden yeniden kurar.
package main

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

type alertInfo struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
	Bad   bool   `json:"bad"`
}

var (
	alertMu   sync.Mutex
	lastAlert alertInfo
	// notifyFn: bildirimi gösterir (Windows'ta tepsi baloncuğu; telefonda durum satırıyla uygulamaya gider)
	notifyFn = func(title, text string, bad bool) {}
)

func notifyOn() bool {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return !cfg.NoNotify && !gameMode() // oyun modunda bildirim yok (uyarı Loglar'da kalır)
}

// alert: kayda yazar; uyarılar açıksa bildirim gösterir
func alert(title, text string, bad bool) {
	if bad {
		applog("[!] %s %s", title, text)
	} else {
		applog("[OK] %s %s", title, text)
	}
	alertMu.Lock()
	lastAlert = alertInfo{ID: lastAlert.ID + 1, Title: title, Text: text, Bad: bad}
	alertMu.Unlock()
	if notifyOn() {
		notifyFn(title, text, bad)
	}
}

func alertSnapshot() alertInfo {
	alertMu.Lock()
	defer alertMu.Unlock()
	return lastAlert
}

// dnsReachable: önbelleğe bakmadan seçili sunuculara sorar
var dnsReachable = func() bool {
	_, _, err := race(buildQuery("example.com"), "\x00saglik")
	return err == nil
}

// Gerçek sorguların son başarılı / başarısız anı (UnixNano). Denetim bunlara bakar: trafik varken ayrıca
// sorgu gönderilmez, trafik yokken hiç sorulmaz (telefon ve dizüstünde radyo boşuna uyanmasın).
var lastUpOK, lastUpFail atomic.Int64

// healthFresh: bu süre içindeki sonuç denetim yerine geçer
const healthFresh = 45 * time.Second

// routeCheck: Windows'ta DNS yönlendirmesinin hâlâ çalışıp çalışmadığı (diğer sistemlerde her zaman true)
var routeCheck = func(domains []string) bool { return true }

// healthLoop: bağlıyken her 20 saniyede bir denetler. reroute: yönlendirme kuralı kaybolmuşsa yeniden kurar
// (telefonda nil).
func healthLoop(ctx context.Context, domains []string, reroute func() bool) {
	t := time.NewTicker(20 * time.Second)
	defer t.Stop()
	step := healthStepper(ctx, domains, reroute)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			step()
		}
	}
}

// healthStepper: tek denetim adımı. İki denetim üst üste başarısızsa "koptu", sonra ilk başarılı denetimde
// "geri geldi" der. Yönlendirme iki denetim üst üste çalışmıyorsa yeniden kurulur.
// DNS'e yalnızca son gerçek sorgu başarısızsa ya da bağlantı kopuk sayılıyorsa ayrıca sorulur.
func healthStepper(ctx context.Context, domains []string, reroute func() bool) func() {
	fails, down, routeFails := 0, false, 0
	reachable := func() bool {
		now := time.Now().UnixNano()
		okAt, failAt := lastUpOK.Load(), lastUpFail.Load()
		if fails > 0 || down || (now-failAt < int64(healthFresh) && failAt >= okAt) {
			return dnsReachable()
		}
		// Son sorgu başarılıydı ya da hiç trafik yok: ağa çıkmadan çalışıyor sayılır
		return true
	}
	return func() {
		if reachable() {
			fails = 0
			if down {
				down = false
				alert(tr("Bağlantı geri geldi.", "Connection restored."),
					tr("LocalDNS yeniden çalışıyor.", "LocalDNS is working again."), false)
			}
		} else if fails++; fails == 2 && !down {
			down = true
			alert(tr("Bağlantı koptu.", "Connection lost."),
				tr("İnternete ya da DNS sunucularına ulaşılamıyor. İnternet gelince LocalDNS kendiliğinden devam eder.",
					"The internet or the DNS servers can't be reached. LocalDNS continues by itself when it's back."), true)
		}
		if reroute == nil || down {
			return
		}
		if routeCheck(domains) {
			routeFails = 0
			return
		}
		if routeFails++; routeFails < 2 || ctx.Err() != nil {
			return
		}
		routeFails = 0
		if reroute() {
			alert(tr("Yeniden bağlandı.", "Reconnected."),
				tr("DNS yönlendirmesi başka bir program tarafından kaldırılmıştı; yeniden kuruldu.",
					"Another program removed the DNS rule; it was set up again."), false)
		} else {
			alert(tr("Yeniden bağlanılamadı.", "Couldn't reconnect."),
				tr("DNS yönlendirmesi kaldırılmış ve yeniden kurulamadı. Bağlantıyı kesip yeniden bağlan.",
					"The DNS rule was removed and couldn't be restored. Disconnect and connect again."), true)
		}
	}
}
