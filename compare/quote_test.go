// Package checks measures the cost of escaping metacharacters in strings.
package checks

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkEscape controls the location and density of metacharacters.
func BenchmarkEscape(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"Empty", ""},
		{"Plain", "abcdefghijklmnopqrstuvwxyz"},
		{"All", "\\.+*?()|[]{}^$"},
		{"Single", "*"},
		{"First", "*alpha"},
		{"Last", "alpha?"},
		{"Mixed", "v1.2/a[b]?foo*"},
		{"Unicode", "界.+β\xff?"},
		{"Path", strings.Repeat("src/regexp/", 128) + "test.go"},
		{"Dense", strings.Repeat(".*[ab]?", 128)},
		{"MostlyPlain", "." + strings.Repeat("abcdef", 256)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var got string
			for b.Loop() {
				got = regexp.QuoteMeta(tc.text)
			}
			if len(got) < len(tc.text) {
				b.Fatal("truncated output")
			}
		})
	}
}
