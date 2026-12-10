// Package recoverytest supplies operation-scoped storage for Recovery tests.
package recoverytest

import (
	"os"
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// ProofScratch lends the production unnamed staging over a fresh temporary
// work directory until test cleanup. Every staged file is unnamed, so cleanup
// fails the test if the directory holds any entry.
func ProofScratch(t testing.TB) recovery.TemporaryWork {
	t.Helper()
	path := t.TempDir()
	work, err := recoveryassembly.OpenTemporaryWork(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := work.Close(); err != nil {
			t.Error(err)
		}
		entries, err := os.ReadDir(path)
		if err != nil || len(entries) != 0 {
			t.Errorf("proof scratch holds %d entries after the test: %v", len(entries), err)
		}
	})
	return work
}
