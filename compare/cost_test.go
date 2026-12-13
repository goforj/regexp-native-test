// Package cost tracks compilation and the work before an immediate match.
package cost

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// expressions loads the same three patterns used for document timing and a few controls.
func expressions(b *testing.B) []string {
	data, err := os.ReadFile("patterns.txt")
	if err != nil {
		b.Fatal(err)
	}
	inputs := strings.Split(strings.TrimSpace(string(data)), "\n")
	return append(inputs, `needle`, `\w+@\w+`, `[A-Z]{5}`, `(a|ab)+[0-9]*`, `[0-9]+::[a-z]+`)
}

// BenchmarkBuild includes unsupported programs to measure the cost of rejecting them.
func BenchmarkBuild(b *testing.B) {
	for i, expr := range expressions(b) {
		b.Run([]string{"Email", "URI", "IP", "Literal", "Single", "Upper", "Other", "Pair"}[i], func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := regexp.Compile(expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkImmediate measures latency before a match at the start of a long document.
func BenchmarkImmediate(b *testing.B) {
	for i, expr := range expressions(b) {
		b.Run([]string{"Email", "URI", "IP", "Literal", "Single", "Upper", "Other", "Pair"}[i], func(b *testing.B) {
			b.ReportAllocs()
			text := []string{"a@b.c ", "x://ab ", "10.20.30.40 ", "needle ", "a@b ", "ABCDE ", "a1 ", "1::a "}[i] + strings.Repeat(" ", 1<<18)
			re := regexp.MustCompile(expr)
			for b.Loop() {
				if !re.MatchString(text) {
					b.Fatal("expected match")
				}
			}
		})
	}
}
