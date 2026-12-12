//go:build !windows && !darwin && (android || androidlinux || !linux)

package main

import "errors"

const canSelfUpdate = false

func startUpdate(string) error { return errors.New("Bu sistemde uygulama içi güncelleme yok") }

func waitOldInstance() {}

func cleanupOldExe() {}

func execPending() {}
