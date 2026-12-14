// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"bytes"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
)

// TestSeparatorExhaustive enumerates all words through length seven over four symbols.
func TestSeparatorExhaustive(t *testing.T) {
	checks := 0
	for _, expr := range []string{
		`([ab]+)@`, `[ab]+@($|a)`, `([ab]+?)(@)(a|aa)`, `[ab]+@(a*?|a@)`,
		`([ab]+@)+`, `([ab]+@){1,3}`, `(([ab]+)(@)a?)+b`, `[ab]+@(?:a|b@)*a`,
		`([ab]+)@\b`, `[ab]+@\B`, `[ab]+@.*@b`, `([ab]+@.*?)(a+b|b+a)`,
		`[ab]+@((b?)*|a@)`, `[ab]+@(?m:$|^)`, `[ab]+@(a+@|b)`,
	} {
		re := MustCompile(expr)
		if class, _ := initialClass(re.prog); class == nil {
			t.Fatalf("ineligible %s", expr)
		}
		re.maxBitStateLen = 0
		ref := withoutClass(re)
		for _, longest := range []bool{false, true} {
			re.longest, ref.longest = longest, longest
			for j := 1; j < 1<<15; j++ {
				n := j
				var buf [8]byte
				k := 0
				for n >= 4 {
					buf[k] = "ab@\n"[n%4]
					k++
					n /= 4
				}
				if n != 1 {
					continue
				}
				s := string(buf[:k])
				if !slices.Equal(re.FindStringIndex(s), ref.FindStringIndex(s)) ||
					!slices.Equal(re.FindStringSubmatchIndex(s), ref.FindStringSubmatchIndex(s)) ||
					re.MatchString(s) != ref.MatchString(s) {
					t.Fatalf("mismatch %q %q longest=%t", expr, s, longest)
				}
				checks++
			}
		}
	}
	t.Logf("%d exhaustive comparisons", checks)
}

// TestSharedSeparator exercises pooled machines, readers and immutable copies concurrently.
func TestSharedSeparator(t *testing.T) {
	expr := `([ab]+)@(a|aa)`
	re := MustCompile(expr)
	other := re.Copy()
	other.Longest()
	var wg sync.WaitGroup
	for k := range 12 {
		wg.Go(func() {
			chosen := []*Regexp{re, other}[k%2]
			ref := withoutClass(chosen)
			for j := range 32 {
				text := strings.Repeat("!界\xff", 16000+j) + "aa@aa!bb@a"
				a, b := bytes.NewReader([]byte(text)), bytes.NewReader([]byte(text))
				if !reflect.DeepEqual(chosen.FindAllStringSubmatchIndex(text, -1), ref.FindAllStringSubmatchIndex(text, -1)) ||
					!slices.Equal(chosen.FindReaderIndex(a), ref.FindReaderIndex(b)) || a.Len() != b.Len() ||
					!slices.Equal(chosen.FindStringIndex(text), ref.FindStringIndex(text)) {
					t.Errorf("shared mismatch %d %d", k, j)
					return
				}
			}
		})
	}
	wg.Wait()
}
