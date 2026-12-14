// Package regexp checks escaping across every transition between two bytes.
package regexp

import (
	"strings"
	"testing"
)

// TestQuoteMetaPairs checks the boundary between scanning and copying
// for every possible pair, including invalid UTF-8 and embedded NULs.
func TestQuoteMetaPairs(t *testing.T) {
	for i := 0; i < 65536; i++ {
		s := string([]byte{byte(i >> 8), byte(i)})
		var want strings.Builder
		for j := 0; j < len(s); j++ {
			if strings.IndexByte(`\.+*?()|[]{}^$`, s[j]) >= 0 {
				want.WriteByte('\\')
			}
			want.WriteByte(s[j])
		}
		if got := QuoteMeta(s); got != want.String() {
			t.Fatalf("QuoteMeta(%q) = %q, want %q", s, got, want.String())
		}
	}
}

// TestQuoteMetaOffsets exercises the first escape at both positions in a
// pair, the final unpaired byte, and unescaped suffixes of different lengths.
func TestQuoteMetaOffsets(t *testing.T) {
	for n := 0; n < 19; n++ {
		for _, tail := range []string{"", "end", ".*", "\xff\\\x00+"} {
			for c := 0; c < 256; c++ {
				s := strings.Repeat("a", n) + string([]byte{byte(c)}) + tail
				var want strings.Builder
				for i := 0; i < len(s); i++ {
					if strings.IndexByte(`\.+*?()|[]{}^$`, s[i]) >= 0 {
						want.WriteByte('\\')
					}
					want.WriteByte(s[i])
				}
				if got := QuoteMeta(s); got != want.String() {
					t.Fatalf("QuoteMeta(%q) = %q, want %q", s, got, want.String())
				}
			}
		}
	}
}
