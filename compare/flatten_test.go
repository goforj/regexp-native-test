// Package controls checks flattened concatenations and alternatives.
package controls

import (
	"regexp/syntax"
	"testing"
)

// BenchmarkChildren includes non-capturing groups that disappear from the tree.
func BenchmarkChildren(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Pair", "x.y"},
		{"GroupFirst", "(?:a.b)."},
		{"GroupLast", ".(?:a.b)"},
		{"TwoGroups", "(?:a.b)(?:c.d)"},
		{"FourGroups", "(?:a.b)(?:c.d)(?:e.f)(?:g.h)"},
		{"Flat", "a.b.c.d.e.f.g.h.i"},
		{"Branches", "abc|def|ghi|jkl|mno|pqr|stu|vwx"},
		{"Groups", "(?:abc|def|ghi)|(?:jkl|mno|pqr)"},
		{"Pairs", "(?:a.)b"},
		{"Triples", "(?:a.b)c"},
		{"Four", "(?:a.b.)c"},
		{"PairPlusTwo", "(?:a.)b."},
		{"ThreePairs", "(?:a.)(?:b.)(?:c.)"},
		{"PairPlusFour", "(?:a.)b.c."},
		{"PairPlusSix", "(?:a.)b.c.d."},
		{"TwoPairs", "(?:a.)(?:b.)"},
		{"FirstAlternative", "(?:aa|bb)|cc|dd"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := syntax.Parse(tc.expr, syntax.Perl); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
