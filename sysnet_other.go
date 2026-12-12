//go:build !windows && !darwin && (android || androidlinux || !linux)

package main

// Windows dışında sistem ayarı yapılmaz; test için yalnızca kayda yazılır.
func routeOn(domains []string) bool { return ps("nrpt", domains) }
func pacOn() bool                   { return ps("pac", nil) }
func sysRestore() bool              { return ps("restore", nil) }
func flushSystemDNS()               {}

func platformInit(bool) bool       { return true }
func openUI(string)                {}
func platformDNSServers() []string { return nil }
