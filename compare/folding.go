// Package main compares all match indices across case folds, malformed
// encodings and greedy tails without relying on the optimized search.
package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"log"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// record keeps the ordered capture boundaries and nil submatches in the digest.
func record(h hash.Hash, got [][]int) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(len(got)))
	h.Write(b[:])
	for _, row := range got {
		binary.LittleEndian.PutUint64(b[:], uint64(len(row)))
		h.Write(b[:])
		for _, v := range row {
			binary.LittleEndian.PutUint64(b[:], uint64(v))
			h.Write(b[:])
		}
	}
}

// main checks both public input forms at every case and crosses both
// backtracking and NFA thresholds in a separate group.
func main() {
	h := sha256.New()
	n := 0
	for c := 'a'; c <= 'z'; c++ {
		head := "(?i:" + string(c) + ")"
		for _, suffix := range []string{"[0-9]+", "x[0-9]+", "(?i:x)[0-9]+", string(c) + "[0-9]+", "(?i:" + string(c) + ")[0-9]+", "x([0-9]+)", "x[0-9]+?", "x[0-9]+!", "x[0-9A-Z]+", "x[α-ω]+", "界[0-9]+", "�[0-9]+", "x\\b", "(?:x|y)[0-9]+", "\\x00[0-9]+"} {
			re := regexp.MustCompile(head + suffix)
			for r := c; ; {
				a := string(r)
				fragments := []string{a + "012!", a + "x34!", a + "X56", a + a + "78", a + string(c) + "9", a + "xΩαβ", a + "\x0042", a + "\xff42", a + "界55", a + "x", a + a + "x88", a + "y1"}
				for _, length := range []int{0, 63, 64, 127, 128, 255, 270, 271, 272, 767, 783, 4095, 4096, 65536} {
					if length > 800 && (c != 'k' && c != 's' && c != 'b') {
						continue
					}
					if length > 4096 && (r != c || len(suffix) > 12) {
						continue
					}
					prefix := strings.Repeat(".", length)
					for j := 0; j < 6; j++ {
						if length > 4096 && j > 0 {
							break
						}
						text := prefix + fragments[j] + "\xe2\x84!\xff" + fragments[j+6] + "\x80" + strings.Repeat(".", 130) + fragments[(j+4)%12]
						if j == 1 {
							text = strings.Repeat("ÅŚ\xff", length/6) + text
						}
						if j == 3 {
							text = strings.Repeat(a+"!", length/2) + text
						}
						if j == 5 {
							text = strings.Repeat("x?", length/2) + text
						}
						b := []byte(text)
						got := re.FindAllStringSubmatchIndex(text, -1)
						other := re.FindAllSubmatchIndex(b, -1)
						if !slices.EqualFunc(got, other, slices.Equal[[]int]) || (len(got) > 0) != re.MatchString(text) || (len(got) > 0) != re.Match(b) {
							log.Fatalf("%s %U length %d case %d", re, r, length, j)
						}
						record(h, got)
						n++
					}
				}
				r = unicode.SimpleFold(r)
				if r == c {
					break
				}
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
}
