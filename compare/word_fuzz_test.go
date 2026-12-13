package regexp

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// FuzzWordMinimum varies both classes so that rejecting a required byte
// cannot silently discard possible starts at the rejected position.
func FuzzWordMinimum(f *testing.F) {
	for _, s := range []string{"abc", "a b12 c345", "a000\xffAA7", "\x80a12界_Z1b.1", "ABCdef !ABC", "a\nb\nc", ""} {
		f.Add(s, byte(3), byte(2), byte(5), byte(2), false)
		f.Add(s, byte(0), byte(0), byte(12), byte(0), true)
	}
	classes := []string{`\w`, `[A-Z_]`, `[0-9]`, `[a-z]`, `[a-zA-Z_]`, `[ab0]`}
	f.Fuzz(func(t *testing.T, s string, first, rest, min, more byte, longest bool) {
		if len(s) > 256 {
			t.Skip()
		}
		n := int(min % 24)
		expr := fmt.Sprintf(`\b%s%s{%d,%d}\b`, classes[int(first)%len(classes)], classes[int(rest)%len(classes)], n, n+int(more%16))
		re := MustCompile(expr)
		if _, ok := re.plan.(*wordSearch); !ok {
			t.Skip()
		}
		re.longest = longest
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		text := s + "!" + strings.Repeat(s+" ", 3) + "A" + strings.Repeat("0", n) + " b12 " + s
		want := ref.FindAllStringIndex(text, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(text, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(text), -1), want) || re.MatchString(text) != (len(want) > 0) {
			t.Fatalf("%q on %q want %v", expr, text, want)
		}
	})
}
