// Package checkout names the files of the repository checkout a test runs in.
// It is the one way tests and test support find the repository.
//
// The checkout is the nearest ancestor of the working directory that holds
// go.mod: a test runs in its package's directory, and a test-support program
// runs inside the checkout. No path is taken from a compiled-in source
// location, which a binary built without source paths does not have, and
// there is no fallback: outside a checkout, finding it fails.
package checkout

import (
	"path/filepath"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/harnessruntime/runevidence"
)

// Find returns the checkout's root directory. Test support that reports
// errors uses it; a test uses Root or Path.
func Find() (string, error) {
	return runevidence.RepositoryRoot()
}

// Root returns the checkout's root directory and fails the test when the
// test does not run inside a checkout.
func Root(t testing.TB) string {
	t.Helper()
	root, err := Find()
	if err != nil {
		t.Fatalf("find the repository checkout: %v", err)
	}
	return root
}

// Path returns the absolute path of a repository path. The elements are
// joined; each may itself be a slash-separated repository path.
func Path(t testing.TB, elements ...string) string {
	t.Helper()
	return Join(Root(t), elements...)
}

// Join returns the absolute path of a repository path under a root that Find
// returned.
func Join(root string, elements ...string) string {
	parts := make([]string, 0, len(elements)+1)
	parts = append(parts, root)
	for _, element := range elements {
		parts = append(parts, filepath.FromSlash(element))
	}
	return filepath.Join(parts...)
}
