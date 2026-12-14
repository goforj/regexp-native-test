// Package endings compares the complete match and index APIs for anchored searches.
package endings

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkEnding checks successful matches, absent prefixes and long repeated runs.
func BenchmarkEnding(b *testing.B) {
	const expr = "status:[0-9]+Z$"
	pending := strings.Repeat("pending ", 8192)
	digits := strings.Repeat("1", 65536)
	for _, tc := range []struct{ name, expr, text string }{
		{"Late", expr, pending + "status:123Z"},
		{"FinalMiss", expr, pending + "status:123X"},
		{"NoPrefix", expr, pending + "123Z"},
		{"NoDigits", expr, pending + "status:Z"},
		{"ManyStarts", expr, strings.Repeat("status:123X", 4096) + "status:123Z"},
		{"LongRun", expr, "status:" + digits + "Z"},
		{"LongMiss", expr, digits + "Z"},
		{"FalseDelimiter", expr, "unrelated:" + digits + "Z"},
		{"LongNear", expr, pending + "status:" + strings.Repeat("2", 19) + "Z"},
		{"LongLater", expr, pending + "status:" + digits + "Z"},
		{"Short", expr, "status:123Z"},
		{"ShortMiss", expr, "status:123X"},
		{"EmptyStar", "status:[0-9]*Z$", pending + "status:Z"},
		{"Fold", "key:(?i:k)+!$", pending + "key:KkK!"},
		{"Multibyte", "λ[^λ]+終$", pending + "λ界界終"},
		{"Overlap", "foo[a-z]+Z$", pending + "fooabcZ"},
		{"Unanchored", "status:[0-9]+Z", pending + "status:123Z"},
		{"Fixed", "abcZ$", pending + "abcZ"},
		{"LeadingRun", "[0-9]+Z$", digits + "Z"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := regexp.Compile(tc.expr)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			count := 0
			for b.Loop() {
				for pair := range re.AllStringIndex(tc.text) {
					count += pair[1] - pair[0]
				}
			}
			consumed = count
		})
	}
}

// consumed makes index calculation observable even when matching is inlined.
var consumed int
