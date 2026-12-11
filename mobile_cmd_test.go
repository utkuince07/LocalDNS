//go:build androidlinux

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"
)

// Uygulamadan gelen "test" komutu: geçersiz adres hemen hata döner, geçerli ad için rapor gelir
func TestPhoneCommand(t *testing.T) {
	initPaths()
	consoleLog = false
	r, w, _ := os.Pipe()
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()
	command("test a\x00b")
	command("test ornek.invalid 192.168.1.1,bozuk")
	command("bilinmeyen komut")
	done := make(chan []byte)
	go func() {
		var all []byte
		buf := make([]byte, 65536)
		for !bytes.Contains(all, []byte("ornek.invalid")) || bytes.Count(all, []byte("\n")) < 2 {
			n, err := r.Read(buf)
			all = append(all, buf[:n]...)
			if err != nil {
				break
			}
		}
		done <- all
	}()
	var out []byte
	select {
	case out = <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("rapor gelmedi")
	}
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))
	var first, second struct{ Sitetest siteReport }
	json.Unmarshal(lines[0], &first)
	json.Unmarshal(lines[1], &second)
	if first.Sitetest.Error == "" {
		t.Fatalf("geçersiz adres hata vermeliydi: %s", lines[0])
	}
	if second.Sitetest.Host != "ornek.invalid" || second.Sitetest.PhoneDNS == nil || *second.Sitetest.PhoneDNS || second.Sitetest.Kind != "nodns" {
		t.Fatalf("rapor beklenmedik: %s", lines[1])
	}
	if got := siteISPDNS(); len(got) != 1 || got[0] != "192.168.1.1" {
		t.Fatalf("sağlayıcı DNS'i: %v", got)
	}
	t.Logf("rapor: %s", lines[1])
}
