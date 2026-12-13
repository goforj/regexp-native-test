// Package main compares repeated boolean searches after validating match offsets.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// read loads one generated input outside the timing interval.
func read(name string) []byte {
	data, err := os.ReadFile(filepath.Join(os.Args[1], name))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return data
}

// main observes every result and amortizes clock reads on short inputs.
func main() {
	for id, expr := range strings.Split(strings.TrimSuffix(string(read("patterns")), "\n"), "\n") {
		re := regexp.MustCompile(expr)
		data := read(strconv.Itoa(id))
		lo, hi := -1, -1
		if m := re.FindIndex(data); m != nil {
			lo, hi = m[0], m[1]
		}
		if re.Match(data) != (lo >= 0) {
			os.Exit(1)
		}
		if os.Args[2] == "verify" {
			fmt.Println(id, lo, hi)
			continue
		}
		batch := 1
		calls, hits := 0, 0
		start := time.Now()
		for {
			for range batch {
				if re.Match(data) {
					hits++
				}
			}
			calls += batch
			ns := time.Since(start).Nanoseconds()
			if batch < 256 && ns < 100000 {
				batch *= 2
			}
			if ns >= 80000000 {
				fmt.Println(id, lo, hi, ns, calls, hits)
				break
			}
		}
	}
}
