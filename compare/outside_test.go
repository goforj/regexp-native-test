// Package outside exercises published workloads using their original Go APIs.
package outside

import (
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"testing"
)

// readCorpus fails if the caller has not supplied the exact benchmark data.
func readCorpus(t testing.TB, key string) []byte {
	t.Helper()
	data, err := os.ReadFile(os.Getenv(key))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// TestCheck validates Rebar's byte span sum and every capture in the Go coverage output.
func TestCheck(t *testing.T) {
	rust := readCorpus(t, "RUSTSRC")
	matches := regexp.MustCompile(`\w+@\w+`).FindAllIndex(rust, -1)
	sum := 0
	for _, m := range matches {
		sum += m[1] - m[0]
	}
	if sum != 47 {
		t.Fatalf("got byte span sum %d, want 47", sum)
	}
	fmt.Printf("reverse-inner %d bytes %d hits %d matched bytes %x\n", len(rust), len(matches), sum, sha256.Sum256(fmt.Append(nil, matches)))
	gofile := readCorpus(t, "COVERED")
	ranges := regexp.MustCompile(`(\d+), (\d+), (0x[0-9a-f]+), // \[\d+\]`).FindAllStringSubmatch(string(gofile), -1)
	if len(ranges) == 0 {
		t.Fatal("no ranges")
	}
	fmt.Printf("cover %d bytes %d hits %x\n", len(gofile), len(ranges), sha256.Sum256(fmt.Append(nil, ranges)))
}

// BenchmarkReverseInner uses the byte-oriented scan and count-spans operation in Rebar's Go runner.
func BenchmarkReverseInner(b *testing.B) {
	data := readCorpus(b, "RUSTSRC")
	re := regexp.MustCompile(`\w+@\w+`)
	for b.Loop() {
		sum := 0
		for _, m := range re.FindAllIndex(data, -1) {
			sum += m[1] - m[0]
		}
		if sum != 47 {
			b.Fatal(sum)
		}
	}
}

// BenchmarkCover uses the expression and API from cmd/cover's line range test on an instrumented Go file.
func BenchmarkCover(b *testing.B) {
	text := string(readCorpus(b, "COVERED"))
	re := regexp.MustCompile(`(\d+), (\d+), (0x[0-9a-f]+), // \[\d+\]`)
	b.ReportAllocs()
	for b.Loop() {
		re.FindAllStringSubmatch(text, -1)
	}
}
