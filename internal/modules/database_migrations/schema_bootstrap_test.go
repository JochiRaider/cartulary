package database_migrations_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestSchemaBootstrap_Integration(t *testing.T) {
	db := pgtest.Start(t).EmptyMigrationDatabaseT(t).SQL()
	source := canonicalMigrationSource(t)
	if err := migrate(t, db, source); err != nil {
		t.Fatalf("apply canonical head: %v", err)
	}
	if err := migrate(t, db, source); err != nil {
		t.Fatalf("repeat canonical head apply: %v", err)
	}
	assertCount(t, db, `SELECT COUNT(*) FROM schema_migration_lineage WHERE lineage_id = 'cartulary.prod_ddl_rebaseline.v6'`, 1)

	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("borrowed database handle was closed by migration apply: %v", err)
	}

	assertCount(t, db, `SELECT COUNT(*) FROM pg_extension WHERE extname IN ('pgcrypto', 'citext')`, 2)
	assertCount(t, db, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name IN ('users', 'deployment_bootstrap_state', 'deployment_admin_audit_events')`, 3)
}

func assertCount(t testing.TB, db *sql.DB, query string, want int) {
	t.Helper()

	var got int
	if err := db.QueryRowContext(context.Background(), query).Scan(&got); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	if got != want {
		t.Fatalf("unexpected count for %q: got %d want %d", query, got, want)
	}
}
