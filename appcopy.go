//go:build windows || darwin || (linux && !android && !androidlinux)

// Açılışta başlatma için programın yalnızca yöneticilerin (root) yazabildiği klasördeki kopyası.
package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func selfExe() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	return exe
}

func fileSum(p string) []byte {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil
	}
	return h.Sum(nil)
}

// installCopy: çalışan programı güvenli klasöre kopyalar. Oradaki sürüm daha yeniyse dokunmaz (eski bir
// kopyadan açılınca yeni sürümün üzerine yazılmasın).
func installCopy() error {
	self := selfExe()
	if self == "" {
		return errors.New("program yolu bulunamadı")
	}
	dst := autostartExe()
	verFile := filepath.Join(autostartDir(), "version.txt")
	if sameFile(self, dst) {
		_ = os.WriteFile(verFile, []byte(appVersion), 0o644)
		return nil
	}
	if b, err := os.ReadFile(verFile); err == nil {
		if have := strings.TrimSpace(string(b)); newer(have, appVersion) {
			return nil
		}
	}
	if s := fileSum(dst); s != nil && bytes.Equal(s, fileSum(self)) {
		return nil
	}
	if err := lockDir(secureDir()); err != nil {
		return err
	}
	if err := os.MkdirAll(autostartDir(), 0o755); err != nil {
		return err
	}
	data, err := os.ReadFile(self)
	if err != nil {
		return err
	}
	tmp := dst + ".new"
	if err := os.WriteFile(tmp, data, 0o755); err != nil {
		return err
	}
	_ = os.Remove(dst + ".old")
	if _, err := os.Stat(dst); err == nil {
		if err := os.Rename(dst, dst+".old"); err != nil {
			_ = os.Remove(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	_ = os.Remove(dst + ".old")
	return os.WriteFile(verFile, []byte(appVersion), 0o644)
}
