// Package repeat_test measures the compiler cost of recognizing a final repeated byte.
package repeat_test

import (
	"regexp"
	"testing"
)

// BenchmarkCompileRepeat includes eligible patterns and ordinary fallbacks.
func BenchmarkCompileRepeat(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Pair", "[a-z]x"},
		{"WidePair", "[a-z界]x"},
		{"PairFold", "(?i:[a-z]x)"},
		{"Short", "[A-Z]x(?:a|ab)+"},
		{"Long", "[a-z]+x(?:a|ab)+"},
		{"Bounded", "[a-c]{1,4}xy(?:a|ab)+"},
		{"Unicode", "[a-z界]+界a+"},
		{"Simple", "[a-z]+xa+"},
		{"Optional", "[a-z]?xa+"},
		{"Class", "[a-z]+ab[a-z]+"},
		{"Literal", "[a-z]shing"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(tc.expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
