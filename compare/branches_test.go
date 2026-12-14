// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// TestBranchEquivalence checks nested choices against the same compiled
// program with the search plan disabled. Include invalid bytes near matches.
func TestBranchEquivalence(t *testing.T) {
	r := rand.New(rand.NewPCG(768711, 824358))
	parts := []string{"abc", "abcd", "abcde", "axb", "axbc", "a", "b", "x", "K", "k", "ſ", "S", "σ", "Σ", "ς", "Шер", "шЕРл", "парк", "𐐨xy", "Ⱥüa", "ⱥüA", "界界界", "xyz", "xyza", "abcß", "abcẞ"}
	tails := []string{"", "x", "(a?)", "[a-z]", "(abc)", "(?i:ß)", "\\b", ".*?", "[^x]", "(?:abc)?", "a|xyz", "\\x{FFFD}"}
	pick := func(xs []string) string { return xs[r.IntN(len(xs))] }
	counts := make(map[string]int)
	for range 1500 {
		a, b, c := pick(parts), pick(parts), pick(parts)
		expr := "(" + a + ")|(" + b + ")|(" + c + ")" + pick(tails)
		if r.IntN(2) == 1 {
			expr = "(?i:" + expr + ")"
		}
		re := MustCompile(expr)
		f, ok := re.plan.(*startFilter)
		if !ok {
			continue
		}
		key := "filter"
		if f.paths[0][0] != 0 {
			key = "direct"
		}
		ref := *re
		ref.plan = nil
		for n := range 64 {
			pad := strings.Repeat(pick([]string{"!", "\xff", "Ш", "\x80", "é", "x"}), r.IntN(90))
			s := pad + pick([]string{a, b, c}) + pick(parts) + "\xff" + a + b + c
			pos := 0
			if n%3 == 1 {
				pos = r.IntN(len(s) + 1)
			}
			if n%3 == 2 {
				pos = len(pad)
			}
			re.longest = n%2 == 0
			ref.longest = re.longest
			bs := []byte(s)
			for _, cap := range []int{0, 2, re.matchcap} {
				want := ref.find(nil, nil, s, pos, cap, nil)
				for _, got := range [][]int{re.find(nil, nil, s, pos, cap, nil), re.find(nil, bs, "", pos, cap, nil)} {
					if (want == nil) != (got == nil) || !slices.Equal(want, got) {
						t.Fatalf("pattern %q text %q pos %d cap %d longest %v got %v want %v", expr, s, pos, cap, re.longest, got, want)
					}
				}
			}
			counts[key]++
		}
	}
	if counts["direct"] < 5000 || counts["filter"] < 5000 {
		t.Fatal(counts)
	}
	t.Log(counts)
}
