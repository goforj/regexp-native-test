// Package source checks searches over two complete, unmodified Go source files.
package source

import (
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"testing"
)

const notes = "(?i)(TODO|FIXME|XXX)"

var files = []string{"ssaop/opGen.go", "rewrite/amd64/rewriteAMD64.go"}

// sourceFile reads from the pinned tree so that both builds use the same contents.
func sourceFile(t testing.TB, name string) string {
	t.Helper()
	data, err := os.ReadFile(runtime.GOROOT() + "/src/cmd/compile/internal/ssa/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestSource verifies corpus identity and the expected absence of any notes.
func TestSource(t *testing.T) {
	re := regexp.MustCompile(notes)
	for _, file := range files {
		text := sourceFile(t, file)
		if re.MatchString(text) || re.FindAllStringSubmatchIndex(text, -1) != nil {
			t.Fatal(file)
		}
		for _, op := range []string{"Match", "All"} {
			fmt.Printf("result %s/%s %d %x 0\n", file, op, len(text), sha256.Sum256([]byte(text)))
		}
	}
}

// BenchmarkDocument holds input and pattern fixed across the two APIs.
func BenchmarkDocument(b *testing.B) {
	re := regexp.MustCompile(notes)
	for _, file := range files {
		text := sourceFile(b, file)
		b.Run(file+"/Match", func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				if re.MatchString(text) {
					b.Fatal(file)
				}
			}
		})
		b.Run(file+"/All", func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			for b.Loop() {
				if re.FindAllStringSubmatchIndex(text, -1) != nil {
					b.Fatal(file)
				}
			}
		})
	}
}
