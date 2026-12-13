// Package literal compares complete literals and unchanged fallback paths.
package literal

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkLiteralSearch includes byte and string input, indexed results and capture fallback.
func BenchmarkLiteralSearch(b *testing.B) {
	padding := strings.Repeat("x", 2048)
	for _, tc := range []struct {
		name, pattern, text string
		found               bool
	}{
		{"Start", "substring", "substring" + padding, true},
		{"Middle", "substring", padding + "substring" + padding, true},
		{"Miss", "substring", padding, false},
		{"Short", "substring", "a", false},
		{"Unicode", "東京", padding + "東京", true},
		{"Malformed", "猫", "\xff猫", true},
		{"Large", "needle", strings.Repeat("x", 1<<20) + "needle", true},
		{"ByteLiteral", "needle", padding + "needle", true},
		{"ByteClass", "[a-z]", "123abc", true},
		{"ByteUnicode", "猫", "今日は猫", true},
		{"ByteFallback", "猫|犬", "今日は犬", true},
		{"Fold", "(?i)header", "HTTP-Header", true},
		{"Anchored", "^substring$", "substring", true},
		{"Alternation", "cat|dog", "visit the dog", true},
		{"MultiFallback", "子猫|子犬達", "今日は子犬達", true},
		{"Capture", "(sub)(string)", padding + "substring", true},
		{"Index", "(sub)(string)", padding + "substring", true},
		{"Submatch", "(sub)(string)", padding + "substring", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re := regexp.MustCompile(tc.pattern)
			data := []byte(tc.text)
			if re.MatchString(tc.text) != tc.found || re.Match(data) != tc.found {
				b.Fatal(tc.name)
			}
			switch {
			case strings.HasPrefix(tc.name, "Byte"):
				for b.Loop() {
					re.Match(data)
				}
			case tc.name == "Index":
				for b.Loop() {
					re.FindStringIndex(tc.text)
				}
			case tc.name == "Submatch":
				for b.Loop() {
					re.FindStringSubmatchIndex(tc.text)
				}
			default:
				for b.Loop() {
					re.MatchString(tc.text)
				}
			}
		})
	}
}
