//go:build windows

package main

import (
	"net"
	"syscall"

	"golang.org/x/sys/windows"
)

func ttlOpt(c net.Conn) (level, opt int) {
	if a, ok := c.RemoteAddr().(*net.TCPAddr); ok && a.IP.To4() == nil {
		return windows.IPPROTO_IPV6, windows.IPV6_UNICAST_HOPS
	}
	return windows.IPPROTO_IP, windows.IP_TTL
}

// getTTL: bağlantının şimdiki TTL'i (okunamazsa 0: sıra bozma atlanır)
func getTTL(c net.Conn) int {
	tc, ok := c.(*net.TCPConn)
	if !ok {
		return 0
	}
	rc, err := tc.SyscallConn()
	if err != nil {
		return 0
	}
	lvl, opt := ttlOpt(c)
	v := 0
	_ = rc.Control(func(fd uintptr) {
		if x, err := windows.GetsockoptInt(windows.Handle(fd), lvl, opt); err == nil {
			v = x
		}
	})
	return v
}

func setTTL(c net.Conn, ttl int) {
	tc, ok := c.(*net.TCPConn)
	if !ok {
		return
	}
	rc, err := tc.SyscallConn()
	if err != nil {
		return
	}
	lvl, opt := ttlOpt(c)
	_ = rc.Control(func(fd uintptr) { _ = syscall.SetsockoptInt(syscall.Handle(fd), lvl, opt, ttl) })
}

// sendOOB: b'yi "acil veri" (MSG_OOB) olarak gönderir; son bayt acil bayt sayılır ve sunucu onu akıştan çıkarır.
func sendOOB(c net.Conn, b []byte) error {
	tc, ok := c.(*net.TCPConn)
	if !ok || len(b) == 0 {
		return errOOB
	}
	rc, err := tc.SyscallConn()
	if err != nil {
		return err
	}
	var serr error
	werr := rc.Write(func(fd uintptr) bool {
		buf := windows.WSABuf{Len: uint32(len(b)), Buf: &b[0]}
		var sent uint32
		serr = windows.WSASend(windows.Handle(fd), &buf, 1, &sent, windows.MSG_OOB, nil, nil)
		if serr == nil && int(sent) != len(b) {
			serr = errOOB
		}
		return true
	})
	if werr != nil {
		return werr
	}
	return serr
}
