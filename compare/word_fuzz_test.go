package regexp

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// FuzzWordMinimum varies the search offset, run length and trailing
// boundary across malformed, ASCII and Unicode input.
func FuzzWordMinimum(f *testing.F) {
	for _, s := range []string{"abc", "a b12 c345", "a000\xffAA7", "\x80a12界_Z1b.1", "ABCdef !ABC", "a\nb\nc", ""} {
		f.Add(s, byte(2), byte(5), byte(2), false)
		f.Add(s, byte(0), byte(12), byte(0), true)
	}
	f.Fuzz(func(t *testing.T, s string, offset, min, more byte, longest bool) {
		if len(s) > 256 {
			t.Skip()
		}
		n := 1 + int(min%24)
		expr := fmt.Sprintf(`\b\w{%d,%d}\b`, n, n+int(more%16))
		if more%2 == 0 {
			expr = fmt.Sprintf(`\b\w{%d,}\b`, n)
		}
		re := MustCompile(expr)
		if a, ok := re.plan.(*atomSearch); !ok || !a.word {
			t.Fatalf("no word plan for %q", expr)
		}
		re.longest = longest
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		text := s + "!" + strings.Repeat(s+" ", 3) + "A" + strings.Repeat("0", n) + " b12 " + s
		pos := int(offset) % (len(text) + 1)
		want := ref.FindAllStringIndex(text, -1)
		at := ref.find(nil, nil, text, pos, 2, nil)
		if !reflect.DeepEqual(re.FindAllStringIndex(text, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(text), -1), want) || re.MatchString(text) != (len(want) > 0) || !reflect.DeepEqual(re.find(nil, []byte(text), "", pos, 2, nil), at) {
			t.Fatalf("%q on %q want %v", expr, text, want)
		}
	})
}
