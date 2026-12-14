// Package comparisons measures callers of the syntax API independently of regexp.Compile.
package comparisons

import (
	"regexp/syntax"
	"testing"
)

// BenchmarkSyntax compares identical public call sequences for both packages.
func BenchmarkSyntax(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Literal", "ordinary_literal_text"},
		{"Fold", "(?i:error)"},
		{"Class", `[a-z]+\d+`},
		{"Count", `a.{2,64}b`},
		{"Nested", `((a|b)*|(x?)+)*`},
	} {
		re, err := syntax.Parse(tc.expr, syntax.Perl)
		if err != nil {
			b.Fatal(err)
		}
		simple := re.Simplify()
		b.Run(tc.name+"/Parse", func(b *testing.B) {
			for b.Loop() {
				if _, err := syntax.Parse(tc.expr, syntax.Perl); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run(tc.name+"/CompileSimplified", func(b *testing.B) {
			for b.Loop() {
				if _, err := syntax.Compile(simple); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
