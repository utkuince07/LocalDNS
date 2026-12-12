// Sorun raporu: sürüm, sistem, mod, ayarların özeti ve son kayıt satırları tek bir metin olarak kopyalanır.
// Ziyaret edilen sitelerin listesi, izin verilen siteler ve özel DNS adresi rapora girmez.
package main

import (
	"fmt"
	"net/url"
	"runtime"
	"strings"
	"time"
)

func runtimeOS() string { return runtime.GOOS + "/" + runtime.GOARCH }

func yesNo(b bool) string {
	return tr(map[bool]string{true: "açık", false: "kapalı"}[b], map[bool]string{true: "on", false: "off"}[b])
}

func filterLine(s adStatus) string {
	if !s.On {
		return yesNo(false)
	}
	t := yesNo(true) + " · " + s.Level + " · " + itoa(s.Count) + tr(" adres", " names") + " · " + itoa(s.Blocked) + tr(" engellendi", " blocked")
	if s.State != "" {
		t += " · " + s.State
	}
	if s.Err != "" {
		t += " · " + s.Err
	}
	return t
}

func reportText() string {
	var b strings.Builder
	w := func(k, v string) { fmt.Fprintf(&b, "%-22s %s\n", k+":", v) }
	s := eng.snapshot()
	cfgMu.Lock()
	c := cfg
	allowN := len(cfg.AdAllow)
	cfgMu.Unlock()
	b.WriteString(tr("LocalDNS sorun raporu", "LocalDNS problem report") + " · " + time.Now().Format("2006-01-02 15:04") + "\n\n")
	w(tr("Sürüm", "Version"), appVersion)
	w(tr("Sistem", "System"), osVersion())
	w(tr("Yönetici", "Administrator"), yesNo(s.Admin))
	w(tr("Durum", "State"), s.State+map[bool]string{true: " · " + s.Msg, false: ""}[s.Msg != ""])
	w(tr("Mod", "Mode"), modeNames[s.Mode])
	// Özel DoH adresi (içinde kişisel anahtar olabilir) rapora yazılmaz, yalnızca varlığı belirtilir
	ids, cu := dnsSelection()
	var names []string
	for _, id := range ids {
		names = append(names, providerByID(id).Name)
	}
	d := strings.Join(names, " + ")
	if cu != "" {
		d = strings.TrimPrefix(d+tr(" + özel adres", " + custom address"), " + ")
	}
	w("DNS", d+map[bool]string{true: tr(" · otomatik", " · automatic"), false: ""}[c.DNSAuto])
	w(tr("Reklam engelleyici", "Ad blocker"), filterLine(adSnapshot()))
	w(tr("Zararlı site koruması", "Malicious sites"), filterLine(threatSnapshot()))
	if allowN > 0 {
		w(tr("İzin verilen", "Allowed"), itoa(allowN)+tr(" site", " sites"))
	}
	z := yesNo(s.ZapretOn)
	if s.ZapretOn {
		z += " · " + tr("yöntem ", "method ") + itoa(zapretProfile()) + " · " + s.ZapretState
		if s.ZapretVersion != "" {
			z += " · " + s.ZapretVersion
		}
		if s.ZapretMsg != "" {
			z += " · " + s.ZapretMsg
		}
	}
	if isWindows {
		w(tr("Ses düzeltmesi", "Voice fix"), z)
	}
	voiceMu.Lock()
	v := voice
	voiceMu.Unlock()
	switch {
	case v.OK == nil:
		w(tr("Ses sunucusu", "Voice server"), tr("henüz yok", "none yet"))
	case *v.OK:
		t := tr("bağlandı", "connected") + " · " + stratTR[v.Strat]
		if v.Ms > 0 {
			t += " · " + itoa(v.Ms) + " ms"
		}
		w(tr("Ses sunucusu", "Voice server"), t)
	default:
		w(tr("Ses sunucusu", "Voice server"), tr("bağlanamadı", "failed")+" · "+v.Err)
	}
	n := stats.total.Load()
	avg := int64(0)
	if n > 0 {
		avg = stats.sumMs.Load() / n
	}
	w(tr("Sorgular", "Queries"), fmt.Sprintf("%d · %s %d ms · %s %d", n, tr("ort.", "avg."), avg, tr("hata", "errors"), stats.errors.Load()))
	w(tr("Tünel", "Tunnel"), fmt.Sprintf("%d · %s %d", stats.tunnels.Load(), tr("başarısız", "failed"), stats.failures.Load()))
	if s.Mode == "web" && isWindows {
		w(tr("Tarayıcı", "Browser"), fmt.Sprintf("PAC %d · %s %d", pacFetches.Load(), tr("bağlantı", "connections"), browserConns.Load()))
	}
	b.WriteString("\n" + tr("Son kayıtlar", "Recent log") + ":\n")
	hide := customHost(cu)
	allowMu.Lock()
	allowed := append([]string(nil), adAllow...)
	allowMu.Unlock()
	for _, l := range recentLog(60) {
		if hide != "" {
			l = strings.ReplaceAll(l, hide, tr("<özel adres>", "<custom address>"))
		}
		for _, h := range allowed {
			if h != "" {
				l = strings.ReplaceAll(l, h, tr("<izinli site>", "<allowed site>"))
			}
		}
		b.WriteString(l + "\n")
	}
	return b.String()
}

// customHost: özel DoH adresinin sunucu adı (kayıt satırlarından gizlemek için)
func customHost(cu string) string {
	if cu == "" {
		return ""
	}
	if u, err := url.Parse(cu); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return cu
}

// GitHub'da hazır doldurulmuş hata kaydı: rapor "Sorun raporu" alanına konur. Adres çok uzun olmasın diye
// (tarayıcılar ve GitHub ~8 KB üstünü kesebilir) en eski kayıt satırları atılır; üstteki özet hep kalır.
const issueBase = "https://github.com/utkuince07/LocalDNS/issues/new"

func issueURL(platform, report string) string {
	lines := strings.Split(strings.TrimRight(report, "\n"), "\n")
	head := len(lines)
	for i, l := range lines {
		if strings.HasSuffix(l, ":") && (strings.HasPrefix(l, "Son kayıtlar") || strings.HasPrefix(l, "Recent log")) {
			head = i + 1
			break
		}
	}
	for {
		q := url.Values{}
		q.Set("template", "hata.yml")
		q.Set("platform", platform)
		q.Set("log", strings.Join(lines, "\n"))
		u := issueBase + "?" + q.Encode()
		if len(u) <= 7000 || head >= len(lines) {
			return u
		}
		lines = append(lines[:head], lines[head+1:]...)
	}
}

func platformName() string {
	switch runtime.GOOS {
	case "windows":
		return "Windows"
	case "linux":
		return "Linux"
	case "darwin":
		return "macOS"
	}
	return ""
}
