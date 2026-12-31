package database_migrations_test

import (
	"database/sql"
	"strings"
	"testing"

	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

const reversibleLaterMigration = `-- +goose Up
ALTER TABLE public.users ADD COLUMN later_probe text;
UPDATE public.users SET later_probe = display_name;
ALTER TABLE public.users ALTER COLUMN later_probe SET NOT NULL;
CREATE INDEX users_later_probe_idx ON public.users USING btree (later_probe);
-- +goose Down
DROP INDEX public.users_later_probe_idx;
ALTER TABLE public.users DROP COLUMN later_probe;
`

// The next migration runs on a database that holds data. A step that fails
// leaves nothing of itself, keeps the steps before it, and can run again when
// its cause is gone.
func TestLaterMigrationOnPopulatedBaseline_Integration(t *testing.T) {
	ctx := t.Context()
	harness := pgtest.Start(t)
	db := harness.MigrationDatabaseT(t).SQL()
	pool := openSchemaReadinessPoolForDatabase(t, harness.AdminDSN(), migrationScratchDatabaseName(t, db))
	head := canonicalRepositoryHead(t)
	addLaterMigrationUsers(t, db)
	later := laterCatalog(t, reversibleLaterMigration, `-- +goose Up
CREATE TABLE public.later_table (id bigint CONSTRAINT later_table_pkey PRIMARY KEY);
ALTER TABLE public.users ADD CONSTRAINT users_later_probe_ck CHECK (later_probe <> 'Refused');
-- +goose Down
ALTER TABLE public.users DROP CONSTRAINT users_later_probe_ck;
DROP TABLE public.later_table;
`)

	requireExternalMigrationFailureReason(t, database_migrations.Apply(ctx, db, later), "schema_migration_execution_failed")
	assertMigrationHead(t, db, head+1)
	assertCount(t, db, `SELECT count(*) FROM public.users WHERE later_probe = display_name`, 2)
	assertCount(t, db, `SELECT count(*) FROM pg_catalog.pg_class WHERE relname = 'later_table'`, 0)
	requireNoMigrationAdvisoryLocks(t, db)
	// A server of either release refuses the database between the two.
	requireSchemaReadinessDiagnostic(t, database_migrations.EnsureSchemaReady(ctx, pool, canonicalMigrationSource(t)), "schema_version_ahead")
	requireSchemaReadinessDiagnostic(t, database_migrations.EnsureSchemaReady(ctx, pool, later), "schema_migration_required")

	if _, err := db.ExecContext(ctx, `UPDATE public.users SET later_probe = 'Accepted' WHERE later_probe = 'Refused'`); err != nil {
		t.Fatal(err)
	}
	applySource(t, db, later)
	assertMigrationHead(t, db, head+2)
	if err := database_migrations.EnsureSchemaReady(ctx, pool, later); err != nil {
		t.Fatalf("completed later catalog is not ready: %v", err)
	}
	ledger := migrationLedger(t, db)
	applySource(t, db, later)
	if repeated := migrationLedger(t, db); repeated != ledger {
		t.Fatalf("a repeated apply changed the ledger:\n%s\n%s", ledger, repeated)
	}
	assertCount(t, db, `SELECT count(*) FROM public.goose_db_version WHERE is_applied`, int(head)+3)
}

// The first migration has no way back. The attempt changes no object, no row
// and no ledger entry, and its error names no data.
func TestBaselineDownRefuses_Integration(t *testing.T) {
	db := pgtest.Start(t).MigrationDatabaseT(t).SQL()
	source := laterCatalog(t)
	if err := moveTo(t, db, source, 1); err != nil {
		t.Fatal(err)
	}
	addLaterMigrationUsers(t, db)
	before, ledger := semanticCatalogState(t, db), migrationLedger(t, db)
	for range 2 {
		err := moveTo(t, db, source, 0)
		if err == nil || !strings.Contains(err.Error(), "ERROR: schema_baseline_down_refused (SQLSTATE 0A000)") || strings.Contains(err.Error(), "example.test") {
			t.Fatalf("baseline Down answered %v", err)
		}
		requireSameCatalog(t, before, semanticCatalogState(t, db))
		if after := migrationLedger(t, db); after != ledger {
			t.Fatalf("the refused Down changed the ledger:\n%s\n%s", ledger, after)
		}
	}
	assertCount(t, db, `SELECT count(*) FROM public.users`, 2)
}

// TestCatalogRollbackAndForwardTraversal_Integration takes every version after
// the first up, down and up again. Its Down must restore the schema that its Up
// found. Two synthetic versions keep the proof running while the canonical
// catalog has no later version.
func TestCatalogRollbackAndForwardTraversal_Integration(t *testing.T) {
	db := pgtest.Start(t).EmptyMigrationDatabaseT(t).SQL()
	source := laterCatalog(t, reversibleLaterMigration, `-- +goose Up
CREATE TABLE public.later_table (id bigint CONSTRAINT later_table_pkey PRIMARY KEY);
-- +goose Down
DROP TABLE public.later_table;
`)
	head := canonicalRepositoryHead(t) + 2
	move := func(version int64) {
		t.Helper()
		if err := moveTo(t, db, source, version); err != nil {
			t.Fatalf("move to version %d: %v", version, err)
		}
		assertMigrationHead(t, db, version)
	}
	move(1)
	for version := int64(2); version <= head; version++ {
		before := semanticCatalogState(t, db)
		move(version)
		move(version - 1)
		requireSameSchema(t, before, semanticCatalogState(t, db))
		move(version)
	}
	for version := head - 1; version >= 1; version-- {
		move(version)
	}
}

// TestScratchRollbackPreservesCompletedSteps_Integration covers Core 04 AC-542:
// each step of a rollback commits by itself, so a later step that fails or
// refuses leaves the Down of the step before it applied.
func TestScratchRollbackPreservesCompletedSteps_Integration(t *testing.T) {
	for _, test := range []struct{ name, down string }{
		{"failing", "DROP TABLE public.later_first;"},
		{"refusing", "-- +goose StatementBegin\nDO $$ BEGIN RAISE EXCEPTION 'step refuses'; END $$;\n-- +goose StatementEnd"},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := pgtest.Start(t).EmptyMigrationDatabaseT(t).SQL()
			source := laterCatalog(t,
				"-- +goose Up\nCREATE TABLE public.later_first (id bigint);\n-- +goose Down\n"+test.down+"\n",
				"-- +goose Up\nCREATE TABLE public.later_second (id bigint);\n-- +goose Down\nDROP TABLE public.later_second;\n")
			applySource(t, db, source)
			stop := canonicalRepositoryHead(t) + 1
			if _, err := db.ExecContext(t.Context(), `CREATE VIEW public.rollback_step_probe AS SELECT count(*) AS counted FROM public.later_first`); err != nil {
				t.Fatal(err)
			}
			if err := moveTo(t, db, source, stop-1); err == nil {
				t.Fatalf("the Down of version %d succeeded", stop)
			}
			assertMigrationHead(t, db, stop)
			assertCount(t, db, `SELECT count(*) FROM pg_catalog.pg_class WHERE relname IN ('later_first', 'later_second')`, 1)
			state, ledger := semanticCatalogState(t, db), migrationLedger(t, db)
			if err := moveTo(t, db, source, stop-1); err == nil {
				t.Fatalf("the repeated Down of version %d succeeded", stop)
			}
			requireSameCatalog(t, state, semanticCatalogState(t, db))
			if ledger != migrationLedger(t, db) {
				t.Fatalf("the failing Down of version %d changed the ledger", stop)
			}
		})
	}
}

func addLaterMigrationUsers(t testing.TB, db *sql.DB) {
	t.Helper()
	if _, err := db.ExecContext(t.Context(), `INSERT INTO public.users(email,display_name,password_hash) VALUES ('accepted@example.test','Accepted','unused'),('refused@example.test','Refused','unused')`); err != nil {
		t.Fatal(err)
	}
}
