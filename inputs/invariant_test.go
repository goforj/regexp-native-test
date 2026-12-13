// Package regexp checks the start filter independently of its syntax-tree traversal.
package regexp

import (
	"fmt"
	"regexp/syntax"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestReviewProgram checks every possible leading instruction, even when
// only a subset of its matches could reach the end of the regexp.
func TestReviewProgram(t *testing.T) {
	total, filtered, starts := 0, 0, 0
	folded := make(map[rune]bool)
	check := func(expr string) {
		total++
		re := MustCompile(expr)
		if re.startMask == 0 {
			return
		}
		filtered++
		if re.onepass != nil || re.prefix != "" || re.maxBitStateLen == 0 {
			t.Fatalf("%q has an unreachable filter", expr)
		}
		seen := make([]bool, len(re.prog.Inst))
		stack := []uint32{uint32(re.prog.Start)}
		for len(stack) != 0 {
			pc := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[pc] {
				continue
			}
			seen[pc] = true
			i := &re.prog.Inst[pc]
			switch i.Op {
			case syntax.InstCapture, syntax.InstNop, syntax.InstEmptyWidth:
				stack = append(stack, i.Out)
			case syntax.InstAlt, syntax.InstAltMatch:
				stack = append(stack, i.Out, i.Arg)
			case syntax.InstFail:
			case syntax.InstRune, syntax.InstRune1:
				starts++
				for _, r := range i.Rune {
					if r >= utf8.RuneSelf {
						t.Fatalf("%q reaches %v with a non-ASCII rune", expr, i)
					}
				}
				if len(i.Rune) == 1 && syntax.Flags(i.Arg)&syntax.FoldCase != 0 && !folded[i.Rune[0]] {
					for r := rune(utf8.RuneSelf); r <= utf8.MaxRune; r++ {
						if i.MatchRune(r) {
							t.Fatalf("%q accepts %U at start", expr, r)
						}
					}
					folded[i.Rune[0]] = true
				}
				for r := rune(0); r < utf8.RuneSelf; r++ {
					if i.MatchRune(r) && re.startMask&(1<<(r%32)) == 0 {
						t.Fatalf("%q excludes %U from mask %#x", expr, r, re.startMask)
					}
				}
			default:
				t.Fatalf("%q unexpectedly reaches %v before consuming a rune", expr, i)
			}
		}
	}
	for lo := 0; lo < 128; lo++ {
		check(fmt.Sprintf("(?i)\\x%02xz", lo))
		for hi := lo; hi < 128; hi++ {
			expr := fmt.Sprintf("[\\x%02x-\\x%02x]z", lo, hi)
			check(expr)
			check("(?i)" + expr)
		}
	}
	atoms := []string{"", "a", "(a)", "(?i:t)", "(?i:k)", "(?i:s)", "[a-z]", "[ab]", "[^a]", "é", "K", "界", ".", "^", "$", `\b`, "a?", "a*", "a+", "(?:a?)+", "a{0}", "[ab]{1,3}", "a|bc", "a|", "(a|aa)", "(?i:foo|bar)"}
	for _, a := range atoms {
		for _, b := range atoms {
			for _, form := range []string{"(?:%s)(?:%s)", "(%s)|(%s)", "(?i:(?:%s)+|(?:%s))", "(?:(%s)|(%s)){2,3}?"} {
				check(fmt.Sprintf(form, a, b))
			}
		}
	}
	if filtered == 0 || len(folded) == 0 {
		t.Fatal("filter or fold checks did not execute")
	}
	t.Logf("%d expressions, %d filtered, %d first instructions, %d distinct folded literals", total, filtered, starts, len(folded))
}

// TestReviewNFA compares submatches with the general engine, including
// times when the search resumes in the middle of a larger input.
func TestReviewNFA(t *testing.T) {
	inputs := []string{"", "東京\xffabc", "Kåſ", "ab\xffa\x00b", "a\u0301bcc", "aaabbbccc"}
	alphabet := []byte("aAbBc0!\x00\xff\xc3\xa9")
	for _, a := range alphabet {
		for _, b := range alphabet {
			for _, c := range alphabet {
				inputs = append(inputs, string([]byte{a, b, c}))
			}
		}
	}
	n := 0
	for _, expr := range []string{"(?i)(abc|ba)", "(a|aa)|(bb)", "[ab]+(c)?", "[ac](b|b*)", "([ab])+(a?)", "(ab|a)+|(abc)", "[ab]$", "[0-9]|[a-z]c", "[ab]{1,3}?c?", `[\x00\x1f]a?`, "([ab].*)|c", "(?m)[ab]$", "[ab](?:a?|a)*b", "[a-b](?P<x>.)?"} {
		re := MustCompile(expr)
		if re.startMask == 0 {
			t.Fatal("expected filter", expr)
		}
		for _, longest := range []bool{false, true} {
			re.longest = longest
			nfa := *re
			nfa.maxBitStateLen = 0
			for _, s := range inputs {
				want := nfa.FindAllStringSubmatchIndex(s, -1)
				if !slices.EqualFunc(re.FindAllStringSubmatchIndex(s, -1), want, slices.Equal[[]int]) ||
					!slices.EqualFunc(re.FindAllSubmatchIndex([]byte(s), -1), want, slices.Equal[[]int]) ||
					re.MatchString(s) != (len(want) > 0) || re.Match([]byte(s)) != (len(want) > 0) {
					t.Fatalf("%q on %q longest %v differs from NFA", expr, s, longest)
				}
				n++
			}
		}
	}
	t.Logf("%d comparisons with general engine", n)
}

// TestReviewCutoff checks exact switch points, program size, and stale metadata.
func TestReviewCutoff(t *testing.T) {
	for _, count := range []int{maxBacktrackProg - 4, maxBacktrackProg - 3, maxBacktrackProg - 2} {
		re := MustCompile("[ab]" + strings.Repeat("c", count))
		if len(re.prog.Inst) != count+3 || (re.startMask != 0) != (count+3 <= maxBacktrackProg) {
			t.Fatalf("unexpected cutoff for %d instructions", len(re.prog.Inst))
		}
	}
	re := MustCompilePOSIX("(a|aa)|(bb)")
	if re.startMask == 0 || !slices.Equal(re.FindStringIndex("!aa"), []int{1, 3}) {
		t.Fatal("POSIX priority")
	}
	for _, expr := range []string{"(?i)kz", "[ab]c", "a*", "(?i)http", "^foo$", "[ab]"} {
		if err := re.UnmarshalText([]byte(expr)); err != nil {
			t.Fatal(err)
		}
		fresh := MustCompile(expr)
		if re.startMask != fresh.startMask || re.longest != fresh.longest {
			t.Fatal("stale metadata", expr)
		}
	}
}
