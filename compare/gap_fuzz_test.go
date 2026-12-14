// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// checkGapResult compares both input types and every non-overlapping match
// with the original program, even when an early search must fall back.
func checkGapResult(t *testing.T, re *Regexp, text string) {
	t.Helper()
	ref := *re
	ref.plan = nil
	normal := *re
	for _, longest := range []bool{false, true} {
		normal.longest, ref.longest = longest, longest
		want := ref.FindAllStringIndex(text, -1)
		got := normal.FindAllStringIndex(text, -1)
		raw := normal.FindAllIndex([]byte(text), -1)
		if !slices.EqualFunc(got, want, slices.Equal[[]int]) || !slices.EqualFunc(raw, want, slices.Equal[[]int]) {
			t.Fatalf("expr %q, longest=%v input %.150q got %v and %v want %v", re.String(), longest, text, got, raw, want)
		}
	}
}

// TestGapBounds exercises every permitted bound and both sides of the
// all-greedy shortcut's former cutoff.
func TestGapBounds(t *testing.T) {
	for n := 1; n <= 128; n++ {
		for min := 0; min <= 1; min++ {
			re := MustCompile(fmt.Sprintf(`abc(?:[\n,]*.+[\n,]*){%d,%d}xyx`, min, n))
			if _, ok := re.plan.(*gapSearch); !ok {
				t.Fatal(re)
			}
			for _, prefix := range []string{"", "\n\n", "\n,\n", "x\n,,", "\xff,界"} {
				s := "abc" + prefix + strings.Repeat("xyxyx,\n,\n", n+1) + "abcxyxyx"
				checkGapResult(t, re, s)
			}
		}
	}
}

// FuzzGapWindow explores ordered quantifiers, ambiguous endpoints,
// malformed UTF-8 and overlapping separators in a small alphabet.
func FuzzGapWindow(f *testing.F) {
	parts := []string{"\n", ",", "\n,\n", "x", "y", "xyx", "xyxyx", "abc", "\xff", "界", "🤔", "z", "\x80"}
	var programs []*Regexp
	for mask := 0; mask < 16; mask++ {
		flag := func(bit int) string {
			if mask&bit != 0 {
				return "?"
			}
			return ""
		}
		for _, n := range []int{1, 2, 4, 17} {
			for min := 0; min <= 1; min++ {
				expr := fmt.Sprintf(`abc(?:[\n,]*%s.+%s[\n,]*%s){%d,%d}%sxyx`, flag(1), flag(2), flag(4), min, n, flag(8))
				re := MustCompile(expr)
				if _, ok := re.plan.(*gapSearch); !ok {
					f.Fatal(expr)
				}
				programs = append(programs, re)
			}
		}
	}
	for i := range programs {
		f.Add(uint8(i), []byte{2, 1, 5, 6, 7, 3, 5, 7, 1, 8, 6, 0, 5})
	}
	f.Fuzz(func(t *testing.T, which uint8, data []byte) {
		if len(data) > 256 {
			return
		}
		var text strings.Builder
		text.WriteString("abc")
		for _, b := range data {
			text.WriteString(parts[int(b)%len(parts)])
		}
		text.WriteString("xyxyx")
		checkGapResult(t, programs[int(which)%len(programs)], text.String())
	})
}
