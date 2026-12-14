// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syntax

import "testing"

// TestWordDomain checks all Unicode code points and both ends of the
// signed rune range, including non-ASCII aliases for every low byte.
func TestWordDomain(t *testing.T) {
	for _, span := range [][2]int64{{-1 << 31, -1<<31 + 255}, {-256, 0x10ffff}, {1<<31 - 256, 1<<31 - 1}} {
		for v := span[0]; v <= span[1]; v++ {
			r := rune(v)
			want := 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || '0' <= r && r <= '9' || r == '_'
			if IsWordChar(r) != want {
				t.Fatalf("IsWordChar(%U) = %t, want %t", r, !want, want)
			}
		}
	}
}
