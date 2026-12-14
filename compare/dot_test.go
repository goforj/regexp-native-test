// Package checks measures leading wildcards and repetitions after a literal.
package checks

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkWildcard covers failed probes, dense matches and UTF-8 boundaries.
func BenchmarkWildcard(b *testing.B) {
	for _, tc := range []struct {
		name, expr, text string
		want             bool
	}{
		{"Short", ".z", "az", true},
		{"Late", ".z", strings.Repeat("a", 65536) + "z", true},
		{"Absent", ".z", strings.Repeat("a", 65536), false},
		{"Newlines", ".z", strings.Repeat("\nz", 1024), false},
		{"Unicode", ".end", "界end", true},
		{"Invalid", ".end", "\xffend", true},
		{"Overlap", ".aa[0-9]", strings.Repeat("a", 512) + "2", true},
		{"EmptyRun", ".id=([0-9])*$", " id=", true},
		{"LongRun", ".id=([0-9])*$", " id=" + strings.Repeat("1", 4096), true},
		{"NearMiss", ".id=([0-9])*$", " id=" + strings.Repeat("1", 4096) + "!", false},
		{"ManyRuns", ".id=([0-9])*$", strings.Repeat(" id=428 ", 256) + " id=9", true},
		{"Lazy", ".id=([0-9])*?;", " id=492;", true},
		{"Dense", ".ab([0-9])*!", "xab1xab2xab3xab4", false},
		{"Plain", "id=([0-9])*!", "id=123456!", true},
		{"OverlapRun", ".ab[0-9b]+X", "xab!界ab" + strings.Repeat("1", 200) + "X", true},
		{"Restart", ".ab[0-9b]+[XY]", "xab!界ab" + strings.Repeat("1", 200) + "X", true},
		{"Intersect", ".ab[0-9b]+[0X]", "xab!界ab" + strings.Repeat("1", 200) + "X", true},
		{"GiveBack", ".ab[0-9b]+[0X]", "xab!界ab" + strings.Repeat("1", 200) + "0", true},
		{"DotAll", "(?s).z", "\nz", true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := regexp.Compile(tc.expr)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				if re.MatchString(tc.text) != tc.want {
					b.Fatalf("unexpected match for %s", tc.expr)
				}
			}
		})
	}
}
