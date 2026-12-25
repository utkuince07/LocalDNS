//go:build !windows && (!linux || android || androidlinux)

package main

func installMenuEntry() {}
func removeMenuEntry()  {}
