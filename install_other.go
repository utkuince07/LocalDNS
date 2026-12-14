//go:build !windows

package main

import "errors"

// Kurulum yalnızca Windows'ta; Linux/macOS'ta install.sh ve paket yöneticileri var.
func installInfo() map[string]any { return map[string]any{"canInstall": false} }
func syncInstallInfo()            {}
func installFromApp() error       { return errors.New("yalnızca Windows") }
func uninstallFromApp() error     { return errors.New("yalnızca Windows") }
