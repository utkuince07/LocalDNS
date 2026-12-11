//go:build !windows

package main

import "errors"

func setAutostart(on bool) error {
	if on {
		return errors.New("yalnızca Windows'ta")
	}
	return nil
}

func syncAutostart()      {}
func startedHidden() bool { return false }
