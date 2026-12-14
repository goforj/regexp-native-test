// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import "testing"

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
