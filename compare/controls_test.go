// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"strings"
	"testing"
)

// BenchmarkRunSearch includes absent, dense and late transitions.
func BenchmarkRunSearch(b *testing.B) {
	for _, tc := range []struct{ name, pattern, text string }{
		{"SmallMiss", "a+b+", "acddee"},
		{"SmallHit", "a+b+", "xxaabb"},
		{"MissingLeft", "a+b+", strings.Repeat("b", 1<<18)},
		{"MissingRight", "a+b+", strings.Repeat("a", 1<<18)},
		{"NoPair", "a+b+", strings.Repeat("acbc", 1<<16)},
		{"Late", "a+b+", strings.Repeat("-", 1<<18) + "aaabbb"},
		{"NearRange", "a+[0-9]+", strings.Repeat("abcd", 1<<16) + "aaa345"},
		{"NoRange", "a+[0-9]+", strings.Repeat("-", 1<<18)},
		{"Optional", "a*[0-9]+", strings.Repeat("-", 1<<18) + "700"},
		{"LeftOverlap", "(a+)*[b-z]", strings.Repeat("a", 25)},
		{"Dense", "a+b+", strings.Repeat("aabbbb", 1024)},
		{"Lower", "ab+", "abcdef"},
		{"Untouched", "[a-z]+[0-9]+", "!abcd."},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := Compile(tc.pattern)
			if err != nil {
				b.Fatal(err)
			}
			text := []byte(tc.text)
			b.ReportAllocs()
			for b.Loop() {
				_ = re.FindAll(text, -1)
			}
		})
	}
}
