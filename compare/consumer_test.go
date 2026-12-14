// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax_test

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkSearch measures the effect of word classification on matching,
// including searches that read beyond the backtracking engine's limit.
func BenchmarkSearch(b *testing.B) {
	for _, tc := range []struct {
		name, expr, text string
		matches          int
	}{
		{"Lower", `\b[a-z]+\b`, strings.Repeat("abc def ", 32), 64},
		{"Lines", `(?m)^\w+\b`, strings.Repeat("key=1\n_2: v\n", 16), 32},
		{"Inside", `\Babc\B`, strings.Repeat("0abc7 abc ", 16), 16},
		{"Malformed", `\bgo\b`, strings.Repeat("\xffgo\x80 _go go7 ", 16), 16},
		{"Mixed", `\bGo\b`, strings.Repeat("goGo 界Goλ Go7 ", 8), 8},
		{"Miss", `\bfoo\b`, strings.Repeat("food foot football ", 4096), 0},
		{"Control", `a+b+`, "xxaaabbxxaabb", 2},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := regexp.Compile(tc.expr)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				found := 0
				for range re.AllStringIndex(tc.text) {
					found++
				}
				if found != tc.matches {
					b.Fatalf("got %d matches, want %d", found, tc.matches)
				}
			}
		})
	}
}
