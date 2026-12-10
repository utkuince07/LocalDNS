//go:build !windows

package main

import (
	"net"
	"syscall"
)

func ttlOpt(c net.Conn) (level, opt int) {
	if a, ok := c.RemoteAddr().(*net.TCPAddr); ok && a.IP.To4() == nil {
		return syscall.IPPROTO_IPV6, syscall.IPV6_UNICAST_HOPS
	}
	return syscall.IPPROTO_IP, syscall.IP_TTL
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
		if x, err := syscall.GetsockoptInt(int(fd), lvl, opt); err == nil {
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
	_ = rc.Control(func(fd uintptr) { _ = syscall.SetsockoptInt(int(fd), lvl, opt, ttl) })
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
		for len(b) > 0 {
			n, err := syscall.SendmsgN(int(fd), b, nil, nil, syscall.MSG_OOB)
			if err == syscall.EAGAIN {
				return false // yazılabilir olunca yeniden çağrılır
			}
			if err != nil {
				serr = err
				return true
			}
			if n != len(b) {
				serr = errOOB // yarım kaldıysa acil bayt yanlış yere düşer
				return true
			}
			b = b[n:]
		}
		return true
	})
	if werr != nil {
		return werr
	}
	return serr
}
