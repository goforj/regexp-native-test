package regexp

import (
	"reflect"
	"testing"
)

// FuzzPrefixProbe keeps the literal fixed so mutations reach the verifier
// even when a random expression alone would rarely match the test string.
func FuzzPrefixProbe(f *testing.F) {
	for _, tail := range []string{`.*?X`, `(a|ab)*b`, `(a?)*`, `(a*)*X`, `[^\n]+$`, `\b`, `\B`, `(?i:k|s)`, `(?:\x{FFFD}|Σ)+`, `[A-Z]\z`, `[0-9]{133}`, `(.*Z|.)`} {
		for _, text := range []string{"", "ab", "aaaaX", "aba", "\n", "X", "Kſ", "ΣΣ", "\xff"} {
			f.Add(tail, text, false)
		}
	}
	f.Fuzz(func(t *testing.T, tail, text string, lines bool) {
		if len(tail) > 90 || len(text) > 256 {
			t.Skip()
		}
		expr := "ab(?:" + tail + ")"
		if lines {
			expr = "(?m)^" + expr
		}
		re, err := Compile(expr)
		if err != nil || re.probe == nil {
			t.Skip()
		}
		ref := *re
		ref.probe = nil
		ref.maxBitStateLen = 0
		s := "xab!\nab" + text + "abab\nab" + text
		want := ref.FindAllStringIndex(s, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || re.MatchString(s) != (len(want) > 0) || re.Match([]byte(s)) != (len(want) > 0) {
			t.Fatalf("expr=%q input=%q got %v want %v", expr, s, re.FindAllStringIndex(s, -1), want)
		}
	})
}
