//go:build ignore

// macOS için tek program: Apple Silicon (arm64) ve Intel (x86_64) programlarını tek "evrensel" (universal)
// dosyada birleştirir; Apple'ın lipo aracının yaptığının aynısı. macOS makinesi olmayan Linux derlemesinde kullanılır.
//
//	go run packaging/fatmacho.go <çıktı> <program1> <program2>
package main

import (
	"encoding/binary"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "kullanım: go run packaging/fatmacho.go <çıktı> <program>...")
		os.Exit(2)
	}
	type slice struct {
		data                 []byte
		cpu, sub, off, align uint32
	}
	var sl []slice
	for _, p := range os.Args[2:] {
		b, err := os.ReadFile(p)
		check(err)
		if len(b) < 12 || binary.LittleEndian.Uint32(b) != 0xfeedfacf {
			check(fmt.Errorf("%s: 64 bit Mach-O programı değil", p))
		}
		cpu, sub := binary.LittleEndian.Uint32(b[4:]), binary.LittleEndian.Uint32(b[8:])
		align := uint32(12)    // x86_64: 4 KB sayfa
		if cpu == 0x0100000c { // arm64: 16 KB sayfa
			align = 14
		}
		sl = append(sl, slice{data: b, cpu: cpu, sub: sub & 0x00ffffff, align: align})
	}
	off := uint32(8 + 20*len(sl))
	for i := range sl {
		a := uint32(1) << sl[i].align
		off = (off + a - 1) &^ (a - 1)
		sl[i].off = off
		off += uint32(len(sl[i].data))
	}
	out := make([]byte, off)
	binary.BigEndian.PutUint32(out, 0xcafebabe)
	binary.BigEndian.PutUint32(out[4:], uint32(len(sl)))
	for i, s := range sl {
		h := out[8+20*i:]
		for j, v := range []uint32{s.cpu, s.sub, s.off, uint32(len(s.data)), s.align} {
			binary.BigEndian.PutUint32(h[4*j:], v)
		}
		copy(out[s.off:], s.data)
	}
	check(os.WriteFile(os.Args[1], out, 0o755))
	fmt.Printf("Hazır: %s (evrensel, %d mimari)\n", os.Args[1], len(sl))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
