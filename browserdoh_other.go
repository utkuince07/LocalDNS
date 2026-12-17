//go:build !windows && !android

package main

// Linux / macOS: kuruluş ilkesi okunmaz; tarayıcının kendi ayarına bakılır
func chromiumPolicy(string) (string, bool) { return "", false }
