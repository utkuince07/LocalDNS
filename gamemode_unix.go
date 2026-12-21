//go:build linux || darwin

package main

import (
	"os"
	"runtime"
	"strconv"
	"syscall"
)

// setProcPerf: oyun modunda LocalDNS'in önceliği bir kademe yükselir (nice -5), kapanınca normale (0) döner.
// Yönetici yetkisi gerekir; yoksa hata döner ve diğer oyun modu ayarları yine çalışır.
// Linux'ta öncelik iş parçacığı başınadır: var olan bütün iş parçacıklarına uygulanır (yenileri devralır).
func setProcPerf(on bool) error {
	n := 0
	if on {
		n = -5
	}
	if runtime.GOOS != "linux" {
		return syscall.Setpriority(syscall.PRIO_PROCESS, 0, n)
	}
	ents, err := os.ReadDir("/proc/self/task")
	if err != nil {
		return syscall.Setpriority(syscall.PRIO_PROCESS, 0, n)
	}
	var last error
	for _, e := range ents {
		if tid, err := strconv.Atoi(e.Name()); err == nil {
			if err := syscall.Setpriority(syscall.PRIO_PROCESS, tid, n); err != nil {
				last = err
			}
		}
	}
	return last
}
