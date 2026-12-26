//go:build windows

// Tauri penceresi: motor (bu program) gömülü LocalDNS-UI.exe'yi yalnızca yöneticilerin yazabildiği klasöre çıkarır,
// içeriğini doğrular ve başlatır. Pencere ve tepsi orada; motor pencere olmadan çalışır.
// Tauri penceresi açılamaz ya da beklenmedik şekilde kapanırsa yerleşik WebView2 penceresine dönülür.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// extractUI: gömülü pencereyi %ProgramData%\LocalDNS\ui altına çıkarır. Dosya, başlatılana kadar yazmaya ve
// silinmeye kapalı tutulan bir tanıtıcıyla doğrulanır. Dönen kapatma işlevi süreç başladıktan sonra çağrılır.
func extractUI() (path string, release func(), err error) {
	if len(uiExe) == 0 {
		return "", nil, errors.New("gömülü pencere yok")
	}
	sum := uiSum()
	// Üst klasör de kilitlenir: yönetici olmayan bir program klasörü ya da dosyayı değiştiremez
	if err := lockDir(secureDir()); err != nil {
		return "", nil, err
	}
	dir := filepath.Join(secureDir(), "ui")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", nil, err
	}
	path = filepath.Join(dir, "LocalDNS-UI-"+hex.EncodeToString(sum[:6])+".exe")
	h, err := openVerified(path, sum[:])
	if err != nil {
		_ = os.Remove(path)
		if err := os.WriteFile(path, unsafe.Slice(unsafe.StringData(uiExe), len(uiExe)), 0o755); err != nil {
			return "", nil, err
		}
		if h, err = openVerified(path, sum[:]); err != nil {
			// hazır özet bu dosyanın değilse (elle derleme): gömülü dosyanın özeti hesaplanıp yeniden denenir
			if real := sha256.Sum256([]byte(uiExe)); real != sum {
				sum = real
				h, err = openVerified(path, sum[:])
			}
			if err != nil {
				return "", nil, err
			}
		}
	}
	// Eski sürümlerin pencerelerini temizle
	if old, _ := filepath.Glob(filepath.Join(dir, "LocalDNS-UI-*.exe")); len(old) > 0 {
		for _, f := range old {
			if !strings.EqualFold(f, path) {
				_ = os.Remove(f)
			}
		}
	}
	return path, func() { windows.CloseHandle(h) }, nil
}

// uiSum: gömülü pencerenin SHA-256 özeti (build.sh'nin hazırladığı; yoksa hesaplanır)
func uiSum() [32]byte {
	var sum [32]byte
	if h := strings.TrimSpace(uiExeSum); len(h) >= 64 {
		if b, err := hex.DecodeString(h[:64]); err == nil {
			copy(sum[:], b)
			return sum
		}
	}
	return sha256.Sum256([]byte(uiExe))
}

// openVerified: dosyayı başkalarının yazamayacağı/silemeyeceği şekilde açar ve özetini karşılaştırır
func openVerified(path string, want []byte) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return 0, err
	}
	// Doğrudan Windows ile okunur. os.NewFile kullanılmaz: o dosya nesnesi çöp toplanınca tanıtıcıyı kendisi
	// kapatıyordu. Hem dosyanın kilidi erkenden kalkıyordu, hem de sonradan aynı numarayı almış başka bir
	// tanıtıcı (ör. Go'nun kendi zamanlayıcısı) kapanıp program çöküyordu.
	hs := sha256.New()
	buf := make([]byte, 1<<16)
	for {
		var n uint32
		rerr := windows.ReadFile(h, buf, &n, nil)
		hs.Write(buf[:n])
		if rerr != nil || n == 0 {
			break
		}
	}
	if !bytes.Equal(hs.Sum(nil), want) {
		windows.CloseHandle(h)
		return 0, errors.New("pencere dosyası doğrulanamadı")
	}
	return h, nil
}

