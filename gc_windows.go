//go:build windows

package main

import "golang.org/x/sys/windows"

// Windows: açılışta ve bağlanırken dokunulup bir daha gerekmeyen sayfalar (başlangıç kodu, geçici arabellekler)
// çalışma kümesinden çıkarılır. Gerekirse Windows onları sessizce geri getirir; arka planda bekleyen programın
// Görev Yöneticisi'nde görünen belleği bu kadar azalır.
func init() {
	trimWS = func() {
		if h, err := windows.GetCurrentProcess(); err == nil {
			_ = windows.SetProcessWorkingSetSizeEx(h, ^uintptr(0), ^uintptr(0), 0)
		}
	}
}
