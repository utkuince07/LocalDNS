// Ses sunucusu gecikmesi: Discord'un ses sunucusuna (discord.media) bağlanma süresi ölçülür ve ana sayfadaki
// "Ses sunucusu" satırında gösterilir. Yalnızca TCP el sıkışması yapılır, veri gönderilmez.
package main

import (
	"context"
	"net"
	"sync/atomic"
	"time"
)

var voiceDial = func(addr string, timeout time.Duration) (time.Duration, error) {
	t0 := time.Now()
	c, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return 0, err
	}
	d := time.Since(t0)
	c.Close()
	return d, nil
}

// noteVoiceHost: Discord'un sorduğu ses sunucusu adı (Windows'ta ses tünele girmez, ad DNS'ten öğrenilir)
func noteVoiceHost(name string) {
	voiceMu.Lock()
	if voice.OK == nil && voice.Host != name {
		voice.Host, voice.Ms = name, 0
	}
	voiceMu.Unlock()
}

// measureVoice: sunucunun adresine 3 kez bağlanır, en kısa süreyi döndürür (0: ölçülemedi)
func measureVoice(host string) int64 {
	ips := lookupIPs(host)
	if len(ips) == 0 {
		return 0
	}
	best := time.Duration(0)
	for i := 0; i < 3; i++ {
		d, err := voiceDial(net.JoinHostPort(ips[0], "443"), 2*time.Second)
		if err == nil && (best == 0 || d < best) {
			best = d
		}
	}
	if best == 0 {
		return 0
	}
	return max(1, best.Milliseconds())
}

// uiSeen: arayüzün son açık görüldüğü an (UnixNano). Pencere / uygulama kapalıyken gereksiz ölçüm yapılmaz.
var uiSeen atomic.Int64

// uiWake: arayüz yeniden açılınca ölçüm döngüsü beklemeden uyanır
var uiWake = make(chan struct{}, 1)

func markUI() {
	if !uiActive() {
		select {
		case uiWake <- struct{}{}:
		default:
		}
	}
	uiSeen.Store(time.Now().UnixNano())
}

func uiActive() bool { return time.Since(time.Unix(0, uiSeen.Load())) < 15*time.Second }

// voicePingLoop: bağlıyken ses sunucusu bilindiği sürece ölçer (yeni sunucuda hemen, sonra 15 saniyede bir).
// Arayüz açık değilse ölçmez: sonucu gören yoksa ağ ve pil harcanmasın.
func voicePingLoop(ctx context.Context) {
	t := time.NewTimer(5 * time.Second)
	defer t.Stop()
	var lastHost string
	var lastAt time.Time
	for {
		voiceMu.Lock()
		host, ok := voice.Host, voice.OK == nil || *voice.OK
		voiceMu.Unlock()
		if host != "" && ok && uiActive() && (host != lastHost || time.Since(lastAt) >= 15*time.Second) {
			lastHost, lastAt = host, time.Now()
			ms := measureVoice(host)
			voiceMu.Lock()
			if voice.Host == host {
				voice.Ms = ms
			}
			voiceMu.Unlock()
		}
		// Arayüz kapalıyken seyrek uyanır (açılınca uiWake ile hemen döner)
		if uiActive() {
			t.Reset(5 * time.Second)
		} else {
			t.Reset(time.Minute)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-uiWake:
		}
	}
}
