// Package main checks complete match sequences for terminal repetitions.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// main includes short exhaustive inputs, random sparse runs and bounds
// at the machine-word and compiler repetition limits.
func main() {
	h := sha256.New()
	n := 0
	rng := rand.New(rand.NewPCG(89123, 1703))
	for _, expr := range []string{"[ab]a(?:b|ba)+", "[ab]b(?:a|abc)+", "[ab]ab(?:a|abc|ab)+", "[ab]b(?:ab|a)+", "[ab]a(?:a|a$)+", "[ab]a(?:a|aa|a(b))+", "[ab]a(?:b|ba)+?", "[ab]b(?i:a+)", "[ab]a(?:a|ab)+b", "[ab]aa+", "[ab]界a+", "[ab]a\\x00+", "[a-b]+a(?:b|ba)+", "[a-b]+b(?:a|abc)+", "[a-b]+ab(?:a|abc|ab)+", "[a-b]+b(?:ab|a)+", "[a-b]+a(?:a|a$)+", "[a-b]+a(?:a|aa|a(b))+", "[a-b]+a(?:b|ba)+?", "[a-b]+b(?i:a+)", "[a-b]+a(?:a|ab)+b", "[a-b]+aa+", "[a-b]+界a+", "[a-b]+a\\x00+", "[ab]{1,4}a(?:b|ba)+", "[ab]{1,4}b(?:a|abc)+", "[ab]{1,4}ab(?:a|abc|ab)+", "[ab]{1,4}b(?:ab|a)+", "[ab]{1,4}a(?:a|a$)+", "[ab]{1,4}a(?:a|aa|a(b))+", "[ab]{1,4}a(?:b|ba)+?", "[ab]{1,4}b(?i:a+)", "[ab]{1,4}a(?:a|ab)+b", "[ab]{1,4}aa+", "[ab]{1,4}界a+", "[ab]{1,4}a\\x00+", "[ab]{2,}a(?:b|ba)+", "[ab]{2,}b(?:a|abc)+", "[ab]{2,}ab(?:a|abc|ab)+", "[ab]{2,}b(?:ab|a)+", "[ab]{2,}a(?:a|a$)+", "[ab]{2,}a(?:a|aa|a(b))+", "[ab]{2,}a(?:b|ba)+?", "[ab]{2,}b(?i:a+)", "[ab]{2,}a(?:a|ab)+b", "[ab]{2,}aa+", "[ab]{2,}界a+", "[ab]{2,}a\\x00+", "[ab界]+a(?:b|ba)+", "[ab界]+b(?:a|abc)+", "[ab界]+ab(?:a|abc|ab)+", "[ab界]+b(?:ab|a)+", "[ab界]+a(?:a|a$)+", "[ab界]+a(?:a|aa|a(b))+", "[ab界]+a(?:b|ba)+?", "[ab界]+b(?i:a+)", "[ab界]+a(?:a|ab)+b", "[ab界]+aa+", "[ab界]+界a+", "[ab界]+a\\x00+", "[ab]{2,2}a(?:b|ba)+", "[ab]{2,2}b(?:a|abc)+", "[ab]{2,2}ab(?:a|abc|ab)+", "[ab]{2,2}b(?:ab|a)+", "[ab]{2,2}a(?:a|a$)+", "[ab]{2,2}a(?:a|aa|a(b))+", "[ab]{2,2}a(?:b|ba)+?", "[ab]{2,2}b(?i:a+)", "[ab]{2,2}a(?:a|ab)+b", "[ab]{2,2}aa+", "[ab]{2,2}界a+", "[ab]{2,2}a\\x00+"} {
		for _, longest := range []bool{false, true} {
			re := regexp.MustCompile(expr)
			if longest {
				re.Longest()
			}
			check := func(s string) {
				fmt.Fprintln(h, expr, longest, re.FindAllStringIndex(s, -1), re.FindAllIndex([]byte(s), 2), re.FindAllStringSubmatchIndex(s, 2), re.MatchString(s), re.ReplaceAllString(s, "<$0>"))
				n++
			}
			{
				for code := 0; code < 1093; code++ {
					var b strings.Builder
					for k := code; k > 0; k = (k - 1) / 3 {
						b.WriteByte("abc"[(k-1)%3])
					}
					check(b.String())
				}
			}
			for i := 0; i < 120; i++ {
				var b strings.Builder
				parts := []string{"a", "b", "a", "c", "aab", "ba", "abc", "bb", "bc", "c", "\x00", "\xff", "界", "xyz", "abcxyz", "aac", "baa"}
				for j := rng.IntN(55); j > 0; j-- {
					b.WriteString(parts[rng.IntN(len(parts))])
				}
				check(b.String())
			}
			for _, size := range []int{16, 63, 64, 65, 127, 256, 1024, 1050} {
				check(strings.Repeat("x", size) + strings.Repeat("a", size) + "aab" + strings.Repeat("bbc", size/3) + "abcxyz")
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
}
