// Package comparisons measures complete scans with word and line assertions.
package comparisons

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkAssertions includes boundary-heavy and assertion-free controls.
func BenchmarkAssertions(b *testing.B) {
	for _, tc := range []struct {
		name, expr, text string
		n                int
	}{
		{"Begin", `^abc`, "abc", 1},
		{"End", `abc$`, "abc", 1},
		{"Anchored", `^ab[cd]$`, "abc", 1},
		{"Lines", `(?m)^ab$`, strings.Repeat("ab\nac\n", 32), 32},
		{"Word", `\b\w+\b`, strings.Repeat("foo abc ! ", 32), 64},
		{"NoWord", `\Babc\B`, strings.Repeat("0abc7 abc ", 16), 16},
		{"Zero", `\b`, strings.Repeat("go! ", 32), 64},
		{"Miss", `\bxyz\b`, strings.Repeat("the quick brown fox jumps over ", 4096), 0},
		{"UTF8", `\bgo\b`, strings.Repeat("界go雪\xffgo! ", 16), 32},
		{"Control", `a+b+`, "acbbaaabbdd", 1},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := regexp.Compile(tc.expr)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				n := 0
				for range re.AllStringIndex(tc.text) {
					n++
				}
				if n != tc.n {
					b.Fatalf("got %d matches, want %d", n, tc.n)
				}
			}
		})
	}
}
