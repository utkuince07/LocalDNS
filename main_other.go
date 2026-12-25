//go:build !windows && !android && !androidlinux

// Windows dışı masaüstü (Linux): pencere yok; motor ve arayüz (tarayıcıda http://127.0.0.1:8053) çalışır.
// Sistemin DNS ayarı için root gerekir: sudo ./localdns. -dry ile sistem ayarlarına dokunulmaz (test).
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

var (
	dryFlag     = flag.Bool("dry", false, "sistem ayarlarına dokunma (test)")
	restoreFlag = flag.Bool("restore", false, "kalan DNS ayarını geri al ve çık")
	noOpenFlag  = flag.Bool("no-open", false, "arayüzü tarayıcıda açma")
	noTrayFlag  = flag.Bool("no-tray", false, "tepsi / menü çubuğu simgesini gösterme")
	trayFlag    = flag.Bool("tray", false, "(iç kullanım) yalnızca tepsi simgesi; motora 127.0.0.1'den bağlanır")
	rmMenuFlag  = flag.Bool("remove-menu", false, "Linux: uygulama menüsündeki kısayolu sil ve çık")
)

func main() {
	flag.Parse()
	if *trayFlag {
		runTray(*uiPort)
		return
	}
	admin := platformInit(*dryFlag)
	if *rmMenuFlag {
		removeMenuEntry()
		return
	}
	if *restoreFlag {
		initPaths()
		if !admin {
			fmt.Println("root gerekli: sudo ./localdns -restore")
			os.Exit(1)
		}
		if !sysRestore() {
			os.Exit(1)
		}
		fmt.Println("Tamam: DNS ayarı geri alındı.")
		return
	}
	if alreadyRunning() {
		url := fmt.Sprintf("http://127.0.0.1:%d/", *uiPort)
		fmt.Println("LocalDNS zaten çalışıyor:", url)
		if !*noOpenFlag && !startedHidden() {
			// ör. açılışta servis olarak başladıysa: arayüzü aç. Anahtar yalnızca root'a özel dosyada.
			initPaths()
			if k := readKeyFile(); k != "" {
				openUI(url + "#k=" + k)
			} else {
				fmt.Println("Arayüzü açmak için: sudo localdns")
			}
		}
		return
	}
	if err := boot(admin); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	writeKeyFile()
	if admin && !*dryFlag {
		installMenuEntry()
	}
	url := fmt.Sprintf("http://127.0.0.1:%d/", *uiPort)
	fmt.Println("LocalDNS arayüzü:", url, "(yeniden açmak için: sudo localdns)")
	if !admin {
		fmt.Println("Bağlanmak için root gerekli: sudo ./localdns")
	}
	go cleanupOldExe()
	if !*dryFlag && !*noOpenFlag && !startedHidden() {
		openUI(uiURLWithKey(url))
	}
	if m := launchMode(); m != "" {
		eng.Start(m)
	}
	if !*noTrayFlag {
		startTray()
	}
	done := make(chan struct{})
	quitFn = func() { close(done) }
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	select {
	case <-done:
	case <-sig:
	}
	stopTray()
	eng.Shutdown()
	execPending() // güncellemeden sonra: yeni sürüm aynı süreçte açılır
}
