//go:build !windows

package main

import "errors"

const canSelfUpdate = false

func startUpdate() error { return errors.New("Otomatik güncelleme yalnızca Windows'ta") }

func waitOldInstance() {}

func cleanupOldExe() {}
