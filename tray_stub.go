//go:build !windows && !android && !androidlinux && !(linux || (darwin && cgo))

package main

import (
	"fmt"
	"os"
)

// Bu derlemede tepsi simgesi yok (ör. cgo'suz macOS derlemesi): arayüz tarayıcıda kullanılır
const traySupported = false

func runTray(int) {
	fmt.Fprintln(os.Stderr, "tepsi simgesi bu derlemede yok")
	os.Exit(2)
}
