// Package syntax_test measures word counting with a normal function boundary.
package syntax_test

import (
	"regexp/syntax"
	"testing"
)

// countText keeps the timed loop outside the benchmark framework's loop.
//
//go:noinline
func countText(s string) int {
	n := 0
	for _, r := range s {
		if syntax.IsWordChar(r) {
			n++
		}
	}
	return n
}

// BenchmarkDirect uses the same strings as BenchmarkCaller but returns
// the complete count before the next testing.B.Loop call.
func BenchmarkDirect(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"Sentence", "Don't communicate by sharing memory, share memory by communicating."},
		{"Identifier", "a_randomNameWith32AsciiLetters01234_0123456789"},
		{"Lower", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz"},
		{"Symbols", "{}[]\\^$\n-$%&^, .;:=+!<>()\t\n"},
		{"Digits", "1983375259384914559391122122885408366439"},
		{"Mixed", "a_Ж界7w_жé𐐀☀☁é123_ΑΒΓΣΦ⛅"},
		{"Wide", "Σκέψου διαφορετικά. 大家好 こんにちは你們好"},
		{"Malformed", "ab\xff\xe2\x80c中文!"}} {
		b.Run(tc.name, func(b *testing.B) {
			want := countText(tc.text)
			for b.Loop() {
				if countText(tc.text) != want {
					b.Fatal("unstable word count")
				}
			}
		})
	}
}
