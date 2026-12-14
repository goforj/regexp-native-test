// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"slices"
	"strings"
	"testing"
)

// FuzzPrefixPairs compares every match with the regular expression engine
// after removing the prefix probe and backtracking shortcuts.
func FuzzPrefixPairs(f *testing.F) {
	for _, s := range []string{"", "aaabc", "id=; no match ", "\x00\x7f", "\n", "🤔", "\xff", "aabacac", strings.Repeat("id=; abc ", 30)} {
		f.Add(s)
	}
	var patterns []*Regexp
	for _, expr := range []string{`id=[a-zA-Z_0-9]+;`, `aa[bc]{2}!`, `aab[ac]{2,4}`, `(?m)^ab[0-9]+X`, `\bab[0-9]+X`, `a\x00[\x7fA]+`, `aba[bcd]+?c`} {
		re := MustCompile(expr)
		p, ok := re.plan.(*prefixProbe)
		if !ok || p.count == 0 {
			f.Fatal(expr)
		}
		patterns = append(patterns, re)
	}
	f.Fuzz(func(t *testing.T, body string) {
		if len(body) > 4096 {
			return
		}
		for _, re := range patterns {
			p := re.plan.(*prefixProbe)
			raw := p.literal + "!" + body + "\nab12Xid=x;aaabc!aabaca\x00Aababcc"
			for _, longest := range []bool{false, true} {
				normal, ref := *re, *re
				normal.longest, ref.longest = longest, longest
				ref.plan, ref.maxBitStateLen = nil, 0
				want := ref.FindAllStringIndex(raw, -1)
				got := normal.FindAllStringIndex(raw, -1)
				bytesGot := normal.FindAllIndex([]byte(raw), -1)
				if !slices.EqualFunc(want, got, slices.Equal[[]int]) || !slices.EqualFunc(want, bytesGot, slices.Equal[[]int]) {
					t.Fatalf("%q text %.100q longest %v got %v and %v want %v", re.String(), raw, longest, got, bytesGot, want)
				}
			}
		}
	})
}
