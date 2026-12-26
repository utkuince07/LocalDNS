//go:build !windows

package main

import (
	"os"
	"path/filepath"
)

// Windows dışında (test): güvenli klasör veri klasörünün altındadır, izinler değiştirilmez.
func secureDir() string { return filepath.Join(dataDir, "system") }

func sysExe(name string) string { return name }

func psModulePath() string { return "" }

func programData() string { return filepath.Dir(secureDir()) }

func lockDir(dir string) error { return os.MkdirAll(dir, 0o755) }

func userLeftovers() bool { return false }
