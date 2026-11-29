package checkout

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckout(t *testing.T) {
	t.Run("a test finds the checkout from its package directory", func(t *testing.T) {
		root := Root(t)
		if !filepath.IsAbs(root) {
			t.Fatalf("root %q is not absolute", root)
		}
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
			t.Fatalf("root %q holds no go.mod: %v", root, err)
		}
		// The package directory is the working directory, so its repository
		// path names the directory the test runs in.
		here, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		if got := Path(t, "internal/testutil", "checkout"); got != here {
			t.Fatalf("Path = %q; want the package directory %q", got, here)
		}
		if got := Path(t); got != root {
			t.Fatalf("Path with no elements = %q; want the root %q", got, root)
		}
	})

	t.Run("there is no fallback outside a checkout", func(t *testing.T) {
		t.Chdir(t.TempDir())
		if root, err := Find(); err == nil {
			t.Fatalf("Find returned %q outside a checkout", root)
		}
	})
}
