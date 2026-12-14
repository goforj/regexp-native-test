// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"strings"
	"testing"
)

// TestQuoteMetaBytes covers the entire lookup table, including malformed UTF-8.
func TestQuoteMetaBytes(t *testing.T) {
	for n := 0; n <= 255; n++ {
		s := string([]byte{byte(n)})
		want := s
		if strings.IndexByte(`\.+*?()|[]{}^$`, byte(n)) >= 0 {
			want = "\\" + s
		}
		if got := QuoteMeta(s); got != want {
			t.Fatalf("byte %02x yielded %q, want %q", n, got, want)
		}
	}
}

// TestQuoteMetaFirstEscape checks both ends of the output buffer,
// including a metacharacter preceded by invalid UTF-8.
func TestQuoteMetaFirstEscape(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"", ""},
		{"abc.", "abc\\."},
		{"\xff?\x80", "\xff\\?\x80"},
		{"a*b+c", "a\\*b\\+c"},
		{".[]", "\\.\\[\\]"},
		{"界|.", "界\\|\\."},
	} {
		if got := QuoteMeta(tc.text); got != tc.want {
			t.Fatalf("QuoteMeta(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}
