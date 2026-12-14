// Package main hashes public capture and replacement results across separately built engines.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
)

// main exercises prefixes ending before captures, Unicode, branches and overlapping retries.
func main() {
	rng := rand.New(rand.NewPCG(31, 7001))
	h := sha256.New()
	n := 0
	for _, prefix := range []string{"a", "aa", "abc", "account:", "GET /v1/", "x界", "界", "a�", "abc\x00", strings.Repeat("x", 48)} {
		for _, tail := range []string{`(a+b+)b`, `(.?)(a*)`, `(abc|a)`, `(a|abc)`, `a(b|ab)`, `(x*)x`, `[0-9]+(ms|s)`, `()b`, `(x)?(a*)`, `[^a]*a`, `((abc)?)`, `(.*)$`, `a+`, `(b?)$`, `.`, `[a-z]*`} {
			for _, mode := range []string{"perl", "longest", "posix"} {
				expr := regexp.QuoteMeta(prefix) + tail
				var re *regexp.Regexp
				var err error
				if mode == "posix" {
					re, err = regexp.CompilePOSIX(expr)
				} else {
					re, err = regexp.Compile(expr)
				}
				if err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				if mode == "longest" {
					re.Longest()
				}
				pool := []string{"", "aaa", "abc", "aabb", "123ms", "xx", "a!", "\x80", "\xff", "界", "\x00", "\n", prefix}
				for i := range 24 {
					var text strings.Builder
					for j := range 6 {
						if i%6 == j {
							text.WriteString(prefix)
						}
						text.WriteString(pool[rng.IntN(len(pool))])
					}
					s := text.String()
					b := []byte(s)
					fmt.Fprintln(h, re.FindAllStringSubmatchIndex(s, -1), re.FindAllSubmatchIndex(b, -1), re.FindStringSubmatchIndex(s), re.FindSubmatchIndex(b))
					fmt.Fprintf(h, "%q %q %q %v\n", re.FindStringSubmatch(s), re.FindSubmatch(b), re.ReplaceAllString(s, "$2-$1-$0"), re.MatchString(s))
					n++
				}
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
}
