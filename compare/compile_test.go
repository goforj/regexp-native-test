// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp_test

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkCompilePrefix measures the extra walk over a known literal and
// checks cases where compilation should stop at the first instruction.
func BenchmarkCompilePrefix(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{
		{"Short", "a(a+b+)b"},
		{"Path", "/api/v2/users/([0-9]+)"},
		{"Unicode", "界界([0-9]+)"},
		{"LeadingCapture", "(a+)b"},
		{"NoPrefix", "[a-z]+(x)"},
		{"OnePass", "^abc(d)$"},
		{"Long", strings.Repeat("abc", 32) + "([cd])"},
		{"OverLimit", strings.Repeat("abc", 256) + "([cd])"},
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
