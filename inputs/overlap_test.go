// Package regexp_test compares exact searches over overlapping possible starts.
package regexp_test

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkRepeatedLiteral keeps pattern compilation and input creation outside the timer.
func BenchmarkRepeatedLiteral(b *testing.B) {
	pattern := strings.Repeat("a", 63) + "b"
	text := strings.Repeat("a", (1<<20)-1) + "b"
	re := regexp.MustCompile(pattern)
	b.Run("Regexp", func(b *testing.B) {
		for b.Loop() {
			if !re.MatchString(text) {
				b.Fatal("miss")
			}
		}
	})
	b.Run("Contains", func(b *testing.B) {
		for b.Loop() {
			if !strings.Contains(text, pattern) {
				b.Fatal("miss")
			}
		}
	})
}
