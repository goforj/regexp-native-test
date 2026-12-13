// Package costs measures setup separately from matching with a cached program.
package costs

import (
	"regexp"
	"testing"
)

// BenchmarkPrefixCost includes ineligible expressions to expose changes to
// the cost of compiling ordinary patterns and allocating a Regexp.
func BenchmarkPrefixCost(b *testing.B) {
	for _, tc := range []struct{ name, pattern string }{
		{"Mixed", "KſK|界文字|ghi|jkl|mno|pqr|stu|vwx|yzA"},
		{"Cities", "東京|香港|京都|上海|重庆|大阪|台北|深圳|北京|名古屋|広島"},
		{"Asset", "GET /assets/index.html"},
		{"Literal", `GET /assets/index\.html`},
		{"Eight", `author|build|cache|debug|error|field|group|header`},
		{"Twelve", `author|build|cache|debug|error|field|group|header|index|join|key|load`},
		{"Seventeen", `author|build|cache|debug|error|field|group|header|index|join|key|load|merge|node|output|parser|query`},
		{"Repeated", `break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var`},
		{"Duplicate", `author|build|cache|debug|error|field|group|header|index|join|key|load|merge|node|output|parser|query|address`},
		{"Priority", `abcdef|abc|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd`},
		{"TooLarge", `abc(?:de|fg){6}|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd`},
		{"Folded", `(?i:break|case|const|continue|default|else|func|for|goto|import|map|package|range|return|select|struct|type|var)`},
		{"FoldWidth", `(?i:key|keys|ask|ark|sky|skid|mask|aks|kss|sss|kks|!k!|stu|value|end)`},
		{"Capture", `.bc(d|e)*$`},
		{"Class", `[a-z]+`},
		{"Line", `(?m)REQ-[0-9]+Z$`},
		{"Query", `id=[0-9]+`},
		{"Count", `ab[0-9]{200}X`},
		{"Boundary", `\bStatus[A-Za-z]+\b`},
		{"Optional", `https?://[^ "<>]+`},
		{"Unicode", `ab\p{Greek}+`},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := regexp.Compile(tc.pattern); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
