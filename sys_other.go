//go:build !windows

package main

import (
	"net"
	"os"
	"os/exec"
	"strings"
)

const isWindows = false

var consoleLog = true

func hideWindow(*exec.Cmd) {}

// systemDNSServers: /etc/resolv.conf'taki sunucular (yalnızca testler için; Android kullanmaz)
func systemDNSServers() []string {
	b, err := os.ReadFile("/etc/resolv.conf")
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
func revealFile(string)    {}

func osVersion() string { return runtimeOS() }
