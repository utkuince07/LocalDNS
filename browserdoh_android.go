//go:build android

package main

// Android: tarayıcıların ayarları başka uygulamalara kapalı; VPN açıkken Chrome kendi DoH'unu zaten kullanmaz
type dohHit struct {
	Browser  string `json:"browser"`
	Settings string `json:"settings"`
	Policy   bool   `json:"policy,omitempty"`
}

func browserDoH() []dohHit     { return nil }
func dohNames([]dohHit) string { return "" }
