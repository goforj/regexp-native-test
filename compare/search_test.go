// Package measurements checks the additional search path against controls.
package measurements

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkClassLiteral consumes the full stream of non-overlapping matches.
func BenchmarkClassLiteral(b *testing.B) {
	for _, tc := range []struct {
		name, expr, text string
		count            int
	}{
		{"Pair", "[a-z]x", "sx", 1},
		{"PairDense", "[a-z]x", strings.Repeat("sx", 65536), 65536},
		{"PairFalse", "[a-z]x", strings.Repeat(".x", 65536), 0},
		{"PairOverlap", "[a-z]x", strings.Repeat("xxx!", 16384), 16384},
		{"PairMiss", "[a-z]x", strings.Repeat(".", 1<<18), 0},
		{"PairLate", "[a-z]x", strings.Repeat(".", 1<<18) + "ax", 1},
		{"PairBytes", "[a-z]x", strings.Repeat("sx", 4096), 4096},
		{"PairUnicode", "[a-z界]x", strings.Repeat("界x", 1024), 1024},
		{"PairInvalid", "[a-z]x", strings.Repeat("\xffx", 32768) + "ax", 1},
		{"Tail", "[a-z]shing", "fishing", 1},
		{"TailDense", "[a-z]shing", strings.Repeat("fishing", 4096), 4096},
		{"TailMiss", "[a-z]shing", strings.Repeat("ashung", 4096), 0},
		{"TailOverlap", "[a-z]ssss", strings.Repeat("ssssss!", 4096), 4096},
		{"TailLate", "[a-z]shing", strings.Repeat(".", 1<<18) + "ashing", 1},
		{"Repeat", "[a-z]" + strings.Repeat("a", 128) + "b", strings.Repeat("a", 16384), 0},
	} {
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name, func(b *testing.B) {
			matches := re.AllStringIndex(tc.text)
			if tc.name == "PairBytes" {
				matches = re.AllIndex([]byte(tc.text))
			}
			for b.Loop() {
				n := 0
				for m := range matches {
					n++
					if m[1] <= m[0] {
						b.Fatal(m)
					}
				}
				if n != tc.count {
					b.Fatalf("got %d, want %d", n, tc.count)
				}
			}
		})
	}
}
