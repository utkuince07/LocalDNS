//go:build windows

// Sistem tepsisi: pencere kapatılınca LocalDNS gizlenir ve tepside çalışmaya devam eder;
// tamamen kapatmak için tepsi simgesine sağ tıklayıp "Çıkış" seçilir.
package main

import (
	"sync"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

var (
	shell32             = windows.NewLazySystemDLL("shell32.dll")
	pShellNotifyIconW   = shell32.NewProc("Shell_NotifyIconW")
	pSetWindowLongPtrW  = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW    = user32.NewProc("CallWindowProcW")
	pLoadImageW         = user32.NewProc("LoadImageW")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	pCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	pAppendMenuW        = user32.NewProc("AppendMenuW")
	pTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	pDestroyMenu        = user32.NewProc("DestroyMenu")
	pGetCursorPos       = user32.NewProc("GetCursorPos")
	pPostMessageW       = user32.NewProc("PostMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pRegisterWindowMsgW = user32.NewProc("RegisterWindowMessageW")
	pSetMenuDefaultItem = user32.NewProc("SetMenuDefaultItem")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
)

const (
	wmClose       = 0x0010
	wmNull        = 0x0000
	wmContextMenu = 0x007B
	wmLButtonUp   = 0x0202
	wmLButtonDbl  = 0x0203
	wmRButtonUp   = 0x0205
	wmTray        = 0x0400 + 77 // WM_USER+77

	nimAdd    = 0
	nimModify = 1
	nimDelete = 2
	nifMsg    = 0x1
	nifIcon   = 0x2
	nifTip    = 0x4
	nifInfo   = 0x10
	niifInfo  = 0x1

	mfString    = 0x0
	mfGrayed    = 0x1
	mfSeparator = 0x800
	mfChecked   = 0x8

	tpmReturnCmd   = 0x100
	tpmRightButton = 0x2
	tpmBottomAlign = 0x20

	swHide    = 0
	swShow    = 5
	swRestore = 9

	cmdOpen = 1
	cmdConn = 2
	cmdQuit = 3
	cmdMode = 10 // + modeOrder içindeki sıra
)

// Tepsi menüsünde gösterilen modlar
var modeOrder = []string{"discord", "web"}

type notifyIconData struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	UFlags           uint32
	UCallbackMessage uint32
	HIcon            uintptr
	SzTip            [128]uint16
	DwState          uint32
	DwStateMask      uint32
	SzInfo           [256]uint16
	UVersion         uint32
	SzInfoTitle      [64]uint16
	DwInfoFlags      uint32
	GuidItem         windows.GUID
	HBalloonIcon     uintptr
}

type tray struct {
	hwnd       uintptr
	oldProc    uintptr
	icon       uintptr
	taskbarMsg uintptr
	mu         sync.Mutex
	tip        string
	hinted     bool
	removed    bool
}

var theTray *tray

func copyUTF16(dst []uint16, s string) {
	u, _ := windows.UTF16FromString(s)
	if len(u) > len(dst) {
		u = u[:len(dst)]
		u[len(u)-1] = 0
	}
	copy(dst, u)
}

func (t *tray) data() *notifyIconData {
	d := &notifyIconData{HWnd: t.hwnd, UID: 1}
	d.CbSize = uint32(unsafe.Sizeof(*d))
	return d
}

func (t *tray) add() {
	d := t.data()
	d.UFlags = nifMsg | nifIcon | nifTip
	d.UCallbackMessage = wmTray
	d.HIcon = t.icon
	t.mu.Lock()
	copyUTF16(d.SzTip[:], t.tip)
	t.mu.Unlock()
	pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(d)))
}

func (t *tray) setTip(s string) {
	t.mu.Lock()
	if s == t.tip || t.removed {
		t.mu.Unlock()
		return
	}
	t.tip = s
	t.mu.Unlock()
	d := t.data()
	d.UFlags = nifTip
	copyUTF16(d.SzTip[:], s)
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(d)))
}

func (t *tray) balloon(title, text string) { t.balloonFlags(title, text, niifInfo) }

func (t *tray) balloonFlags(title, text string, flags uint32) {
	d := t.data()
	d.UFlags = nifInfo
	d.DwInfoFlags = flags
	copyUTF16(d.SzInfoTitle[:], title)
	copyUTF16(d.SzInfo[:], text)
	pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(d)))
}

func (t *tray) remove() {
	t.mu.Lock()
	done := t.removed
	t.removed = true
	t.mu.Unlock()
	if !done {
		pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(t.data())))
	}
}

func (t *tray) show() {
	pShowWindow.Call(t.hwnd, swShow)
	pShowWindow.Call(t.hwnd, swRestore)
	pSetForeground.Call(t.hwnd)
}

func (t *tray) quit() {
	t.remove()
	pPostQuitMessage.Call(0) // w.Run döner; main'deki defer ayarları geri alır
}

func trayTip() string {
	s := eng.snapshot()
	switch s.State {
	case "açık":
		return "LocalDNS – Bağlı (" + modeNames[s.Mode] + " modu)"
	case "başlıyor":
		return "LocalDNS – Bağlanıyor…"
	case "duruyor":
		return "LocalDNS – Kesiliyor…"
	case "hata":
		return "LocalDNS – Hata"
	}
	return "LocalDNS – Kapalı"
}

