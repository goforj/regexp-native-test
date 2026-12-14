// Package main compares complete public outputs for competing class repetitions.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
)

// main checks priority, caller-owned byte slices and reader positions on
// ordinary and malformed text with the same seed in each executable.
func main() {
	gen := rand.New(rand.NewPCG(61191, 33003))
	h := sha256.New()
	alphabet := []string{"a", "b", "b", "a", "a", "x", "!", "abc", "abba", "aaaaa", "baa", "123", "123ms", "A", "B", "Z", "?", "\xff", "\x80", "\x00", "界"}
	suffix := []string{"a", "ab", "abc", "aaa", "aba", "baa", "bbb", "abcx", "aaax", "aaxy", "xyz", "00", "01", "ms", "s", "A", "B", "bA", "x!", "界", "a.b", "(a)", "[ab]", "ba$"}
	inputs := 0
	for i := range 512 {
		var parts []string
		head := []string{"[ab]+", "[a-z]+", "[0-9]+", "[AB]+", "[a-x]+"}[i%5]
		for j := range 2 + gen.IntN(3) {
			lead := head
			if i%9 == 0 && j == 0 {
				lead = "[ac]+"
			}
			if i%7 == 0 {
				lead = head[:len(head)-1] + "{1,}"
			}
			if i%11 == 0 {
				lead = head[:len(head)-1] + "*"
			}
			parts = append(parts, lead+suffix[gen.IntN(len(suffix))])
		}
		expr := strings.Join(parts, "|")
		for mode := range 3 {
			compile := regexp.Compile
			if mode == 2 {
				compile = regexp.CompilePOSIX
			}
			re, err := compile(expr)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			if mode == 1 {
				re.Longest()
			}
			a, b := re.LiteralPrefix()
			fmt.Fprintln(h, expr, a, b, re.NumSubexp(), re.SubexpNames())
			for k := range 16 {
				var sb strings.Builder
				if k == 0 {
					sb.WriteString(strings.Repeat("ab", 440))
				}
				for range 32 {
					sb.WriteString(alphabet[gen.IntN(len(alphabet))])
				}
				s := sb.String()
				buf := []byte("!" + s)
				data := buf[1:len(buf):len(buf)]
				rr := strings.NewReader(s)
				fmt.Fprintln(h, re.FindAllStringIndex(s, -1), re.FindAllSubmatchIndex(data, -1), re.FindStringSubmatchIndex(s), re.FindReaderIndex(rr), rr.Len(), re.Match(data), re.MatchString(s))
				fmt.Fprintf(h, "%q %q %q\n", re.ReplaceAllString(s, "X$0:$1"), re.Split(s, -1), buf)
				for m := range re.AllStringIndex(s) {
					fmt.Fprint(h, m)
				}
				inputs++
			}
		}
	}
	fmt.Printf("%d %x\n", inputs, h.Sum(nil))
}
