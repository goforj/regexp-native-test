// Command programs hashes all public instruction fields for expanded patterns.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp/syntax"
)

// main includes the expression in the digest so different orderings cannot agree.
func main() {
	if err := compare(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// compare exercises changes in greediness, captures and nested suffixes on
// inputs parsed independently by the stock and experimental syntax packages.
func compare() error {
	h := sha256.New()
	enc := json.NewEncoder(h)
	n := 0
	record := func(expr string) error {
		re, err := syntax.Parse(expr, syntax.Perl)
		if err != nil {
			return fmt.Errorf("%s: %w", expr, err)
		}
		p, err := syntax.Compile(re.Simplify())
		if err != nil {
			return fmt.Errorf("%s: %w", expr, err)
		}
		if err := enc.Encode(expr); err != nil {
			return err
		}
		if err := enc.Encode(p); err != nil {
			return err
		}
		n++
		return nil
	}
	atoms := []string{"a", "界", "[a-z]", "[^a-z]", "(?i:s)", ".", "(?s:.)", "(?:ab)", "[[:alpha:]]", "(?:a|bc)", "(字)", "(a*)", "(?:)", "(?:x?)"}
	for _, a := range atoms {
		for _, bound := range []string{"{0,1}", "{0,2}", "{1,3}", "{2,8}", "{0,64}", "{2,64}", "{63,64}", "{4}", "{12,}", "{0,1000}"} {
			for _, lazy := range []string{"", "?"} {
				x := a + bound + lazy
				for _, expr := range []string{x, "(" + x + ")", "a" + x + "z", "(?:abc|" + x + "|x)", "(?:" + x + ")*"} {
					if err := record(expr); err != nil {
						return err
					}
				}
			}
		}
		for _, b := range atoms {
			for _, tail := range []string{"?", "??", "*", "+", "{2,4}", "{1,3}?", "(?:xx)?", "(?:a|b)", "(x)?"} {
				for _, outer := range []string{"?", "??"} {
					expr := "(?:" + a + "(?:" + b + tail + ")" + outer + ")" + outer
					if err := record(expr); err != nil {
						return err
					}
				}
			}
		}
	}
	fmt.Printf("%d %x\n", n, h.Sum(nil))
	return nil
}
