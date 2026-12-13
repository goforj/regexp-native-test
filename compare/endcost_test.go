// Package endcost measures compile overhead separately from execution.
package endcost

import (
	"regexp"
	"testing"
)

// BenchmarkCompileCost keeps the filter's setup cost visible on small patterns.
func BenchmarkCompileCost(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Nested", `(?:a+|b+)+$`}, {"Class", `(?:[A-Z]+|[0-9]+)+$`}, {"Optional", `(?:a+|b?)+$`},
		{"Plain", `a+b+`}, {"Fold", `(?i)k+$`}, {"Literal", `context\.Context`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(tc.expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
