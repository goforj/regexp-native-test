// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// TestSkipCapture compares the memoized interpreter with the NFA.
// Nested groups allow the same path to include live and unused slots.
func TestSkipCapture(t *testing.T) {
	for _, expr := range []string{".bc(d|e)*$", "((a)|(.))*?", "(?:((.)?)|a)*?b", "(?s:(.*?))*z", "(?i:([sk])*)", "((?:a|b)*)c", "((a)|())*a", "(()?)*X", "(a|a?)*b", "(?:([xy])|(a))+", "((a?)*)*b", "(?:()|a)*a", "(a|ab)(b*)", "x(()(()))y", "(((a|)*)*?)b", "((a?)*)+?$", "(a*)(b?)(a*)", "(?:x|(a))(b)", "((α)|(界))*x", "(x?)(?:()|((x?)*))*!"} {
		re := MustCompile(expr)
		re.onepass, re.plan = nil, nil
		ref := *re
		ref.maxBitStateLen = 0
		for _, longest := range []bool{false, true} {
			re.longest, ref.longest = longest, longest
			for _, s := range []string{"", "abcddddddeeeededd", "aba", "aab", "xy", "aaax", "α界x", "\xffαb", "x!", "xxb", "b", strings.Repeat("a", 160) + "!"} {
				if len(s) >= re.maxBitStateLen {
					t.Fatalf("no backtracking for %q", expr)
				}
				for _, ncap := range []int{0, 2, 4, re.matchcap} {
					if ncap > re.matchcap {
						continue
					}
					want := ref.find(nil, nil, s, 0, ncap, nil)
					for _, got := range [][]int{re.find(nil, nil, s, 0, ncap, nil), re.find(nil, []byte(s), "", 0, ncap, nil)} {
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("%q longest=%t on %q ncap=%d got %v want %v", expr, longest, s, ncap, got, want)
						}
					}
				}
			}
		}
	}
}
