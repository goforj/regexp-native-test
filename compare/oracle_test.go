// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"bytes"
	"math/rand/v2"
	"reflect"
	"regexp/syntax"
	"slices"
	"strings"
	"testing"
)

// TestClassOracle exercises both the optimized and ordinary NFA on identical programs.
func TestClassOracle(t *testing.T) {
	rng := rand.New(rand.NewPCG(78346, 197017))
	prefixes := []string{`[ab]+@`, `([a-zA-Z]+?)(@)`, `((\w+)@)`, `([0-9]+):`, `[a-zA-Z0-9_]+\x00`, `[a-b]+\.\.`, `[\x00-\x7e]+\x7f`, `(?i:[ab]+)@`, `[a-z.]+\n`, `[ab]+(@)`, `([a-z]+)@([0-9]+):`, `[a-z]+\x01`}
	suffixes := []string{"", `(a|ab)`, `(ab|a)?`, `(.*?)(\b|$)`, `\B`, `(?:界|\x{FFFD})`, `(?m:$)`, `((x)?)*`, `[^@]+@([a-z]+)`, `.*Z`, `(a*)*($|b)`, `([ab]+@)*`}
	tokens := []string{"a", "b", "@", "abc", "12", "..", "\x80", "\xff", "\x00", "\x7f", "\x01", "x", "!", " ", "ab@", "ba@ab", "hi@123:", "界", "😊", "\n", "abc\n", "abc\x00", "aa..", "12:", "@@@", "a@Z", "a@a@", "a@界"}
	programs, cases := 0, 0
	for _, pre := range prefixes {
		for _, tail := range suffixes {
			for mode := 0; mode < 3; mode++ {
				expr := pre + tail
				re := MustCompile(expr)
				if mode == 1 {
					re.Longest()
				}
				if mode == 2 {
					var err error
					re, err = CompilePOSIX(expr)
					if err != nil {
						continue
					}
				}
				// POSIX parses +? as an optional repetition and allows an empty run.
				if mode == 2 && strings.Contains(pre, "+?") {
					if class, _ := initialClass(re.prog); class != nil {
						t.Fatalf("optional run optimized %q", expr)
					}
					continue
				}
				if class, _ := initialClass(re.prog); class == nil {
					t.Fatalf("pattern missed %q mode %d", expr, mode)
				}
				programs++
				re.maxBitStateLen = 0
				off := withoutClass(re)
				for j := 0; j < 256; j++ {
					var text strings.Builder
					text.WriteByte(byte(j))
					for n := rng.IntN(20); n > 0; n-- {
						if rng.IntN(6) == 0 {
							text.WriteByte(byte(rng.Uint32()))
						} else {
							text.WriteString(tokens[rng.IntN(len(tokens))])
						}
					}
					s := text.String()
					b := []byte(s)
					start := rng.IntN(len(s) + 1)
					want := off.FindAllStringSubmatchIndex(s, -1)
					if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), off.FindAllStringIndex(s, -1)) ||
						!reflect.DeepEqual(re.FindAllIndex(b, -1), off.FindAllIndex(b, -1)) ||
						!reflect.DeepEqual(re.FindAllStringSubmatchIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllSubmatchIndex(b, -1), want) ||
						re.MatchString(s) != (want != nil) || re.Match(b) != (want != nil) ||
						!slices.Equal(re.find(nil, b, "", start, re.matchcap, nil), off.find(nil, b, "", start, off.matchcap, nil)) ||
						re.ReplaceAllString(s, "<$1:$2>") != off.ReplaceAllString(s, "<$1:$2>") {
						t.Fatalf("mismatch on %q mode %d text %q start %d", expr, mode, s, start)
					}
					if j%16 == 0 {
						a, c := bytes.NewReader(b), bytes.NewReader(b)
						if !slices.Equal(re.FindReaderSubmatchIndex(a), off.FindReaderSubmatchIndex(c)) || a.Len() != c.Len() {
							t.Fatal("reader mismatch", expr, mode, j)
						}
					}
					cases++
				}
			}
		}
	}
	t.Logf("%d programs and modes, %d comparisons", programs, cases)
}

// withoutClass adds a no-op before the pattern to force ordinary NFA matching.
func withoutClass(re *Regexp) *Regexp {
	off := *re
	off.plan = nil
	off.window = byteWindow{}
	prog := *re.prog
	prog.Inst = append(prog.Inst[:len(prog.Inst):len(prog.Inst)], syntax.Inst{Op: syntax.InstNop, Out: uint32(prog.Start)})
	prog.Start = len(prog.Inst) - 1
	off.prog = &prog
	return &off
}
