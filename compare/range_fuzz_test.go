// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"reflect"
	"strings"
	"testing"
)

// FuzzPrefixRange compares repeated matches against ordinary NFA execution.
func FuzzPrefixRange(f *testing.F) {
	for _, s := range []string{"", "#1#22#x", "x\x00yz", "a8:Σ", "xabca", "xabc\xff", "xAAA!" + strings.Repeat("a", 512) + "Y", `"net/http"`, "x1aaa", "@host:12", "r1:\xffxy"} {
		f.Add(s)
	}
	var patterns []*Regexp
	for _, expr := range []string{`"[a-z]+(?:/[a-z0-9]+)+"`, `@[a-z]+:[0-9]+`, `#[0-9]+#x`, `(x)[0-9]+a(a|aa)`, `x[\x00-\x1f]+yz`, `x[A-Z]+!.*Y`, `a[0-9]+:Σ`, `r[0-9]+:.(?:x|xy)`, `x[ab]+c\x{FFFD}`, `x[ab]+c(?:a*)*z`, `x[ab]+c(?:a{1,2}|a{1,3})`, `x[ab]+c(?m:$)`, `x[ab]+c\B`} {
		re := MustCompile(expr)
		if _, ok := re.plan.(shortPrefix); !ok {
			f.Fatalf("no short prefix for %q", expr)
		}
		patterns = append(patterns, re)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if len(s) > 4096 {
			return
		}
		for _, re := range patterns {
			ref := *re
			ref.plan, ref.maxBitStateLen = nil, 0
			want := ref.FindAllStringIndex(s, -1)
			if !reflect.DeepEqual(re.FindAllStringIndex(s, -1), want) || !reflect.DeepEqual(re.FindAllIndex([]byte(s), -1), want) || re.MatchString(s) != (len(want) > 0) || re.Match([]byte(s)) != (len(want) > 0) {
				t.Fatalf("expr %s, input %q, want %v", re, s, want)
			}
		}
	})
}
