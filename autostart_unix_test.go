//go:build darwin || (linux && !android && !androidlinux)

package main

import (
	"strings"
	"testing"
)

func TestServiceFiles(t *testing.T) {
	u := unitText("/var/lib/LocalDNS/system/app/localdns")
	for _, w := range []string{`ExecStart="/var/lib/LocalDNS/system/app/localdns" -autostart -no-open`, "Restart=on-failure", "WantedBy=multi-user.target", "After=network-online.target"} {
		if !strings.Contains(u, w) {
			t.Errorf("systemd: %q yok", w)
		}
	}
	p := plistText("/Library/Application Support/LocalDNS/system/app/localdns")
	for _, w := range []string{"<string>com.localdns.app</string>", "<string>/Library/Application Support/LocalDNS/system/app/localdns</string>", "<string>-autostart</string>", "<key>SuccessfulExit</key><false/>"} {
		if !strings.Contains(p, w) {
			t.Errorf("launchd: %q yok", w)
		}
	}
	if strings.Contains(plistText("/a&b<c"), "&b") {
		t.Error("plist kaçışı yok")
	}
}

func TestSetAutostartNeedsRoot(t *testing.T) {
	if linuxOrMacSys() {
		t.Skip("gerçek sistemde çalışıyor")
	}
	if err := setAutostart(true); err == nil {
		t.Fatal("root değilken servis eklendi")
	}
}
