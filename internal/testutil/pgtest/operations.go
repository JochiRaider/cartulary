package pgtest

import (
	"context"
	"database/sql"

	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
)

// Each fixture carries its own database operations; contract faults cannot alter
// another fixture or the process attachment registry.
type databaseOperations struct {
	create        func(context.Context, string, string, string, func() error) (bool, error)
	drop          func(context.Context, string, string, func(postgrescleanup.DropAttempt)) error
	migrate       func(context.Context, *sql.DB, *database_migrations.Source) error
	openMigration func(context.Context, string, postgres.Purpose) (*sql.DB, error)
}

func defaultDatabaseOperations() databaseOperations {
	return databaseOperations{
		create:        createDatabase,
		drop:          postgrescleanup.DropOwnedDatabaseWithObservation,
		migrate:       database_migrations.Apply,
		openMigration: OpenPurposeDatabase,
	}
}
func (h *Harness) databaseOperations() databaseOperations {
	if h.operations != nil {
		return *h.operations
	}
	return defaultDatabaseOperations()
}
