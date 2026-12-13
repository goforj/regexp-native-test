// Package keyword measures compilation cost and allocations while matching.
package keyword

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// BenchmarkKeyword distinguishes setup cost from searches over reused expressions.
func BenchmarkKeyword(b *testing.B) {
	raw, err := os.ReadFile("keywords.txt")
	if err != nil {
		b.Fatal(err)
	}
	expressions := strings.Split(strings.TrimSpace(string(raw)), "\n")
	extra, err := os.ReadFile("bounds.txt")
	if err != nil {
		b.Fatal(err)
	}
	expressions = append(expressions[:7], strings.Split(strings.TrimSpace(string(extra)), "\n")...)
	for j, name := range []string{"keywords", "literal", "methods", "class7", "class8", "repeat", "folded", "explicit7", "explicit8", "markers", "two", "nested", "ambiguous"} {
		expr := expressions[j]
		b.Run("compile/"+name, func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(expr); err != nil {
					b.Fatal(err)
				}
			}
		})
		re := regexp.MustCompile(expr)
		input := []byte(strings.Repeat("not_a_match xyz. ", 48) + "return GET aaaazaa")
		b.Run("match/"+name, func(b *testing.B) {
			for b.Loop() {
				re.Match(input)
			}
		})
	}
}
