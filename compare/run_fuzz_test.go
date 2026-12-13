package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// FuzzPrefixRuns fixes the first class so mutations exercise suffix
// priority, UTF-8 boundaries and the transition back to the NFA.
func FuzzPrefixRuns(f *testing.F) {
	for _, tail := range []string{`+`, `+X`, `+9`, `{2,4}X`, `{150}X`, `+?X`, `+(9|X)`, `.*?Q`, `(?:9?)*`, `\b`, `+Σ`, `[^\n]+$`} {
		for _, s := range []string{"", "1X", "999", "abab", "\n", "Σ", "\xff"} {
			f.Add(tail, s, false)
		}
	}
	f.Fuzz(func(t *testing.T, tail, s string, lines bool) {
		if len(tail) > 72 || len(s) > 256 {
			t.Skip()
		}
		expr := "ab[0-9]" + tail
		if lines {
			expr = "(?m)^" + expr
		}
		re, err := Compile(expr)
		if err != nil {
			t.Skip()
		}
		p, ok := re.plan.(*prefixProbe)
		if !ok || p.count == 0 {
			t.Skip()
		}
		ref := *re
		ref.plan = nil
		ref.maxBitStateLen = 0
		text := "ab!" + strings.Repeat("ab", 33) + "\nab1" + s + "ab" + s + "\nab1239X"
		want := ref.FindAllStringIndex(text, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(text, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(text), -1), want) || re.MatchString(text) != (len(want) > 0) {
			t.Fatalf("expr=%q input=%q got=%v want=%v", expr, text, re.FindAllStringIndex(text, -1), want)
		}
	})
}
