//go:build !windows

package main

import "errors"

func canRestartDiscord() bool { return false }

func restartDiscord() error { return errors.New("desteklenmiyor") }
