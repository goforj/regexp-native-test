package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// FuzzBranchLoop exercises coincident and distinct exits of a repetition
// before checking both byte offsets and submatches against the NFA.
func FuzzBranchLoop(f *testing.F) {
	for _, seed := range []string{"", "aab", "ab", "xabβ", "\xffa", "aaaab", strings.Repeat("a", 260)} {
		for i := byte(0); i < 8; i++ {
			f.Add(i, seed)
		}
	}
	f.Fuzz(func(t *testing.T, n byte, text string) {
		if len(text) > 512 {
			t.Skip()
		}
		tests := [...]string{"a+b+", "a+ab", "a+?b+", "a+?ab", "a(?:bc|β)", "x(?:βa|γb)", "(a)(?:β|bc)", "a(?:b(.*?)z|c)"}
		re := MustCompile(tests[int(n)%len(tests)])
		if _, ok := re.plan.(prefixBranch); !ok {
			t.Fatalf("missing branch for %s", re)
		}
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		s := "axβ" + text + "aβabcaabxγb"
		want := ref.FindAllStringIndex(s, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || !reflect.DeepEqual(re.FindAllStringSubmatchIndex(s, -1), ref.FindAllStringSubmatchIndex(s, -1)) {
			t.Fatalf("%s on %q, want %v", re, s, want)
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
		if _, ok := re.plan.(prefixBranch); !ok {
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
