//go:build !windows

package main

import "errors"

const canSelfUpdate = false

func startUpdate(string) error { return errors.New("Otomatik güncelleme yalnızca Windows'ta") }

func waitOldInstance() {}

func cleanupOldExe() {}
