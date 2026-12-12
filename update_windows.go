//go:build windows

package main

import "os/exec"

func binFromPackage(data []byte) ([]byte, error) { return exeFromZip(data) }

func relaunchArgs() []string { return nil }

func keepOwner(string, string) {}

// relaunch: yeni sürümü başlatır; bu süreç ardından kapanır (yeni sürüm eskisinin kapanmasını bekler)
func relaunch(exe string, args []string) error { return exec.Command(exe, args...).Start() }
