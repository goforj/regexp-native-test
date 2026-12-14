// Package main exposes a word counter without the testing package.
package main

import "regexp/syntax"

// countText keeps the entire word loop in a separately inspectable function.
//
//go:noinline
func countText(s string) int {
	n := 0
	for _, r := range s {
		if syntax.IsWordChar(r) {
			n++
		}
	}
	return n
}

// main consumes the count so the linker must keep the loop.
func main() {
	println(countText("Read 2_0 on 世界."))
}
