// Package main checks every span before measuring repeated document scans.
package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// read fails the comparison if an input file is unavailable.
func read(file string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return string(b)
}

// main times the complete scan of each precompiled pattern after one warmup.
func main() {
	text := read(os.Args[1])
	for id, expr := range strings.Split(strings.TrimSpace(read(os.Args[2])), "\n") {
		re := regexp.MustCompile(expr)
		verify := os.Args[3] == "verify"
		scan := func() (int, int) {
			count, sum := 0, 0
			for m := range re.AllStringIndex(text) {
				if verify {
					fmt.Println(id, m[0], m[1])
				}
				count++
				sum += m[1] - m[0]
			}
			return count, sum
		}
		count, sum := scan()
		if verify {
			continue
		}
		start := time.Now()
		for i := 1; ; i++ {
			n, total := scan()
			if n != count || total != sum {
				os.Exit(1)
			}
			if elapsed := time.Since(start); elapsed >= 100*time.Millisecond {
				fmt.Println(id, n, total, elapsed.Nanoseconds(), i)
				break
			}
		}
	}
}
