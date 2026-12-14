// Package main checks complete match sequences for overlapping run classes.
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
	for _, expr := range []string{"[ab][bc]{0,3}bb", "[ab][bc]{1,2}b", "[ab][ab]{0,4}aaa", "[ab][bc]{1,3}bc", "[ab][bc]{1,3}cb", "[ab][bc]{2,4}bcb", "[ab][bc]{1,4}bbbc", "[ab][bc]{2,4}?bc", "[ac][ab]{2,3}b", "[ab][ac]{1,3}aa", "[ac][bc]{1,4}ba", "[ab][bc]{1,4}bc[cd]+", "[ab][cd]{0,2}cd", "[ab][ab]{1,4}aa", "[ab][ab]{0,4}bb", "[ac][ab]{2,4}ab", "[ab][ab]{0,63}aa", "[ab][ab]{2,64}aaa", "[ab][ab]{5,1000}aab", "[ab][ab]{2,1000}aa", "[a-z][b-z]{0,5}xyz", "[ab][bc]{0,4}\\x00", "[a\\x00][\\x00-b]{0,9}a\\x00"} {
		for _, longest := range []bool{false, true} {
			re := regexp.MustCompile(expr)
			if longest {
				re.Longest()
			}
			check := func(s string) {
				fmt.Fprintln(h, expr, longest, re.FindAllStringIndex(s, -1), re.FindAllIndex([]byte(s), 2), re.MatchString(s), re.ReplaceAllString(s, "<$0>"))
				n++
			}
			if !strings.Contains(expr, "1000") {
				for code := 0; code < 3280; code++ {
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
