//go:build !windows && !darwin && (android || androidlinux || !linux)

package main

import "errors"

func setAutostart(on bool) error {
	if on {
		return errors.New("bu sistemde yok")
	}
	return nil
}

func autostartSupported() bool { return false }

func syncAutostart()      {}
func startedHidden() bool { return false }
