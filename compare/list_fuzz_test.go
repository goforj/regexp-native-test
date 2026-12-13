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
		if _, ok := re.plan.(*directList); !ok {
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

// FuzzOrderedList uses shared prefixes and both match orders. The longer
// word may start a new match inside the suffix that the short word skips.
func FuzzOrderedList(f *testing.F) {
	for _, s := range []string{"abc", "def", "abcdef", "abcabc", "!", "\x00", "\xff"} {
		for order := byte(0); order < 4; order++ {
			f.Add(s, s, order)
		}
	}
	f.Fuzz(func(t *testing.T, suffix, input string, order byte) {
		if len(suffix) > 120 || len(input) > 256 {
			t.Skip()
		}
		const rest = "|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd"
		tail := []byte(suffix + "z")
		for i := range tail {
			tail[i] &= 127
		}
		long := "abc" + string(tail)
		a, b := "(abc)", "("+QuoteMeta(long)+")"
		if order&1 != 0 {
			a, b = b, a
		}
		expr := a + "|" + b + rest
		if order&2 != 0 {
			expr = a + rest + "|" + b
		}
		re := MustCompile(expr)
		if _, ok := re.plan.(*literalList); !ok {
			t.Fatalf("missing list for %q", expr)
		}
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		s := input + long[:len(long)-1] + "\xff" + long + input + "abc"
		for _, longest := range []bool{false, true} {
			re.longest, ref.longest = longest, longest
			want := ref.FindAllStringIndex(s, -1)
			if !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllStringSubmatchIndex(s, -1), ref.FindAllStringSubmatchIndex(s, -1)) || re.MatchString(s) != (len(want) > 0) {
				t.Fatalf("%q on %q longest=%t, want %v", expr, s, longest, want)
			}
		}
	})
}

// FuzzFoldedList exercises byte widths in common prefixes and compares
// actual text offsets with the reference engine in both priority modes.
func FuzzFoldedList(f *testing.F) {
	for _, input := range []string{"ſKY", "Keyſ", "ſKK", "\xc5\x80\xff", "!AKſ", "ſTU", "KEys"} {
		f.Add(input, "sK", true)
		f.Add(input, "x", false)
	}
	f.Fuzz(func(t *testing.T, input, tail string, reverse bool) {
		if len(input) > 384 || len(tail) > 64 {
			t.Skip()
		}
		const alpha = "sSkKabcXYZ!09"
		suffix := []byte(tail + "s")
		for i, c := range suffix {
			suffix[i] = alpha[int(c)%len(alpha)]
		}
		a, b := "(sky)", "(sky"+string(suffix)+")"
		if reverse {
			a, b = b, a
		}
		re := MustCompile("(?i:" + a + "|" + b + "|key|mask|ark|aks|kss|!ks|xyz|abc|def|tuv|stu|kks)")
		if _, ok := re.plan.(*foldedList); !ok {
			t.Fatalf("no folded plan for %q", re.String())
		}
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		s := input + "ſKy" + string(suffix) + "\xff" + input + "ſtuKeY"
		for _, longest := range []bool{false, true} {
			re.longest, ref.longest = longest, longest
			want := ref.FindAllStringIndex(s, -1)
			if !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || re.MatchString(s) != (len(want) > 0) {
				t.Fatalf("%q longest=%t on %q, want %v", re.String(), longest, s, want)
			}
		}
	})
}

// FuzzUTF8List forces a common prefix, a competing longer match and
// arbitrary input bytes at both possible match boundaries.
func FuzzUTF8List(f *testing.F) {
	for _, s := range []string{"", "é", "\x80", "👋", "世界", "\xff\xe7\x95", "Kſ"} {
		f.Add(s, s, false)
		f.Add(s, s, true)
	}
	f.Fuzz(func(t *testing.T, word, raw string, longest bool) {
		if len(word) > 64 || len(raw) > 512 {
			t.Skip()
		}
		var b strings.Builder
		b.WriteRune('界')
		for _, r := range word {
			if r != '�' {
				b.WriteRune(r)
			}
		}
		first := b.String()
		second := first + "😃"
		if len(raw)%2 == 1 {
			first, second = second, first
		}
		expr := QuoteMeta(first) + "|" + QuoteMeta(second) + "|éx|abc|def|ghi|jkl|mno|pqr|stu|vx界|界末"
		re := MustCompile(expr)
		if _, ok := re.plan.(*literalList); !ok {
			t.Fatalf("missing UTF-8 list for %q: %T", expr, re.plan)
		}
		re.longest = longest
		ref := *re
		ref.maxBitStateLen, ref.plan = 0, nil
		s := raw + "\xe7\x95" + first + raw + second + "\xfféx界末" + raw
		want := ref.FindAllStringIndex(s, -1)
		if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || re.MatchString(s) != (len(want) > 0) {
			t.Fatalf("%q on %q, longest=%t want %v", expr, s, longest, want)
		}
	})
}
