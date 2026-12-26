//go:build windows

// Yönetici izni: LocalDNS iki şekilde çalışır.
//   - Tam mod (yönetici): bütün uygulamaların DNS soruları LocalDNS'e yönlendirilir (NRPT) ve tarayıcıya proxy
//     betiği verilir. Açılışta Windows izin sorar (UAC).
//   - Normal mod (izinsiz): yalnızca proxy betiği (kullanıcının kendi ayarı, izin gerekmez). Tarayıcılar ve Windows
//     proxy ayarını kullanan uygulamalar (Discord uygulaması dahil) çalışır.
//
// Program "asInvoker" manifestiyle açılır; Ayarlar'da "Yönetici izni isteme" kapalıysa kendini bir kez izin
// isteyerek yeniden başlatır. Kullanıcı izin vermezse normal modda devam eder.
package main

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var noElevateFlag = flag.Bool("no-elevate", false, "yönetici izni isteme (normal mod)")

// elevateDeclined: açılışta izin istendi ama kullanıcı vermedi (arayüz bunu söyler)
var elevateDeclined bool

// runAs: programı yönetici izniyle başlatır (Windows izin sorar). Kullanıcı "Hayır" derse hata döner.
func runAs(exe string, args []string) error {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = syscall.EscapeArg(a)
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	params, _ := windows.UTF16PtrFromString(strings.Join(q, " "))
	dir, _ := windows.UTF16PtrFromString(filepath.Dir(exe))
	return windows.ShellExecute(0, verb, file, params, dir, windows.SW_SHOWNORMAL)
}

func isCancelled(err error) bool { return errors.Is(err, windows.ERROR_CANCELLED) }

// maybeElevate: açılışta, izinsiz açıldıysa ve normal mod seçilmemişse kendini yönetici izniyle yeniden başlatır.
// true: yeni süreç başladı, bu süreç kapanmalı.
func maybeElevate() bool {
	// Açılışta "Başlangıç" kaydından (normal mod) açıldıysa izin sorulmaz: her oturum açılışında soru çıkmasın
	if isElevated() || *noElevateFlag || *autostartFlag || storePackaged() {
		return false
	}
	initPaths()
	loadConfig()
	cfgMu.Lock()
	noAdmin := cfg.NoAdmin
	cfgMu.Unlock()
	if noAdmin {
		return false
	}
	err := runAs(selfExe(), os.Args[1:])
	if err == nil {
		return true
	}
	elevateDeclined = true
	return false
}

// elevateNow: arayüzdeki "Tam moda geç": bu süreç kapanır, yönetici izniyle yeniden açılır (bağlıysa yeniden bağlanır)
func elevateNow() error {
	if isElevated() {
		return errors.New(tr("Zaten yönetici izniyle çalışıyor.", "Already running as administrator."))
	}
	args := []string{"-after-update"}
	if s := eng.snapshot(); s.State == "açık" {
		args = append(args, "-start", s.Mode)
	}
	if err := runAs(selfExe(), args); err != nil {
		if isCancelled(err) {
			return errors.New(tr("Yönetici izni verilmedi.", "Administrator permission wasn't given."))
		}
		return err
	}
	go quitApp()
	return nil
}

// canElevate: arayüz "Tam moda geç" düğmesini gösterebilir mi (Store paketinde yönetici izni yok)
func canElevate() bool { return !isElevated() && !storePackaged() }

// ---------- Normal modda Windows açılınca başlatma: kullanıcının "Başlangıç" kaydı ----------

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

func setRunKey(on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE|registry.QUERY_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue("LocalDNS"); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	return k.SetStringValue("LocalDNS", syscall.EscapeArg(selfExe())+" -autostart")
}

func runKeySet() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue("LocalDNS")
	return err == nil
}

// elevateSelf: yönetici izni gereken bir iş için (kurma, kaldırma) programı aynı bağımsız değişkenlerle izin
// isteyerek yeniden başlatır. true: iş yeni süreçte yapılır (ya da kullanıcı izin vermedi), bu süreç kapanmalı.
func elevateSelf(what string, extra ...string) bool {
	if isElevated() {
		return false
	}
	args := append(append([]string{}, os.Args[1:]...), extra...)
	if err := runAs(selfExe(), args); err != nil && !isCancelled(err) {
		msgBox("LocalDNS "+what+" için yönetici izni alınamadı:\n"+err.Error(), true)
	}
	return true
}

// dirWritable: bu klasöre (izin istemeden) dosya yazılabiliyor mu
func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".ldtest-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	_ = os.Remove(name)
	return true
}

// canReplaceSelf: güncelleme programın dosyasını değiştirebilir mi (Program Files'taysa yönetici izni gerekir)
func canReplaceSelf() error {
	if isElevated() || dirWritable(filepath.Dir(selfExe())) {
		return nil
	}
	return errors.New(tr("Güncellemek için yönetici izni gerekiyor: önce Ayarlar'dan \"Tam moda geç\"e bas.",
		"Updating needs administrator permission: first press \"Switch to Full mode\" in Settings."))
}
