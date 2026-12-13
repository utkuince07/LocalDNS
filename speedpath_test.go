package main

import (
	"io"
	"net"
	"strconv"
	"sync"
	"testing"
	"time"
)

// Engelsiz site önce bölünmeden açılır ve Discord'un öğrenilmiş yöntem sırasını bozmaz; Discord bölünerek açılır.
func TestOpenTunnelPlainFirstForUnblocked(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(io.Discard, c); c.Close() }()
		}
	}()
	old := helloFn
	defer func() { helloFn = old }()
	var mu sync.Mutex
	var first []string
	helloFn = func(up net.Conn, hello []byte, mode string, wait time.Duration) ([]byte, error) {
		mu.Lock()
		first = append(first, mode)
		mu.Unlock()
		return []byte{0x16, 3, 3}, nil
	}
	learnMu.Lock()
	oldLearned, oldWins := learned, stratWins
	learned, stratWins = map[string]string{}, map[string]int{}
	learnMu.Unlock()
	defer func() { learnMu.Lock(); learned, stratWins = oldLearned, oldWins; learnMu.Unlock() }()

	host, port, _ := net.SplitHostPort(ln.Addr().String())
	p, _ := strconv.Atoi(port)
	run := func(name string) string {
		mu.Lock()
		first = nil
		mu.Unlock()
		a, b := net.Pipe()
		go func() { io.Copy(io.Discard, b) }()
		done := make(chan struct{})
		go func() { openTunnel(a, name, p, []byte{0x16, 3, 1}, []string{host}); close(done) }()
		time.Sleep(200 * time.Millisecond)
		a.Close()
		b.Close()
		<-done
		mu.Lock()
		defer mu.Unlock()
		return first[0]
	}
	if m := run("video.kick.test"); m != "record" {
		t.Fatalf("DNS'i temiz site önce TLS kaydı bölünerek denenmeli (DPI'ı tetiklememek için), ilk: %s", m)
	}
	learnMu.Lock()
	if stratWins["plain"] != 0 || stratWins["record"] != 0 || learned["kick.test"] != "" {
		t.Fatalf("engelsiz sitenin başarısı yöntem sırasına yazılmamalı: %v %v", stratWins, learned)
	}
	learnMu.Unlock()
	if m := run("gateway.discord.gg"); m == "plain" {
		t.Fatal("Discord bölünerek açılmalı")
	}
}
