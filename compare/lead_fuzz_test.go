// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// FuzzClassLeads compares both input forms with ordinary execution,
// including independently generated ranges and invalid UTF-8.
func FuzzClassLeads(f *testing.F) {
	for _, s := range []string{"αβ", "\xf0\x80\x80", "東𐀀\xed\xa0\x80", "a\ufffd", strings.Repeat("!", 65) + "γ"} {
		f.Add(s, uint32(0x370), uint32(0x3ff), true)
	}
	f.Fuzz(func(t *testing.T, s string, a, b uint32, repeat bool) {
		if len(s) > 2048 {
			t.Skip()
		}
		a, b = 128+a%0x10ff80, 128+b%0x10ff80
		lo, hi := min(a, b), max(a, b)
		pattern := fmt.Sprintf(`[\x{%x}-\x{%x}]`, lo, hi)
		if repeat {
			pattern += "+"
		}
		re := MustCompile(pattern)
		ref := *re
		ref.plan, ref.maxBitStateLen = nil, 0
		text := strings.Repeat(s, 2) + string(rune(lo)) + strings.Repeat("!", 67) + string(rune(hi)) + s
		for _, longest := range []bool{false, true} {
			re.longest, ref.longest = longest, longest
			want := ref.FindAllStringIndex(text, -1)
			if !reflect.DeepEqual(re.FindAllStringIndex(text, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(text), -1), want) || re.MatchString(text) != (len(want) > 0) || re.Match([]byte(text)) != (len(want) > 0) {
				t.Fatalf("mismatch for %s on %q, longest=%t", pattern, text, longest)
			}
		}
	})
}
