// Package measurements checks the fixed cost on ineligible inputs.
package measurements

import (
	"regexp"
	"testing"
	"unsafe"
)

// BenchmarkBuild separates the cost of compilation from matching.
func BenchmarkBuild(b *testing.B) {
	for _, tc := range []struct{ name, expr, text string }{
		{"Pair", "[a-z]x", "sx"},
		{"Tail", "[a-z]shing", "fishing"},
		{"Address", `[A-Za-z0-9_.+-]+@[A-Za-z0-9_.-]+\.[A-Za-z0-9_.-]+`, "me@host.net"},
		{"Simple", `[a-z]+:[a-z]+`, "aa:bb"},
		{"Literal", "needle", "needle"},
		{"Anchored", `^ab+$`, "abbb"},
		{"Class", `[0-9]+`, "123"},
		{"Capture", `a(a+b+)b`, "acbbaaabbdd"},
		{"Alternative", `a(b|bc)d`, "abcd"},
		{"Ineligible", `[ab]+:[cd]+x[cd]+`, "a:cxd"},
	} {
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name+"/Compile", func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(tc.expr); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(unsafe.Sizeof(*re)), "struct-bytes")
		})
		b.Run(tc.name+"/Match", func(b *testing.B) {
			for b.Loop() {
				if !re.MatchString(tc.text) {
					b.Fatal(tc.expr)
				}
			}
		})
	}
}
