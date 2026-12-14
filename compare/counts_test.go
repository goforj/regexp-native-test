// Package comparisons checks public compiler behavior on expanded repeats.
package comparisons

import (
	"regexp/syntax"
	"testing"
)

// BenchmarkCounts covers optional and mandatory prefixes and changes
// in branch order after simplification of nested repetitions.
func BenchmarkCounts(b *testing.B) {
	for _, expr := range []string{"x{0,2}", "x{0,8}", "x{0,64}", "x{0,1000}", "界{1,8}", "[a-z]{2,64}?", "x{2,64}", "x{64}", "(?:a(b))?", "(?:a(?:b(?:c(d))??)?)?", "(ab){2,64}"} {
		re, err := syntax.Parse(expr, syntax.Perl)
		if err != nil {
			b.Fatal(err)
		}
		simple := re.Simplify()
		b.Run(expr, func(b *testing.B) {
			for b.Loop() {
				if _, err := syntax.Compile(simple); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
