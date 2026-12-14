// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"testing"
	"unicode"
)

// TestWordMembership checks the ASCII set and non-ASCII runes with
// the same low bits, including values outside the Unicode range.
func TestWordMembership(t *testing.T) {
	// Include invalid runes that alias all ASCII word entries.
	for _, base := range []rune{-1 << 31, -256, unicode.MaxRune + 1, 1<<31 - 256} {
		for i := range rune(256) {
			if IsWordChar(base + i) {
				t.Fatalf("word character outside ASCII: %d", base+i)
			}
		}
	}
	for r := rune(-1); r <= unicode.MaxRune; r++ {
		want := 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '_'
		if IsWordChar(r) != want {
			t.Fatalf("word character %U, want %v", r, want)
		}
	}
}
