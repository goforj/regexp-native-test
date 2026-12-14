// Command matching checks complete results from stock and experimental packages.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"regexp"
	"strings"
)

// texts mixes structured runs and invalid UTF-8 with overlapping literals.
func texts() []string {
	rng := rand.New(rand.NewPCG(412, 182))
	texts := []string{"bccxyz", "cbcbxyz", "xyyxyabcxyzab", "bbbdxyde", "xxxxaaa", "xaba", "bbaba", "abbbxyzabc", "cccbccxyz", "", "0", "x", "界", "aa", "aaaaax", "aababa0aba", "aaaababb", "aabaabaa", "ab界語aa0", "笑語界界a", "KsſKk", "\x00", "a\xff\x80aaba", "\xf0\x9f\x8c\x8d\xe2界", "a\x00a\n", "0!aaxxaba", "0123abc", strings.Repeat("x", 109) + "a" + strings.Repeat("x", 113), strings.Repeat("aba", 48)}
	pieces := []string{"xyz", "bbc", "cb", "0x", "cc", "xyzab", "xyde", "a", "x", "a", "b", "1", "!", "語", "界", "K", "ſ", "å", "🌎", "界a", "aba", "xxxx", "\xff", "\x00", "\xe2", "\xb0", "\n", "\x9a", "\x80\x81", "�", "0aaba"}
	for range 60 {
		var b strings.Builder
		for range rng.IntN(56) {
			b.WriteString(pieces[rng.IntN(len(pieces))])
		}
		texts = append(texts, b.String())
	}
	return texts
}

// patterns includes adjacent classes that overlap and optional parts that
// require the general interpreter to resolve ambiguity.
func patterns() []string {
	classes := []string{`[ab]`, `[^0-9]`, `[a界]`, `[^!]`, `[\x00-\x7f]`, `[界語]`, `[a\x{fffd}]`, `\pL`, `[A-Za-z]`, `[^\x{fffd}]`, `[kKsSKſ]`}
	var out []string
	for i, c := range classes {
		other := classes[(i+3)%len(classes)]
		for _, suffix := range []string{`x`, `aa`, `aba`, `界`, `界a`, `\x00`, `🌎`, `a\x{fffd}`, `\x{d800}`} {
			for _, pre := range []string{c, c + "{0}", c + "{1,2}", c + "{1,4}?", c + "{1,8}", c + "{3,7}", c + "{3,}", c + "{0,4}", c + "{2}", c + "{5}?", c + other + "{4}", other + "{2}" + c + "{3}", c + other + "{2}" + c + other, "\\b" + c + "{2}", "(" + c + "{2})"} {
				out = append(out, pre+suffix)
			}
		}
	}
	for _, head := range []string{"[ab]", "[bc]", "[a-c]", "[abcxyz]", "[b0-9]"} {
		for _, middle := range []string{"[ab]", "[bc]", "[a-z]", "[ax]", "[^b]"} {
			for _, count := range []string{"+", "{0,3}", "{1,3}", "{2,5}?", "{1,}", "{3}"} {
				for _, tail := range []string{"xyz", "aba", "aa", "xy[de]+", "xyz[ab]{1,3}", "0x[abc]"} {
					out = append(out, head+middle+count+tail)
				}
			}
		}
	}
	return out
}

// main hashes ordered spans after checking the two input representations.
func main() {
	sum := sha256.New()
	inputs := texts()
	n := 0
	for _, expr := range patterns() {
		re, err := regexp.Compile(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, longest := range []bool{false, true} {
			if longest {
				re.Longest()
			}
			for _, text := range inputs {
				got := re.FindAllStringIndex(text, -1)
				other := re.FindAllIndex([]byte(text), -1)
				if !reflect.DeepEqual(got, other) || re.MatchString(text) != (len(got) > 0) {
					fmt.Fprintf(os.Stderr, "API mismatch %q on %q at %d\n", expr, text, n)
					os.Exit(1)
				}
				fmt.Fprintln(sum, got)
				n++
			}
		}
	}
	fmt.Printf("%d %x\n", n, sum.Sum(nil))
}
