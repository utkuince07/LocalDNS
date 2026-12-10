//go:build windows

package main

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const isWindows = true

var consoleLog = false

// Çağrılan programların (powershell, taskkill, winws) penceresi görünmesin
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	pMessageBoxW     = user32.NewProc("MessageBoxW")
	pFindWindowW     = user32.NewProc("FindWindowW")
	pShowWindow      = user32.NewProc("ShowWindow")
	pSetForeground   = user32.NewProc("SetForegroundWindow")
	pGetDpiForSystem = user32.NewProc("GetDpiForSystem")
)

func msgBox(text string, warn bool) {
	t, _ := windows.UTF16PtrFromString(text)
	c, _ := windows.UTF16PtrFromString("LocalDNS")
	flags := uintptr(0x40) // MB_ICONINFORMATION
	if warn {
		flags = 0x10 // MB_ICONERROR
	}
	pMessageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags)
}

// Zaten açık olan pencereyi öne getir
func focusExisting() bool {
	cls, _ := windows.UTF16PtrFromString("webview")
	title, _ := windows.UTF16PtrFromString("LocalDNS")
	h, _, _ := pFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title)))
	if h == 0 {
		return false
	}
	pShowWindow.Call(h, 5) // SW_SHOW (tepsiye gizlenmiş olabilir)
	pShowWindow.Call(h, 9) // SW_RESTORE
	pSetForeground.Call(h)
	return true
}

func systemDPI() uint {
	if pGetDpiForSystem.Find() != nil {
		return 96
	}
	d, _, _ := pGetDpiForSystem.Call()
	if d == 0 {
		return 96
	}
	return uint(d)
}

func isElevated() bool { return windows.GetCurrentProcessToken().IsElevated() }
