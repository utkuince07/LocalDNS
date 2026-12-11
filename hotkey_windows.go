//go:build windows

// Kısayol tuşu (isteğe bağlı, Ayarlar'dan açılır): Ctrl+Alt+D her yerden, pencereyi açmadan bağlanır ya da keser.
package main

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

const hotkeyLabel = "Ctrl+Alt+D"

var (
	pRegisterHotKey     = user32.NewProc("RegisterHotKey")
	pUnregisterHotKey   = user32.NewProc("UnregisterHotKey")
	pPeekMessageW       = user32.NewProc("PeekMessageW")
	pPostThreadMessageW = user32.NewProc("PostThreadMessageW")

	hkMu   sync.Mutex
	hkTid  uint32
	hkDone chan struct{}
)

type hkMsg struct {
	HWnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

// setHotkey: kısayolu kaydeder ya da kaldırır. Başka bir program aynı tuşları kullanıyorsa hata döner.
func setHotkey(on bool) error {
	hkMu.Lock()
	defer hkMu.Unlock()
	if !on {
		if hkTid != 0 {
			pPostThreadMessageW.Call(uintptr(hkTid), 0x0012 /*WM_QUIT*/, 0, 0)
			<-hkDone
			hkTid = 0
		}
		return nil
	}
	if hkTid != 0 {
		return nil
	}
	res := make(chan uint32, 1)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)
		var m hkMsg
		pPeekMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 0) // iş parçacığının mesaj kuyruğu oluşsun
		const modAlt, modCtrl, modNoRepeat = 0x1, 0x2, 0x4000
		r, _, _ := pRegisterHotKey.Call(0, 1, modAlt|modCtrl|modNoRepeat, 'D')
		if r == 0 {
			res <- 0
			return
		}
		defer pUnregisterHotKey.Call(0, 1)
		res <- windows.GetCurrentThreadId()
		for {
			r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.Message == 0x0312 /*WM_HOTKEY*/ {
				go hotkeyToggle()
			}
		}
	}()
	tid := <-res
	if tid == 0 {
		<-done
		return errors.New(tr(hotkeyLabel+" başka bir program tarafından kullanılıyor.", hotkeyLabel+" is used by another program."))
	}
	hkTid, hkDone = tid, done
	return nil
}
