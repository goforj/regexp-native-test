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
