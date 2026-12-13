//go:build !windows

package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const isWindows = false

var consoleLog = true

func hideWindow(*exec.Cmd) {}

func aboveNormal(*exec.Cmd) {}

// systemDNSServers: sağlayıcının DNS sunucuları. Linux'ta LocalDNS bağlıyken /etc/resolv.conf bizim dosyamızdır:
// önce yedeği, sonra resolv.conf, sonra systemd-resolved'in gerçek sunucu listesi okunur.
func systemDNSServers() []string {
	if out := platformDNSServers(); len(out) > 0 { // macOS: networksetup yedeği / scutil
		return out
	}
	for _, p := range []string{filepath.Join(secureDir(), "resolv.conf.bak"), "/etc/resolv.conf", "/run/systemd/resolve/resolv.conf"} {
		if out := parseResolv(p); len(out) > 0 {
			return out
		}
	}
	return nil
}

func parseResolv(p string) []string {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && f[0] == "nameserver" {
			if ip := net.ParseIP(f[1]); ip != nil && ip.To4() != nil && !ip.IsLoopback() {
				out = append(out, f[1])
			}
		}
	}
	return out
}

func downloadsDir() string { return "" }

// openURL: Linux'ta sudo'yu çalıştıran kullanıcının tarayıcısında açar
func openURL(u string)  { openUI(u) }
func revealFile(string) {}

func osVersion() string {
	if runtime.GOOS == "darwin" { // sorun raporu için: "macOS 14.5 (darwin/arm64)"
		if out, err := exec.Command("/usr/bin/sw_vers", "-productVersion").Output(); err == nil {
			return "macOS " + strings.TrimSpace(string(out)) + " (" + runtimeOS() + ")"
		}
	}
	return runtimeOS()
}
