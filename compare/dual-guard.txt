//go:build goexperiment.simdstable && !race && !msan && !asan && (amd64 || arm64)

package regexp

import (
	"syscall"
	"testing"
	"unsafe"
)

// TestLiteralWordGuard checks the first and last legal positions with
// both the literal and subject next to unmapped memory.
func TestLiteralWordGuard(t *testing.T) {
	if !literalSIMD() {
		t.Skip("vector instructions unavailable")
	}
	page := syscall.Getpagesize()
	buf, err := syscall.Mmap(-1, 0, 5*page, syscall.PROT_NONE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Munmap(buf); err != nil {
			t.Error(err)
		}
	}()
	data, needle := buf[page:2*page], buf[3*page:4*page]
	for _, b := range [][]byte{data, needle} {
		if err := syscall.Mprotect(b, syscall.PROT_READ|syscall.PROT_WRITE); err != nil {
			t.Fatal(err)
		}
	}
	for width := 8; width <= 32; width++ {
		for _, pat := range [][]byte{needle[:width], needle[page-width:]} {
			for i := range pat {
				pat[i] = byte(1 + i)
			}
			lit := unsafe.String(&pat[0], len(pat))
			for starts := wordLanes; starts < 512; starts++ {
				n := starts + width - 1
				for _, b := range [][]byte{data[:n], data[page-n:]} {
					s := unsafe.String(&b[0], len(b))
					if wordEnds(s, lit) != -1 {
						t.Fatal("match on empty buffer")
					}
					copy(b[starts-1:], lit)
					if wordEnds(unsafe.String(&b[0], len(b)), lit) != starts-1 {
						t.Fatal("last")
					}
					copy(b, lit)
					if wordEnds(unsafe.String(&b[0], len(b)), lit) != 0 {
						t.Fatal("first")
					}
					clear(b)
				}
			}
		}
	}
}
