// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// checkBacktrackPair compares the two interpreters directly, so the
// dispatcher cannot route a test input around the code under test.
func checkBacktrackPair(t *testing.T, re *Regexp, s string, pos int) {
	t.Helper()
	raw := []byte(s)
	for _, longest := range []bool{false, true} {
		re.longest = longest
		for _, n := range []int{0, 2, re.matchcap} {
			for _, useBytes := range []bool{false, true} {
				b, text := raw, ""
				if !useBytes {
					b, text = nil, s
				}
				want := re.stockBacktrack(b, text, pos, n, []int{71, 83})
				got := re.backtrack(b, text, pos, n, []int{71, 83})
				if (got == nil) != (want == nil) || !slices.Equal(got, want) {
					t.Fatalf("pattern=%q input=%.48q len=%d pos=%d bytes=%t longest=%t ncap=%d got=%v want=%v", re, s, len(s), pos, useBytes, longest, n, got, want)
				}
			}
		}
	}
}

// TestBacktrackLimit exercises the largest legal bit vectors and job
// stacks that must grow beyond their original allocation.
func TestBacktrackLimit(t *testing.T) {
	for _, expr := range []string{
		`(a|aa)*bc`, `(a+?)(a*)(b?)`, `(a?)*?b`, `\b(a*)\b`, `(?:a(b)?)+`, `(a|\x{FFFD})*b`,
		`(界)*?a`, `[[:word:]]+\z`, `\A(?:a|aa)*b`, `(a+)(a+)(a+)(a+)(a+)(a+)(b)`,
	} {
		re := MustCompile(expr)
		if re.onepass != nil || re.maxBitStateLen < 16 {
			t.Fatalf("no backtracking for %q", expr)
		}
		for _, tail := range []string{"bc", "\xff", "界", "\n", "\x00", "a"} {
			s := strings.Repeat("a", re.maxBitStateLen-len(tail)-1) + tail
			for _, pos := range []int{0, 1, len(s) - len(tail), len(s)} {
				checkBacktrackPair(t, re, s, pos)
			}
		}
	}
}

// FuzzBacktrackPair checks empty and nonempty matches, captures, invalid
// byte sequences, and starts other than zero in both match modes.
func FuzzBacktrackPair(f *testing.F) {
	for _, expr := range []string{
		`(a|aa)*bc`, `(a?|b)*?c`, `(?:a*)*b`, `((ab)?a)*b`, `(?i)[sk]*`, `\b\pL+\b`,
		`(.*)b`, `(.*?)b`, `\x{fffd}\B`, `(a)(b)?()()()()()`, `\A(a|ab)`, `a.*$`,
		`(?m)^a.*$`, `a+b+`, `(?:)`, `$`, `(界)\W`, `a|(a)b`, `[\x00-\xff]+`,
	} {
		for i, s := range []string{"", "a", "aaab", "\xffa界\x00b", "a\nba\n", "Kſ界!", "aabca", "a\xc0\x80"} {
			f.Add(expr, s, uint16(i%3))
		}
	}
	f.Fuzz(func(t *testing.T, expr, s string, offset uint16) {
		if len(expr) > 96 || len(s) > 512 {
			t.Skip()
		}
		re, err := Compile(expr)
		if err != nil || re.onepass != nil || len(s) >= re.maxBitStateLen {
			t.Skip()
		}
		pos := 0
		for left := int(offset) % (len(s) + 1); pos < left; {
			_, width := utf8.DecodeRuneInString(s[pos:])
			pos += width
		}
		checkBacktrackPair(t, re, s, pos)
	})
}
