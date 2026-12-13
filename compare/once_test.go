// Package once compares matching, capture management and reader processing.
package once

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkExecution separates early exits from searches that consume
// the whole input and exercises both sides of the capture buffer limit.
func BenchmarkExecution(b *testing.B) {
	for _, tc := range []struct {
		name, expr, text string
		found            bool
	}{
		{"PrefixHit", `^https://`, "https://example.org", true},
		{"PrefixMiss", `^https://`, "http://example.org", false},
		{"Boundary", `^界\b.$`, "界x", true},
		{"Invalid", `^\x{FFFD}.$`, "\x80x", true},
		{"Unicode", `^\pL+$`, strings.Repeat("Σß界", 256), true},
		{"ASCII", `^[A-Za-z0-9_]+$`, strings.Repeat("abc238_Z", 512), true},
		{"LiteralControl", `example`, "https://example.org", true},
		{"UnanchoredControl", `[a-z]+\d+`, "abc123", true},
	} {
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if re.MatchString(tc.text) != tc.found {
					b.Fatal(tc.name)
				}
			}
		})
	}
	for _, tc := range []struct {
		name, expr, text string
		n                int
	}{
		{"Three", `^(a)(b)(c)$`, "abc", 8},
		{"Four", `^(a)(b)(c)(d)$`, "abcd", 10},
		{"Eight", `^(a)(b)(c)(d)(e)(f)(g)(h)$`, "abcdefgh", 18},
		{"FourMiss", `^(a)(b)(c)(d)$`, "abce", 0},
	} {
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if len(re.FindStringSubmatchIndex(tc.text)) != tc.n {
					b.Fatal(tc.name)
				}
			}
		})
	}
	b.Run("Reader", func(b *testing.B) {
		re := regexp.MustCompile(`^prefix`)
		var r strings.Reader
		for b.Loop() {
			r.Reset("prefix argument")
			if !re.MatchReader(&r) || r.Len() != 7 {
				b.Fatal(r.Len())
			}
		}
	})
}
