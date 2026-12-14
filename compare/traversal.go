// Package main checks long string iterators against separately compiled Go builds.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"regexp"
	"strings"
)

// main records every ordered span, including captures on the shortest prefix.
// Different prefix lengths place the same UTF-8 sequences across window edges.
func main() {
	h := sha256.New()
	rows, count := 0, 0
	var buf [16]byte
	for _, tc := range []struct{ p, unit string }{
		{"[A-Z]x(a|ab)+", "XxaXxab"},
		{"[A-Z]x.*q", "Xxq\nXxaq\n"},
		{"[A-Z]x.*?q", "Xxaq\nXxq\n"},
		{`\b[A-Z]x(?:a|ab)+`, " Xxa Xxab"},
		{`\B[A-Z]x(?:a|ab)+`, "aXxa_Xxab"},
		{`(?m)^[A-Z]x(?:a|ab)+`, "Xxa\nXxab\n"},
		{`[A-Z]x(?:a*\z|a)`, "XxaXxaaa!"},
		{`[A-Z]x(?:a*\b|a)`, "Xxa Xxaaa!"},
		{"[ab]*xy(a|ab)+", "xyaxaaxyaxyab"},
		{"[A-Z]x(界|.)+?", "Xx界XxéXx👋Xx\xff"},
		{"[A-Z界]x(é|.)+?", "界xéXx\x80Xx😃"},
		{"[A-Z]x(?:.*?Z|a)", "XxaZ\nXxa\n"},
		{"[A-Z]x(a*)", "XxXxaaa"},
		{"[A-Z]x(?:a{1,4}b|a)", "XxaXxaaab"},
		{"(?i)[a-z]x(?:s|k)+", "XxsXxKXxſ"},
		{"a+b|a", "aabaaaaab"},
		{"[a-z]+", "abc def "},
		{"(?:.??).*?x", "abxéx\n"},
		{`\b|[a-z]`, "Aaa _ é "},
		{"abc", "abc1abc"},
	} {
		for _, longest := range []bool{false, true} {
			re := regexp.MustCompile(tc.p)
			if longest {
				re.Longest()
			}
			base := strings.Repeat(tc.unit, 50100/len(tc.unit)+1)
			for j, extra := range []string{"", "👋界é", "\xf0\x9f\x80\x80\x80\xff", "Xx" + strings.Repeat("a", 4097) + "!q\n", "Xxq" + strings.Repeat("界", 2111) + "q\n", "Xx" + strings.Repeat("a", 2045) + "👋q", strings.Repeat("!", 4096)} {
				text := base[:len(tc.unit)*(3+j)] + extra + base
				fmt.Fprintln(h, tc.p, longest, j, re.FindAllStringSubmatchIndex(text, 6))
				for m := range re.AllStringIndex(text) {
					binary.LittleEndian.PutUint64(buf[:8], uint64(m[0]))
					binary.LittleEndian.PutUint64(buf[8:], uint64(m[1]))
					h.Write(buf[:])
					count++
				}
				rows++
			}
		}
	}
	fmt.Printf("%d %d %x\n", rows, count, h.Sum(nil))
}
