package regexp

import (
	"strings"
	"testing"
)

// FuzzFinalRune checks boolean decisions against a reader that cannot skip to the end.
func FuzzFinalRune(f *testing.F) {
	for _, expr := range []string{`(?:a+|b+)+$`, `(?i)(?:k+|s+)+$`, `\pL+$`, `(?:\x{fffd}|.)+\z`, `(?:\x{d800}|a)+$`, `(a+|bc)+$`, `(?:a+|b?)+$`} {
		for _, text := range []string{"", "a", "abba", "Kſ", "a\xff", "b\n", "🍎"} {
			f.Add(expr, text)
		}
	}
	f.Fuzz(func(t *testing.T, expr, text string) {
		if len(expr) > 96 || len(text) > 512 {
			t.Skip()
		}
		re, err := Compile(expr)
		if err != nil || !re.finalRune {
			t.Skip()
		}
		want := re.MatchReader(strings.NewReader(text))
		if re.MatchString(text) != want || re.Match([]byte(text)) != want || (re.FindStringIndex(text) != nil) != want {
			t.Fatalf("expr=%q text=%q reader=%t", expr, text, want)
		}
	})
}
