//go:build linux && !android

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectBrowserDoH(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("SUDO_USER", "")
	write := func(p, s string) {
		p = filepath.Join(h, p)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := detectBrowserDoH(); len(got) != 0 {
		t.Fatalf("boş klasörde %v", got)
	}
	write(".config/google-chrome/Local State", `{"browser":{"x":1},"dns_over_https":{"mode":"secure","templates":"https://chrome.cloudflare-dns.com/dns-query"}}`)
	write(".config/microsoft-edge/Local State", `{"dns_over_https":{"mode":"automatic"}}`) // sistem DNS'ine göre: sorun değil
	write(".config/BraveSoftware/Brave-Browser/Local State", `{bozuk`)
	write(".mozilla/firefox/abc.default-release/prefs.js", "// Mozilla\nuser_pref(\"browser.x\", true);\nuser_pref(\"network.trr.mode\", 2);\n")
	write(".mozilla/firefox/eski.default/prefs.js", "user_pref(\"network.trr.mode\", 5);\n")
	got := detectBrowserDoH()
	if len(got) != 2 || got[0].Browser != "Chrome" || got[0].Settings != "chrome://settings/security" || got[1].Browser != "Firefox" {
		t.Fatalf("beklenen Chrome ve Firefox, gelen %+v", got)
	}
	if dohNames(got) != "Chrome, Firefox" {
		t.Fatal(dohNames(got))
	}
	write(".mozilla/firefox/abc.default-release/prefs.js", "user_pref(\"network.trr.mode\", 5);\n")
	write(".config/google-chrome/Local State", `{"dns_over_https":{"mode":"off"}}`)
	if got := detectBrowserDoH(); len(got) != 0 {
		t.Fatalf("kapatıldıktan sonra %v", got)
	}
}
