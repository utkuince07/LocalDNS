//go:build !windows

package main

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const isWindows = false

var consoleLog = true

func hideWindow(*exec.Cmd) {}

// systemDNSServers: sağlayıcının DNS sunucuları. Linux'ta LocalDNS bağlıyken /etc/resolv.conf bizim dosyamızdır:
// önce yedeği, sonra resolv.conf, sonra systemd-resolved'in gerçek sunucu listesi okunur.
func systemDNSServers() []string {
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

func osVersion() string { return runtimeOS() }
