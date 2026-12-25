//go:build linux && !android && !androidlinux

package main

import (
	"bytes"
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

//go:embed trayicons/app.png
var appIconPNG []byte

const (
	menuDesktop = "/usr/local/share/applications/localdns.desktop"
	menuIcon    = "/usr/local/share/icons/hicolor/128x128/apps/localdns.png"
)

// desktopEntry: uygulama menüsündeki kısayol. pkexec yönetici şifresini sorar; LocalDNS açan kullanıcıyı
// PKEXEC_UID'den bulur (adoptPkexecUser), arayüz ve tepsi simgesi onun masaüstünde açılır.
func desktopEntry(exe string) string {
	q := exe
	if strings.ContainsAny(exe, " \t\"'\\$`%") {
		q = `"` + strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "$", `\\$`, "`", "\\\\`", "%", "%%").Replace(exe) + `"`
	}
	return "[Desktop Entry]\nType=Application\nName=LocalDNS\nGenericName=DNS\n" +
		"Comment=Discord'a ve engelli sitelere VPN'siz bağlan\nComment[en]=Open Discord and blocked sites without a VPN\n" +
		"Exec=pkexec " + q + "\nIcon=localdns\nTerminal=false\nCategories=Network;\nKeywords=dns;doh;discord;dpi;\n"
}

// menuExe: kısayolun açacağı dosya; geçici bir yerden (/tmp, go run) çalışıyorsa kısayol yazılmaz
func menuExe() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	if !filepath.IsAbs(exe) || strings.HasPrefix(exe, os.TempDir()+"/") || strings.HasPrefix(exe, "/tmp/") ||
		strings.Contains(exe, "/go-build") {
		return ""
	}
	return exe
}

// installMenuEntry: root olarak her açılışta uygulama menüsüne "LocalDNS" kısayolunu ekler ya da yolunu
// günceller (tek dosya .run nereye açıldıysa orayı gösterir). Değişiklik yoksa diske dokunmaz.
func installMenuEntry() {
	if !linuxSys || os.Getenv("LOCALDNS_NO_MENU") != "" {
		return
	}
	exe := menuExe()
	if exe == "" {
		return
	}
	writeIfChanged(menuIcon, appIconPNG)
	if writeIfChanged(menuDesktop, []byte(desktopEntry(exe))) {
		applog("[i] Uygulama menüsüne LocalDNS kısayolu eklendi")
	}
}

// removeMenuEntry: "-remove-menu": kısayolu ve simgesini siler (kaldırırken)
func removeMenuEntry() {
	_ = os.Remove(menuDesktop)
	_ = os.Remove(menuIcon)
}

func writeIfChanged(path string, data []byte) bool {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return false
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return false
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return false
	}
	return true
}
