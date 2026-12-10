//go:build windows

// LocalDNS masaüstü uygulaması: motor ve yerel pencere tek bir küçük programda (WebView ya da tarayıcı yok).
package main

import (
	"flag"
	"os"
	"path/filepath"
	"runtime/debug"
)

func main() {
	// Bellek: çöp toplayıcı daha sık çalışır, yığın küçük kalır (toplam ~15 MB hedefi)
	debug.SetGCPercent(40)
	debug.SetMemoryLimit(14 << 20)
	flag.Parse()
	waitOldInstance()
	if alreadyRunning() { // ikinci kez açılırsa mevcut pencereyi öne getir
		if !requestShow() && !focusExisting() {
			msgBox("LocalDNS zaten çalışıyor.", false)
		}
		return
	}
	if err := boot(isElevated()); err != nil {
		msgBox("LocalDNS başlatılamadı:\n"+err.Error(), true)
		os.Exit(1)
	}
	defer eng.Shutdown()
	go cleanupOldExe()
	go cleanupOldUI()
	if validMode(*startFlag) {
		go eng.Start(*startFlag)
	}
	runGUI() // Çıkış seçilince döner; defer'lar ayarları geri alır
}

// cleanupOldUI: eski sürümlerin (Tauri penceresi ve WebView2 verisi) bıraktığı dosyaları siler
func cleanupOldUI() {
	waitBoot()
	_ = os.RemoveAll(filepath.Join(secureDir(), "ui"))
	_ = os.RemoveAll(filepath.Join(dataDir, "webview"))
}
