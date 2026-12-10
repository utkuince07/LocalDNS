//go:build android || androidlinux

// Android giriş noktası. Uygulama (Java) bu ikiliyi çalıştırır, VPN'in TUN dosya tanıtıcısını
// soyut bir unix soketi üzerinden (SCM_RIGHTS) verir. Durum her saniye stdout'a tek satır JSON yazılır.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var (
	sockFlag = flag.String("sock", "", "TUN tanıtıcısının alınacağı soyut unix soketi")
	modeFlag = flag.String("mode", "discord", "discord|all")
	tzFlag   = flag.Int("tz", 0, "yerel saat farkı (saniye); kayıt saatleri için")
	dnsFlag  = flag.String("dns", "", "DNS sağlayıcıları, virgülle (cloudflare,google,quad9,adguard)")
	dnsURL   = flag.String("dns-custom", "", "isteğe bağlı özel DoH adresi (https://…)")
)

func emit(v any) {
	b, _ := json.Marshal(v)
	os.Stdout.Write(append(b, '\n'))
}

func receiveTun(name string) (*os.File, error) {
	c, err := net.Dial("unix", "@"+name)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	uc := c.(*net.UnixConn)
	// Soketin karşı ucu yalnızca kendi uygulamamız olabilir (başka uygulama VPN arayüzünü veremez/çalamaz)
	if err := checkPeerUID(uc); err != nil {
		return nil, err
	}
	_ = uc.SetDeadline(time.Now().Add(10 * time.Second))
	buf := make([]byte, 16)
	oob := make([]byte, syscall.CmsgSpace(4*4))
	_, oobn, _, _, err := uc.ReadMsgUnix(buf, oob)
	if err != nil {
		return nil, err
	}
	msgs, err := syscall.ParseSocketControlMessage(oob[:oobn])
	if err != nil {
		return nil, err
	}
	for _, m := range msgs {
		fds, err := syscall.ParseUnixRights(&m)
		if err == nil && len(fds) > 0 {
			_, _ = uc.Write([]byte{1}) // alındı
			syscall.CloseOnExec(fds[0])
			return os.NewFile(uintptr(fds[0]), "tun"), nil
		}
	}
	return nil, errors.New("TUN tanıtıcısı gelmedi")
}

func checkPeerUID(uc *net.UnixConn) error {
	rc, err := uc.SyscallConn()
	if err != nil {
		return err
	}
	var cred *syscall.Ucred
	var serr error
	if err := rc.Control(func(fd uintptr) {
		cred, serr = syscall.GetsockoptUcred(int(fd), syscall.SOL_SOCKET, syscall.SO_PEERCRED)
	}); err != nil {
		return err
	}
	if serr != nil {
		return serr
	}
	if int(cred.Uid) != os.Getuid() {
		return fmt.Errorf("soket başka bir uygulamaya ait (uid %d)", cred.Uid)
	}
	return nil
}

func main() {
	flag.Parse()
	consoleLog = false
	time.Local = time.FixedZone("yerel", *tzFlag)
	initPaths()
	modeName := map[string]string{"discord": "Discord uygulaması", "all": "Tüm uygulamalar"}[*modeFlag]
	if modeName == "" {
		modeName = *modeFlag
	}
	var ids []string
	for _, id := range strings.Split(*dnsFlag, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	if _, _, err := setDNSServers(ids, *dnsURL); err != nil {
		applog("[!] %v", err)
		_, _, _ = setDNSServers(ids, "")
	}
	tun, err := receiveTun(*sockFlag)
	if err != nil {
		emit(map[string]any{"fatal": "VPN arayüzü alınamadı: " + err.Error()})
		os.Exit(2)
	}
	applog("[OK] LocalDNS telefon motoru başladı (%s). Güvenli DNS: %s", modeName, dnsLabel())
	if *modeFlag == "discord" {
		applog("[i] Discord açıksa tamamen kapatıp yeniden açın; eski bağlantılar ancak böyle yenilenir.")
	}

	ctx, cancel := context.WithCancel(context.Background())
	// Uygulama kapanırsa (stdin kapanır) ya da sinyal gelirse çık
	go func() {
		r := bufio.NewReader(os.Stdin)
		for {
			if _, err := r.ReadByte(); err != nil {
				cancel()
				return
			}
		}
	}()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, os.Interrupt)
	go func() { <-sig; cancel() }()

	start := time.Now()
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			n := stats.total.Load()
			var avg int64
			if n > 0 {
				avg = stats.sumMs.Load() / n
			}
			stats.mu.Lock()
			recent := append([]recentItem{}, stats.recent[:min(20, len(stats.recent))]...)
			stats.mu.Unlock()
			emit(map[string]any{
				"up": int64(time.Since(start).Seconds()), "dns": n, "hits": stats.hits.Load(), "errors": stats.errors.Load(),
				"tunnels": stats.tunnels.Load(), "failures": stats.failures.Load(), "avgMs": avg,
				"tcp": mstats.tcpOpen.Load(), "udp": mstats.udpOpen.Load(),
				"in": mstats.bytesIn.Load(), "out": mstats.bytesOut.Load(),
				"voice": voiceSnapshot(), "recent": recent, "log": recentLog(80),
			})
		}
	}()

	errc := make(chan error, 1)
	go func() { errc <- runMobile(ctx, tun) }()
	select {
	case <-ctx.Done():
	case err := <-errc:
		if err != nil {
			applog("[!] VPN arayüzü kapandı: %v", err)
		}
	}
	tun.Close()
	applog("[OK] Motor durdu.")
}
