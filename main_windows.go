//go:build windows

// LocalDNS masaüstü uygulaması: kendi penceresi (WebView2), tarayıcı yok.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	webview2 "github.com/jchv/go-webview2"
)

func main() {
	flag.Parse()
	if *uninstallFlag { // Ayarlar > Uygulamalar > Kaldır
		runUninstall()
		return
	}
	if runSetup() { // LocalDNS-Setup.exe ya da -install: kurup kurulu programı açar
		return
	}
	crashLog()
	tuneGC()
	waitOldInstance()
	if alreadyRunning() { // ikinci kez açılırsa mevcut pencereyi öne getir
		if !requestShow() && !focusExisting() {
			msgBox("LocalDNS zaten çalışıyor.", false)
		}
		return
	}
	if maybeElevate() { // izinsiz açıldı: bir kez yönetici izni istenir; verilmezse normal modda devam
		return
	}
	if err := boot(isElevated()); err != nil {
		msgBox("LocalDNS başlatılamadı:\n"+err.Error(), true)
		os.Exit(1)
	}
	defer eng.Shutdown()
	go cleanupOldExe()
	if runTauri() { // Tauri penceresi (gömülüyse); açılamazsa aşağıdaki yerleşik pencere
		return
	}

	dpi := systemDPI()
	wv, hv := 380*dpi/96, 720*dpi/96 // iç alan (arayüz 380x720 için tasarlandı)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(dataDir, "webview"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: "LocalDNS", Width: wv, Height: hv, IconId: 1, Center: true,
		},
	})
	if w == nil {
		applog("[HATA] WebView2 başlatılamadı.")
		msgBox("LocalDNS penceresi açılamadı: Microsoft Edge WebView2 Runtime gerekli.\n\n"+
			"Windows 10/11'de genelde hazır gelir. Yoksa Microsoft'un sitesinden \"WebView2 Runtime\" indirip kur.", true)
		return
	}
	w.SetSize(int(wv), int(hv), webview2.HintFixed)
	tr := setupTray(w) // pencereyi kapatmak = tepsiye gizle; Çıkış tepsi menüsünden
	defer tr.remove()
	quitFn = func() { w.Dispatch(tr.quit) }
	// Oturum anahtarı yalnızca kendi adresimizdeki sayfaya verilir (bkz. apikey.go)
	w.Init(fmt.Sprintf(`if(location.origin==="http://127.0.0.1:%d")window.__ldKey=%q;`, *uiPort, apiKey))
	w.Navigate(fmt.Sprintf("http://127.0.0.1:%d/", *uiPort))
	if startedHidden() { // Windows açılışında: yalnızca tepside
		pShowWindow.Call(uintptr(w.Window()), swHide)
	}
	if m := launchMode(); m != "" {
		eng.Start(m)
	}
	w.Run() // Çıkış seçilince döner; defer'lar ayarları geri alır
}

// crashLog: program beklenmedik şekilde çökerse nedeni %LOCALAPPDATA%\LocalDNS\crash.txt dosyasına yazılır
// (penceresiz programın hata çıktısı hiçbir yere gitmez). Sorun raporuna eklemek için.
func crashLog() {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return
	}
	dir := filepath.Join(base, "LocalDNS")
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "crash.txt"), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	_ = debug.SetCrashOutput(f, debug.CrashOptions{})
	_ = f.Close() // SetCrashOutput kendi kopyasını tutar
}
