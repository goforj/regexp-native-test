// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"bytes"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// TestSearchOracle compares optimized searches with an ordinary NFA on identical byte positions.
func TestSearchOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(77221, 355595))
	atoms := []string{"a", "b", "c", "d", "::", "a::", "b::a", "aa::aa", "a::cd", "abc", "a::cdef", "12", "~", "x", "!", "#!", "\x00", "\xff", "\x80", "界", "😃", "?", "#", "\n", "\r\n", " ", "aa//aa", "99.99.99.99", "12345", "999", "abcd", "x://a?z#f"}
	patterns := []string{`[a-c]{4}`, `[b-f]{4,6}`, `[a-p]{5,8}`, `[a-c]{4,8}?b`, `([a-c])([a-c]{4})`, `[0-9]{4,8}\b`, `\B[0-9]{4,8}\B`, `(?m)^[a-c]{4}$`, `([a-d]{3})[a-f]+?[b-d]`, `(?:[0-9]{2,3}\.){3}[0-9]{2,3}`, `([a-d]{2}|[cd]{3}){2,3}`, `(?:\x00[\x00-\x0f]){2}`, `(a|bbb|ccc){4}`, `[ab]+::[cd]+(?:x[bc]*)?(?:x[^ ]*)?`, `[a-z]+://[^/\s?#]+[^\s?#]+(?:\?[^\s#]*)?(?:#[^\s]*)?`}
	for _, left := range []string{`[ab]+`, `([a-z]+?)`, `\w+`, `[a-bA-Z]+`} {
		for _, literal := range []string{":", "::", "//", "xy", "!!", "a:", "1234"} {
			for _, right := range []string{`[a-z]+`, `[cd]+[a-z]+`, `[^# ]+[^ ]+`, `[a-z]+(?:#[a-z]*)?`, `[a-z]+[a-z]+(?:\?[^#]*)?(?:#\w*)?`, `[^\x00]+(?:\x00[ab]*)?`} {
				patterns = append(patterns, left+literal+right)
			}
		}
	}
	cases, wins, runs := 0, 0, 0
	for _, expr := range patterns {
		re := MustCompile(expr)
		re.maxBitStateLen = 0
		if re.run != nil {
			runs++
		} else if re.window.size != 0 {
			wins++
		} else {
			continue
		}
		ref := withoutClass(re)
		for j := range 1024 {
			var text strings.Builder
			text.WriteByte(byte(j))
			for k := rng.IntN(22); k > 0; k-- {
				text.WriteString(atoms[rng.IntN(len(atoms))])
			}
			s := text.String()
			start := rng.IntN(len(s) + 1)
			if j%2 == 0 {
				start = 0
			}
			b := []byte(s)
			re.longest = j%5 == 0
			ref.longest = re.longest
			for _, n := range []int{0, 2, re.matchcap} {
				want := ref.find(nil, b, "", start, n, nil)
				got := re.find(nil, nil, s, start, n, nil)
				raw := re.find(nil, b, "", start, n, nil)
				if (want == nil) != (got == nil) || (raw == nil) != (want == nil) || !slices.Equal(want, got) || !slices.Equal(raw, want) {
					t.Fatalf("%s %q at %d longest=%v n=%d got %v bytes %v want %v", expr, s, start, re.longest, n, got, raw, want)
				}
			}
			if j%16 == 0 {
				a, c := bytes.NewReader(b), bytes.NewReader(b)
				if !slices.Equal(re.FindReaderSubmatchIndex(a), ref.FindReaderSubmatchIndex(c)) || a.Len() != c.Len() || re.ReplaceAllString(s, "<$0,$1>") != ref.ReplaceAllString(s, "<$0,$1>") {
					t.Fatal(expr, s)
				}
			}
			cases++
		}
	}
	if wins < 10 || runs < 90 {
		t.Fatal(wins, runs)
	}
	t.Logf("%d windows %d run programs %d inputs", wins, runs, cases)
}
