// Package body compares the two regexp experiments on complete documents.
package body

import (
	"crypto/sha256"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

type search struct {
	name, pattern, text string
	op                  string
	count               int
}

// searches uses one contiguous buffer even when the input resembles a log file.
func searches(t testing.TB) []search {
	t.Helper()
	b, err := os.ReadFile(runtime.GOROOT() + "/src/internal/trace/traceviewer/static/trace_viewer_full.html")
	if err != nil {
		t.Fatal(err)
	}
	const expr = "(?i)(REVIEWMARKER|NOHIT)-([0-9]+)"
	const marker = "REVIEWMARKER-782046"
	const row = "2026-12-12T00:00:00Z INFO request=13579 GET /api/reports status=200 duration=14ms\n"
	html := string(b)
	log := strings.Repeat(row, (100<<20)/len(row)+1)
	late := log[:1<<20] + marker
	return []search{
		{"HTML/Notes", "(?i)(TODO|FIXME|XXX)", html, "all", 31},
		{"HTML/URLs", "(?i)https?://", html, "all", 17},
		{"HTML/Absent", expr, html, "match", 0},
		{"HTML/Late", expr, html + marker, "match", 1},
		{"ASCII/1MiB", expr, late, "match", 1},
		{"ASCII/32MiB", expr, log[:32<<20] + marker, "match", 1},
		{"ASCII/100MiB", expr, log[:100<<20] + marker, "match", 1},
		{"ASCII/Absent", expr, log[:1<<20], "match", 0},
		{"ASCII/Capture", expr, late, "first", 1},
		{"ASCII/Literal", marker, log[:32<<20] + marker, "match", 1},
		{"Unicode/32MiB", "(?i)(MARKER|NOHIT)-([0-9]+)", strings.Repeat("東京ab", 4<<20) + "ΩMARKER-782046", "match", 1},
	}
}

// TestSearches checks the expected match count and hashes the entire capture result.
func TestSearches(t *testing.T) {
	for _, tc := range searches(t) {
		re := regexp.MustCompile(tc.pattern)
		got := re.FindAllStringSubmatchIndex(tc.text, -1)
		if len(got) != tc.count || re.MatchString(tc.text) != (tc.count > 0) {
			t.Fatalf("%s: %v", tc.name, got)
		}
		if tc.count == 1 && got[0][1] != len(tc.text) {
			t.Fatalf("%s: expected a final match", tc.name)
		}
		fmt.Printf("result %s %s %d %d %x %x\n", tc.name, tc.op, len(tc.text), len(got), sha256.Sum256([]byte(tc.text)), sha256.Sum256([]byte(fmt.Sprint(got))))
	}
}

// BenchmarkDocument excludes input creation and regexp compilation.
func BenchmarkDocument(b *testing.B) {
	for _, tc := range searches(b) {
		b.Run(tc.name, func(b *testing.B) {
			re := regexp.MustCompile(tc.pattern)
			b.SetBytes(int64(len(tc.text)))
			b.ReportAllocs()
			switch tc.op {
			case "match":
				for b.Loop() {
					if re.MatchString(tc.text) != (tc.count > 0) {
						b.Fatal(tc.name)
					}
				}
			case "first":
				for b.Loop() {
					if hit := re.FindStringSubmatchIndex(tc.text); len(hit) != 6 || hit[1] != len(tc.text) {
						b.Fatal(tc.name)
					}
				}
			case "all":
				for b.Loop() {
					if len(re.FindAllStringSubmatchIndex(tc.text, -1)) != tc.count {
						b.Fatal(tc.name)
					}
				}
			default:
				b.Fatal(tc.op)
			}
		})
	}
}
