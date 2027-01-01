package database_migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"reflect"

	"github.com/pressly/goose/v3"
)

// This file gives the package's external tests what no caller has. They are
// external because their database fixtures import this package.

type SourceFile struct {
	Version  int64
	Filename string
	SHA256   string
}

func SourceFilesOf(source *Source) []SourceFile {
	files := make([]SourceFile, len(source.migrations))
	for index, migration := range source.migrations {
		digest := sha256.Sum256(migration.body)
		files[index] = SourceFile{Version: migration.version, Filename: migration.filename, SHA256: hex.EncodeToString(digest[:])}
	}
	return files
}

// ProviderFor is the provider that Apply runs, for a test that stops at a
// version of its own.
func ProviderFor(db *sql.DB, source *Source) (*goose.Provider, error) {
	locker, err := newSessionLocker(migrationLockID)
	if err != nil {
		return nil, err
	}
	return newProvider(db, source, locker)
}

// ReadersAgree reports whether a migration over database/sql and a server over
// pgx read the same state from one database.
func ReadersAgree(ctx context.Context, db *sql.DB, reader LedgerReader) (bool, error) {
	overSQL, err := readMigrationState(sqlStateRows(ctx, db))
	if err != nil {
		return false, err
	}
	overPGX, err := readMigrationState(pgxStateRows(ctx, reader))
	return reflect.DeepEqual(overSQL, overPGX), err
}
