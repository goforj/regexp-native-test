package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// FuzzLiteralList chooses distinct leading bytes and arbitrary suffixes,
// then forces a partial hit and a complete match after malformed input.
func FuzzLiteralList(f *testing.F) {
	for _, s := range []string{"azc", "abc", "yzA", "\xff", "and", "aaax", "a\x00b"} {
		f.Add("abcdefgh", s, byte(0), false)
		f.Add("hello world", s, byte(8), true)
	}
	f.Fuzz(func(t *testing.T, suffix, input string, count byte, longest bool) {
		if len(input) > 256 || len(suffix) > 120 {
			t.Skip()
		}
		n := 9 + int(count)%18
		arms := make([]string, n)
		for i := range arms {
			w := []byte{byte('a' + i), 'b', '0'}
			for j := i; j < len(suffix); j += n {
				w = append(w, suffix[j]&127)
			}
			arms[i] = string(w)
		}
		s := input + arms[0][:2] + "\xff" + strings.Repeat(input+"azc", 2) + arms[n-1]
		for i := range arms {
			arms[i] = QuoteMeta(arms[i])
		}
		re := MustCompile(strings.Join(arms, "|"))
		if _, ok := re.plan.(*literalList); !ok {
			t.Fatalf("missing list for %q", re.String())
		}
		re.longest = longest
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		want := ref.FindAllStringIndex(s, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || re.MatchString(s) != (len(want) > 0) {
			t.Fatalf("%q on %q, want %v", re.String(), s, want)
		}
	})
}
