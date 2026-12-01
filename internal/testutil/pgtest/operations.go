package pgtest

import (
	"context"
	"database/sql"
	"fmt"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
)

// Each fixture carries its own database operations; contract faults cannot alter
// another fixture or the process attachment registry.
type databaseOperations struct {
	source          func() (*database_migrations.Source, error)
	create          func(context.Context, string, string, string, func() error) (bool, error)
	adopt           func(context.Context, string, string, string, func() error) (bool, error)
	drop            func(context.Context, string, string, func(postgrescleanup.DropAttempt)) error
	migrate         func(context.Context, *sql.DB, *database_migrations.Source) error
	openMigration   func(context.Context, string, postgres.Purpose) (*sql.DB, error)
	applyThrough    func(context.Context, *sql.DB, *database_migrations.Source, int64) error
	rollbackThrough func(context.Context, *sql.DB, *database_migrations.Source, int64) error
}

func defaultDatabaseOperations() databaseOperations {
	return databaseOperations{
		source:          dbmigrations.Source,
		create:          createDatabase,
		adopt:           adoptSeedTemplate,
		drop:            postgrescleanup.DropOwnedDatabaseWithObservation,
		migrate:         database_migrations.Apply,
		openMigration:   OpenPurposeDatabase,
		applyThrough:    applyCanonicalMigrationsThrough,
		rollbackThrough: rollbackCanonicalMigrationsThrough,
	}
}
func (h *Harness) databaseOperations() databaseOperations {
	if h.operations != nil {
		return *h.operations
	}
	return defaultDatabaseOperations()
}

// ActiveConnections counts the sessions other than its own that are
// connected to each named database of the cluster adminDSN reaches. A
// database with none is absent from the result. The test services ask it
// before they remove a browser fixture's database: the statement is the
// PostgreSQL package's, as every statement the services run is (G133).
func ActiveConnections(ctx context.Context, adminDSN string, databases []string) (map[string]int, error) {
	admin, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres admin handle: %w", err)
	}
	defer admin.Close()
	rows, err := admin.QueryContext(ctx, `SELECT datname, count(*) FROM pg_stat_activity WHERE datname = ANY($1) AND pid <> pg_backend_pid() GROUP BY datname ORDER BY datname`, databases)
	if err != nil {
		return nil, fmt.Errorf("query postgres connections: %w", err)
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var name string
		var count int
		if err := rows.Scan(&name, &count); err != nil {
			return nil, fmt.Errorf("scan postgres connections: %w", err)
		}
		if count > 0 {
			counts[name] = count
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read postgres connections: %w", err)
	}
	return counts, nil
}
