// Package main checks the observable results of matching long class runs.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
)

// main records all offsets, including submatch slots, from each API.
func main() {
	rng := rand.New(rand.NewPCG(188725, 992131))
	h := sha256.New()
	total := 0
	check := func(re *regexp.Regexp, text string) {
		data := []byte(text)
		fmt.Fprintln(h, re.MatchString(text), re.FindStringIndex(text), re.FindIndex(data), re.FindStringSubmatchIndex(text), re.FindAllSubmatchIndex(data, -1))
		for m := range re.AllStringIndex(text) {
			fmt.Fprint(h, m)
		}
		fmt.Fprintln(h, re.FindReaderIndex(strings.NewReader(text)))
		total++
	}
	for _, expr := range []string{"a+b+", "a+[0-9]+", "a+[b-z]", "(a?)+b+", "(a+)*[b-z]", "a*?b+"} {
		re, err := regexp.Compile(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, size := range []int{2, 3, 63, 64, 127, 128, 255, 256, 511, 512, 513, 1024, 4096} {
			for _, suffix := range []string{"!a", "aa", "a7", "ab", "!7", "!!"} {
				check(re, strings.Repeat("!", size-2)+suffix)
			}
		}
	}
	classes := []string{"[ab]", "[a-z]", "[0-9]", "[\\x00-\\x1F]", "[[:alnum:]]", "[^!]", "\\pL"}
	words := []string{"aaa", "abc", "xyz", "abcx", "x", "x123", "xy", "xyzabc", "ababX", "123", "NZ", "01!", "!z", "!", "!ab", "!a", "界", "\\x00Z"}
	tokens := []string{"a", "b", "ab", "abc", "x", "xyz", "aax", "0", "!", "!ab", "xy", "123", "界", "Æ", "\x80", "\xff", "\xc3", "\xa9", "\x00", "\n"}
	for j := range 512 {
		c := classes[j%len(classes)]
		var branches []string
		for range 2 + rng.IntN(6) {
			head := c + "+"
			if rng.IntN(5) == 0 {
				head += "?"
			}
			branches = append(branches, head+words[rng.IntN(len(words))])
		}
		expr := strings.Join(branches, "|")
		re, err := regexp.Compile(expr)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, longest := range []bool{false, true} {
			if longest {
				re.Longest()
			}
			for k := range 10 {
				var text strings.Builder
				for range 30 {
					text.WriteString(tokens[rng.IntN(len(tokens))])
				}
				if k == 0 {
					text.WriteString(strings.Repeat("ab", 520))
				}
				text.WriteString("aaabxyzabc!ababa!z00123!zzabcx")
				check(re, text.String())
			}
		}
	}
	fmt.Printf("%d %x\n", total, h.Sum(nil))
}
