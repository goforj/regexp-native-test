// Package main compares class and literal searches using public APIs.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// main hashes complete offsets under both priority rules. The generated
// inputs put invalid UTF-8 before and between overlapping candidates.
func main() {
	h := sha256.New()
	count := 0
	rng := rand.New(rand.NewPCG(72345, 773667))
	exprs := []string{
		"[ab]a", "[ab]aa", "[ab]aba", "[a-z]x", "[a-z]shing", "[a-z]ssss", "[a-z]x{3}",
		"[a界]a", "[a界]abc", "[a界]x", "[^a]a", "[^a]aaa", "[a�]a", "[\x00-\x7f]x", "[a-z]\x00",
		"[a-z]�", "[a-z]a�", "[a-z]界", "[a-z](?i:x)", "[a-z]x?", "[a-z]x*", "[a-z]x+", "[a-z]x$", "[a-z](x)", "([a-z])x",
		"(?i:key|keys|ask|ark|sky|skid|mask|aks|kss|sss|kks|!k!|stu|value|end)",
		"(?i:ſKa|sks|sksz|SsS|stu|sky|kss|ask|mask|ark|end|keys|k12|k1!)",
		"[a-z]abcdefgh", "[a-z]xy", "[a-z]+shing", "[a-z]{1,8}shing", "[a-z]+ing[0-9]+",
	}
	for _, expr := range exprs {
		for _, longest := range []bool{false, true} {
			re := regexp.MustCompile(expr)
			if longest {
				re.Longest()
			}
			check := func(s string) {
				b := []byte(s)
				fmt.Fprintln(h, expr, longest, re.FindAllStringSubmatchIndex(s, -1), re.FindAllIndex(b, 2), re.MatchString(s), re.Match(b), re.ReplaceAllString(s, "<$0>"), re.FindReaderIndex(strings.NewReader(s)))
				count++
			}
			for code := 0; code < 1365; code++ {
				var b strings.Builder
				for i := code; i > 0; i = (i - 1) / 4 {
					b.WriteString([]string{"a", "b", "界", "\xff"}[(i-1)%4])
				}
				check(b.String())
			}
			parts := []string{"a", "x", "aa", "shing", "ashing", "sss", "ſ", "K", "ſKy", "Keyſ", "\x00", "\xff", "\x80", "\xc5", "\xe2\x84", "\xbfx", "\xe7\x95", "\x8c", "界", "�", "aabc", "!k!", "aabcdefgh", "xy", "ing1", "Ł"}
			for i := 0; i < 140; i++ {
				var b strings.Builder
				for j := rng.IntN(42); j > 0; j-- {
					b.WriteString(parts[rng.IntN(len(parts))])
				}
				check(b.String())
			}
			for _, n := range []int{63, 64, 255, 256, 257, 8191, 8192, 8193} {
				check(strings.Repeat(".", n) + "\xe2\x84\xaaeyſKeyſ界a\xffaaaxxxaabcdefghashing")
			}
		}
	}
	fmt.Printf("%d %x\n", count, h.Sum(nil))
}
