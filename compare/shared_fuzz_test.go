package regexp

import (
	"reflect"
	"testing"
)

// FuzzSharedStarts mixes paths that share a mask bit with a variable
// branch and checks captures against the unfiltered automaton.
func FuzzSharedStarts(f *testing.F) {
	for _, a := range []string{"yzA", "abcd", "(?i:ksk)", "(abc)", "abc.*Z", "xyz$", "xyz|efg", "Σβγ"} {
		for _, s := range []string{"", "yzA", "azc", "abc", "xyz", "KſK", "\xff"} {
			f.Add(a, s, false)
		}
	}
	f.Fuzz(func(t *testing.T, arm, s string, longest bool) {
		if len(arm) > 72 || len(s) > 256 {
			t.Skip()
		}
		re, err := Compile("abc|def|ghi|jkl|mno|pqr|stu|vwx|(?:" + arm + ")")
		if err != nil {
			t.Skip()
		}
		p, ok := re.plan.(*startFilter)
		if !ok || p.paths[0][0] != 0 {
			t.Skip()
		}
		re.longest = longest
		ref := *re
		ref.plan = nil
		ref.maxBitStateLen = 0
		text := "azc" + s + "abcdZ\xff" + s + "xyzyzA!.......!.......!.......!.......!.......!.......!.......!.......!"
		want := ref.FindAllStringSubmatchIndex(text, -1)
		if !reflect.DeepEqual(re.FindAllStringSubmatchIndex(text, -1), want) || !reflect.DeepEqual(re.FindAllSubmatchIndex([]byte(text), -1), want) || re.MatchString(text) != (len(want) > 0) {
			t.Fatalf("expr=%q input=%q got=%v want=%v", re.String(), text, re.FindAllStringSubmatchIndex(text, -1), want)
		}
	})
}
