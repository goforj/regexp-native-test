// Package main measures regexp compilation and steady searches in isolation.
package main

import (
	"reflect"
	"regexp"
	"testing"
)

// TestSize records the size of a Regexp on each architecture.
func TestSize(t *testing.T) {
	t.Logf("Regexp size %d", reflect.TypeFor[regexp.Regexp]().Size())
}

// BenchmarkGroupCost checks common expressions that should use the general matcher.
func BenchmarkGroupCost(b *testing.B) {
	for _, tc := range []struct{ name, expr, text string }{
		{"Plain", `abc`, "xyz abc"},
		{"Alternation", `one|two|three`, "test three"},
		{"Anchored", `^foo[0-9]+$`, "foo1234"},
		{"Class", `[a-z]{2,12}`, "abcd"},
		{"Overlap", `(?:[AB][A-Z]+ *){2,4}`, "AZ BZ"},
		{"Unicode", `(?:[AB][a-ž]+ *){2,4}`, "Ahoj Bbb"},
		{"Grouped", `(?:[AB][a-z]+ *){2,4}`, "Ah Bb"},
		{"Capitals", `(?:[A-Z][a-z]+\s*){10,100}`, "This Is A Test For Groups In A Longer Sentence"},
	} {
		b.Run(tc.name+"/Compile", func(b *testing.B) {
			for b.Loop() {
				regexp.Compile(tc.expr)
			}
		})
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name+"/Match", func(b *testing.B) {
			for b.Loop() {
				re.MatchString(tc.text)
			}
		})
	}
}
