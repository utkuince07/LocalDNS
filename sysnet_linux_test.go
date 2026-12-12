//go:build linux && !android && !androidlinux

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func withLinuxSys(t *testing.T) string {
	dir := t.TempDir()
	dataDir = filepath.Join(dir, "data")
	oldConf, oldRes, oldSys := resolvConf, useResolved, linuxSys
	resolvConf, useResolved, linuxSys = filepath.Join(dir, "resolv.conf"), func() bool { return false }, true
	t.Cleanup(func() { resolvConf, useResolved, linuxSys = oldConf, oldRes, oldSys })
	return dir
}

func TestLinuxResolvFile(t *testing.T) {
	withLinuxSys(t)
	orig := []byte("nameserver 192.0.2.1\nsearch lan\n")
	if err := os.WriteFile(resolvConf, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	if !routeOn([]string{"."}) {
		t.Fatal("routeOn")
	}
	if b, _ := os.ReadFile(resolvConf); !bytes.Equal(b, ourResolv()) {
		t.Fatalf("resolv.conf yazılmadı: %q", b)
	}
	if !hasLeftovers() || !linuxRouteIntact() {
		t.Fatal("yedek ya da denetim yanlış")
	}
	if got := systemDNSServers(); len(got) != 1 || got[0] != "192.0.2.1" {
		t.Fatalf("sağlayıcı DNS'i yedekten okunmadı: %v", got)
	}
	// ağ yöneticisi dosyayı yeniden yazdı: denetim fark eder, yeniden kurulum yedeği bozmaz
	_ = os.WriteFile(resolvConf, []byte("nameserver 198.51.100.7\n"), 0o644)
	if linuxRouteIntact() {
		t.Fatal("bozulma fark edilmedi")
	}
	if !routeOn([]string{"."}) {
		t.Fatal("yeniden kurulum")
	}
	if !sysRestore() {
		t.Fatal("sysRestore")
	}
	if b, _ := os.ReadFile(resolvConf); !bytes.Equal(b, orig) {
		t.Fatalf("eski hali geri gelmedi: %q", b)
	}
	if hasLeftovers() {
		t.Fatal("yedek silinmedi")
	}
}

func TestLinuxResolvSymlink(t *testing.T) {
	dir := withLinuxSys(t)
	target := filepath.Join(dir, "nm-resolv.conf")
	_ = os.WriteFile(target, []byte("nameserver 192.0.2.9\n"), 0o644)
	if err := os.Symlink(target, resolvConf); err != nil {
		t.Fatal(err)
	}
	if !routeOn([]string{"."}) {
		t.Fatal("routeOn")
	}
	if fi, _ := os.Lstat(resolvConf); fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("bağlantının yerine dosya konmadı")
	}
	if b, _ := os.ReadFile(target); !bytes.Contains(b, []byte("192.0.2.9")) {
		t.Fatal("bağlantının hedefi değişti")
	}
	if !sysRestore() {
		t.Fatal("sysRestore")
	}
	if l, err := os.Readlink(resolvConf); err != nil || l != target {
		t.Fatalf("bağlantı geri gelmedi: %q %v", l, err)
	}
}

func TestLinuxDryTouchesNothing(t *testing.T) {
	withLinuxSys(t)
	linuxSys = false
	_ = os.WriteFile(resolvConf, []byte("nameserver 192.0.2.1\n"), 0o644)
	routeOn([]string{"."})
	if b, _ := os.ReadFile(resolvConf); !bytes.Contains(b, []byte("192.0.2.1")) {
		t.Fatal("test modunda dosya değişti")
	}
}
