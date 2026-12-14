//go:build goexperiment.simdstable && !race && !msan && !asan && (amd64 || arm64) && (linux || darwin)

package regexp

import (
	"syscall"
	"testing"
)

// TestStartGuard places both edges of every permitted block size against
// an inaccessible page. The string and byte wrappers share the loop.
func TestStartGuard(t *testing.T) {
	if !literalSIMD() {
		t.Skip("native instructions unavailable")
	}
	page := syscall.Getpagesize()
	buf, err := syscall.Mmap(-1, 0, 4*page, syscall.PROT_NONE, syscall.MAP_ANON|syscall.MAP_PRIVATE)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := syscall.Munmap(buf); err != nil {
			t.Error(err)
		}
	}()
	data := buf[page : 3*page]
	if err := syscall.Mprotect(data, syscall.PROT_READ|syscall.PROT_WRITE); err != nil {
		t.Fatal(err)
	}
	var f startFilter
	for i := range f.tables {
		f.tables[i][0] = 1
	}
	f.tables[0][0], f.tables[0][1] = 0, 1
	for _, step := range []int{1, 2} {
		for n := startWidth; n <= 4096; n += startWidth {
			for _, s := range [][]byte{data[:n+2*step], data[len(data)-n-2*step:]} {
				if k, m := startBytes(s, step, &f.tables); k != n || m != 0 {
					t.Fatalf("miss at %d/%x", k, m)
				}
				s[n-1] = 1
				if k, m := startBytes(s, step, &f.tables); k != n-startWidth || m != 1<<((startWidth-1)<<startShift) {
					t.Fatalf("last lane at %d/%x", k, m)
				}
				s[n-1] = 0
			}
		}
	}
}
