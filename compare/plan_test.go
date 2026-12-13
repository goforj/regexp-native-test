// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package regexp

import (
	"os"
	"strings"
	"testing"
)

// TestPanelPlans records the actual engine selected by each build.
func TestPanelPlans(t *testing.T) {
	b, err := os.ReadFile(os.Getenv("PATTERNS"))
	if err != nil {
		t.Fatal(err)
	}
	for i, expr := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		re := MustCompile(expr)
		t.Logf("plan %d %t %d", i, re.onepass != nil, len(re.prefix))
	}
}
