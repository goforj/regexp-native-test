// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import (
	"strings"
	"testing"
	"unicode"
)

// TestAssertionPairs covers both sides of a word boundary and keeps
// negative sentinels distinct from non-ASCII input.
func TestAssertionPairs(t *testing.T) {
	runes := []rune{-1, -2, -1 << 31, 128, 0x3b1, 0xfffd, 0x10ffff, 1<<31 - 1}
	for r := rune(0); r < 128; r++ {
		runes = append(runes, r)
	}
	for _, left := range runes {
		for _, right := range runes {
			var want EmptyOp
			if left < 0 {
				want |= EmptyBeginText | EmptyBeginLine
			}
			if left == '\n' {
				want |= EmptyBeginLine
			}
			if right < 0 {
				want |= EmptyEndText | EmptyEndLine
			}
			if right == '\n' {
				want |= EmptyEndLine
			}
			if IsWordChar(left) != IsWordChar(right) {
				want |= EmptyWordBoundary
			} else {
				want |= EmptyNoWordBoundary
			}
			if got := EmptyOpContext(left, right); got != want {
				t.Fatalf("context(%U,%U) = %x, want %x", left, right, got, want)
			}
		}
	}
}

// TestRenderedRunes covers metacharacters, forced hyphens, printable
// non-ASCII runes and numeric escapes at each encoding boundary.
func TestRenderedRunes(t *testing.T) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if r >= 0xd800 && r <= 0xdfff {
			continue
		}
		var b strings.Builder
		escape(&b, r, false)
		if unicode.IsPrint(r) {
			want := string(r)
			if strings.ContainsRune(meta, r) {
				want = "\\" + want
			}
			if b.String() != want {
				t.Fatalf("%U has spelling %q, want %q", r, b.String(), want)
			}
		}
	}
	for _, tc := range []struct {
		r     rune
		force bool
		want  string
	}{
		{'-', true, `\-`}, {'界', true, `\界`}, {'\n', false, `\n`}, {0, false, `\x00`}, {0x7f, false, `\x7f`},
		{0x200b, false, `\x{200b}`}, {0x10ffff, false, `\x{10ffff}`},
	} {
		var b strings.Builder
		escape(&b, tc.r, tc.force)
		if b.String() != tc.want {
			t.Fatalf("%U escaped as %q, want %q", tc.r, b.String(), tc.want)
		}
	}
}
