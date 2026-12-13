// Package regexp exercises machine.match regardless of the backtracking threshold.
package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// TestMachineLiteral forces the same input through the general matcher with and without the shortcut.
func TestMachineLiteral(t *testing.T) {
	for _, pattern := range []string{"", "()", "aa", "aab", "(a)(b)", "(x){0}y", "猫", "�", `\x{D800}`, `a(\x{DFFF})b`, "(?i)a", "a$"} {
		re := MustCompile(pattern)
		re.maxBitStateLen = 0
		off := *re
		off.literal = false
		for _, s := range []string{"", "aaaab", "abab", "ayy", "\xff猫猫", "a�b", "a\xffb", "猫aa", strings.Repeat("a", 128) + "b"} {
			b := []byte(s)
			if re.MatchString(s) != off.MatchString(s) || re.Match(b) != off.Match(b) ||
				!reflect.DeepEqual(re.FindAllStringIndex(s, -1), off.FindAllStringIndex(s, -1)) ||
				!reflect.DeepEqual(re.FindAllIndex(b, -1), off.FindAllIndex(b, -1)) ||
				!reflect.DeepEqual(re.FindStringSubmatchIndex(s), off.FindStringSubmatchIndex(s)) ||
				re.ReplaceAllString(s, "$1!") != off.ReplaceAllString(s, "$1!") {
				t.Fatalf("mismatch for %q on %q", pattern, s)
			}
		}
	}
}
