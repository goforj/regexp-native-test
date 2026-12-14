// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// TestRunTransitions compares all match offsets with an unfiltered NFA,
// including starts inside malformed UTF-8 and a nonempty initial offset.
func TestRunTransitions(t *testing.T) {
	rng := rand.New(rand.NewPCG(3205, 4632))
	const alphabet = "aaaabbb000..z!\x00\x80\xff\xc3\xa9"
	for _, prefix := range []string{"a+", "a+?", "a*", "a*?", "(a?)+", "(a*)+", "(a+)*", "((a+)?)+", "(?:a+?)+", "(?:a*)*"} {
		for _, suffix := range []string{"b", "b+", "[b-z]+", "[0-9]", "[0-9]+", "[\\x00-\\x1f]+", "b+?", "a+", "[0-z]+"} {
			re := MustCompile(prefix + suffix)
			slow := *re
			slow.plan, slow.maxBitStateLen = nil, 0
			for j := 0; j < 80; j++ {
				re.longest, slow.longest = j%2 == 0, j%2 == 0
				data := make([]byte, rng.IntN(280))
				for i := range data {
					data[i] = alphabet[rng.IntN(len(alphabet))]
				}
				if j%4 == 0 {
					data = append([]byte(strings.Repeat("!", 535)), data...)
				}
				offset := rng.IntN(len(data) + 1)
				if j%3 == 0 {
					offset = 0
				}
				text := string(data)
				for _, ncap := range []int{0, 2, re.matchcap} {
					want := slow.find(nil, nil, text, offset, ncap, nil)
					for _, got := range [][]int{re.find(nil, nil, text, offset, ncap, nil), re.find(nil, data, "", offset, ncap, nil)} {
						if !reflect.DeepEqual(got, want) {
							t.Fatalf("%s %q at %d longest %v got %v want %v", re, text, offset, re.longest, got, want)
						}
					}
				}
			}
		}
	}
}

// TestSparseSamples checks every possible differing byte after a partial
// prefix, with both overlapping matches and dense runs of false positives.
func TestSparseSamples(t *testing.T) {
	for size := 2; size <= 32; size++ {
		lit := strings.Repeat("abca", 8)[:size]
		for i := 1; i < size; i++ {
			miss := lit[:i] + "!" + lit[i+1:]
			for _, prefix := range []string{"", strings.Repeat("!", 511), strings.Repeat("-", 512), strings.Repeat("\x80", 4096)} {
				for _, tail := range []string{"", lit[1:], lit, strings.Repeat("c", 8000) + lit, strings.Repeat(miss, 32) + lit} {
					input := prefix + miss + tail
					want := strings.Index(input, lit)
					if indexComplete(input, lit) != want || indexComplete([]byte(input), lit) != want {
						t.Fatalf("literal %q gap %d miss %d want %d", lit, len(prefix), i, want)
					}
				}
			}
		}
	}
}
