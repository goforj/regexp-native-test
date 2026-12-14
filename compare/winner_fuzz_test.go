package regexp

import (
	"reflect"
	"testing"
)

// FuzzIteratorLongest compares a priority change on a shared iterator
// with independent NFA searches, including failed alternatives.
func FuzzIteratorLongest(f *testing.F) {
	for _, expr := range []string{`(a|aa)(b)?`, `(aa)|(aa)`, `(a*?)(a*)`, `(a?)*(b|)`, `(aa)|(a)`, `(a)|(aa)`, `(.*X)|(aa)|(a)`, `(a?)|(ab)`, `([ab]+)|(a+?)`, `(a){0}|(.)`, `(a+?)|()`, `(a?)*`, `\b|(.)`, `\x{fffd}|(a+)`} {
		for _, s := range []string{"aaaaaa!", "aa", "ababa!", "a\xffa", "\n界界a", ""} {
			f.Add(expr, s, uint8(1))
			f.Add(expr, s, uint8(128))
		}
	}
	f.Fuzz(func(t *testing.T, expr, s string, step uint8) {
		if len(expr) > 96 || len(s) > 256 {
			t.Skip()
		}
		re, err := Compile(expr)
		if err != nil {
			t.Skip()
		}
		ref := *re
		ref.onepass = nil
		ref.maxBitStateLen = 0
		ref.plan = nil
		ref.prefixComplete = false
		at := int(step%12) + 1
		if step >= 128 {
			re.Longest()
			ref.Longest()
		}
		var got, want [][]int
		for span := range re.AllStringSubmatchIndex(s) {
			got = append(got, span)
			if len(got) == at {
				re.Longest()
			}
		}
		for span := range ref.AllSubmatchIndex([]byte(s)) {
			want = append(want, span)
			if len(want) == at {
				ref.Longest()
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%q on %q after %d got %v, want %v", expr, s, at, got, want)
		}
	})
}