func appendMenu(m uintptr, flags uintptr, id uintptr, text string) {
	var p *uint16
	if text != "" {
		p, _ = windows.UTF16PtrFromString(text)
	}
	pAppendMenuW.Call(m, flags, id, uintptr(unsafe.Pointer(p)))
}

func (t *tray) menu() {
	s := eng.snapshot()
	m, _, _ := pCreatePopupMenu.Call()
	if m == 0 {
		return
	}
	defer pDestroyMenu.Call(m)
	appendMenu(m, mfString, cmdOpen, "LocalDNS'i aç")
	pSetMenuDefaultItem.Call(m, cmdOpen, 0)
	busy := s.State == "başlıyor" || s.State == "duruyor"
	label := "Bağlan (" + modeNames[s.Mode] + " modu)"
	if s.State == "açık" {
		label = "Bağlantıyı kes"
	}
	var fl uintptr = mfString
	if busy {
		fl |= mfGrayed
	}
	appendMenu(m, fl, cmdConn, label)
	appendMenu(m, mfSeparator, 0, "")
	// Mod seçimi: bağlıysa yeni modla yeniden bağlanır
	for i, md := range modeOrder {
		f := uintptr(mfString)
		if md == s.Mode {
			f |= mfChecked
		}
		if busy {
			f |= mfGrayed
		}
		appendMenu(m, f, uintptr(cmdMode+i), tr(modeNames[md]+" modu", modeNames[md]+" mode"))
	}
	appendMenu(m, mfSeparator, 0, "")
	appendMenu(m, mfString, cmdQuit, tr("Çıkış", "Quit"))

	var pt struct{ X, Y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForeground.Call(t.hwnd) // menü dışına tıklanınca kapansın
	cmd, _, _ := pTrackPopupMenu.Call(m, tpmReturnCmd|tpmRightButton|tpmBottomAlign,
		uintptr(pt.X), uintptr(pt.Y), 0, t.hwnd, 0)
	pPostMessageW.Call(t.hwnd, wmNull, 0, 0)
	switch cmd {
	case cmdOpen:
		t.show()
	case cmdConn:
		if s.State == "açık" {
			go eng.Stop()
		} else {
			go eng.Start(s.Mode)
		}
	case cmdQuit:
		t.quit()
	default:
		if i := int(cmd) - cmdMode; i >= 0 && i < len(modeOrder) {
			go eng.SwitchMode(modeOrder[i])
		}
	}
}

func trayProc(hwnd, msg, wp, lp uintptr) uintptr {
	t := theTray
	if t != nil && hwnd == t.hwnd {
		switch {
		case msg == wmClose: // kapatma = tepsiye gizle
			pShowWindow.Call(hwnd, swHide)
			if !t.hinted {
				t.hinted = true
				t.balloon("LocalDNS arka planda çalışıyor",
					"Bağlantı açık kalır. Tamamen kapatmak için bu simgeye sağ tıklayıp Çıkış'ı seç.")
			}
			return 0
		case msg == 0x0016 && wp != 0: // WM_ENDSESSION: Windows kapanıyor, ayarları geri al
			t.remove()
			eng.Shutdown()
			return 0
		case msg == wmTray:
			switch lp & 0xFFFF {
			case wmLButtonUp, wmLButtonDbl:
				t.show()
			case wmRButtonUp, wmContextMenu:
				t.menu()
			}
			return 0
		case t.taskbarMsg != 0 && msg == t.taskbarMsg: // Explorer yeniden başladı
			t.mu.Lock()
			removed := t.removed
			t.mu.Unlock()
			if !removed {
				t.add()
			}
		}
	}
	if t == nil || t.oldProc == 0 {
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
		return r
	}
	r, _, _ := pCallWindowProcW.Call(t.oldProc, hwnd, msg, wp, lp)
	return r
}

func setupTray(w webview2.WebView) *tray {
	hwnd := uintptr(w.Window())
	var hinst windows.Handle
	_ = windows.GetModuleHandleEx(0, nil, &hinst)
	cx, _, _ := pGetSystemMetrics.Call(49) // SM_CXSMICON
	cy, _, _ := pGetSystemMetrics.Call(50) // SM_CYSMICON
	icon, _, _ := pLoadImageW.Call(uintptr(hinst), 1, 1 /*IMAGE_ICON*/, cx, cy, 0)
	if icon == 0 {
		icon, _, _ = pLoadImageW.Call(0, 32512, 1, cx, cy, 0x8000 /*LR_SHARED*/) // IDI_APPLICATION
	}
	name, _ := windows.UTF16PtrFromString("TaskbarCreated")
	tbm, _, _ := pRegisterWindowMsgW.Call(uintptr(unsafe.Pointer(name)))
	t := &tray{hwnd: hwnd, icon: icon, taskbarMsg: tbm, tip: trayTip()}
	theTray = t
	old, _, _ := pSetWindowLongPtrW.Call(hwnd, ^uintptr(3) /*GWLP_WNDPROC = -4*/, windows.NewCallback(trayProc))
	t.oldProc = old
	t.add()
	go func() {
		last := ""
		for range time.Tick(2 * time.Second) {
			// yalnızca değişince arayüz iş parçacığına iş gönderilir
			if tip := trayTip(); tip != last {
				last = tip
				w.Dispatch(func() { t.setTip(tip) })
			}
		}
	}()
	return t
}
