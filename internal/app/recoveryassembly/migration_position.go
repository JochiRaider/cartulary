package recoveryassembly

import (
	"context"
	"errors"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// CurrentMigrationPosition returns the migration position of this release:
// the lineage and the head of its embedded migration source.
func CurrentMigrationPosition() (recovery.MigrationPosition, error) {
	source, err := dbmigrations.Source()
	if err != nil {
		return recovery.MigrationPosition{}, err
	}
	position, err := database_migrations.SourcePosition(source)
	if err != nil {
		return recovery.MigrationPosition{}, err
	}
	return recovery.MigrationPosition{LineageID: position.LineageID, Version: position.Version}, nil
}

// ReadMigrationPosition reads a database's migration position through the
// Database Migrations owner. Recovery reads no migration ledger itself (Core
// 01 REQ-01-648).
func ReadMigrationPosition(ctx context.Context, reader database_migrations.LedgerReader) (recovery.MigrationPosition, error) {
	if reader == nil {
		return recovery.MigrationPosition{}, errors.New("recovery assembly: migration position requires a database")
	}
	position, err := database_migrations.ReadPosition(ctx, reader)
	if err != nil {
		return recovery.MigrationPosition{}, err
	}
	return recovery.MigrationPosition{LineageID: position.LineageID, Version: position.Version}, nil
}
