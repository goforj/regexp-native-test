// Package checks compares compile costs on the same literal lists used for searches.
package checks

import (
	"regexp"
	"testing"
)

// BenchmarkListCompile includes inputs that cannot use the bounded list.
func BenchmarkListCompile(b *testing.B) {
	const rest = "|def|ghi|jkl|mno|pqr|stu|vwx|yzA|Bcd"
	for _, tc := range []struct{ name, expr string }{
		{"Japanese", "保存|開く|戻る|閉じる|取消|挿入|移動|削除|選択|選ぶ"},
		{"Cyrillic", "рынок|кошка|фото|школа|история|проект|мир|дом|рассказ"},
		{"Emoji", "🙃x|🙂y|🌎🌎|😀😁|🥳🚲|😇🎂|❄️|⚙️|🍃💚"},
		{"Direct", "abc" + rest},
		{"Nested", "ab[XY][01]x" + rest},
		{"Oversize", "abc(?:de|fg){6}" + rest},
		{"Rejected", "abc[0-9]{6}" + rest},
		{"Cyclic", "abc(?:de|fg)*" + rest},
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
