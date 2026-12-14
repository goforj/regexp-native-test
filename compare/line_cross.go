// Package main exercises greedy line searches with byte classes at their ends.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// main compares captures, newlines and trailing runs on valid and malformed text.
func main() {
	rng := rand.New(rand.NewPCG(11, 72))
	h := sha256.New()
	parts := []string{"X", "Yabc", "", "\n", "X\n", "ab", "b", "1", "123", "zz", "abc", "foo", "\x00", "\xff", "\u212a", "ł", "Σ", "\r", "\t", "ababa", "Xabczabc", "Xabc9", "aabaa", "\nfooabc1"}
	n := 0
	for _, prefix := range []string{"[A-Z]", "[ab]", "[a-z]", "foo", "(?m)^foo", ".*foo", "[\\x00-\\x05]", "[\\x00-\\x0f]", "[a界]", "(?i:[A-Z])"} {
		for _, op := range []string{".*", "[^\\n]*", ".*?", "(?s:.*)"} {
			for _, suffix := range []string{"", "a", "abc", "abc[a-z]+", "a[ab]+", "abc[0-9]+", "abc[a-z]+?", "abc[\\x00-\\xff]+", "aba[\\x00-\\x05]+", "foo(abc)+", "b[bc]+", "abc[ab]+x"} {
				for _, longest := range []bool{false, true} {
					re := regexp.MustCompile(prefix + op + suffix)
					if longest {
						re.Longest()
					}
					for j := 0; j < 100; j++ {
						var b strings.Builder
						if j < 3 {
							b.WriteString(strings.Repeat(parts[5+j]+"\nX", 96))
						}
						for k := rng.IntN(40); k > 0; k-- {
							b.WriteString(parts[rng.IntN(len(parts))])
						}
						s := b.String()
						fmt.Fprintln(h, re.String(), longest, re.FindAllStringIndex(s, -1), re.FindAllIndex([]byte(s), 3), re.FindAllStringSubmatchIndex(s, -1), re.MatchString(s), re.ReplaceAllString(s, "<$0>"))
						n++
					}
				}
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
}
