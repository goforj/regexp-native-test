// Package grepstudy measures go-git searches over complete pinned trees.
package grepstudy

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"testing"
	"time"

	"github.com/go-git/go-billy/v5/memfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/go-git/go-git/v5/storage/memory"
)

// repository builds a deterministic snapshot outside the measured operation.
func repository(t testing.TB, name string) (*git.Repository, plumbing.Hash) {
	t.Helper()
	root := filepath.Join(os.Getenv("GREP_INPUT"), name)
	tree := memfs.New()
	repo, err := git.Init(memory.NewStorage(), tree)
	if err != nil {
		t.Fatal(err)
	}
	work, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	files, size := 0, 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		f, err := tree.Create(rel)
		if err != nil {
			return err
		}
		if _, err = f.Write(data); err != nil {
			return err
		}
		if err = f.Close(); err != nil {
			return err
		}
		if err = work.AddWithOptions(&git.AddOptions{Path: rel, SkipStatus: true}); err != nil {
			return err
		}
		files++
		size += len(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	id, err := work.Commit("test: capture grep input", &git.CommitOptions{Author: &object.Signature{Name: os.Getenv("GREP_NAME"), Email: os.Getenv("GREP_EMAIL"), When: time.Unix(1, 0).UTC()}})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(name, id, files, size)
	return repo, id
}

// queries fixes the same mix of search requests across builds.
var queries = []struct{ name, pattern string }{
	{"Literal", "TODO"}, {"Notes", "(?i)(TODO|FIXME|XXX)"}, {"URLs", "(?i)https?://"},
}

// TestResults includes complete matching lines in the digest without logging content.
func TestResults(t *testing.T) {
	for _, name := range []string{"Process", "Viewer"} {
		repo, id := repository(t, name)
		for _, q := range queries {
			got, err := repo.Grep(&git.GrepOptions{CommitHash: id, Patterns: []*regexp.Regexp{regexp.MustCompile(q.pattern)}})
			if err != nil {
				t.Fatal(err)
			}
			h := sha256.New()
			for _, r := range got {
				fmt.Fprintf(h, "%q %q %d %q\n", r.TreeName, r.FileName, r.LineNumber, r.Content)
			}
			fmt.Printf("results %s %s %s %d %x\n", name, q.name, id, len(got), h.Sum(nil))
		}
	}
}

// BenchmarkGrep retains the library's traversal, line splitting and output construction.
func BenchmarkGrep(b *testing.B) {
	for _, name := range []string{"Process", "Viewer"} {
		b.Run(name, func(b *testing.B) {
			repo, id := repository(b, name)
			for _, q := range queries {
				b.Run(q.name, func(b *testing.B) {
					opts := &git.GrepOptions{CommitHash: id, Patterns: []*regexp.Regexp{regexp.MustCompile(q.pattern)}}
					for b.Loop() {
						if _, err := repo.Grep(opts); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}
