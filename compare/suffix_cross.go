// Package main compares the public results of end-anchored expressions across builds.
package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// main includes invalid bytes and end assertions that depend on multiline mode.
func main() {
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for _, prefix := range []string{"a:", "K", "界", `\x{fffd}`, `\x{d800}`, "[α-ω]:", `\n`, "(?i:k):", `\x00`} {
		for _, loop := range []string{"[0-9]", `[^:]`, "(?i:k)", "界", `\x{fffd}`, ".", "(?s:.)", "[ab]"} {
			for _, q := range []string{"*", "*?", "+", "+?"} {
				for _, suffix := range []string{"$", "Z$", `終\z`, "(?m)Z$", `\x{fffd}$`} {
					expr := prefix + loop + q + suffix
					re, err := regexp.Compile(expr)
					if err != nil {
						fmt.Fprintln(os.Stderr, err)
						os.Exit(1)
					}
					for _, longest := range []bool{false, true} {
						if longest {
							re.Longest()
						}
						for _, s := range []string{"", "a:", "a:1", "a:0Z", "a:0123456789012345Z", "a:" + strings.Repeat("1", 17) + "Z", "a:" + strings.Repeat("9", 128), "a:\nZ", "a:1Z\nx", "界界終", "界a終", "KkKZ", "\nKkZ", "k:KkZ", "Κ:α終", "α:kZ", "\x0012Z", "x\x00\xffZ", "\xff\xffZ", "\xff\xff", "�\xffZ", "�Z", "\xf0\x80\x80\x80終", "a:\xed\xa0\x80Z", "a:\xff\x80", "a:12\xff"} {
							fmt.Fprintln(out, expr, longest, re.MatchString(s), re.FindStringIndex(s), re.FindIndex([]byte(s)), re.FindAllStringIndex(s, -1), re.ReplaceAllString(s, "!") == s)
						}
					}
				}
			}
		}
	}
}
