//go:build !windows && !linux && !darwin

package main

func setProcPerf(bool) error { return nil }
