package syntax

import (
	"strings"
	"testing"
)

// contextSink keeps zero-width checks observable when the function inlines.
var contextSink int

// BenchmarkBoundaries includes the cost of using the assertion flags.
func BenchmarkBoundaries(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"Sentence", "foo, bar, baz\nsome input text.\n"},
		{"Word", "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"},
		{"Lines", "\n.,$?--\r\n___\n\n\n\n"},
		{"Mixed", "Δ_界Hello, Привет! café 漢字 Ａ😀\n"},
		{"Unicode", "世界は美しい。Привіт світові 山水 林森林"},
		{"Malformed", "\xff\x80x\xc0y\xff\n\x80"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			sum := 0
			for b.Loop() {
				prev := rune(-1)
				for _, r := range tc.text {
					sum += int(EmptyOpContext(prev, r))
					prev = r
				}
				sum += int(EmptyOpContext(prev, -1))
			}
			contextSink = sum
		})
	}
}

// BenchmarkRendering includes printable and escaped characters.
func BenchmarkRendering(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Word", "ordinary"}, {"Escape", `a\.\[\]\$\^`}, {"Digits", `\d+`},
		{"NonASCII", "界Жειάσου"}, {"Class", `[a-zA-Z0-9]+`},
		{"NUL", strings.Repeat(`\x00`, 8)}, {"Nonprint", `\x{10FFFF}`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := Parse(tc.expr, Perl)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				_ = re.String()
			}
		})
	}
}
