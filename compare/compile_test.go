// Package scan measures standalone compilation on the released toolchain.
package scan

import (
	"regexp"
	"testing"
)

// BenchmarkBuild tracks compilation costs for eligible and ineligible expressions.
func BenchmarkBuild(b *testing.B) {
	for _, tt := range []struct{ name, expr string }{
		{"Eligible", `([a-zA-Z_]+)\.Errorf\(`},
		{"Literal", "needle"},
		{"Other", `(a|ab)+[0-9]*`},
	} {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := regexp.Compile(tt.expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
