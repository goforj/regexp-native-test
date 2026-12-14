//go:build goexperiment.simdstable && !race && !msan && !asan && (amd64 || arm64)

package regexp

import (
	"syscall"
	"testing"
	"unsafe"
)

// TestLiteralGuard places either end of the input beside inaccessible
// memory. Both argument layouts enter the same native loop.
func TestLiteralGuard(t *testing.T) {
	if !literalSIMD() {
		t.Skip("pair instructions unavailable")
	}
	page := syscall.Getpagesize()
	buf, err := syscall.Mmap(-1, 0, 3*page, syscall.PROT_NONE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Munmap(buf); err != nil {
			t.Error(err)
		}
	}()
	data := buf[page : 2*page]
	if err := syscall.Mprotect(data, syscall.PROT_READ|syscall.PROT_WRITE); err != nil {
		t.Fatal(err)
	}
	for n := 64; n <= 2048; n++ {
		for _, raw := range [][]byte{data[:n], data[page-n:]} {
			if i := pairBytes(raw, 0, 1, 1); i != -1 {
				t.Fatalf("unexpected lead at %d", i)
			}
			raw[n-1] = 1
			if i := pairBytes(raw, 0, 1, 1); i != n-1 {
				t.Fatalf("n %d got lead %d", n, i)
			}
			raw[n-1] = 0
		}
	}
	for off := 1; off <= 31; off++ {
		for n := 64; n <= 1024; n++ {
			for _, raw := range [][]byte{data[:n+off], data[page-n-off:]} {
				if off >= 2 {
					var d byte
					if off == 2 {
						d = 3
					}
					if i := anchorString(unsafe.String(&raw[0], len(raw)), off, 1, 3, 2, d); i != -1 {
						t.Fatal(i)
					}
					raw[n-1], raw[n], raw[n-1+off] = 1, 3, 2
					if i := anchorString(unsafe.String(&raw[0], len(raw)), off, 1, 3, 2, d); i != n-1 {
						t.Fatalf("triple off %d n %d got %d", off, n, i)
					}
					raw[n-1], raw[n], raw[n-1+off] = 0, 0, 0
				}
				if i := pairBytes(raw, off, 1, 2); i != -1 {
					t.Fatalf("unexpected match at %d", i)
				}
				raw[n-1], raw[n-1+off] = 1, 2
				if i := pairBytes(raw, off, 1, 2); i != n-1 {
					t.Fatalf("off %d n %d got %d", off, n, i)
				}
				raw[n-1], raw[n-1+off] = 0, 0
			}
		}
	}
}
