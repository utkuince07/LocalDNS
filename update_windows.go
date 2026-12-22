//go:build windows

package main

import "os/exec"

// binFromPackage: sürümdeki LocalDNS-Setup.exe programın kendisidir; zip (eski paket biçimi) de açılır
func binFromPackage(data []byte) ([]byte, error) {
	if len(data) >= 2 && data[0] == 'M' && data[1] == 'Z' {
		return data, nil
	}
	return exeFromZip(data)
}

func relaunchArgs() []string { return nil }

func keepOwner(string, string) {}

func noteVersion(string, string) {}

// relaunch: yeni sürümü başlatır; bu süreç ardından kapanır (yeni sürüm eskisinin kapanmasını bekler)
func relaunch(exe string, args []string) error { return exec.Command(exe, args...).Start() }
