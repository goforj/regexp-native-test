// Command transition compares public string and byte iterators during a mode change.
package main

import (
	"crypto/sha256"
	"fmt"
	"iter"
	"os"
	"regexp"
	"strings"
)

// collect retains every result until iteration finishes, exposing an accidental
// alias between a previously returned slice and reused internal match storage.
func collect[T any](re *regexp.Regexp, seq iter.Seq[T], at int) []T {
	var got []T
	for result := range seq {
		got = append(got, result)
		if len(got) == at {
			re.Longest()
		}
		if len(got) > 200 {
			fmt.Fprintln(os.Stderr, "excessive matches")
			os.Exit(1)
		}
	}
	return got
}

// main checks both orders of each alternative, empty matches, repeated
// transitions, Unicode boundaries and arbitrary non-UTF-8 data.
func main() {
	hash := sha256.New()
	n := 0
	units := []string{"a", "aa", "a*", "a+?", "a{0,2}", "a?", "[ab]+", "(?:a|b)*?", ".", ".*x", "[^X]*", "(a)?(b)?", "(a){0}", `\b`, `\B`, "", `界`, `\x{fffd}`}
	for _, left := range units {
		for _, right := range units {
			expr := "(" + left + ")|(" + right + ")"
			re, err := regexp.Compile(expr)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			for _, s := range []string{"", "!", "aaa", "aaaaaa!", "baaaabaaa!", "x\n!", "a界界界a", "\xff\xffa\xff\xffa!", "b ba ba", strings.Repeat("aa!", 8)} {
				b := []byte(s)
				for at := 0; at <= 4; at++ {
					next := func() *regexp.Regexp {
						copy := re.Copy()
						if at == 0 {
							copy.Longest()
						}
						return copy
					}
					x := next()
					fmt.Fprintf(hash, "%q %q %d %q ", expr, s, at, collect(x, x.AllString(s), at))
					x = next()
					fmt.Fprintf(hash, "%v ", collect(x, x.AllStringIndex(s), at))
					x = next()
					fmt.Fprintf(hash, "%q ", collect(x, x.AllStringSubmatch(s), at))
					x = next()
					fmt.Fprintf(hash, "%v ", collect(x, x.AllStringSubmatchIndex(s), at))
					x = next()
					fmt.Fprintf(hash, "%q ", collect(x, x.All(b), at))
					x = next()
					fmt.Fprintf(hash, "%v ", collect(x, x.AllIndex(b), at))
					x = next()
					fmt.Fprintf(hash, "%q ", collect(x, x.AllSubmatch(b), at))
					x = next()
					fmt.Fprintf(hash, "%v\n", collect(x, x.AllSubmatchIndex(b), at))
					n += 8
				}
			}
		}
	}
	fmt.Printf("%d %x\n", n, hash.Sum(nil))
}
