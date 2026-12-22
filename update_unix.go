//go:build darwin || (linux && !android && !androidlinux)

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
)

func binFromPackage(data []byte) ([]byte, error) {
	if runtime.GOOS != "darwin" {
		return binFromRun(data, runtime.GOARCH)
	}
	return binFromMacTarGz(data)
}

// noteVersion: program Linux'un tek dosyasından çıkarıldıysa (yanında localdns.version var) sürüm de yazılır.
// Böylece eski .run dosyası yeniden açılsa da uygulama içinden kurulan yeni sürüm çalışır.
func noteVersion(exe, version string) {
	f := filepath.Join(filepath.Dir(exe), "localdns.version")
	if _, err := os.Stat(f); err == nil {
		_ = os.WriteFile(f, []byte(strings.TrimPrefix(version, "v")+"\n"), 0o644)
	}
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
