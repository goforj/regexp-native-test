package regexp

import (
	"reflect"
	"testing"
)

// FuzzIteratorState compares repeated searches with and without the visited
// table. Independent byte searches cannot carry results across matches.
func FuzzIteratorState(f *testing.F) {
	for _, expr := range []string{`.*[^A-Z]|[A-Z]`, `(.*X)|(.)`, `a*X|a`, `\b|a`, `((a?)*)?`, `(a)?(b)?`, `(a)|(a+)`, `(a){0}|(b)`, `[a-z]*?b|[a-z]`, `(?i)k+X|s`, `(?:[ab]|ac)*X|.`} {
		for _, s := range []string{"", "aaaaa", "aaaaXaa", "ABC\nDEF", "abcab", "a\xffb", "Kſ"} {
			f.Add(expr, s, false)
		}
	}
	f.Fuzz(func(t *testing.T, expr, s string, longest bool) {
		if len(expr) > 96 || len(s) > 512 {
			t.Skip()
		}
		re, err := Compile(expr)
		if err != nil || re.prefix != "" || len(s) >= re.maxBitStateLen || len(s) < re.minInputLen {
			t.Skip()
		}
		re.longest = longest
		ref := *re
		ref.maxBitStateLen = 0
		got := re.FindAllStringSubmatchIndex(s, -1)
		want := re.FindAllSubmatchIndex([]byte(s), -1)
		if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(got, ref.FindAllStringSubmatchIndex(s, -1)) || !reflect.DeepEqual(re.FindAllStringIndex(s, -1), ref.FindAllStringIndex(s, -1)) {
			t.Fatalf("expr=%q text=%q longest=%t got=%v want=%v", expr, s, longest, got, want)
		}
	})
}
