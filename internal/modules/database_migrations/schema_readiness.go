package database_migrations

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LedgerReader is the whole capability that readiness needs of a database.
type LedgerReader interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

// EnsureSchemaReady verifies that an already-open database matches the
// repository migration source before runtime subsystems touch schema objects.
func EnsureSchemaReady(ctx context.Context, pool *pgxpool.Pool, source *Source) error {
	if ctx == nil {
		return newMigrationFailure(reasonMigrationContextInvalid, errNilMigrateContext)
	}
	if err := ctx.Err(); err != nil {
		return newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	if err := validateSource(source); err != nil {
		return newMigrationFailure(reasonMigrationSourceInvalid, err)
	}
	if pool == nil {
		return newMigrationFailure(reasonMigrationDatabaseUnavailable, nil)
	}

	snapshot, err := readMigrationState(pgxStateRows(ctx, pool))
	if err != nil {
		return newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	state, err := classifyMigrationState(source, snapshot)
	if err != nil {
		return err
	}
	switch state {
	case migrationStatePristine, migrationStateBehind:
		return newMigrationFailure(reasonSchemaMigrationRequired, nil)
	case migrationStateCurrent:
		return nil
	case migrationStateAhead:
		return newMigrationFailure(reasonSchemaVersionAhead, nil)
	default:
		return newMigrationFailure(reasonSchemaMigrationHistoryInvalid, nil)
	}
}
