//go:build (linux && !android && !androidlinux) || (darwin && cgo)

// Linux ve macOS tepsi / menü çubuğu simgesi. Motor root olarak çalışır; simge ise kullanıcının oturumunda ayrı,
// yetkisiz bir süreçtir ("localdns -tray"). Motorla yalnızca 127.0.0.1'deki arayüz üzerinden konuşur; oturum
// anahtarını başlatan motordan standart girdiyle alır (ortam değişkeni ya da dosya kullanılmaz).
// Linux'ta simge D-Bus StatusNotifierItem ile gösterilir (KDE, Cinnamon, XFCE, MATE, Budgie; GNOME'da
// AppIndicator eklentisiyle). Simge gösterilemezse süreç sessizce kapanır, LocalDNS etkilenmez.
package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"fyne.io/systray"
)

const traySupported = true

var (
	//go:embed trayicons/on.png
	trayIconOn []byte
	//go:embed trayicons/off.png
	trayIconOff []byte
)

type trayClient struct {
	base, key string
	hc, poll  *http.Client // poll: uzun yoklama (cevap 25 sn bekleyebilir)
}

func (c *trayClient) call(method, path, body string) (map[string]any, error) {
	return c.do(c.hc, method, path, body)
}

func (c *trayClient) do(hc *http.Client, method, path, body string) (map[string]any, error) {
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-localdns", c.key)
	if body != "" {
		req.Header.Set("content-type", "application/json")
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var m map[string]any
	err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&m)
	return m, err
}

// trayOpen: arayüzü kullanıcının tarayıcısında açar (bu süreç zaten kullanıcının kendisi)
func trayOpen(url string) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "/usr/bin/open"
	}
	cmd := exec.Command(name, url)
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }()
	}
}

// runTray: "localdns -tray" sürecinin tamamı; anahtar standart girdinin ilk satırında gelir
func runTray(port int) {
	line, _ := bufio.NewReader(io.LimitReader(os.Stdin, 256)).ReadString('\n')
	key := strings.TrimSpace(line)
	if len(key) != 64 {
		fmt.Fprintln(os.Stderr, "tepsi: anahtar yok")
		os.Exit(2)
	}
	c := &trayClient{base: fmt.Sprintf("http://127.0.0.1:%d", port), key: key, hc: &http.Client{Timeout: 5 * time.Second},
		poll: &http.Client{Timeout: trayWait + 10*time.Second}}
	systray.Run(func() { trayReady(c) }, func() {})
}

func trayReady(c *trayClient) {
	en := false
	tt := func(tr, eng string) string {
		if en {
			return eng
		}
		return tr
	}
	systray.SetIcon(trayIconOff)
	systray.SetTitle("")
	systray.SetTooltip("LocalDNS")
	st := systray.AddMenuItem("LocalDNS", "")
	st.Disable()
	systray.AddSeparator()
	toggle := systray.AddMenuItem("Bağlan", "")
	open := systray.AddMenuItem("Arayüzü aç", "")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Çıkış", "")

	state, lastIcon, misses := "", "", 0
	refresh := func(s map[string]any) bool {
		if s == nil {
			misses++
			return misses < 5 // motor kapandıysa (ya da yeniden başlarken) birkaç denemeden sonra simge de kapanır
		}
		misses = 0
		if p, ok := s["prefs"].(map[string]any); ok {
			en = p["lang"] != "tr"
		}
		state, _ = s["state"].(string)
		label := map[string][2]string{"açık": {"Bağlı", "Connected"}, "başlıyor": {"Bağlanıyor…", "Connecting…"},
			"duruyor": {"Kesiliyor…", "Disconnecting…"}, "hata": {"Hata", "Error"}}[state]
		if label[0] == "" {
			label = [2]string{"Kapalı", "Off"}
		}
		st.SetTitle("LocalDNS: " + tt(label[0], label[1]))
		systray.SetTooltip("LocalDNS: " + tt(label[0], label[1]))
		if state == "açık" {
			toggle.SetTitle(tt("Bağlantıyı kes", "Disconnect"))
		} else {
			toggle.SetTitle(tt("Bağlan", "Connect"))
		}
		if state == "başlıyor" || state == "duruyor" {
			toggle.Disable()
		} else {
			toggle.Enable()
		}
		open.SetTitle(tt("Arayüzü aç", "Open LocalDNS"))
		quit.SetTitle(tt("Çıkış (bağlantıyı keser)", "Quit (disconnects)"))
		icon := "off"
		if state == "açık" {
			icon = "on"
		}
		if icon != lastIcon {
			lastIcon = icon
			if icon == "on" {
				systray.SetIcon(trayIconOn)
			} else {
				systray.SetIcon(trayIconOff)
			}
		}
		return true
	}
	// Durum uzun yoklamayla gelir: motor yalnızca bir şey değişince (ya da 25 sn'de bir) cevap verir
	updates := make(chan map[string]any, 1)
	go func() {
		h := ""
		for {
			s, err := c.do(c.poll, "GET", "/api/tray?h="+h, "")
			if err != nil {
				updates <- nil
				time.Sleep(2 * time.Second)
				continue
			}
			h, _ = s["h"].(string)
			updates <- s
		}
	}()
	go func() {
		for {
			select {
			case s := <-updates:
				if !refresh(s) {
					systray.Quit()
					return
				}
			case <-toggle.ClickedCh:
				if state == "açık" {
					_, _ = c.call("POST", "/api/stop", "{}")
				} else {
					_, _ = c.call("POST", "/api/start", `{"mode":"web"}`)
				}
			case <-open.ClickedCh:
				trayOpen(c.base + "/#k=" + c.key)
			case <-quit.ClickedCh:
				_, _ = c.call("POST", "/api/quit", "{}")
				systray.Quit()
				return
			}
		}
	}()
}
