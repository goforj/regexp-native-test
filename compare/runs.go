// Package main compares public match results across separate builds.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
)

// main exercises branch priority, captured suffixes and assertion placement
// with long inputs that bypass the small-input backtracker.
func main() {
	rng := rand.New(rand.NewPCG(12131, 9119))
	roots := []string{"[ab]", "[[:alpha:]]", "[^!]", "\\pL", "[a-zA-Z]", "[[:digit:]]", "[\\x00-\\x7f]", "[^0-9]"}
	suffixes := []string{"abc", "xyz", "aaa", "ABC", "olme", "bar", "111", "界Ж好", "(?i:skk)"}
	ends := []string{"", "!", "(?:xyz)?", "(a*)", "(?P<tail>[^!]*)", "$", "\\b", "(?m:$)", "(a+)?", "[a-z]*?", "(?:ab|cd)*"}
	tokens := []string{"a", "b", "ab", "X", "abc", "xyz", "aaa", "olme", "111", "123", "SKK", "ſKk", "界Ж好", "Ж", "\xf0\x9f", "\xff", "\x80", "!", "\n", " "}
	h := sha256.New()
	count := 0
	for j := range 192 {
		c := roots[j%len(roots)]
		x := suffixes[rng.IntN(len(suffixes))]
		y := suffixes[rng.IntN(len(suffixes))]
		expr := c + "+" + x + ends[rng.IntN(len(ends))] + "|" + c + "+" + y + ends[rng.IntN(len(ends))]
		if j%5 == 0 {
			expr += "|" + c + "+XYZ"
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Fprintln(h, expr)
		for _, longest := range []bool{false, true} {
			if longest {
				re.Longest()
			}
			for k := range 14 {
				var b strings.Builder
				if k%3 == 0 {
					b.WriteString(strings.Repeat(tokens[rng.IntN(len(tokens))], 128))
				}
				for range 30 {
					b.WriteString(tokens[rng.IntN(len(tokens))])
				}
				b.WriteString("!aaaabc!aaaxyz!abaaa!AAABC!111111!Жolme!")
				s := b.String()
				data := []byte(s)
				fmt.Fprintln(h, re.MatchString(s), re.FindStringIndex(s), re.FindSubmatchIndex(data), re.FindAllStringSubmatchIndex(s, -1))
				for m := range re.AllStringIndex(s) {
					fmt.Fprint(h, m)
				}
				if k == 0 {
					s = strings.Repeat(tokens[j%len(tokens)], 17000) + s
					fmt.Fprintln(h, re.FindStringIndex(s), re.FindStringSubmatchIndex(s))
				}
				count++
			}
		}
	}
	fmt.Printf("%d %x\n", count, h.Sum(nil))
}
