// Package groups measures boolean matching and searches with live captures.
package groups

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkGroups includes paths with no capture instructions to expose
// changes in the cost of alternation and loop dispatch.
func BenchmarkGroups(b *testing.B) {
	for _, tc := range []struct {
		name, pattern, text string
		match               bool
	}{
		{"Repeated", ".bc(d|e)*$", "abcddddddeeeededd", true},
		{"Plain", ".bc(?:d|e)*$", "abcddddddeeeededd", true},
		{"Byte", "(a)*x", strings.Repeat("a", 128) + "x", true},
		{"Class", "([ab])*x", strings.Repeat("ab", 64) + "x", true},
		{"ClassMiss", "([ab])*x", strings.Repeat("ab", 64) + "!", false},
		{"ClassPlain", "[ab]*x", strings.Repeat("ab", 64) + "x", true},
		{"Dot", "(.)+!", "abcdef世界!", true},
		{"Any", "(?s:(.)+!)", "a\nb\nc!", true},
		{"Nested", "((a?)*)*b", "aaaaaaaaaab", true},
		{"Alternation", "(a|ab)*z", strings.Repeat("ab", 16) + "z", true},
		{"NoCapture", "(?:xyz|yz|x)*t", "xyzxyzxyzt", true},
		{"Priority", "(?:(a)?|ab)*z", "ababaz", true},
		{"Empty", "(?:()|a)*b", "aaaaaaaab", true},
		{"Unicode", "(?i:([ks])*)!", "KſKſ!", true},
	} {
		re := regexp.MustCompile(tc.pattern)
		raw := []byte(tc.text)
		b.Run(tc.name+"/Match", func(b *testing.B) {
			for b.Loop() {
				if re.Match(raw) != tc.match {
					b.Fatal("wrong result")
				}
			}
		})
		b.Run(tc.name+"/Capture", func(b *testing.B) {
			for b.Loop() {
				if (re.FindStringSubmatchIndex(tc.text) != nil) != tc.match {
					b.Fatal("wrong result")
				}
			}
		})
	}
}
