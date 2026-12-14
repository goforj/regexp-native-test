// Package comparisons exercises the parser independently of execution.
package comparisons

import (
	"regexp/syntax"
	"strings"
	"testing"
)

// BenchmarkParse keeps literal runs, isolated atoms and error paths separate.
func BenchmarkParse(b *testing.B) {
	for _, tc := range []struct {
		name, expr string
		invalid    bool
	}{
		{"Escape", `context\.Context`, false},
		{"Rune", "a", false},
		{"Optional", "xy(?i)?", false},
		{"Mixed", "界abc界def", false},
		{"Classes", `[[:alpha:]]+[0-9]*[^x]`, false},
		{"Branches", "aa|bb|cc|dd|ee|ff", false},
		{"MultipleCounts", "start[0-9]{3}mid[A-Z]{1,8}end", false},
		{"Long", strings.Repeat("abc", 1024), false},
		{"Malformed", "abc\xff", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := syntax.Parse(tc.expr, syntax.Perl); (err != nil) != tc.invalid {
					b.Fatalf("unexpected Parse result for %q, err %v", tc.expr, err)
				}
			}
		})
	}
}
