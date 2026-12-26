//go:build !windows

package main

import "errors"

// Linux / macOS: LocalDNS root izniyle çalışır (normal mod yalnızca Windows'ta)
func elevateNow() error {
	return errors.New(tr("Bu sistemde yok.", "Not available on this system."))
}

func canElevate() bool { return false }

func canReplaceSelf() error { return nil }

var elevateDeclined bool
