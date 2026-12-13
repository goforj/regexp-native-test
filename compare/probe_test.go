// Package probe checks literal searches on repetitive and ordinary documents.
package probe

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// BenchmarkLiteralProbe compares immediate hits and sparse and dense misses
// using identical byte offsets on all four implementations.
func BenchmarkLiteralProbe(b *testing.B) {
	data, err := os.ReadFile(os.Getenv("BOOK"))
	if err != nil {
		b.Fatal(err)
	}
	book := string(data)
	for _, tc := range []struct{ name, lit, text string }{
		{"early", "abc", "abc"},
		{"tiny", "abc", "no"},
		{"dense", "abc", strings.Repeat("abd", 4096)},
		{"denseLate", "abc", strings.Repeat("abd", 4096) + "abc"},
		{"delayedDense", "abc", strings.Repeat("z", 32) + strings.Repeat("abd", 4096)},
		{"offsetDense", "abc", strings.Repeat("z", 100) + strings.Repeat("abd", 4096) + "abc"},
		{"denseAfterSparse", "abc", "abd" + strings.Repeat("z", 32) + strings.Repeat("abd", 4096)},
		{"sparseAfterDense", "abc", "abdabd" + strings.Repeat("z", 32768)},
		{"sparseAfterDenseLate", "abc", "abdabd" + strings.Repeat("z", 32768) + "abc"},
		{"denseTail", "abc", strings.Repeat("z", 4096) + strings.Repeat("abd", 4096)},
		{"partialEnd", "abc", strings.Repeat("z", 125) + "aad"},
		{"mixed", "abc", strings.Repeat(strings.Repeat("z", 4096)+strings.Repeat("abd", 128), 8)},
		{"shortRare", "abc", "abd" + strings.Repeat("z", 500)},
		{"firstOnly", "abc", "abd" + strings.Repeat("z", 65536)},
		{"bytesAt64", "abc", strings.Repeat("a"+strings.Repeat("z", 63), 512)},
		{"overlap", "aaa", strings.Repeat("aab", 4096)},
		{"periodic", "abc", strings.Repeat("axy12345", 4096)},
		{"sparse", "abc", strings.Repeat("field,", 4096)},
		{"natural", "the", book},
		{"commonMiss", "aqj", book},
		{"frequentMiss", "aei", book},
		{"rareMiss", "zqj", book},
		{"tenCommon", "aeaeaeaeae", book},
		{"tenRare", "ZQZQZQZQZQ", book},
		{"five", "quuxy", book},
		{"long", "Sherlock Holmes", book},
	} {
		re := regexp.MustCompile(tc.lit)
		start := strings.Index(tc.text, tc.lit)
		var want []int
		if start >= 0 {
			want = []int{start, start + len(tc.lit)}
		}
		if !slices.Equal(want, re.FindStringIndex(tc.text)) || !slices.Equal(want, re.FindIndex([]byte(tc.text))) {
			b.Fatalf("%s wrong offset, want %v", tc.name, want)
		}
		raw := []byte(tc.text)
		b.Run(tc.name+"/string", func(b *testing.B) {
			for b.Loop() {
				re.MatchString(tc.text)
			}
		})
		b.Run(tc.name+"/bytes", func(b *testing.B) {
			for b.Loop() {
				re.Match(raw)
			}
		})
	}
}
