//go:build windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// discordDir: Discord'un kurulu olduğu klasör (kullanıcının LOCALAPPDATA'sında)
func discordDir() string {
	if b := os.Getenv("LOCALAPPDATA"); b != "" {
		d := filepath.Join(b, "Discord")
		if _, err := os.Stat(filepath.Join(d, "Update.exe")); err == nil {
			return d
		}
	}
	return ""
}

func canRestartDiscord() bool { return discordDir() != "" }

// restartDiscord: Discord uygulamasını kapatır ve yeniden açar. LocalDNS yönetici olarak çalışır; Discord'u
// doğrudan başlatmak onu da yönetici yapardı. Bu yüzden Discord, Windows Gezgini üzerinden kendi bağlantı
// adresiyle (discord://) açılır: Gezgin onu kullanıcının normal yetkisiyle başlatır.
func restartDiscord() error {
	if discordDir() == "" {
		return errors.New(tr("Discord uygulaması bu bilgisayarda bulunamadı.", "The Discord app wasn't found on this computer."))
	}
	k := exec.Command("taskkill", "/IM", "Discord.exe", "/F", "/T")
	hideWindow(k)
	_ = k.Run() // açık değilse hata verir; önemi yok
	time.Sleep(1500 * time.Millisecond)
	c := exec.Command("explorer.exe", "discord://")
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}
