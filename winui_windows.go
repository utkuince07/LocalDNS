//go:build windows

// Tauri penceresiyle çalışırken tepsi simgesi motordadır (bu program): pencere kapatılınca pencere programı
// (LocalDNS-UI) tamamen kapanır ve belleği boşalır; arka planda yalnızca motor ve simgesi kalır. Simgeye
// tıklayınca (ya da LocalDNS ikinci kez açılınca) pencere yeniden başlatılır.
package main

import (
	"bytes"
	_ "embed"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

//go:embed trayicons/app.png
var appIconPNG []byte

// uiProc: çalışan pencere programı (yoksa nil)
var (
	uiMu      sync.Mutex
	uiCmd     *exec.Cmd
	uiStarted time.Time
	uiQuit    bool // Çıkış seçildi: pencere yeniden açılmaz
	uiErr     bool // pencere programı son kez hatayla kapandı
)

// uiFailed: pencere programı hatayla kapandı mı (Çıkış seçilmeden)
func uiFailed() bool {
	uiMu.Lock()
	defer uiMu.Unlock()
	return uiErr && !uiQuit
}

// startUI: pencere programını başlatır. Zaten açıksa öne getirmesini ister.
func startUI(hidden bool) error {
	uiMu.Lock()
	defer uiMu.Unlock()
	if uiQuit {
		return nil
	}
	if uiCmd != nil {
		showReq.Add(1) // açık pencere durumu izler ve öne gelir
		return nil
	}
	path, release, err := extractUI()
	if err != nil {
		return err
	}
	args := []string{"--port", strconv.Itoa(*uiPort), "--no-tray"}
	if hidden {
		args = append(args, "--hidden")
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	// Oturum anahtarı komut satırında değil ortam değişkeninde: başka programlar okuyamaz (bkz. apikey.go)
	cmd.Env = append(os.Environ(), "LOCALDNS_KEY="+apiKey)
	err = cmd.Start()
	release()
	if err != nil {
		return err
	}
	uiCmd, uiStarted = cmd, time.Now()
	go func() {
		err := cmd.Wait()
		uiMu.Lock()
		if uiCmd == cmd {
			uiCmd = nil
			uiErr = err != nil
		}
		quitting := uiQuit
		uiMu.Unlock()
		if quitting {
			return
		}
		if err != nil {
			applog("[!] Pencere beklenmedik şekilde kapandı (%v); tepsi simgesinden yeniden açılabilir.", err)
			return
		}
		// Pencere kapatıldı: ilk seferde LocalDNS'in arka planda sürdüğünü söyle
		if t := theTray; t != nil && !t.hinted {
			t.hinted = true
			t.balloon(tr("LocalDNS arka planda çalışıyor", "LocalDNS keeps running in the background"),
				tr("Bağlantı açık kalır. Pencereyi bu simgeden açarsın; tamamen kapatmak için sağ tıklayıp Çıkış'ı seç.",
					"The connection stays on. Open the window from this icon; to quit, right-click it and choose Quit."))
		}
	}()
	return nil
}

// stopUI: Çıkış: pencere programını kapatır (kendisi kapanmazsa 1,5 sn sonra sonlandırır)
func stopUI() {
	uiMu.Lock()
	uiQuit = true
	cmd := uiCmd
	uiMu.Unlock()
	if cmd == nil || cmd.Process == nil {
		return
	}
	for i := 0; i < 15; i++ {
		uiMu.Lock()
		gone := uiCmd == nil
		uiMu.Unlock()
		if gone {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
}

// uiRunning: pencere programı açık mı; ne kadar süredir
func uiRunning() (bool, time.Duration) {
	uiMu.Lock()
	defer uiMu.Unlock()
	return uiCmd != nil, time.Since(uiStarted)
}

// openFromTray: simgeye tıklanınca / "LocalDNS'i aç"
func openFromTray() {
	go func() {
		if err := startUI(false); err != nil {
			applog("[!] Pencere açılamadı: %v", err)
			msgBox(tr("LocalDNS penceresi açılamadı:\n", "The LocalDNS window could not be opened:\n")+err.Error(), true)
		}
	}()
}

// setupEngineTray: motorun görünmez penceresinde tepsi simgesi (watchEndSession'ın iş parçacığında çağrılır)
func setupEngineTray(hwnd uintptr) {
	name, _ := windows.UTF16PtrFromString("TaskbarCreated")
	tbm, _, _ := pRegisterWindowMsgW.Call(uintptr(unsafe.Pointer(name)))
	cfgMu.Lock()
	color := iconColorOr(cfg.IconColor)
	cfgMu.Unlock()
	t := &tray{hwnd: hwnd, icon: trayIcon(color), taskbarMsg: tbm, tip: trayTip(),
		onShow: openFromTray, onQuit: func() { quitFn() }}
	theTray = t
	t.add()
	go func() {
		lastColor := color
		for range time.Tick(2 * time.Second) {
			t.mu.Lock()
			removed := t.removed
			t.mu.Unlock()
			if removed {
				return
			}
			t.setTip(trayTip())
			cfgMu.Lock()
			c := iconColorOr(cfg.IconColor)
			cfgMu.Unlock()
			if c != lastColor { // Ayarlar › Görünüm › Simge rengi
				lastColor = c
				t.setIcon(trayIcon(c))
			}
		}
	}()
}

// engineTrayProc: görünmez motor penceresinin tepsi mesajları. true: mesaj işlendi.
func engineTrayProc(hwnd, msg, wp, lp uintptr) bool {
	t := theTray
	if t == nil || hwnd != t.hwnd {
		return false
	}
	switch {
	case msg == wmTray:
		switch lp & 0xFFFF {
		case wmLButtonUp, wmLButtonDbl:
			t.show()
		case wmRButtonUp, wmContextMenu:
			t.menu()
		}
		return true
	case t.taskbarMsg != 0 && msg == t.taskbarMsg: // Explorer yeniden başladı: simgeyi yeniden ekle
		t.mu.Lock()
		removed := t.removed
		t.mu.Unlock()
		if !removed {
			t.add()
		}
		return true
	}
	return false
}

// --- simge rengi ---

var (
	gdi32               = windows.NewLazySystemDLL("gdi32.dll")
	pCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap       = gdi32.NewProc("CreateBitmap")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pCreateIconIndirect = user32.NewProc("CreateIconIndirect")
	trayIconMu          sync.Mutex
	trayIconCache       = map[string]uintptr{}
)

// trayIcon: tepsi simgesi; mavi (varsayılan) için programın kendi simgesi, diğer renklerde tonu kaydırılmış kopya
func trayIcon(color string) uintptr {
	trayIconMu.Lock()
	defer trayIconMu.Unlock()
	if h, ok := trayIconCache[color]; ok {
		return h
	}
	cx, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	cy, _, _ := pGetSystemMetrics.Call(50)
	var h uintptr
	if shift, ok := iconShift(color); ok && color != "blue" {
		h = tintedHIcon(int(cx), int(cy), shift)
	}
	if h == 0 {
		var hinst windows.Handle
		_ = windows.GetModuleHandleEx(0, nil, &hinst)
		h, _, _ = pLoadImageW.Call(uintptr(hinst), 1, 1 /*IMAGE_ICON*/, cx, cy, 0)
		if h == 0 {
			h, _, _ = pLoadImageW.Call(0, 32512, 1, cx, cy, 0x8000) // IDI_APPLICATION
		}
	}
	trayIconCache[color] = h
	return h
}

type hueShift struct{ deg, light, sat float64 }

// iconShift: Tauri penceresinin simge renkleriyle aynı (desktop/src/main.rs icon_shift)
func iconShift(name string) (hueShift, bool) {
	switch name {
	case "blue":
		return hueShift{0, 1, 1}, true
	case "teal":
		return hueShift{-46, 0.78, 1}, true
	case "violet":
		return hueShift{40, 1, 1}, true
	case "orange":
		return hueShift{160, 0.97, 1}, true
	case "pink":
		return hueShift{105, 0.98, 1}, true
	}
	if len(name) != 7 || name[0] != '#' {
		return hueShift{}, false
	}
	v, err := strconv.ParseUint(name[1:], 16, 32)
	if err != nil {
		return hueShift{}, false
	}
	r, g, b := float64(v>>16&255)/255, float64(v>>8&255)/255, float64(v&255)/255
	h, s, l := rgbToHSL(r, g, b)
	return hueShift{h*360 - 225, clamp(l/0.65, 0.35, 1.1), clamp(s/0.97, 0, 1.03)}, true
}

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l = (mx + mn) / 2
	if mx-mn < 1e-6 {
		return 0, 0, l
	}
	d := mx - mn
	if l > 0.5 {
		s = d / (2 - mx - mn)
	} else {
		s = d / (mx + mn)
	}
	switch mx {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

func hslToRGB(h, s, l float64) (float64, float64, float64) {
	if s <= 0 {
		return l, l, l
	}
	q := l + s - l*s
	if l < 0.5 {
		q = l * (1 + s)
	}
	p := 2*l - q
	f := func(t float64) float64 {
		t -= math.Floor(t)
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 0.5:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	return f(h + 1.0/3), f(h), f(h - 1.0/3)
}

// tintedPixels: gömülü simgeyi w×h boyutuna küçültür (kutu ortalaması) ve tonunu kaydırır. BGRA, üstten alta.
func tintedPixels(w, h int, sh hueShift) []byte {
	src, err := png.Decode(bytes.NewReader(appIconPNG))
	if err != nil || w <= 0 || h <= 0 {
		return nil
	}
	b := src.Bounds()
	out := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+(x+1)*b.Dx()/w
			y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+(y+1)*b.Dy()/h
			var r, g, bl, a, n float64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					cr, cg, cb, ca := src.At(xx, yy).RGBA() // önçarpımlı, 16 bit
					r, g, bl, a, n = r+float64(cr), g+float64(cg), bl+float64(cb), a+float64(ca), n+1
				}
			}
			if n == 0 || a == 0 {
				continue
			}
			alpha := a / n / 65535
			cr, cg, cb := r/a, g/a, bl/a // önçarpımı kaldır: 0..1
			if hh, s, l := rgbToHSL(cr, cg, cb); s >= 0.08 && sh != (hueShift{0, 1, 1}) {
				cr, cg, cb = hslToRGB(hh+sh.deg/360, math.Min(s*sh.sat, 1), math.Min(l*sh.light, 1))
			}
			i := (y*w + x) * 4
			// Windows simgesi önçarpımlı BGRA ister
			out[i], out[i+1], out[i+2], out[i+3] = byte(cb*alpha*255+0.5), byte(cg*alpha*255+0.5), byte(cr*alpha*255+0.5), byte(alpha*255+0.5)
		}
	}
	return out
}

func tintedHIcon(w, h int, sh hueShift) uintptr {
	px := tintedPixels(w, h, sh)
	if px == nil {
		return 0
	}
	type bitmapInfoHeader struct {
		Size                   uint32
		Width, Height          int32
		Planes, BitCount       uint16
		Compression, SizeImage uint32
		XPels, YPels           int32
		ClrUsed, ClrImportant  uint32
	}
	bi := bitmapInfoHeader{Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	bi.Size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	color, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bi)), 0 /*DIB_RGB_COLORS*/, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 || bits == nil {
		return 0
	}
	defer pDeleteObject.Call(color)
	copy(unsafe.Slice((*byte)(bits), len(px)), px)
	mask, _, _ := pCreateBitmap.Call(uintptr(w), uintptr(h), 1, 1, 0)
	if mask == 0 {
		return 0
	}
	defer pDeleteObject.Call(mask)
	ii := struct {
		FIcon              int32
		XHotspot, YHotspot uint32
		HbmMask, HbmColor  uintptr
	}{FIcon: 1, HbmMask: mask, HbmColor: color}
	icon, _, _ := pCreateIconIndirect.Call(uintptr(unsafe.Pointer(&ii)))
	return icon
}
