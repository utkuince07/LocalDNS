package main

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
)

// dnsQuery: name için A sorusu
func dnsQuery(name string) []byte {
	b := []byte{0x12, 0x34, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	for _, l := range splitDots(name) {
		b = append(b, byte(len(l)))
		b = append(b, l...)
	}
	return append(b, 0, 0, 1, 0, 1)
}

func splitDots(s string) []string {
	var out []string
	st := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == '.' {
			out = append(out, s[st:i])
			st = i + 1
		}
	}
	return out
}

// dnsReply: soruya tek A kaydıyla cevap
func dnsReply(q []byte) []byte {
	r := append([]byte(nil), q...)
	r[2], r[3] = 0x81, 0x80
	binary.BigEndian.PutUint16(r[6:], 1)
	return append(r, 0xc0, 12, 0, 1, 0, 1, 0, 0, 1, 0x2c, 0, 4, 1, 2, 3, 4)
}

func BenchmarkParseQuestion(b *testing.B) {
	q := dnsQuery("Cdn.DiscordApp.com")
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if parseQuestion(q) == nil {
			b.Fatal("nil")
		}
	}
}

func BenchmarkResolveCacheHit(b *testing.B) {
	q := dnsQuery("www.example.com")
	pq := parseQuestion(q)
	cacheStore(pq.key, dnsReply(q))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if out := answer(q); len(out) < 12 {
			b.Fatal("kısa")
		}
	}
}

// BenchmarkPipe: kısa bir tünel bağlantısı (istek + cevap, iki yönde kopyalama)
func BenchmarkPipe(b *testing.B) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		b.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { buf := make([]byte, 512); n, _ := c.Read(buf); _, _ = c.Write(buf[:n]); c.Close() }()
		}
	}()
	msg := make([]byte, 512)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		a1, a2 := net.Pipe()
		up, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			b.Fatal(err)
		}
		go pipe(a2, up)
		_, _ = a1.Write(msg)
		_, _ = io.ReadFull(a1, msg)
		a1.Close()
	}
}
