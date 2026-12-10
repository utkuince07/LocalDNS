//go:build !windows

package main

import "os/exec"

const isWindows = false

var consoleLog = true

func hideWindow(*exec.Cmd) {}
