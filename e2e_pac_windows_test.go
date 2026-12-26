//go:build windows && e2e

// Tanı denemesi: Windows proxy betiği bayrağını (4) neden geri okuyunca göstermiyor? Farklı yazma yolları
// denenir ve her birinden sonra ne okunduğu yazılır. Başarısızlık sayılmaz; yalnızca kayıt. Proxy ayarı sonunda
// eski hâline döner.
package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func pacRead(fo uint32) (uint32, string, bool) {
	opts := []inetOpt{{Option: fo}, {Option: optAutoConfigURL}}
	if !inetCall(false, opts) {
		return 0, "", false
	}
	url := ""
	if p := *(**uint16)(unsafe.Pointer(&opts[1].Value)); p != nil {
		url = windows.UTF16PtrToString(p)
		_, _, _ = pGlobalFree.Call(uintptr(opts[1].Value))
	}
	return uint32(opts[0].Value), url, true
}

func regFlags() (uint32, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, inetSettings+`\Connections`, registry.QUERY_VALUE)
	if err != nil {
		return 0, err
	}
	defer k.Close()
	b, _, err := k.GetBinaryValue("DefaultConnectionSettings")
	if err != nil || len(b) < 12 {
		return 0, fmt.Errorf("okunamadı: %v", err)
	}
	return binary.LittleEndian.Uint32(b[8:]), nil
}

func pacState(t *testing.T, label string) {
	f1, u1, ok1 := pacRead(optFlags)
	f10, _, ok10 := pacRead(optFlagsUI)
	rf, rerr := regFlags()
	t.Logf("%-38s bayrak(1)=%d ok=%v | bayrak(10)=%d ok=%v | kayıt=%d %v | adres=%q", label, f1, ok1, f10, ok10, rf, rerr, u1)
}

func setOpts(opts []inetOpt, url string) bool {
	var u *uint16
	if url != "" {
		u, _ = windows.UTF16PtrFromString(url)
		for i := range opts {
			if opts[i].Option == optAutoConfigURL {
				*(**uint16)(unsafe.Pointer(&opts[i].Value)) = u
			}
		}
	}
	ok := inetCall(true, opts)
	_ = u
	return ok
}

func notify() {
	_, _, _ = pInternetSetOptionW.Call(0, inetSettingsChanged, 0, 0)
	_, _, _ = pInternetSetOptionW.Call(0, inetRefresh, 0, 0)
}

// regWrite: DefaultConnectionSettings ikili değerine bayrağı ve betik adresini doğrudan yazar
func regWrite(flags uint32, url string) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, inetSettings+`\Connections`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	b, _, err := k.GetBinaryValue("DefaultConnectionSettings")
	if err != nil || len(b) < 16 {
		return fmt.Errorf("okunamadı: %v", err)
	}
	off := 12
	for i := 0; i < 2; i++ { // proxy sunucusu, istisnalar
		if off+4 > len(b) {
			return fmt.Errorf("bozuk")
		}
		off += 4 + int(binary.LittleEndian.Uint32(b[off:]))
	}
	if off+4 > len(b) {
		return fmt.Errorf("bozuk")
	}
	end := off + 4 + int(binary.LittleEndian.Uint32(b[off:]))
	if end > len(b) {
		return fmt.Errorf("bozuk")
	}
	out := append([]byte{}, b[:off]...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(url)))
	out = append(out, url...)
	out = append(out, b[end:]...)
	binary.LittleEndian.PutUint32(out[4:], binary.LittleEndian.Uint32(out[4:])+1)
	binary.LittleEndian.PutUint32(out[8:], flags)
	if err := k.SetBinaryValue("DefaultConnectionSettings", out); err != nil {
		return err
	}
	return k.SetStringValue("AutoConfigURL", url)
}

func TestE2EPacTani(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	fetched := 0
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetched++
		w.Header().Set("content-type", "application/x-ns-proxy-autoconfig")
		_, _ = w.Write([]byte(`function FindProxyForURL(url, host) { return "DIRECT"; }`))
	})}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()
	base := "http://" + ln.Addr().String() + "/proxy.pac"

	of, ou, _ := pacRead(optFlags)
	ofu, _, _ := pacRead(optFlagsUI)
	defer func() {
		setOpts([]inetOpt{{Option: optFlagsUI, Value: uint64(ofu)}, {Option: optFlags, Value: uint64(of)}, {Option: optAutoConfigURL}}, ou)
		notify()
		removeLegacyPac()
		pacState(t, "geri alındı")
	}()
	v := windows.RtlGetVersion()
	t.Logf("Windows %d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	pacState(t, "başta")

	try := func(label string, f func() bool) {
		ok := f()
		pacState(t, label+fmt.Sprintf(" (yazma=%v)", ok))
		time.Sleep(1500 * time.Millisecond)
		pacState(t, label+" +1.5 sn")
		// sonraki deneme için sıfırla
		setOpts([]inetOpt{{Option: optFlagsUI, Value: 1}, {Option: optFlags, Value: 1}, {Option: optAutoConfigURL}}, "")
		notify()
	}
	try("A: 1, 5, sorgulu adres, bildir", func() bool {
		ok := setOpts([]inetOpt{{Option: optFlags, Value: 5}, {Option: optAutoConfigURL}}, base+"?v=1")
		notify()
		return ok
	})
	try("B: bildirmeden", func() bool {
		return setOpts([]inetOpt{{Option: optFlags, Value: 5}, {Option: optAutoConfigURL}}, base+"?v=2")
	})
	try("C: sorgusuz adres", func() bool {
		ok := setOpts([]inetOpt{{Option: optFlags, Value: 5}, {Option: optAutoConfigURL}}, base)
		notify()
		return ok
	})
	try("D: yalnız 4", func() bool {
		ok := setOpts([]inetOpt{{Option: optFlags, Value: 4}, {Option: optAutoConfigURL}}, base+"?v=4")
		notify()
		return ok
	})
	try("E: 10 ve 1 birlikte", func() bool {
		ok := setOpts([]inetOpt{{Option: optFlagsUI, Value: 5}, {Option: optFlags, Value: 5}, {Option: optAutoConfigURL}}, base+"?v=5")
		notify()
		return ok
	})
	try("F: önce adres, sonra bayrak", func() bool {
		ok1 := setOpts([]inetOpt{{Option: optAutoConfigURL}}, base+"?v=6")
		ok2 := setOpts([]inetOpt{{Option: optFlags, Value: 5}}, "")
		notify()
		return ok1 && ok2
	})
	try("G: kayıt defterine doğrudan", func() bool {
		err := regWrite(5, base+"?v=7")
		if err != nil {
			t.Logf("kayıt yazılamadı: %v", err)
		}
		notify()
		return err == nil
	})
	try("H: ulaşılamayan adres", func() bool {
		ok := setOpts([]inetOpt{{Option: optFlags, Value: 5}, {Option: optAutoConfigURL}}, "http://127.0.0.1:1/proxy.pac")
		notify()
		return ok
	})
	t.Logf("betik %d kez indirildi", fetched)
}
