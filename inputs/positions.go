// Package main verifies the exact match location on repeated inputs.
package main

import (
	"fmt"
	"regexp"
	"strings"
)

// main checks both the overlapping run and shorter examples with no occurrence.
func main() {
	for _, n := range []int{6, 64, 4096} {
		re := regexp.MustCompile(strings.Repeat("a", n-1) + "b")
		text := strings.Repeat("a", (1<<20)-1) + "b"
		got := re.FindStringIndex(text)
		if len(got) != 2 || got[0] != len(text)-n || got[1] != len(text) || re.MatchString(text[:2*n]) {
			fmt.Printf("unexpected result for %d: %v\n", n, got)
			return
		}
		fmt.Printf("length %d start %d end %d\n", n, got[0], got[1])
	}
}
