// Package main measures candidate filtering separately from regex compilation.
package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// BenchmarkMasks checks complete match streams on real text as well as
// frequent false starts where nibble collisions could dominate the cost.
func BenchmarkMasks(b *testing.B) {
	load := func(path string) string {
		data, err := os.ReadFile(filepath.Join(os.Getenv("TEXT"), path))
		if err != nil {
			b.Fatal(err)
		}
		return string(data)
	}
	book := load("sherlock.txt")
	for _, tc := range []struct{ name, expr, text string }{
		{"English", `(?i:Sherlock|Holmes|Watson)`, book},
		{"Frequent", `(?i:the)`, book},
		{"Boundary", `\b(?i:sherlock|holmes|watson)\b`, book},
		{"Russian", `(?i:Шерлок|парк|Холмс|Ватсон)`, load("opensubtitles/ru-sampled.txt")},
		{"Chinese", `夏洛克|约翰华生`, load("opensubtitles/zh-sampled.txt")},
		{"Collision", `(?i:kss)`, strings.Repeat("Bss bss Kcc ", 4096) + "Kſs"},
		{"Short", `(?i:error)`, "no error"},
		{"Early", `(?i:error)`, "ERROR" + book},
	} {
		re := regexp.MustCompile(tc.expr)
		var count, sum int
		h := sha256.New()
		for match := range re.AllStringIndex(tc.text) {
			fmt.Fprintln(h, match[0], match[1])
			count++
			sum += match[1] - match[0]
		}
		fmt.Printf("matches %s %d %d %x\n", tc.name, count, sum, h.Sum(nil))
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				n, width := 0, 0
				for m := range re.AllStringIndex(tc.text) {
					n++
					width += m[1] - m[0]
				}
				if n != count || width != sum {
					b.Fatal("match stream changed")
				}
			}
		})
	}
}
