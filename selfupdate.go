//go:build windows || darwin || (linux && !android && !androidlinux)

// Uygulama içi güncelleme (Windows, Linux, macOS): kullanıcının seçtiği sürümün bu sistem için paketi bu deponun
// GitHub sürümünden, GitHub'ın bildirdiği SHA-256 özetiyle indirilir; program dosyası yenisiyle değiştirilir ve
// LocalDNS yeni sürümle yeniden açılır (bağlıysa yine bağlanır).
package main

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const canSelfUpdate = true

var afterUpdate = flag.Bool("after-update", false, "güncellemeden sonra açılış (eski sürümün kapanmasını bekler)")

// startUpdate: kullanıcının seçtiği sürümü arka planda indirip kurar; ilerleme checkUpdate().State ile izlenir.
func startUpdate(version string) error {
	r, ok := findRelease(version)
	if !ok {
		return errors.New("Önce Güncellemeleri denetle'ye basın")
	}
	if exe, err := os.Executable(); err == nil && packageManager(exe) != "" {
		return errors.New(packageManager(exe))
	}
	if storePackaged() {
		return errors.New(storeUpdateHint)
	}
	if r.Current {
		return errors.New("Bu sürümü zaten kullanıyorsunuz")
	}
	if !r.Newer {
		return errors.New("Yalnızca daha yeni bir sürüm kurulabilir")
	}
	if err := canReplaceSelf(); err != nil {
		return err
	}
	if r.zipURL == "" {
		return errors.New(tr("Bu sürümde bu sistem için paket yok", "This release has no package for this system"))
	}
	updMu.Lock()
	if updState == "indiriliyor" || updState == "yeniden başlatılıyor" {
		updMu.Unlock()
		return errors.New("Bir kurulum zaten sürüyor")
	}
	updState, updErr, updTarget = "indiriliyor", "", r.Version
	updMu.Unlock()
	go func() {
		applog("[i] LocalDNS %s indiriliyor (kullanıcı seçti)…", r.Version)
		if err := doUpdate(r); err != nil {
			applog("[HATA] Güncelleme: %v", err)
			setUpdState("hata", err.Error())
		}
	}()
	return nil
}

func doUpdate(u relInfo) error {
	// Yalnızca bu deponun GitHub sürümünden, GitHub'ın bildirdiği SHA-256 özetiyle
	if !strings.HasPrefix(u.zipURL, appDLPrefix) {
		return errors.New("beklenmeyen indirme adresi")
	}
	if u.zipDigest == "" {
		return errors.New("GitHub dosya özeti vermedi; güvenlik için güncellenmedi")
	}
	data, err := httpGet(u.zipURL, nil)
	if err != nil {
		return err
	}
	if err := checkDigest(data, u.zipDigest); err != nil {
		return err
	}
	exeData, err := binFromPackage(data)
	if err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	newp, old := exe+".new", exe+".old"
	if err := os.WriteFile(newp, exeData, 0o755); err != nil {
		return err
	}
	keepOwner(exe, newp)
	_ = os.Remove(old)
	// Çalışan .exe silinemez ama adı değiştirilebilir
	if err := os.Rename(exe, old); err != nil {
		_ = os.Remove(newp)
		return err
	}
	if err := os.Rename(newp, exe); err != nil {
		_ = os.Rename(old, exe)
		return err
	}
	noteVersion(exe, u.Version)
	args := append([]string{"-after-update"}, relaunchArgs()...)
	if s := eng.snapshot(); s.State == "açık" {
		args = append(args, "-start", s.Mode) // bağlıysa yeni sürüm de bağlanarak açılır
	}
	if err := relaunch(exe, args); err != nil {
		_ = os.Rename(exe, exe+".bad")
		_ = os.Rename(old, exe)
		return err
	}
	applog("[OK] LocalDNS %s kuruldu, yeniden başlatılıyor…", u.Version)
	setUpdState("yeniden başlatılıyor", "")
	time.Sleep(700 * time.Millisecond) // arayüz durumu görebilsin
	quitApp()
	return nil
}

// waitOldInstance: güncellemeden sonra eski sürümün kapanmasını bekler (en çok 30 sn)
func waitOldInstance() {
	if !*afterUpdate {
		return
	}
	for i := 0; i < 60 && alreadyRunning(); i++ {
		time.Sleep(500 * time.Millisecond)
	}
}

// cleanupOldExe: önceki sürümün dosyasını siler (eski süreç kapanana dek birkaç kez dener)
func cleanupOldExe() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	for i := 0; i < 20; i++ {
		done := true
		for _, f := range []string{exe + ".old", exe + ".new", exe + ".bad"} {
			if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
				done = false
			}
		}
		if done {
			return
		}
		time.Sleep(3 * time.Second)
	}
}
