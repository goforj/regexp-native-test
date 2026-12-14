// Command boundary compares the observable matches of greedy and folded
// expressions, including malformed text and intermittent Unicode matches.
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

// patterns covers accepted literal and class combinations and near misses
// that must still use the interpreter.
func patterns() []string {
	var a []string
	for _, first := range []string{"", ".*", ".*.*", ".*?", "(?s:.*)", "(?m)^", "[A-Z]", "[界S]", "(?i:s)", "(?i:k)", "[^x]", "(.*)"} {
		for _, last := range []string{"", "q", "xy", "界", ".*", "[a-z]+", "q$", "(k)", "[^x]*?", "abc.*ef"} {
			a = append(a, first+"x.*"+last)
		}
	}
	for _, first := range []string{"ab", ".ab", "(?:ab)", "(?s:.)ab"} {
		for _, run := range []string{"[a-z]+", "[a-n]*", "[a-cj-p]{2,}", "[0-9b]*", "[0-9]+?", "[A-Z]+", "[^!]+"} {
			for _, tail := range []string{"[A-Z]", "[a-z]", "[A-Zb]", "[a0]", "[d-k]", "(?i:k)", "[αβ]", "[^x]", "[a-fg-k]x", "[1K]?"} {
				a = append(a, first+run+tail)
			}
		}
	}
	return append(a, ".*.*=.*", "[A-Z].*abc[a-z]+", "(?i:s)1[0-9]+[A-Z]{2}", "([a-z])?x(.*)", "[A-Z]x(?:a|ab)+", "[a-q][^u-z]{13}x", "[^0-9]{2}abc", "(?i:k)x")
}

// main hashes captures and iterator spans separately because callers can
// request fewer positions than the compiled expression provides.
func main() {
	rng := rand.New(rand.NewPCG(14, 306))
	texts := []string{"", "x", "xxxx", "x=abc\n", "\xffax\x80q", "xabaGz", "ab1a", "aabcccck", "xabaaaK", "Kx=\nſxq\n\xff", strings.Repeat("x", 250) + "Xabcz\n", "xab" + strings.Repeat("k", 512) + "!xabkZ"}
	parts := []string{"a", "abc", "X", "b", "!", "\n", "1", "0", "ſ", "K", "界", "α", "\xff", "\xe0\x80", "x", "xq", "q", "k", "yz", "Z", "=", "ſ123AA", "xyz", "Xabcz", "xab", "OP"}
	for range 72 {
		var b strings.Builder
		for range 12 + rng.IntN(75) {
			b.WriteString(parts[rng.IntN(len(parts))])
		}
		texts = append(texts, b.String())
	}
	h := sha256.New()
	n := 0
	for _, expr := range patterns() {
		re := regexp.MustCompile(expr)
		for mode := 0; mode < 2; mode++ {
			if mode == 1 {
				re.Longest()
			}
			for _, s := range texts {
				idx := re.FindAllStringIndex(s, -1)
				b := []byte(s)
				if !reflect.DeepEqual(idx, re.FindAllIndex(b, -1)) || (len(idx) > 0) != re.MatchString(s) || (len(idx) > 0) != re.Match(b) {
					fmt.Fprintln(os.Stderr, expr, mode, []byte(s))
					os.Exit(1)
				}
				fmt.Fprintln(h, expr, mode, idx, re.FindAllStringSubmatchIndex(s, -1))
				n++
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
}
