//go:build windows

// Microsoft Store (MSIX) paketi: program Store'dan kurulduysa güncellemeyi Store yapar; uygulamanın kendi
// güncelleyicisi, Program Files'a kurulumu ve Görev Zamanlayıcı ile açılışta başlatma kapatılır.
package main

import (
	"sync"
	"unsafe"
)

var (
	pGetCurrentPackageFullName = kernel32.NewProc("GetCurrentPackageFullName")
	packagedOnce               sync.Once
	packagedVal                bool
)

// storePackaged: program bir MSIX paketinin içinden mi çalışıyor
func storePackaged() bool {
	packagedOnce.Do(func() {
		if pGetCurrentPackageFullName.Find() != nil {
			return // Windows 8 öncesi: paket yok
		}
		var n uint32
		r, _, _ := pGetCurrentPackageFullName.Call(uintptr(unsafe.Pointer(&n)), 0)
		// APPMODEL_ERROR_NO_PACKAGE (15700): paketli değil; ERROR_INSUFFICIENT_BUFFER (122): paketli
		packagedVal = r == 122 || r == 0
	})
	return packagedVal
}
