// Package main hashes match results and every capture offset for a reproducible stock oracle.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// main checks every byte and varied input lengths across the backtracking boundary.
func main() {
	rng := rand.New(rand.NewPCG(14593, 65))
	h := sha256.New()
	count := 0
	for _, expr := range []string{
		"(?i)(TODO|FIXME|XXX)", "(?i)http", "[a-d]c", "[0-9]+(ab)?", "(?i)[a-c]d",
		"(ab|a)+|(abc)", "(?:foo|bar)(.*?)([xy]|$)", "[pq]c", "[ab](d+)?", "([ab])+?b",
		"([ab]{2,4})|xyz", "[a-z][a-z]?z", "[A-Z]|[a-z]w", "(?i)kz", "(?i)ſx",
		"(?i)åz", "a|東京", "a|b?", "\\bfoo", "[^x]*x", "[a�]x", "[[:ascii:]]x", "[\\x00-\\x1f]x",
		"[a-zA-Z]+$", "[]a]c", "^a", "(?:x?)+a", "(?:[ab]z|[ab])+", "(a)?|b", "(?i)https?://",
		"(xyz)|(x(y|))", "(a|aa)*b", "((a?)+)x", "[ab]" + strings.Repeat("c", 510),
	} {
		for mode := 0; mode < 3; mode++ {
			re, err := regexp.Compile(expr)
			if mode == 1 {
				re.Longest()
			}
			if mode == 2 {
				re, err = regexp.CompilePOSIX(expr)
			}
			if err != nil {
				continue
			}
			check := func(s string) {
				b := []byte(s)
				fmt.Fprintln(h, re.MatchString(s), re.Match(b), re.FindStringSubmatchIndex(s), re.FindSubmatchIndex(b))
				if len(b) < 1024 {
					fmt.Fprintln(h, re.FindAllStringSubmatchIndex(s, -1), re.FindAllSubmatchIndex(b, -1), re.ReplaceAllString(s, "<$1>"))
					r := bytes.NewReader(b)
					fmt.Fprintln(h, re.FindReaderSubmatchIndex(r), r.Len())
				}
				count++
			}
			for c := 0; c < 256; c++ {
				check(string([]byte{byte(c)}) + "ac")
				check("界" + string([]byte{byte(c)}) + "\xffxTODOaz")
			}
			for _, s := range []string{"", "\xff", "Kz", "ſx", "a", "aaa", "abc", "xabcaaa", "a\n", "http://x", "東京ab", "FIXME"} {
				check(s)
			}
			for j := 0; j < 256; j++ {
				buf := make([]byte, rng.IntN(100))
				for k := range buf {
					buf[k] = "abcxyT0X\xff\xc0\x80 gFZ\n"[rng.IntN(len("abcxyT0X\xff\xc0\x80 gFZ\n"))]
				}
				check(string(buf))
			}
			for _, n := range []int{512, 4095, 4096, 8191, 8192, 16383, 16384, 32767, 32768, 65535, 65536, 131072} {
				check(strings.Repeat("!", n) + "a\xffbabc")
			}
		}
	}
	fmt.Printf("%d inputs %x\n", count, h.Sum(nil))
}
