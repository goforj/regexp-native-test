// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp_test

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkStandalone measures the public iterators, including their final unsuccessful search.
func BenchmarkStandalone(b *testing.B) {
	const token = "request_id"
	for _, tc := range []struct {
		name, expr, text string
		count            int
	}{
		{"Short", token, "request_id=7", 1},
		{"NoMatch", token, "remote_addr=localhost", 0},
		{"Repeated", token, strings.Repeat("request_id=7 ", 1024), 1024},
		{"LongMiss", token, strings.Repeat("x", 1<<20), 0},
		{"LongHit", token, strings.Repeat("x", 1<<20) + token, 1},
		{"NearMiss", token, strings.Repeat("request_ix", 8192), 0},
		{"Unicode", "猫", strings.Repeat("\xff猫", 1024), 1024},
		{"Capture", "(request)(_id)", "request_id=7", 1},
		{"Fold", "(?i)request_id", "REQUEST_ID=7", 1},
		{"Anchored", "^request_id$", "request_id", 1},
	} {
		re, err := regexp.Compile(tc.expr)
		if err != nil {
			b.Fatal(err)
		}
		b.Run(tc.name+"/String", func(b *testing.B) {
			for b.Loop() {
				count := 0
				for range re.AllStringIndex(tc.text) {
					count++
				}
				if count != tc.count {
					b.Fatalf("got %d matches, want %d", count, tc.count)
				}
			}
		})
		b.Run(tc.name+"/Bytes", func(b *testing.B) {
			text := []byte(tc.text)
			for b.Loop() {
				count := 0
				for range re.AllIndex(text) {
					count++
				}
				if count != tc.count {
					b.Fatalf("got %d matches, want %d", count, tc.count)
				}
			}
		})
	}
}

// BenchmarkLiteralCompile checks the added cost of excluding surrogate escapes.
func BenchmarkLiteralCompile(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Short", "request_id"},
		{"Long", strings.Repeat("field", 128)},
		{"Unicode", "日本語"},
		{"Surrogate", "a\\x{D800}b"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(tc.expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
