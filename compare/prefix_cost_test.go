// Package costs measures setup separately from matching with a cached program.
package costs

import (
	"regexp"
	"testing"
)

// BenchmarkPrefixCost includes ineligible expressions to expose changes to
// the cost of compiling ordinary patterns and allocating a Regexp.
func BenchmarkPrefixCost(b *testing.B) {
	for _, tc := range []struct{ name, pattern string }{
		{"Loop", "a+b+"},
		{"Same", "a+ab"},
		{"BranchCapture", "(a)(?:β|bc)"},
		{"BranchUnicode", "x(?:βa|γb)"},
		{"Factored", "Sherlock|Street"},
		{"Asset", "GET /assets/index.html"},
		{"Literal", `GET /assets/index\.html`},
		{"Eight", `author|build|cache|debug|error|field|group|header`},
		{"Twelve", `author|build|cache|debug|error|field|group|header|index|join|key|load`},
		{"Seventeen", `author|build|cache|debug|error|field|group|header|index|join|key|load|merge|node|output|parser|query`},
		{"Class", `[a-z]+`},
		{"Line", `(?m)REQ-[0-9]+Z$`},
		{"Query", `id=[0-9]+`},
		{"Count", `ab[0-9]{200}X`},
		{"Boundary", `\bStatus[A-Za-z]+\b`},
		{"Optional", `https?://[^ "<>]+`},
		{"Unicode", `ab\p{Greek}+`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(tc.pattern); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
