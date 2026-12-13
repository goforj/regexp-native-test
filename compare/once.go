// Package main compares one-pass results, submatch offsets and observable reads.
package main

import (
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// counter records reads, including attempts at end of input.
type counter struct {
	r     strings.Reader
	calls int
}

// ReadRune includes unsuccessful reads in the digest.
func (c *counter) ReadRune() (rune, int, error) {
	c.calls++
	return c.r.ReadRune()
}

// main checks expressions with optional groups and empty-width assertions
// under both ordinary and longest mode, including a few general controls.
func main() {
	patterns := []string{`^abc`, `^界`, `^abc$`, `^a\b.$`, `^a\B.$`, `^界\b.$`, `^\x{FFFD}.$`, `^\x{D800}x$`, `^a\x{D800}$`, `^.`, `^.$`, `(?s)^.$`, `^.*$`, `(?s)^.*$`, `^[\s\S]*$`, `^$`, `^\b.*$`, `^\B.*$`, `^[a-c]*$`, `^a((b))c$`, `^a(?:(b)|(c))c$`, `^(a)(b)(c)$`, `^(a)(b)(c)(d)$`, `^(a)(b)(c)(d)(e)(f)(g)(h)(i)$`, `^(a)(b)(c)(?:(d)|(e))$`, `^.bc(d|e)*$`, `^a(?:b?|c+)$`, `(?i)^k[ſS]*$`, `^(?P<lead>[a-z]+)-(?P<num>\d+)$`, `^\pL+$`, `^\s*$`, `^\w+\s+\w+$`, `^a(?:bc)+$`, `^(?:a(?:b|c))*$`, `a+b+`, `abc`,
		`^a\x{DFFF}$`, `^ab\x{D800}cd$`, `^\x{D800}\x{DFFF}xy$`, `\x{D800}`, `ab\x{DFFF}cd`, `(\x{D800})x`, `\x{D800}x`, `x\x{DFFF}`, `^\x{D800}x`, `\x{D800}x$`, `\x{FFFD}x`, `^\x{D7FF}x$`, `^\x{E000}x$`}
	parts := []string{"a", "b", "c", "d", "e", "k", "K", "K", "ſ", "\x80", "\xc3", "\xf0\x9f", "\xff", "\xef\xbf\xbd", "\n", " ", "abc", "abcd", "界", "🙂", "\u0300", "\x00", "123", "-"}
	fixed := []string{"", "abc", "abcX", "abc\n", "abcd", "abcde", "abcdefghi", "abcdee", "ac", "acc", "a.", "a界", "界x", "\xffx", "\ufffdx", "kſs", "abc-123", "Hello World", "\x00", "\n", "\x80", "abc🙂界zz", strings.Repeat("abcd", 200), "\ufffd", "a\ufffd", "ab\ufffdcd", "\ufffd\ufffdxy", "\xed\xa0\x80x", "x\ufffd", "\ud7ffx", "\ue000x"}
	for i, expr := range patterns {
		for mode := range 2 {
			re := regexp.MustCompile(expr)
			if mode != 0 {
				re.Longest()
			}
			h := sha256.New()
			prefix, complete := re.LiteralPrefix()
			fmt.Fprintln(h, prefix, complete)
			rng := rand.New(rand.NewPCG(513, uint64(i)))
			for n := range 512 {
				var s string
				if n < len(fixed) {
					s = fixed[n]
				} else {
					var t strings.Builder
					for count := rng.IntN(20); count > 0; count-- {
						t.WriteString(parts[rng.IntN(len(parts))])
					}
					s = t.String()
				}
				b := []byte(s)
				fmt.Fprintln(h, re.MatchString(s), re.Match(b), re.FindIndex(b), re.FindStringIndex(s), re.FindSubmatchIndex(b), re.FindStringSubmatchIndex(s), re.FindAllStringSubmatchIndex(s, 3), re.ReplaceAllString(s, "$1!$2"), re.Split(s, 3))
				for op := range 3 {
					var c counter
					c.r.Reset(s)
					switch op {
					case 0:
						fmt.Fprint(h, re.MatchReader(&c))
					case 1:
						fmt.Fprint(h, re.FindReaderIndex(&c))
					case 2:
						fmt.Fprint(h, re.FindReaderSubmatchIndex(&c))
					}
					fmt.Fprintln(h, c.calls, c.r.Len())
				}
			}
			fmt.Printf("%d %d %x\n", i, mode, h.Sum(nil))
		}
	}
}
