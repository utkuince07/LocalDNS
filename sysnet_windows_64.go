//go:build windows && (amd64 || arm64)

package main

import "unsafe"

// Derleme anı denetimi: WinINet yapıları C'deki boyutlarla aynı olmalı (x64 ve ARM64: 16 ve 32 bayt).
var (
	_ = [1]struct{}{}[unsafe.Sizeof(inetOpt{})-16]
	_ = [1]struct{}{}[unsafe.Sizeof(inetOptList{})-32]
	_ = [1]struct{}{}[unsafe.Offsetof(inetOpt{}.Value)-8]
	_ = [1]struct{}{}[unsafe.Offsetof(inetOptList{}.Opts)-24]
)
