// Package scan measures complete document searches with stock public regexp APIs.
package scan

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unsafe"
)

type workload struct{ name, expr, text string }

// load pins the independent document to the same Go sources for both executables.
func load(t testing.TB) []workload {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	doc := read(os.Getenv("CORPUS"))
	if fmt.Sprintf("%x", sha256.Sum256([]byte(doc))) != "7b7f70c9ca999b2bede85b7ed8e37c9193edced196f4aed29651e37ef4f8e979" {
		t.Fatal("unexpected document")
	}
	patterns := strings.Split(read("patterns.txt"), "\n")
	var buf strings.Builder
	names, err := filepath.Glob(filepath.Join(os.Getenv("SOURCE"), "src/net/http/*.go"))
	if err != nil || len(names) != 77 {
		t.Fatalf("unexpected Go source files %d, %v", len(names), err)
	}
	for _, name := range names {
		buf.WriteString(read(name))
		buf.WriteByte('\n')
	}
	src := buf.String()
	const size = 1 << 18
	repeat := func(s string) string { return strings.Repeat(s, size/len(s)) }
	return []workload{
		{"Email", patterns[0], doc},
		{"URI", patterns[1], doc},
		{"IP", patterns[2], doc},
		{"HTTPError", `([a-zA-Z_]+)\.Errorf\(`, src},
		{"HTTPDuration", `[0-9]+ms\b`, src},
		{"HTTPCalls", `\w+\(`, src},
		{"HTTPHeader", `[A-Za-z-]+: [^\n]+`, src},
		{"HTTPAssign", `\w+:=\w+`, src},
		{"HTTPURL", `\w+://[^[:space:]]+`, src},
		{"Absent", patterns[0], repeat("alpha 界 beta ")},
		{"Dense", patterns[0], repeat("a@b@c@")},
		{"Reject", patterns[0], repeat("x@! ")},
		{"Separators", patterns[0], repeat("@")},
		{"Hits", patterns[0], repeat("a@b.c ")},
		{"LongRun", patterns[0], repeat("a") + "@b.c"},
		{"Early", patterns[0], "a@b.c " + repeat("!")},
		{"UTF8", `([0-9]+)%(界|.)`, repeat("界1234.😃\xff") + "42%界"},
		{"Unbounded", `[a-z]+@.*Z`, repeat("a@! ")},
		{"Literal", `abccd`, repeat("abccx ")},
		{"ClassOnly", `[0-9]+`, repeat("abcdef ")},
		{"Short", patterns[0], "Contact bob@example.com for help."},
	}
}

// TestDigest checks every byte and submatch offset with both APIs and match policies.
func TestDigest(t *testing.T) {
	fmt.Printf("Regexp size %d\n", unsafe.Sizeof(regexp.Regexp{}))
	for _, w := range load(t) {
		h := sha256.New()
		fmt.Fprint(h, w.expr, w.text)
		re := regexp.MustCompile(w.expr)
		n := 0
		for k := 0; k < 2; k++ {
			if k == 1 {
				re.Longest()
			}
			matches := re.FindAllStringSubmatchIndex(w.text, -1)
			n = len(matches)
			fmt.Fprint(h, matches, re.FindAllSubmatchIndex([]byte(w.text), -1))
		}
		fmt.Printf("%s %d %d %x\n", w.name, len(w.text), n, h.Sum(nil))
	}
}

// BenchmarkScan uses all non-overlapping match offsets and excludes compilation.
func BenchmarkScan(b *testing.B) {
	for _, w := range load(b) {
		b.Run(w.name, func(b *testing.B) {
			re := regexp.MustCompile(w.expr)
			b.ReportAllocs()
			b.SetBytes(int64(len(w.text)))
			re.MatchString(w.text[:min(64, len(w.text))])
			for b.Loop() {
				for range re.AllStringIndex(w.text) {
				}
			}
		})
	}
}

// BenchmarkFirst measures the extra work before an immediate match on long inputs.
func BenchmarkFirst(b *testing.B) {
	re := regexp.MustCompile(`[a-z]+@b\.c`)
	text := "a@b.c " + strings.Repeat("!", 1<<18)
	for b.Loop() {
		if !re.MatchString(text) {
			b.Fatal("missing match")
		}
	}
}

// BenchmarkBuild tracks compilation costs for eligible and ineligible expressions.
func BenchmarkBuild(b *testing.B) {
	for _, tt := range []struct{ name, expr string }{
		{"Eligible", `([a-zA-Z_]+)\.Errorf\(`},
		{"Literal", "needle"},
		{"Other", `(a|ab)+[0-9]*`},
	} {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := regexp.Compile(tt.expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
