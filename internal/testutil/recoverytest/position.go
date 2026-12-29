package recoverytest

import (
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// MigrationPosition returns the migration position of this release, which is
// the position of every database the Postgres fixtures prepare.
func MigrationPosition(t testing.TB) recovery.MigrationPosition {
	t.Helper()
	position, err := recoveryassembly.CurrentMigrationPosition()
	if err != nil {
		t.Fatal(err)
	}
	return position
}
