//go:build darwin || (linux && !android && !androidlinux)

package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
)

func binFromPackage(data []byte) ([]byte, error) { return binFromTarGz(data, pkgMagic()) }

func pkgMagic() []byte {
	if runtime.GOOS == "darwin" {
		return []byte{0xcf, 0xfa, 0xed, 0xfe} // 64 bit Mach-O (arm64 ve amd64)
	}
	return []byte{0x7f, 'E', 'L', 'F'}
}

// relaunchArgs: arayüz zaten tarayıcıda açık; yeni sürüm yeni sekme açmaz
func relaunchArgs() []string {
	a := []string{"-no-open"}
	if *autostartFlag {
		a = append(a, "-autostart")
	}
	if *uiPort != 8053 {
		a = append(a, "-ui", fmt.Sprint(*uiPort))
	}
	return a
}

// keepOwner: yeni dosya eskisiyle aynı sahibe ve izinlere sahip olsun (sudo ile kullanıcı klasöründe çalışırken)
func keepOwner(old, newp string) {
	fi, err := os.Stat(old)
	if err != nil {
		return
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		_ = os.Chown(newp, int(st.Uid), int(st.Gid))
	}
	_ = os.Chmod(newp, fi.Mode().Perm()|0o100)
}

// execAfterQuit: main kapanışta bağlantıyı kesip ayarları geri aldıktan sonra bu programı aynı süreçte çalıştırır
// (systemd / launchd altında süreç kimliği değişmez).
var execAfterQuit []string

func relaunch(exe string, args []string) error {
	if _, err := os.Stat(exe); err != nil {
		return err
	}
	execAfterQuit = append([]string{exe}, args...)
	return nil
}

func execPending() {
	if len(execAfterQuit) == 0 {
		return
	}
	err := syscall.Exec(execAfterQuit[0], execAfterQuit, os.Environ())
	fmt.Println("Yeni sürüm açılamadı:", err)
	os.Exit(1)
}
