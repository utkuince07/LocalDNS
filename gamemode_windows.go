//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var procSetProcessInformation = kernel32.NewProc("SetProcessInformation")

// PROCESS_POWER_THROTTLING_STATE (Windows 10 1709+)
type powerThrottling struct{ Version, ControlMask, StateMask uint32 }

const (
	processPowerThrottling        = 4
	throttleExecutionSpeed        = 0x1
	throttleIgnoreTimerResolution = 0x4
)

// setProcPerf: oyun modunda öncelik "normalin üstü" olur ve Windows LocalDNS'i arka planda verimlilik için
// yavaşlatmaz (EcoQoS kapalı, zamanlayıcı çözünürlüğü korunur). Kapanınca ikisi de Windows'a bırakılır.
func setProcPerf(on bool) error {
	h := windows.CurrentProcess()
	cls := uint32(windows.NORMAL_PRIORITY_CLASS)
	if on {
		cls = windows.ABOVE_NORMAL_PRIORITY_CLASS
	}
	if err := windows.SetPriorityClass(h, cls); err != nil {
		return err
	}
	if procSetProcessInformation.Find() != nil { // Windows 7 / 8: güç kısıtlaması yok
		return nil
	}
	set := func(mask uint32) bool {
		st := powerThrottling{Version: 1, ControlMask: mask} // StateMask 0: kısıtlama kapalı
		if !on {
			st.ControlMask = 0 // kararı Windows'a bırak
		}
		r, _, _ := procSetProcessInformation.Call(uintptr(h), processPowerThrottling, uintptr(unsafe.Pointer(&st)), unsafe.Sizeof(st))
		return r != 0
	}
	if !set(throttleExecutionSpeed | throttleIgnoreTimerResolution) { // ikinci bayrak Windows 11'de var
		set(throttleExecutionSpeed)
	}
	return nil
}
