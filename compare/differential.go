// Command differential compares public regexp results across builds.
package main

import (
	"crypto/sha256"
	"fmt"
	"log"
	"math/rand/v2"
	"regexp"
	"strings"
)

// main exercises overlap, invalid encodings and optional class loops in both match modes.
func main() {
	random := rand.New(rand.NewPCG(1703, 1309))
	hash := sha256.New()
	alphabet := []string{"a", "b", "0", "1", "X", "!", "界", "\n", "\xff", "\x80", "\x00"}
	count := 0
	for _, head := range []string{"", ".", "(?s:.)", ".()", "(?m)^", "\\b", ".\\B"} {
		for _, literal := range []string{"a", "aa", "aba", "ab", "a(b)", "a\\x00", "aaaab"} {
			for _, body := range []string{"[a-b]", "([ab])", "([ab0-9])", "((0|1))", "[0-9b]", "(?i:k)", "(?:[ab]?)", "([ab]|01)"} {
				for _, tail := range []string{"*", "*$", "*X", "+X", "{2,}!", "*a", "*?X", "+[XY]", "*\\b", "*(?:X|b)?", "*\\z", "{2}X"} {
					expr := head + literal + body + tail
					re, err := regexp.Compile(expr)
					if err != nil {
						log.Fatal(err)
					}
					for _, longest := range []bool{false, true} {
						if longest {
							re.Longest()
						}
						for trial := 0; trial < 12; trial++ {
							var buf strings.Builder
							for range random.IntN(9) {
								buf.WriteString(alphabet[random.IntN(len(alphabet))])
							}
							buf.WriteString(strings.NewReplacer("(", "", ")", "", "\\x00", "\x00").Replace(literal))
							if trial == 0 {
								buf.WriteString(strings.Repeat("ab", 72))
							}
							for range random.IntN(9) {
								buf.WriteString(alphabet[random.IntN(6)])
							}
							buf.WriteString([]string{"", "X", "!", "\nxab", "\xffaba0X", "abab"}[trial%6])
							s := buf.String()
							raw := []byte(s)
							fmt.Fprintf(hash, "%s %q %t %t %t %v %v %v %v %q\n", expr, s, longest, re.Match(raw), re.MatchString(s), re.FindIndex(raw), re.FindStringIndex(s), re.FindAllStringIndex(s, -1), re.FindAllSubmatchIndex(raw, -1), re.ReplaceAllString(s, "<$0,$1>"))
							count++
						}
					}
				}
			}
		}
	}
	fmt.Printf("%d %x\n", count, hash.Sum(nil))
}
