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
