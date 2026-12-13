package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// FuzzLiteralDensity targets both short probes and bounded block transitions.
func FuzzLiteralDensity(f *testing.F) {
	for _, lit := range []string{"a", "abc", "aaab", "aba", "x\xff", "界語", strings.Repeat("x", 33)} {
		f.Add(lit, "abd", uint8(0))
		f.Add(lit, "abc", uint8(63))
	}
	f.Fuzz(func(t *testing.T, lit, text string, gap uint8) {
		if len(text) > 256 || len(lit) > 128 {
			t.Skip()
		}
		s := strings.Repeat(text+strings.Repeat("!", int(gap)), 17)
		for _, input := range []string{s, s + lit} {
			want := strings.Index(input, lit)
			if indexLiteral(input, lit) != want || indexLiteral([]byte(input), lit) != want {
				t.Fatalf("%q gap=%d unit=%q, want %d", lit, gap, text, want)
			}
		}
	})
}

// FuzzFactoredPrefix compares the bounded probe with the unfiltered NFA
// when branches have different lengths, priority or nullable suffixes.
func FuzzFactoredPrefix(f *testing.F) {
	for _, tail := range []string{"", "a", ".*z", "(a?)*", "(?:b|bc)", "a*?", "a$", "(?i:K)"} {
		f.Add(tail, "xaxbc", true)
		f.Add(tail, "xaxbc\xff", false)
	}
	f.Fuzz(func(t *testing.T, tail, input string, reverse bool) {
		if len(tail) > 60 || len(input) > 192 {
			t.Skip()
		}
		a, b := "a(?:"+tail+")", "bc"
		if reverse {
			a, b = b, a
		}
		re, err := Compile("x(?:" + a + "|" + b + ")")
		if err != nil {
			t.Skip()
		}
		if p, ok := re.plan.(*prefixProbe); !ok || len(p.literal) != 1 {
			t.Skip()
		}
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		s := "xa" + input + strings.Repeat("x", 80) + "xbc"
		want := ref.FindAllStringIndex(s, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) {
			t.Fatalf("%s on %q, want %v", re, s, want)
		}
	})
}
