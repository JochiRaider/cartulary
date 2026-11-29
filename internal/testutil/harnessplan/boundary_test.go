package harnessplan

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestOutputRoots(t *testing.T) {
	layout := func(t *testing.T, document string) string {
		t.Helper()
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "tools"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, workspaceLayoutPath), []byte(document), 0o644); err != nil {
			t.Fatal(err)
		}
		return root
	}
	t.Run("a root another root contains is left out", func(t *testing.T) {
		root := layout(t, `{"directories":[{"id":"cache","path":".cache/app"},{"id":"store","path":".cache/app/store"},{"id":"bin","path":"build/bin"},
			{"id":"deps","path":"packages/*/node_modules"},{"id":"vite","path":"packages/*/node_modules/.vite"},{"id":"cached","path":".cache/application"}]}`)
		roots, err := outputRoots(root)
		if want := []string{".cache/app", ".cache/application", "build/bin", "packages/*/node_modules"}; err != nil || !slices.Equal(roots, want) {
			t.Fatalf("roots = %v, %v; want %v", roots, err, want)
		}
	})
	for name, path := range map[string]string{"an absolute path": "/var/out", "a parent path": "../out", "a path that is not clean": "build/../out", "the checkout itself": ".", "an empty path": ""} {
		t.Run(name+" is rejected", func(t *testing.T) {
			root := layout(t, `{"directories":[{"id":"out","path":"`+path+`"}]}`)
			if _, err := outputRoots(root); !errors.Is(err, ErrInput) {
				t.Fatalf("outputRoots = %v", err)
			}
		})
	}
	t.Run("a missing layout is rejected", func(t *testing.T) {
		if _, err := outputRoots(t.TempDir()); !errors.Is(err, ErrInput) {
			t.Fatalf("outputRoots = %v", err)
		}
	})
}
