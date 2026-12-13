package regexp

import (
	"strings"
	"testing"
)

// FuzzLiteralDensity targets both short probes and bounded block transitions.
func FuzzLiteralDensity(f *testing.F) {
	for _, lit := range []string{"a", "abc", "aaab", "aba", "x\xff", "界語", strings.Repeat("x", 33)} {
		f.Add(lit, "abd", uint8(0))
		f.Add(lit, "abc", uint8(63))
	}
	f.Fuzz(func(t *testing.T, lit, text string, gap uint8) {
		if len(text) > 256 || len(lit) > 128 {
			t.Skip()
		}
		s := strings.Repeat(text+strings.Repeat("!", int(gap)), 17)
		for _, input := range []string{s, s + lit} {
			want := strings.Index(input, lit)
			if indexComplete(input, lit) != want || indexComplete([]byte(input), lit) != want {
				t.Fatalf("%q gap=%d unit=%q, want %d", lit, gap, text, want)
			}
		}
	})
}

// FuzzLiteralClusters changes how many failed starts precede a match
// and whether the next interval leaves the substring search block.
func FuzzLiteralClusters(f *testing.F) {
	for _, lit := range []string{"ab", "aab", "zzzz", "abababa", "zqj", "\x00z", "\xffa!", "界文字", "12345678901"} {
		for _, gap := range []byte{0, 63, 127, 128, 255} {
			f.Add(lit, gap, byte(3), uint16(2047))
		}
	}
	f.Fuzz(func(t *testing.T, lit string, gap, count byte, width uint16) {
		if len(lit) < 2 || len(lit) > 40 {
			t.Skip()
		}
		unit := lit[:len(lit)-1] + string([]byte{lit[len(lit)-1] ^ 1}) + strings.Repeat("!", int(gap))
		block := strings.Repeat(unit, 1+int(count)%8) + strings.Repeat("!", int(width)%4097)
		s := block + block + lit[:1] + lit
		for _, text := range []string{block, s, s[1:], s[:len(s)-1]} {
			want := strings.Index(text, lit)
			if indexComplete(text, lit) != want || indexComplete([]byte(text), lit) != want {
				t.Fatalf("literal %q gap=%d count=%d width=%d size=%d, want %d", lit, gap, count, width, len(text), want)
			}
		}
	})
}
