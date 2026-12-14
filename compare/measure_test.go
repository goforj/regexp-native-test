// Package measure compares the complete public iterator loops.
package measure

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkIterator measures the cost of consuming the yielded results,
// including both live captures and captures removed by simplification.
func BenchmarkIterator(b *testing.B) {
	for _, tc := range []struct{ name, expr, text string }{
		{"Short", `\w{10,}`, "abcdef"},
		{"Exact", `\w{10,}`, "abcdefghij"},
		{"Absent", `[A-Z]x(?:a|ab)+`, strings.Repeat("Xxb", 256)},
		{"Plain", "ab", strings.Repeat("ab ", 256)},
		{"Capture", "(a)b", strings.Repeat("ab ", 256)},
		{"Nested", "((((((a))))))b", strings.Repeat("ab ", 256)},
		{"Removed", "ab(c){0}", strings.Repeat("ab ", 256)},
		{"Trailing", "(a)b(c){0}", strings.Repeat("ab ", 256)},
		{"Empty", "(x){0}", "a界b"},
	} {
		re := regexp.MustCompile(tc.expr)
		raw := []byte(tc.text)
		b.Run(tc.name+"/StringIndex", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for m := range re.AllStringIndex(tc.text) {
					if m[1] < m[0] {
						b.Fatal(m)
					}
				}
			}
		})
		b.Run(tc.name+"/Bytes", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for m := range re.All(raw) {
					if len(m) > len(raw) {
						b.Fatal(m)
					}
				}
			}
		})
		b.Run(tc.name+"/CaptureIndex", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for m := range re.AllStringSubmatchIndex(tc.text) {
					if len(m) != 2*(re.NumSubexp()+1) {
						b.Fatal(m)
					}
				}
			}
		})
		b.Run(tc.name+"/Captures", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for m := range re.AllSubmatch(raw) {
					if len(m) != re.NumSubexp()+1 {
						b.Fatal(m)
					}
				}
			}
		})
	}
}
