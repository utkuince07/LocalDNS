//go:build !windows && !android && !androidlinux

// Windows dışında yalnızca test içindir: pencere yok, motor ve API çalışır.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	flag.Parse()
	if err := boot(true); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	if validMode(*startFlag) {
		eng.Start(*startFlag)
	}
	done := make(chan struct{})
	quitFn = func() { close(done) }
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-done:
	case <-sig:
	}
	eng.Shutdown()
}
