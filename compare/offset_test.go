// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"bytes"
	"strconv"
	"testing"
)

// TestRunOffsets covers the last valid start and every alignment of the input.
func TestRunOffsets(t *testing.T) {
	for _, expr := range []string{"a+[0-9]+", "a+7+", "a+?[0-9]"} {
		re := MustCompile(expr)
		for _, size := range []int{2, 127, 128, 255, 256, 511, 512, 513, 514, 1023, 4097, 32769} {
			raw := bytes.Repeat([]byte{'x'}, size+64)
			str := string(raw)
			for off := 0; off < 64; off++ {
				s := raw[off : off+size]
				if re.Match(s) || re.MatchString(str[off:off+size]) {
					t.Fatalf("%q size %d offset %d matched an absent byte", expr, size, off)
				}
				s[size-2], s[size-1] = 'a', '7'
				m := re.FindIndex(s)
				if len(m) != 2 || m[0] != size-2 || m[1] != size {
					t.Fatalf("%q size %d offset %d got %v", expr, size, off, m)
				}
				s[size-2], s[size-1] = 'x', 'x'
			}
		}
	}
}

// BenchmarkMissing checks sliced inputs and a mix of alignments from one buffer.
func BenchmarkMissing(b *testing.B) {
	re := MustCompile("a+[0-9]+")
	const size = 1 << 18
	buf := bytes.Repeat([]byte{'x'}, size+64)
	for _, offset := range []int{0, 1, 15, 16, 31, 32, 63, -1} {
		name := strconv.Itoa(offset)
		if offset == -1 {
			name = "rotating"
		}
		b.Run(name, func(b *testing.B) {
			i := 0
			for b.Loop() {
				start := offset
				if start < 0 {
					start = i & 63
				}
				if re.Match(buf[start : start+size]) {
					b.Fatal("unexpected match")
				}
				i++
			}
		})
	}
}
