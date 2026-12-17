//go:build e2e

package main

import "os"

// Yalnızca uçtan uca deneme derlemesinde (-tags e2e) var; sürüm dosyalarına girmez.
// Windows'ta anahtar hiçbir dosyaya yazılmaz; deneme, programı dışarıdan yönetebilmek için onu buradan okur.
func init() {
	if p := os.Getenv("LOCALDNS_E2E_KEYFILE"); p != "" {
		_ = os.WriteFile(p, []byte(apiKey), 0o600)
	}
}
