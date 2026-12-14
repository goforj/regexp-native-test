// Package main fingerprints capture offsets after failed and repeated starts.
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// main checks byte and string paths with and without leftmost-longest matching.
func main() {
	h := sha256.New()
	n := 0
	for _, head := range []string{"", "a", "ab", "é", "界界", "a🌳", "a(?:b)?", "a(?:bc|bd)", "a(?:)b", "(?:a|axy)", "a\\x{fffd}", "a\\x{d800}", strings.Repeat("界", 480)} {
		for _, group := range []string{"(a)", "(a+)", "(a)?", "((a?)*)", "((a|b)+)", "(a|xy)+", "((a*)+)?", "((ab)?)+", "((ab)|(x))*", "(a+?)", "(界*)", "(a|aa)", "((a)?b)*", "((?:a|)*)", "((?:ab|a)+)", "()", "((a)|(b))+", "(?:x|(a))+"} {
			for _, tail := range []string{"", "b", "(?:b|x)", "(b)?$", "(a|y)*z"} {
				expr := head + group + tail
				re, err := regexp.Compile(expr)
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				for _, longest := range []bool{false, true} {
					if longest {
						re.Longest()
					}
					for _, s := range []string{"", "a", "xxa", "aaabb", "aaabxxyb", "\xff\x80aaab", "acbbaaabbdd", "abaabaabab", "abababa", "aaxyb", "bbaabb", "ababaz", "a🌳aaab", "a�ab", "a\xffab", "a界界aaab", "界界界b", "éabab", "aabxyxyz", "abcaabdaab", "xabxz", strings.Repeat("abax", 18) + "ab", head + "aaaaab", head + "aaxz"} {
						x := re.FindAllStringSubmatchIndex(s, -1)
						y := re.FindAllSubmatchIndex([]byte(s), -1)
						fmt.Fprintln(h, x, y, re.FindStringSubmatchIndex(s), re.FindSubmatchIndex([]byte(s)), re.MatchString(s), re.ReplaceAllString(s, "$1/$2"))
						n++
					}
				}
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
}
