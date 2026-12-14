// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build goexperiment.simdstable && !race && !msan && !asan && (amd64 || arm64)

package regexp

import (
	"strings"
	"testing"
)

// TestLiteralSpacing varies both byte frequencies independently. In particular
// the byte that rejects the first near miss can become very common later.
func TestLiteralSpacing(t *testing.T) {
	if !literalSIMD() {
		t.Skip("pair instructions unavailable")
	}
	for _, lit := range []string{"ab", "abac", "aaac", "aaaa", "abXYc", "ab界", "界語", "\x00a\xffb", "abcdefghijklmnopqrstuvwxyzaaabbb"} {
		for _, gap := range []int{1, 31, 32, 63, 64, 65, 127, 128, 255, 256, 510, 511, 512, 513, 600, 767, 768, 769, 1023, 1024, 1025, 4095, 4096} {
			for _, fill := range []byte{'-', lit[0], lit[1], lit[len(lit)-1]} {
				run := strings.Repeat(string([]byte{fill}), gap)
				start := strings.Repeat("-", 513) + lit[:len(lit)-1] + "!" + run
				for _, s := range []string{start, start + lit, start + start + lit, strings.Repeat(lit[:1]+run, 8) + lit, "a-" + strings.Repeat("-", 8192) + lit} {
					want := strings.Index(s, lit)
					if got, raw := indexComplete(s, lit), indexComplete([]byte(s), lit); got != want || raw != want {
						t.Fatalf("literal %q spacing %d fill %02x length %d got %d, %d, want %d", lit, gap, fill, len(s), got, raw, want)
					}
				}
			}
		}
	}
}
