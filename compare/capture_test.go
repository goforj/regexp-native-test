package checks

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkCapture compares the default and longest modes with the same inputs.
func BenchmarkCapture(b *testing.B) {
	for _, tc := range []struct{ name, pattern, text string }{
		{"First", "(a|aa)", "aa"},
		{"Empty", "(|a+)", "aaa"},
		{"Many", strings.Repeat("(a)", 24), strings.Repeat("a", 24)},
		{"Absent", "(a+)(b+)(c+)", "aabb/"},
		{"Optional", "(a)?(b)?(c)?(d)?(e)?", "abe"},
	} {
		for _, mode := range []string{"Default", "Longest"} {
			b.Run(tc.name+"/"+mode, func(b *testing.B) {
				re, err := regexp.Compile(tc.pattern)
				if err != nil {
					b.Fatal(err)
				}
				if mode == "Longest" {
					re.Longest()
				}
				for b.Loop() {
					re.FindStringSubmatchIndex(tc.text)
				}
			})
		}
	}
}