// runTauri: Tauri penceresiyle çalışır ve Çıkış seçilene kadar döner. false: yerleşik pencereye dön.
func runTauri() bool {
	path, release, err := extractUI()
	if err != nil {
		if len(uiExe) > 0 {
			applog("[!] Tauri penceresi hazırlanamadı (%v); yerleşik pencere kullanılıyor.", err)
		}
		return false
	}
	args := []string{"--port", strconv.Itoa(*uiPort)}
	if startedHidden() {
		args = append(args, "--hidden")
	}
	cmd := exec.Command(path, args...)
	cmd.Dir = filepath.Dir(path)
	// Oturum anahtarı komut satırında değil ortam değişkeninde: başka programlar okuyamaz (bkz. apikey.go)
	cmd.Env = append(os.Environ(), "LOCALDNS_KEY="+apiKey)
	err = cmd.Start()
	release()
	if err != nil {
		applog("[!] Tauri penceresi başlatılamadı (%v); yerleşik pencere kullanılıyor.", err)
		return false
	}
	done := make(chan struct{})
	var once sync.Once
	quitFn = func() { once.Do(func() { close(done) }) }
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()
	go watchEndSession()
	if m := launchMode(); m != "" {
		eng.Start(m)
	}
	select {
	case <-done: // Çıkış (tepsi menüsü, pencere ya da güncelleme)
		select {
		case <-exited:
		case <-time.After(1500 * time.Millisecond):
			_ = cmd.Process.Kill()
		}
		return true
	case <-exited:
		select { // pencere Çıkış'ı bildirip kapandıysa motor da kapanır
		case <-done:
			return true
		case <-time.After(2 * time.Second):
		}
		applog("[!] Tauri penceresi beklenmedik şekilde kapandı; yerleşik pencere açılıyor.")
		quitFn = func() {}
		return false
	}
}

// watchEndSession: görünmez bir pencereyle Windows'un kapanış mesajını yakalar ve ayarları geri alır
// (pencere Tauri'deyken motorun kendi penceresi yoktur; mesajı alacak bir pencere gerekir).
func watchEndSession() {
	runtime.LockOSThread()
	cls, _ := windows.UTF16PtrFromString("LocalDNSEngine")
	proc := windows.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
		switch {
		case msg == 0x0011: // WM_QUERYENDSESSION
			return 1
		case msg == 0x0016 && wp != 0: // WM_ENDSESSION: Windows kapanıyor
			eng.Shutdown()
			return 0
		}
		r, _, _ := pDefWindowProcW.Call(hwnd, msg, wp, lp)
		return r
	})
	type wndClassEx struct {
		Size, Style                        uint32
		WndProc                            uintptr
		ClsExtra, WndExtra                 int32
		Instance, Icon, Cursor, Background uintptr
		MenuName, ClassName                *uint16
		IconSm                             uintptr
	}
	wc := wndClassEx{WndProc: proc, ClassName: cls}
	wc.Size = uint32(unsafe.Sizeof(wc))
	if r, _, _ := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return
	}
	// Görünmez üst düzey pencere (yalnızca mesaj pencereleri kapanış mesajını almaz)
	h, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if h == 0 {
		return
	}
	engineHwnd.Store(h)
	defer func() {
		tmpIconMu.Lock()
		tmpIconOn = false
		tmpIconMu.Unlock()
	}()
	var m [48]byte
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m[0])), 0, 0, 0)
		if r == 0 || int32(r) == -1 {
			return
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m[0])))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m[0])))
	}
}

var (
	pRegisterClassExW = user32.NewProc("RegisterClassExW")
	pCreateWindowExW  = user32.NewProc("CreateWindowExW")
	pGetMessageW      = user32.NewProc("GetMessageW")
	pTranslateMessage = user32.NewProc("TranslateMessage")
	pDispatchMessageW = user32.NewProc("DispatchMessageW")
)
