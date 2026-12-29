package database_migrations_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	postgres "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// The position of a database migrated to the head of the canonical source is
// the position of this release.
func TestSourcePositionIsTheCanonicalLineageAndHead(t *testing.T) {
	position, err := postgres.SourcePosition(canonicalMigrationSource(t))
	if err != nil {
		t.Fatalf("position of the canonical source: %v", err)
	}
	want := postgres.Position{LineageID: expectedCanonicalLineageID, Version: canonicalRepositoryHead(t)}
	if position != want {
		t.Fatalf("canonical source position got %+v want %+v", position, want)
	}
	_, err = postgres.SourcePosition(nil)
	requireExternalMigrationFailureReason(t, err, "migration_source_invalid")
	_, err = postgres.ReadPosition(context.Background(), nil)
	requireExternalMigrationFailureReason(t, err, "migration_database_unavailable")
}

// ReadPosition reports where a database stands and judges it against no
// source: a database behind the head or on another lineage has a position,
// and the caller holds it against the one it requires. A database whose
// ledger names no single position has none.
func TestReadPositionReadsTheLedgerOfADatabase(t *testing.T) {
	ctx := context.Background()
	head := canonicalRepositoryHead(t)

	t.Run("current head", func(t *testing.T) {
		testDB := pgtest.Start(t).PrepareIsolatedDatabaseT(t, "read-position-head")
		pool := openSchemaReadinessPool(t, testDB.DSN)
		position, err := postgres.ReadPosition(ctx, pool)
		want := postgres.Position{LineageID: expectedCanonicalLineageID, Version: head}
		if err != nil || position != want {
			t.Fatalf("position at the head got %+v, %v; want %+v", position, err, want)
		}
		source, err := postgres.SourcePosition(canonicalMigrationSource(t))
		if err != nil || source != position {
			t.Fatalf("a database at the head is at %+v, the source at %+v (%v)", position, source, err)
		}
		// The read is the same inside a transaction, where a capture reads it.
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if inside, err := postgres.ReadPosition(ctx, tx); err != nil || inside != want {
			t.Fatalf("position inside a transaction got %+v, %v; want %+v", inside, err, want)
		}
	})

	for _, test := range []struct {
		name    string
		through int64
		mutate  string
		want    postgres.Position
		reason  string
	}{
		{name: "behind the head", through: 2, want: postgres.Position{LineageID: expectedCanonicalLineageID, Version: 2}},
		{
			name: "another lineage", through: 1,
			mutate: `DELETE FROM schema_migration_lineage; INSERT INTO schema_migration_lineage (lineage_id, description) VALUES ('cartulary.legacy_line.v1', 'legacy test line')`,
			want:   postgres.Position{LineageID: "cartulary.legacy_line.v1", Version: 1},
		},
		{
			name: "above the head", through: 1,
			mutate: `INSERT INTO goose_db_version (version_id, is_applied) SELECT version, true FROM generate_series(2, $HEAD + 1) AS version`,
			want:   postgres.Position{LineageID: expectedCanonicalLineageID, Version: head + 1},
		},
		{name: "no migration applied", through: 1, mutate: `DELETE FROM goose_db_version WHERE version_id <> 0; DROP TABLE schema_migration_lineage`, reason: "schema_migration_required"},
		{name: "gap in the applied history", through: 3, mutate: `DELETE FROM goose_db_version WHERE version_id = 2`, reason: "schema_migration_history_invalid"},
		{name: "two lineages", through: 1, mutate: `INSERT INTO schema_migration_lineage (lineage_id, description) VALUES ('cartulary.legacy_line.v1', 'legacy test line')`, reason: "schema_migration_history_invalid"},
		{name: "no lineage recorded", through: 1, mutate: `DELETE FROM schema_migration_lineage`, reason: "schema_migration_history_invalid"},
		{name: "no lineage table", through: 1, mutate: `DROP TABLE schema_migration_lineage`, reason: "schema_migration_history_invalid"},
	} {
		t.Run(test.name, func(t *testing.T) {
			db, pool := migratedSchemaReadinessDatabase(t, "read-position", test.through)
			if test.mutate != "" {
				if _, err := db.ExecContext(ctx, replaceHead(test.mutate, head)); err != nil {
					t.Fatalf("prepare ledger: %v", err)
				}
			}
			position, err := postgres.ReadPosition(ctx, pool)
			if test.reason != "" {
				requireExternalMigrationFailureReason(t, err, test.reason)
				if position != (postgres.Position{}) {
					t.Fatalf("failed read returned position %+v", position)
				}
				return
			}
			if err != nil || position != test.want {
				t.Fatalf("position got %+v, %v; want %+v", position, err, test.want)
			}
		})
	}
}

// replaceHead writes the repository head into a ledger statement.
func replaceHead(statement string, head int64) string {
	return strings.ReplaceAll(statement, "$HEAD", strconv.FormatInt(head, 10))
}
