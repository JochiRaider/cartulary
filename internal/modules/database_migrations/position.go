package database_migrations

import "context"

// Position is where a database stands on a production DDL lineage: the lineage
// it follows and the greatest migration version applied to it.
type Position struct {
	LineageID string
	Version   int64
}

// SourcePosition returns the position of a database migrated to the head of
// source. For the canonical source that is the position of this release.
func SourcePosition(source *Source) (Position, error) {
	if err := validateSource(source); err != nil {
		return Position{}, newMigrationFailure(reasonMigrationSourceInvalid, err)
	}
	return Position{LineageID: sourceLineageID(source), Version: sourceHeadVersion(source)}, nil
}

// ReadPosition reads the position of the database behind reader. It compares
// the position with no source: the caller holds it against the position it
// requires. A database with no applied migration, with an invalid applied
// history, or with anything but one recorded lineage has no position, and the
// read fails.
func ReadPosition(ctx context.Context, reader LedgerReader) (Position, error) {
	if ctx == nil {
		return Position{}, newMigrationFailure(reasonMigrationContextInvalid, errNilMigrateContext)
	}
	if reader == nil {
		return Position{}, newMigrationFailure(reasonMigrationDatabaseUnavailable, nil)
	}
	snapshot, err := readPGXMigrationState(ctx, reader)
	if err != nil {
		return Position{}, newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	version, err := appliedMigrationVersion(snapshot)
	if err != nil {
		return Position{}, err
	}
	if version == 0 {
		return Position{}, newMigrationFailure(reasonSchemaMigrationRequired, nil)
	}
	if !snapshot.LineageTablePresent || len(snapshot.LineageIDs) != 1 || snapshot.LineageIDs[0] == "" {
		return Position{}, invalidMigrationHistory()
	}
	return Position{LineageID: snapshot.LineageIDs[0], Version: version}, nil
}
