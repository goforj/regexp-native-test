// Package main benchmarks construction and searches on sparse and dense inputs.
package main

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkReject separates compilation, early hits, absent suffixes and
// failed candidate checks when many occurrences of a suffix are present.
func BenchmarkReject(b *testing.B) {
	for _, tc := range []struct{ name, expr, hit, near string }{
		{"Bounded", `[A-Za-z]{8,13}`, "alphabet", "abcdefg!"},
		{"Unicode", `\pL{8,13}`, "ШерлокХолмс", "бвгдежз!"},
		{"Anchored", `^\w{8}$`, "alphabet", "aaax"},
		{"Alternatives", `(?i:Sherlock|Watson|Holmes)`, "Holmes", "Watsox"},
		{"LongLiteral", `abcdefghijklmnopqrstuvwxyz01234`, "abcdefghijklmnopqrstuvwxyz01234", "abcd"},
		{"CSV", `(.*?,){13}z`, strings.Repeat("a,", 13) + "z", "a,z\n"},
		{"Log", `[^\n]*ERROR`, "record ERROR", "OR\n"},
		{"Fold", `(?i:error)`, "error", "errox"},
		{"Literal", `abc`, "abc", "abd"},
	} {
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name+"/compile", func(b *testing.B) {
			for b.Loop() {
				regexp.Compile(tc.expr)
			}
		})
		for _, search := range []struct{ mode, text string }{
			{"hit", tc.hit},
			{"tiny", "no"},
			{"absent", strings.Repeat("field,", 4096)},
			{"near", strings.Repeat(tc.near, 4096)},
			{"late", strings.Repeat("field,", 4096) + tc.hit},
		} {
			b.Run(tc.name+"/"+search.mode, func(b *testing.B) {
				for b.Loop() {
					re.MatchString(search.text)
				}
			})
		}
	}
}
