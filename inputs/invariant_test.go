// Package regexp checks literal dispatch against the original matching engines.
package regexp

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestReviewLiteral uses every surrogate escape, including those after a valid prefix.
func TestReviewLiteral(t *testing.T) {
	for r := 0xd800; r <= 0xdfff; r++ {
		for _, pattern := range []string{fmt.Sprintf(`\x{%x}`, r), fmt.Sprintf(`a(\x{%x})b`, r)} {
			re := MustCompile(pattern)
			prefix, complete := re.LiteralPrefix()
			if re.literal || !complete || !strings.ContainsRune(prefix, utf8.RuneError) ||
				re.MatchString(prefix) || re.Match([]byte(prefix)) || re.FindStringIndex(prefix) != nil {
				t.Fatalf("incorrect literal dispatch for %q", pattern)
			}
		}
	}
}

// TestReviewEngines compares empty, repeated and resumed matches with ordinary execution.
func TestReviewEngines(t *testing.T) {
	cases := []struct {
		pattern string
		literal bool
	}{
		{"", true}, {"()", true}, {"(a)(b)", true}, {"abc", true}, {"a{2}", true}, {"(x){0}y", true},
		{"(?i:1)", true}, {"\x00", true}, {"猫", true}, {"é", true}, {"(?:abc|abc)", true},
		{"^a$", false}, {"^a", false}, {"(?m)^a$", false}, {"a$", false}, {"(?i)k", false},
		{"a\ufffd", false}, {"a+", false}, {"(a)?b", false}, {"[ab]", false}, {"a.b", false},
		{strings.Repeat("a", 600), true},
	}
	inputs := []string{"", "a", "ab", "aababaab", "xyy", "\x00", "猫\xff猫", "éé", "\xff", "a\xffb", "a\ufffd", "K", "1", "ba\na", strings.Repeat("x", 1<<17) + "abc猫", strings.Repeat("a", 601)}
	count := 0
	for _, tc := range cases {
		re := MustCompile(tc.pattern)
		if re.literal != tc.literal {
			t.Fatalf("literal(%q) = %v", tc.pattern, re.literal)
		}
		for _, longest := range []bool{false, true} {
			re.longest = longest
			off := *re
			off.literal = false
			for _, s := range inputs {
				b := []byte(s)
				if re.MatchString(s) != off.MatchString(s) || re.Match(b) != off.Match(b) ||
					!slices.EqualFunc(re.FindAllStringIndex(s, 3), off.FindAllStringIndex(s, 3), slices.Equal[[]int]) ||
					!slices.EqualFunc(re.FindAllSubmatchIndex(b, 3), off.FindAllSubmatchIndex(b, 3), slices.Equal[[]int]) ||
					!slices.Equal(re.FindStringSubmatchIndex(s), off.FindStringSubmatchIndex(s)) ||
					!slices.Equal(re.FindIndex(b), off.FindIndex(b)) {
					t.Fatalf("mismatch for %q on %d bytes, longest=%v", tc.pattern, len(s), longest)
				}
				if len(s) < 1024 && (re.ReplaceAllString(s, "<$1>") != off.ReplaceAllString(s, "<$1>") ||
					re.ReplaceAllLiteralString(s, "x") != off.ReplaceAllLiteralString(s, "x")) {
					t.Fatalf("replacement mismatch for %q", tc.pattern)
				}
				a, c := strings.NewReader(s), strings.NewReader(s)
				if !slices.Equal(re.FindReaderIndex(a), off.FindReaderIndex(c)) || a.Len() != c.Len() {
					t.Fatalf("reader mismatch for %q", tc.pattern)
				}
				count++
			}
		}
	}
	t.Logf("%d engine comparisons", count)
}
