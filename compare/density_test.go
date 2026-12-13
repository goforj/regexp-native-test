// Package density exercises searches with varying candidate rates.
package density

import (
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

type sample struct{ name, expr, text string }

// samples compares dense runs, nearly matching input and ordinary documents.
func samples(t testing.TB) []sample {
	data, err := os.ReadFile(os.Getenv("CORPUS"))
	if err != nil {
		t.Fatal(err)
	}
	patterns, err := os.ReadFile("patterns.txt")
	if err != nil {
		t.Fatal(err)
	}
	var cases []sample
	for n, p := range strings.Split(strings.TrimSpace(string(patterns)), "\n") {
		for _, v := range []struct{ name, token string }{
			{"doc", ""}, {"miss", "alpha 界 beta "},
			{"noise", []string{"x@! ", "x://! ", "999999999999."}[n]},
			{"match", []string{"a@b.c ", "x://ab ", "10.20.30.40 "}[n]},
			{"decoy", []string{"a@b@c@", "x://?x://#", "99.99.99.9!"}[n]},
			{"late", []string{"a@" + strings.Repeat("z", 1024) + "! ", "x://a? ", "11.22.33.x "}[n]},
			{"burst", strings.Repeat("9", 256) + strings.Repeat("!", 1024)},
			{"high", []string{"a.@b.c", "http://example.org/ok?foo#bar ", "99.99.99.99"}[n]},
		} {
			text := string(data)
			if v.token != "" {
				text = strings.Repeat(v.token, (1<<18)/len(v.token))
			}
			cases = append(cases, sample{[]string{"email", "uri", "ip"}[n] + "/" + v.name, p, text})
		}
	}
	return cases
}

// TestOutput records every match position for an independent comparison with stock Go.
func TestOutput(t *testing.T) {
	for _, c := range samples(t) {
		re := regexp.MustCompile(c.expr)
		h := sha256.New()
		for _, long := range []bool{false, true} {
			if long {
				re.Longest()
			}
			fmt.Fprint(h, re.FindAllStringIndex(c.text, -1), re.FindAllSubmatchIndex([]byte(c.text), -1))
		}
		fmt.Printf("%s %x\n", c.name, h.Sum(nil))
	}
}

// BenchmarkDensity includes both candidate verification and repeated match searches.
func BenchmarkDensity(b *testing.B) {
	for _, c := range samples(b) {
		b.Run(c.name, func(b *testing.B) {
			re := regexp.MustCompile(c.expr)
			b.ReportAllocs()
			b.SetBytes(int64(len(c.text)))
			for b.Loop() {
				for range re.AllStringIndex(c.text) {
				}
			}
		})
	}
}
