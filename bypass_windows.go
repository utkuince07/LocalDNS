//go:build windows

package main

import (
	"encoding/binary"
	"fmt"
	"net/netip"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var pGetExtendedTcpTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

func selfPID() uint32 { return windows.GetCurrentProcessId() }

// tcpTable: MIB_TCP(6)TABLE_OWNER_PID (izin gerekmez); ilk 4 bayt satır sayısı
func tcpTable(family uintptr) ([]byte, error) {
	const ownerPIDConnections = 4 // TCP_TABLE_OWNER_PID_CONNECTIONS: dinleyiciler hariç
	size := uint32(32 << 10)
	for i := 0; i < 5; i++ {
		b := make([]byte, size)
		r, _, _ := pGetExtendedTcpTable.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&size)), 0, family, ownerPIDConnections, 0)
		switch syscall.Errno(r) {
		case 0:
			return b, nil
		case windows.ERROR_INSUFFICIENT_BUFFER:
			size += 4 << 10 // iki çağrı arasında tablo büyüyebilir
		default:
			return nil, syscall.Errno(r)
		}
	}
	return nil, windows.ERROR_INSUFFICIENT_BUFFER
}

// listTCP: açık (ve açılmakta olan) TCP bağlantıları, IPv4 ve IPv6
func listTCP() ([]tcpConn, error) {
	le := binary.LittleEndian
	port := func(b []byte) uint16 { return binary.BigEndian.Uint16(b) }
	var out []tcpConn
	b, err := tcpTable(windows.AF_INET)
	if err != nil {
		return nil, err
	}
	const row4, row6 = 24, 56
	for i, n := 0, int(le.Uint32(b)); i < n && 4+(i+1)*row4 <= len(b); i++ {
		r := b[4+i*row4:]
		out = append(out, tcpConn{PID: le.Uint32(r[20:]),
			Local:  netip.AddrPortFrom(netip.AddrFrom4([4]byte(r[4:8])), port(r[8:])),
			Remote: netip.AddrPortFrom(netip.AddrFrom4([4]byte(r[12:16])), port(r[16:]))})
	}
	if b, err = tcpTable(windows.AF_INET6); err != nil { // IPv6 kapalı olabilir
		return out, nil
	}
	for i, n := 0, int(le.Uint32(b)); i < n && 4+(i+1)*row6 <= len(b); i++ {
		r := b[4+i*row6:]
		out = append(out, tcpConn{PID: le.Uint32(r[52:]),
			Local:  netip.AddrPortFrom(netip.AddrFrom16([16]byte(r[0:16])), port(r[20:])),
			Remote: netip.AddrPortFrom(netip.AddrFrom16([16]byte(r[24:40])), port(r[44:]))})
	}
	return out, nil
}

// exeCache: süreç -> program yolu, program -> görünen ad
type exeCache struct {
	pids  map[uint32]string
	names map[string]string
	win   string
}

func newExeCache() *exeCache {
	w, err := windows.GetSystemWindowsDirectory()
	if err != nil || w == "" {
		w = `C:\Windows`
	}
	return &exeCache{pids: map[uint32]string{}, names: map[string]string{}, win: strings.ToLower(w) + `\`}
}

// keep: kapanan süreçleri unutur (Windows süreç numaralarını yeniden kullanır)
func (x *exeCache) keep(open []tcpConn) {
	live := map[uint32]bool{}
	for _, c := range open {
		live[c.PID] = true
	}
	for p := range x.pids {
		if !live[p] {
			delete(x.pids, p)
		}
	}
}

func procPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	b := make([]uint16, 1024)
	n := uint32(len(b))
	if windows.QueryFullProcessImageName(h, 0, &b[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(b[:n])
}

func (x *exeCache) path(pid uint32) string {
	if p, ok := x.pids[pid]; ok {
		return p
	}
	p := procPath(pid)
	if strings.HasPrefix(strings.ToLower(p), x.win) { // Windows Update gibi sistem programları
		p = ""
	}
	x.pids[pid] = p
	return p
}

func (x *exeCache) name(exe string) string {
	n, ok := x.names[exe]
	if !ok {
		if n = fileDescription(exe); n == "" {
			n = strings.TrimSuffix(filepath.Base(exe), filepath.Ext(exe))
		}
		x.names[exe] = n
	}
	return n
}

// fileDescription: programın Görev Yöneticisi'nde görünen adı ("" = yok ya da ad olamayacak kadar uzun)
func fileDescription(exe string) string {
	size, err := windows.GetFileVersionInfoSize(exe, nil)
	if err != nil || size == 0 {
		return ""
	}
	b := make([]byte, size)
	if windows.GetFileVersionInfo(exe, 0, size, unsafe.Pointer(&b[0])) != nil {
		return ""
	}
	var tp *[2]uint16
	var n uint32
	if windows.VerQueryValue(unsafe.Pointer(&b[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&tp), &n) != nil || n < 4 {
		return ""
	}
	var s *uint16
	q := fmt.Sprintf(`\StringFileInfo\%04x%04x\FileDescription`, tp[0], tp[1])
	if windows.VerQueryValue(unsafe.Pointer(&b[0]), q, unsafe.Pointer(&s), &n) != nil || n == 0 {
		return ""
	}
	d := strings.TrimSpace(windows.UTF16ToString(unsafe.Slice(s, n)))
	if len([]rune(d)) > 40 {
		return ""
	}
	return d
}
