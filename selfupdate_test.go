package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"strings"
	"testing"
)

func tgz(t *testing.T, name string, data []byte) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "LocalDNS/", Typeflag: tar.TypeDir, Mode: 0o755})
	_ = tw.WriteHeader(&tar.Header{Name: "LocalDNS/OKUBENI.txt", Typeflag: tar.TypeReg, Mode: 0o644, Size: 2})
	_, _ = tw.Write([]byte("hi"))
	if err := tw.WriteHeader(&tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(data))}); err != nil {
		t.Fatal(err)
	}
	_, _ = tw.Write(data)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func TestPkgName(t *testing.T) {
	for _, c := range [][3]string{
		{"windows", "amd64", "LocalDNS-Setup.exe"},
		{"windows", "arm64", "LocalDNS-Setup-arm64.exe"},
		{"linux", "amd64", "LocalDNS-linux-amd64.tar.gz"},
		{"linux", "arm64", "LocalDNS-linux-arm64.tar.gz"},
		{"darwin", "arm64", "LocalDNS-macos-arm64.tar.gz"},
		{"darwin", "amd64", "LocalDNS-macos-amd64.tar.gz"},
	} {
		if g := pkgName(c[0], c[1]); g != c[2] {
			t.Errorf("%s/%s: %s", c[0], c[1], g)
		}
	}
}

func TestBinFromTarGz(t *testing.T) {
	elf := append([]byte{0x7f, 'E', 'L', 'F'}, make([]byte, 2<<20)...)
	b, err := binFromTarGz(tgz(t, "LocalDNS/localdns", elf), []byte{0x7f, 'E', 'L', 'F'})
	if err != nil || len(b) != len(elf) {
		t.Fatalf("geçerli paket: %v", err)
	}
	// Mach-O beklenirken ELF: reddedilir
	if _, err := binFromTarGz(tgz(t, "LocalDNS/localdns", elf), []byte{0xcf, 0xfa, 0xed, 0xfe}); err == nil {
		t.Fatal("yanlış biçim kabul edildi")
	}
	// çok küçük dosya
	if _, err := binFromTarGz(tgz(t, "LocalDNS/localdns", []byte{0x7f, 'E', 'L', 'F', 1}), []byte{0x7f, 'E', 'L', 'F'}); err == nil {
		t.Fatal("küçük dosya kabul edildi")
	}
	// program yok
	if _, err := binFromTarGz(tgz(t, "LocalDNS/baska", elf), nil); err == nil || !strings.Contains(err.Error(), "yok") {
		t.Fatalf("eksik program: %v", err)
	}
	if _, err := binFromTarGz([]byte("bozuk"), nil); err == nil {
		t.Fatal("bozuk paket kabul edildi")
	}
}
