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

// aboveNormal: winws ses paketlerini oyun işlemciyi doldururken de beklemeden işlesin
// (ABOVE_NORMAL_PRIORITY_CLASS; yalnızca yakalanan Discord ses portlarının paketleri winws'ten geçer)
func aboveNormal(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= windows.ABOVE_NORMAL_PRIORITY_CLASS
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

// systemDNSServers: çalışan ağ bağdaştırıcılarının DNS sunucuları (IPv4; LocalDNS'in kendisi hariç).
// Web modunda engel algılamak için sağlayıcının DNS'ine doğrudan sorulur.
func systemDNSServers() []string {
	size := uint32(15000)
	var buf []byte
	for i := 0; i < 3; i++ {
		buf = make([]byte, size)
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_SKIP_ANYCAST|windows.GAA_FLAG_SKIP_MULTICAST, 0,
			(*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])), &size)
		if err == nil {
			break
		}
		if err != windows.ERROR_BUFFER_OVERFLOW {
			return nil
		}
		buf = nil
	}
	if buf == nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for a := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0])); a != nil; a = a.Next {
		if a.OperStatus != windows.IfOperStatusUp || a.IfType == windows.IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		for d := a.FirstDnsServerAddress; d != nil; d = d.Next {
			ip := d.Address.IP()
			if ip == nil || ip.To4() == nil || ip.IsLoopback() || ip.IsUnspecified() {
				continue
			}
			s := ip.String()
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	return out
}

// downloadsDir: kullanıcının İndirilenler klasörü
func downloadsDir() string {
	d, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if err != nil {
		return ""
	}
	return d
}

// revealFile: dosyayı Dosya Gezgini'nde seçili gösterir
// openURL: adresi varsayılan tarayıcıda açar (yalnızca sabit GitHub adresleri için kullanılır)
func openURL(u string) {
	verb, _ := windows.UTF16PtrFromString("open")
	file, err := windows.UTF16PtrFromString(u)
	if err == nil {
		_ = windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL)
	}
}

func revealFile(p string) {
	win, err := windows.GetWindowsDirectory()
	if err != nil || win == "" {
		win = `C:\Windows`
	}
	cmd := exec.Command(win+`\explorer.exe`, "/select,"+p)
	_ = cmd.Start()
}

// osVersion: sorun raporu için Windows sürümü (ör. "Windows 10.0.22631")
func osVersion() string {
	v := windows.RtlGetVersion()
	return "Windows " + itoa(int(v.MajorVersion)) + "." + itoa(int(v.MinorVersion)) + "." + itoa(int(v.BuildNumber))
}
