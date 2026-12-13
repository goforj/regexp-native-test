package regexp

import (
	"reflect"
	"testing"
)

// FuzzFactoredPrefix compares the optimized scan with the ordinary engine,
// including overlapping starts, invalid UTF-8, and fallback to the NFA.
func FuzzFactoredPrefix(f *testing.F) {
	for _, input := range []string{"", "cowcat", "ccat", "cazcow", "xβa", "x\xffxaaz", "StreetSherlock", "aaaab", "aac"} {
		f.Add(input)
	}
	var patterns []*Regexp
	for _, expr := range []string{`cat|cow`, `c(?:a.*z|ow)`, `x(?:β.|a+z)`, `Sherlock|Street`, `a(?:ab|ac+)`, `(a)(?:β|bc)`, `a(?:a|ba)*`, `a+b+`, `a+?b+`} {
		patterns = append(patterns, MustCompile(expr))
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			return
		}
		for _, re := range patterns {
			ref := *re
			ref.plan, ref.maxBitStateLen = nil, 0
			want := ref.FindAllStringIndex(s, -1)
			if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || re.MatchString(s) != (len(want) > 0) {
				t.Fatalf("expr=%q on %q, want %v", re.String(), s, want)
			}
		}
	})
}
