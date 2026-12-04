package utils

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWalkPathsDotGitPrefixedRepo(t *testing.T) {
	root := t.TempDir()
	privateRepo := filepath.Join(root, ".github-private")
	otherRepo := filepath.Join(root, "example")
	for _, repo := range []string{privateRepo, otherRepo} {
		if err := os.MkdirAll(filepath.Join(repo, ".git"), 0755); err != nil {
			t.Fatal(err)
		}
	}

	// Includes the stale, wrong parent entry an older version wrote to the cache.
	for _, cache := range [][]string{nil, {root, otherRepo}} {
		dirs, err := WalkPaths(root, cache)
		if err != nil {
			t.Fatal(err)
		}
		slices.Sort(dirs)
		want := []string{privateRepo, otherRepo}
		if !slices.Equal(dirs, want) {
			t.Fatalf("cache %v: got %v, want %v", cache, dirs, want)
		}
	}
}
