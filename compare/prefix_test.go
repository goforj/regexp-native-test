// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp_test

import (
	"regexp"
	"strings"
	"testing"
)

// BenchmarkPrefix captures the ordinary submatch API and checks controls
// where a capture, a branch or a multibyte rune changes the skip distance.
func BenchmarkPrefix(b *testing.B) {
	for _, tc := range []struct{ name, expr, text, want string }{
		{"Short", "a(a+b+)b", "acbbaaabbdd", "aaabb"},
		{"Late", "a(a+b+)b", strings.Repeat("acbb", 128) + "aaabbdd", "aaabb"},
		{"Path", `/api/v2/users/([0-9]+)`, "GET /api/v2/users/412", "/api/v2/users/412"},
		{"Failed", `/api/v2/users/([0-9]+)`, strings.Repeat("/api/v2/users/abc ", 64), ""},
		{"Missing", `/api/v2/users/([0-9]+)`, strings.Repeat("/api/v1/users/abc ", 64), ""},
		{"Overlap", `aaaaaaaaaaaa([0-9])`, strings.Repeat("a", 128) + "1", "aaaaaaaaaaaa1"},
		{"Long", strings.Repeat("abc", 32) + "([cd])", strings.Repeat("abc", 32) + "d", strings.Repeat("abc", 32) + "d"},
		{"Unicode", "界界([0-9]+)", "abc界界123", "界界123"},
		{"Inner", "ab(cd)foo", "abcdfoo", "abcdfoo"},
		{"Leading", "(a+)b", "acbbaaabbdd", "aaab"},
		{"Control", "[a-z]+(x)", "letterx", "letterx"},
		{"OnePass", "^abc(d)$", "abcd", "abcd"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			re, err := regexp.Compile(tc.expr)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				m := re.FindStringSubmatch(tc.text)
				if m == nil && tc.want != "" || m != nil && m[0] != tc.want {
					b.Fatalf("got %v want %q", m, tc.want)
				}
			}
		})
	}
}
