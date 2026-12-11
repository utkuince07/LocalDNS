//go:build windows

// Windows bildirimi: yerleşik pencerede tepsi simgesinin baloncuğu. Tauri penceresinde tepsi simgesi o programdadır;
// motor bildirim için kendi görünmez penceresine birkaç saniyeliğine bir simge ekleyip baloncuk gösterir.
package main

import (
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const niifWarning = 0x2

var (
	engineHwnd atomic.Uintptr // watchEndSession'ın görünmez penceresi
	tmpIconMu  sync.Mutex
	tmpIconGen int
	tmpIconOn  bool
)

func init() { notifyFn = winNotify }

func winNotify(title, text string, bad bool) {
	flags := uint32(niifInfo)
	if bad {
		flags = niifWarning
	}
	if t := theTray; t != nil {
		t.balloonFlags(title, text, flags)
		return
	}
	h := engineHwnd.Load()
	if h == 0 {
		return
	}
	var hinst windows.Handle
	_ = windows.GetModuleHandleEx(0, nil, &hinst)
	cx, _, _ := pGetSystemMetrics.Call(49)
	cy, _, _ := pGetSystemMetrics.Call(50)
	icon, _, _ := pLoadImageW.Call(uintptr(hinst), 1, 1, cx, cy, 0)
	d := &notifyIconData{HWnd: h, UID: 77, HIcon: icon}
	d.CbSize = uint32(unsafe.Sizeof(*d))
	d.UFlags = nifIcon | nifTip | nifInfo
	d.DwInfoFlags = flags
	copyUTF16(d.SzTip[:], "LocalDNS")
	copyUTF16(d.SzInfoTitle[:], title)
	copyUTF16(d.SzInfo[:], text)
	tmpIconMu.Lock()
	if tmpIconOn {
		pShellNotifyIconW.Call(nimModify, uintptr(unsafe.Pointer(d)))
	} else {
		pShellNotifyIconW.Call(nimAdd, uintptr(unsafe.Pointer(d)))
		tmpIconOn = true
	}
	tmpIconGen++
	gen := tmpIconGen
	tmpIconMu.Unlock()
	go func() {
		time.Sleep(15 * time.Second)
		tmpIconMu.Lock()
		defer tmpIconMu.Unlock()
		if gen != tmpIconGen || !tmpIconOn {
			return
		}
		del := &notifyIconData{HWnd: h, UID: 77}
		del.CbSize = uint32(unsafe.Sizeof(*del))
		pShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(del)))
		tmpIconOn = false
	}()
}
