package pgtest

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
)

// Each fixture carries its own database operations; contract faults cannot alter
// another fixture or the process attachment registry.
type databaseOperations struct {
	create        func(context.Context, string, string, string, func() error) (bool, error)
	drop          func(context.Context, string, string, func(postgrescleanup.DropAttempt)) error
	initialize    func(context.Context, *sql.DB, string, *database_migrations.Source) error
	openMigration func(context.Context, string, postgres.Purpose) (*sql.DB, error)
}

func defaultDatabaseOperations() databaseOperations {
	return databaseOperations{
		create: createDatabase,
		drop:   postgrescleanup.DropOwnedDatabaseWithObservation,
		initialize: func(ctx context.Context, db *sql.DB, dsn string, source *database_migrations.Source) error {
			return InitializeFreshDatabase(ctx, db, dsn, source, OpenPurposeDatabase)
		},
		openMigration: OpenPurposeDatabase,
	}
}

// InitializeFreshDatabase migrates a database that the harness has just created,
// as the product does. Such a database has no object or file storage, so there
// is none to inspect. db is borrowed; the admission handle is opened through
// open and owned here.
func InitializeFreshDatabase(ctx context.Context, db *sql.DB, dsn string, source *database_migrations.Source, open func(context.Context, string, postgres.Purpose) (*sql.DB, error)) (resultErr error) {
	if ctx == nil {
		return errors.New("postgres initialization requires a context")
	}
	admission, err := open(ctx, dsn, postgres.PurposeMigration)
	if err != nil {
		return err
	}
	defer func() {
		if err := admission.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close migration admission handle: %w", err))
		}
	}()
	return database_migrations.Apply(ctx, db, admission, source, func(context.Context) error { return nil })
}

func (h *Harness) databaseOperations() databaseOperations {
	if h.operations != nil {
		return *h.operations
	}
	return defaultDatabaseOperations()
}
