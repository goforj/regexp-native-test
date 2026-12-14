// Package gaps measures construction and reuse separately on matching and missing inputs.
package gaps

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkGaps includes controls that share the same dispatch function.
func BenchmarkGaps(b *testing.B) {
	for _, tc := range []struct{ name, pattern, text string }{
		{"literal", "abc", "abc"},
		{"find", `[a-z]+\d+`, "abc123"},
		{"fold", `(?i:error)`, "error"},
		{"short", `abc.{1,3}xyz`, "abc1xyz"},
		{"bounded", `begin.{2,64}end`, "begin" + strings.Repeat("界", 40) + "end"},
		{"pairs", `begin.{2,64}end|end.{2,64}begin`, "end xyz begin"},
		{"padded", `begin(?:\s*.+\s*){0,5}end`, "begin x\n y end"},
		{"miss", `begin(?:\s*.+\s*){0,5}end`, strings.Repeat("begin x\n", 24)},
		{"ambiguous", `begin(?:\s*.+\s*){0,5}end`, "begin x end y end"},
		{"large", `begin(?:\s*.+\s*){0,5}end`, "begin" + strings.Repeat("x", 8192) + "end"},
	} {
		b.Run(tc.name+"/compile", func(b *testing.B) {
			for b.Loop() {
				regexp.MustCompile(tc.pattern)
			}
		})
		re := regexp.MustCompile(tc.pattern)
		b.Run(tc.name+"/match", func(b *testing.B) {
			for b.Loop() {
				re.MatchString(tc.text)
			}
		})
	}
}
