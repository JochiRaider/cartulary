package recovery

import (
	"errors"
	"fmt"
)

// MigrationPosition is where a database stands on a production DDL lineage:
// the lineage it follows and the greatest migration version applied to it.
// The Database Migrations owner reads it. Recovery records it in a backup's
// integrity manifest and compares it, and reads no migration ledger itself
// (Core 01 REQ-01-648).
type MigrationPosition struct {
	LineageID string
	Version   int64
}

// Valid reports whether the value names a position at all.
func (position MigrationPosition) Valid() bool {
	return position.LineageID != "" && position.Version > 0
}

func (position MigrationPosition) String() string {
	return fmt.Sprintf("%s version %d", position.LineageID, position.Version)
}

var (
	// ErrSourceMigrationPosition reports a capture whose source database is
	// not at the release's migration position. The capture publishes nothing.
	ErrSourceMigrationPosition = errors.New("recovery: source database is not at this release's migration position")
	// ErrBackupMigrationPosition reports an intact backup whose integrity
	// manifest records another migration position than the release's. The
	// backup needs its matching release, and this release selects none.
	ErrBackupMigrationPosition = errors.New("recovery: backup records another migration position than this release's")
)
