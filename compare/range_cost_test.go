// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package operations

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// BenchmarkProbeCost includes both sparse candidates and frequent failed starts.
func BenchmarkProbeCost(b *testing.B) {
	const paths = `"[a-z]+(?:/[a-z0-9]+)+"`
	read := func(name string) string {
		buf, err := os.ReadFile(os.Getenv("SCAN_INPUT") + "/" + name)
		if err != nil {
			b.Fatal(err)
		}
		return string(buf)
	}
	for _, tc := range []struct{ name, expr, text string }{
		{"Go", paths, read("go")},
		{"HTTP", paths, read("http")},
		{"Ident", `@[a-z]+:[0-9]+`, strings.Repeat("row @server:12345 host\n", 512)},
		{"Miss", paths, strings.Repeat(`"foo"`, 8192)},
		{"Quotes", paths, strings.Repeat(`"`, 65536)},
		{"Late", paths, `"` + strings.Repeat("a", 8192) + `/9"`},
		{"Run", paths, strings.Repeat(`"a/9`, 8192)},
		{"Noise", paths, strings.Repeat("line of text without a quote\n", 4096)},
		{"Short", paths, `"a/b"`},
		{"TinyHit", `(foo|bar)[0-9]+z$`, "foo123z"},
		{"Branch", `Sherlock|Street`, read("http")},
	} {
		re := regexp.MustCompile(tc.expr)
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.text)))
			for b.Loop() {
				for range re.AllStringIndex(tc.text) {
				}
			}
		})
	}
	b.Run("Compile", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			regexp.MustCompile(paths)
		}
	})
}
