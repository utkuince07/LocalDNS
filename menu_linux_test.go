//go:build linux && !android && !androidlinux

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesktopEntry(t *testing.T) {
	if e := desktopEntry("/var/lib/LocalDNS/run/localdns"); !strings.Contains(e, "\nExec=pkexec /var/lib/LocalDNS/run/localdns\n") || !strings.Contains(e, "\nIcon=localdns\n") {
		t.Errorf("beklenmeyen kısayol:\n%s", e)
	}
	if e := desktopEntry("/home/a b/my$app%"); !strings.Contains(e, `Exec=pkexec "/home/a b/my\\$app%%"`) {
		t.Errorf("özel karakterler kaçırılmadı:\n%s", e)
	}
}

func TestWriteIfChanged(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x", "a.desktop")
	if !writeIfChanged(p, []byte("1")) || writeIfChanged(p, []byte("1")) || !writeIfChanged(p, []byte("2")) {
		t.Fatal("yalnızca değişince yazmalı")
	}
	if b, _ := os.ReadFile(p); string(b) != "2" {
		t.Fatalf("içerik %q", b)
	}
	if len(appIconPNG) < 100 || string(appIconPNG[1:4]) != "PNG" {
		t.Fatal("simge gömülmedi")
	}
}
