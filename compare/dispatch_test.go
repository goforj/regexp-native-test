// Package dispatch measures repeated string and byte searches independently.
package dispatch

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkDispatch includes the mutable input path to expose any indirect
// costs of the optimization for strings. Compilation is outside the loop.
func BenchmarkDispatch(b *testing.B) {
	for _, tc := range []struct {
		name, expr, text string
		count            int
	}{
		{"Failure", `.*[^A-Z]|[A-Z]`, strings.Repeat("A", 500), 500},
		{"Captures", `(.*X)|(.)`, strings.Repeat("a", 128), 128},
		{"Literal", `abc`, strings.Repeat("abc ", 512), 512},
		{"Prefix", `ab[c-z]+`, strings.Repeat("abc def ", 512), 512},
		{"Words", `[a-zA-Z]+`, strings.Repeat("one two three ", 512), 1536},
		{"Short", `[a-z]+`, "a b c", 3},
		{"Miss", `[a-z]+[0-9]`, strings.Repeat("a", 4096), 0},
		{"First", `[A-Z]`, "X" + strings.Repeat("a", 2048), 1},
		{"Empty", `\b`, "ab cd ", 4},
	} {
		re := regexp.MustCompile(tc.expr)
		raw := []byte(tc.text)
		b.Run(tc.name+"/String", func(b *testing.B) {
			for b.Loop() {
				if n := len(re.FindAllStringIndex(tc.text, -1)); n != tc.count {
					b.Fatalf("got %d matches", n)
				}
			}
		})
		b.Run(tc.name+"/Bytes", func(b *testing.B) {
			for b.Loop() {
				if n := len(re.FindAllIndex(raw, -1)); n != tc.count {
					b.Fatalf("got %d matches", n)
				}
			}
		})
		b.Run(tc.name+"/Submatch", func(b *testing.B) {
			for b.Loop() {
				if n := len(re.FindAllStringSubmatchIndex(tc.text, -1)); n != tc.count {
					b.Fatalf("got %d matches", n)
				}
			}
		})
	}
}
