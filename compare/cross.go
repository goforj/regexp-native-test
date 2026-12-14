// Package main compares public regexp results across independently built engines.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
)

// main hashes indices, captures, replacement text and reader consumption.
// Each longer input crosses the crossover to the ordinary NFA on stock Go.
func main() {
	patterns := []string{
		`.`, `.*`, `(?s:.*)`, `.+`, `.*?`, `[\x00-\xff]`, `\x{FFFD}`, `[\x{FFFD}a]+`, `\p{L}`, `[a-z]*`, `\p{Sm}`, `(a)b`, `(界)`, `(?i:ſ)`, `(?i:K)+`, `\w+`, `[a-z]+(@)(.*)`, `[ab]+::[cd]+(?:x[a-z]*)?`,
		`.{0,2}(abc|xyz)`, `.{2,4}(abx|xyz)`, `([A-Za-z]abc|[ac]xyz)\s`, `(\d+)(?:ab|abc)`, `[ab]+[bc]+Z`, `\b\w+n\b`, `[a-e]{4,7}?`, `\w+\s+abc\s+\w+`, `(?i:sss|ksk|sxy|kKk)`, `[ab]*[ac]{1,6}ababa`, `[^x]*[yz]?abc`, `\w{0,9}xyz(abc)?`, `[\x00-\x7f]{1,4}界`,
		`(?m)^abc|xyz$`, `\B[ab]*ab\B`, `\p{L}+x(.*)`, `\s[a-zA-Z]{0,12}ing\s`, `[a-z]+ing`, `(?i:abc|xyz|kkk|sss)`, `([a-z]+)@([^@]+)@(a|b)`, `[a-z]+::[^:]+[^ ]+(?:#[^ ]*)?`,
	}
	for _, file := range os.Args[1:] {
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		patterns = append(patterns, strings.Split(strings.TrimSpace(string(data)), "\n")...)
	}
	atoms := []string{"a", "x", "xyz", "abc", "aba", "abab", "abc xyz", "a word", "a\tb", "xy", "", "\n", "n", "b", "an ", "\xff", "\xe4\xb8", "\xc5", "\x80", "\x00", "\n\r", "界", "K", "ſ", "ſſſ", "ſKſ", "ſxy", "a@bc.com ", "x://ab?z#b", "ひ", "00.11.22.33", "a::cdef", "abcZ", "@", "::", "ing", "aing", "Holmes", "Watson", "Sherlock", "Huckleberry", "Tom", "ZZZZ", "😄", "a::界界", "(?i)", "\v"}
	for k, expr := range patterns {
		for mode := 0; mode < 3; mode++ {
			var re *regexp.Regexp
			var err error
			if mode == 2 {
				re, err = regexp.CompilePOSIX(expr)
			} else {
				re, err = regexp.Compile(expr)
			}
			if err != nil {
				if mode != 2 {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				continue
			}
			if mode == 1 {
				re.Longest()
			}
			h := sha256.New()
			rng := rand.New(rand.NewPCG(uint64(k), 7936293))
			for i := range 128 {
				var text strings.Builder
				if i%32 == 0 {
					text.WriteString(strings.Repeat("!\xff界_\n", 15000))
				}
				for range rng.IntN(100) {
					text.WriteString(atoms[rng.IntN(len(atoms))])
				}
				s := text.String()
				raw := []byte(s)
				fmt.Fprintln(h, re.Match(raw), re.MatchString(s), re.FindIndex(raw), re.FindStringSubmatchIndex(s), re.FindAllStringIndex(s, 7), re.FindAllSubmatchIndex(raw, 5))
				if i%32 != 0 {
					reader := bytes.NewReader(raw)
					fmt.Fprintln(h, re.FindReaderSubmatchIndex(reader), reader.Len(), re.ReplaceAllString(s, "[$0|$1|$2]"), re.Split(s, 5))
				}
			}
			fmt.Printf("%d %d %x\n", k, mode, h.Sum(nil))
		}
	}
}
