// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax_test

import (
	"regexp/syntax"
	"testing"
)

// wordCount retains a direct integer result to avoid interface assignment.
var wordCount int

// BenchmarkCaller checks real uses of the predicate without boxing a bool.
func BenchmarkCaller(b *testing.B) {
	for _, tc := range []struct{ name, text string }{
		{"Sentence", "Don't communicate by sharing memory, share memory by communicating."},
		{"Identifier", "a_randomNameWith32AsciiLetters01234_0123456789"},
		{"Lower", "abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz"},
		{"Symbols", "{}[]\\^$\n-$%&^, .;:=+!<>()\t\n"},
		{"Digits", "1983375259384914559391122122885408366439"},
		{"Mixed", "a_Ж界7w_жé𐐀☀☁é123_ΑΒΓΣΦ⛅"},
		{"Wide", "Σκέψου διαφορετικά. 大家好 こんにちは你們好"},
		{"Malformed", "ab\xff\xe2\x80c中文!"}} {
		b.Run(tc.name, func(b *testing.B) {
			count := 0
			for b.Loop() {
				for _, r := range tc.text {
					if syntax.IsWordChar(r) {
						count++
					}
				}
			}
			wordCount = count
		})
	}
}
