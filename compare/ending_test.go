// Package operations compares equivalent successful and unsuccessful anchored searches.
package operations

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkEndings separates outright rejections from work that still needs the full engine.
func BenchmarkEndings(b *testing.B) {
	padding := strings.Repeat("row 12345\n", 3276)
	for _, tc := range []struct {
		name, pattern, input string
		want                 bool
	}{
		{"Miss", "[A-Z]+-[0-9]+Z$", padding + "REQ-123N", false},
		{"Hit", "[A-Z]+-[0-9]+Z$", padding + "REQ-123Z", true},
		{"SameEnd", "[A-Z]+-[0-9]+Z$", padding + "REQ-ABCZ", false},
		{"Fold", "(?i)ticket-[a-z]+k$", padding + "Ticket-oK", true},
		{"Lines", "(?m)REQ-[0-9]+Z$", "REQ-123Z\n" + padding, true},
		{"TinyHit", "(foo|bar)[0-9]+z$", "foo123z", true},
		{"TinyMiss", "(foo|bar)[0-9]+z$", "bar123x", false},
		{"TinySameEnd", "(foo|bar)[0-9]+z$", "baz123z", false},
	} {
		re := regexp.MustCompile(tc.pattern)
		data := []byte(tc.input)
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if re.Match(data) != tc.want {
					b.Fatal(tc.name)
				}
			}
		})
	}
}
