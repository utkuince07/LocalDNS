//go:build (linux || darwin) && !android && !androidlinux

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"sync"
	"syscall"
)

var (
	trayMu  sync.Mutex
	trayCmd *exec.Cmd
)

// startTray: tepsi simgesini sudo'yu çağıran kullanıcının oturumunda, onun yetkisiyle başlatır.
// Kullanıcı oturumu yoksa (ör. açılışta servis olarak başladıysa) ya da bu derlemede simge yoksa hiçbir şey yapmaz.
func startTray() {
	if !traySupported {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	args := []string{"-tray", "-ui", strconv.Itoa(*uiPort)}
	uid, user := os.Getenv("SUDO_UID"), os.Getenv("SUDO_USER")
	asUser := os.Geteuid() == 0 && user != "" && user != "root"
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "linux":
		if !asUser {
			uid = strconv.Itoa(os.Getuid())
		}
		bus := "/run/user/" + uid + "/bus"
		if _, err := os.Stat(bus); err != nil {
			return // masaüstü oturumu yok
		}
		env := []string{"XDG_RUNTIME_DIR=/run/user/" + uid, "DBUS_SESSION_BUS_ADDRESS=unix:path=" + bus}
		for _, k := range []string{"DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY", "XDG_CURRENT_DESKTOP", "LANG"} {
			if v := os.Getenv(k); v != "" {
				env = append(env, k+"="+v)
			}
		}
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			env = append(env, "DISPLAY=:0") // "Arayüzü aç" için
		}
		if asUser {
			cmd = exec.Command("runuser", append(append([]string{"-u", user, "--", "env"}, env...), append([]string{exe}, args...)...)...)
		} else {
			cmd = exec.Command(exe, args...)
			cmd.Env = append(os.Environ(), env...)
		}
	default: // macOS: menü çubuğu kullanıcının oturumunda
		if asUser {
			cmd = exec.Command("/usr/bin/sudo", append([]string{"-u", user, exe}, args...)...)
		} else {
			cmd = exec.Command(exe, args...)
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // terminalde Ctrl+C motoru kapatır, simgeyi motor kapatır
	in, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		applog("[i] Tepsi simgesi başlatılamadı: %v", err)
		return
	}
	_, _ = in.Write([]byte(apiKey + "\n"))
	_ = in.Close()
	trayMu.Lock()
	trayCmd = cmd
	trayMu.Unlock()
	go func() { _ = cmd.Wait() }()
}

// stopTray: motor kapanırken simgeyi de kapatır
func stopTray() {
	trayMu.Lock()
	defer trayMu.Unlock()
	if trayCmd != nil && trayCmd.Process != nil {
		_ = trayCmd.Process.Signal(syscall.SIGTERM)
		trayCmd = nil
	}
}
