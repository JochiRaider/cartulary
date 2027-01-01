package database_migrations_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	postgres "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestApplyCancelsLongRunningMigration(t *testing.T) {
	harness := pgtest.Start(t)
	db := harness.EmptyMigrationDatabaseT(t).SQL()
	source := smallCatalog(t, "SELECT pg_sleep(60);\n"+emptyDown)
	admission := admissionHandle(t, db)
	// Only an administrator sees what another session waits for.
	admin := openAdminDatabase(t, harness.AdminDSN(), migrationScratchDatabaseName(t, db))
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- postgres.Apply(ctx, db, admission, source, emptyCryptoDependencies) }()
	for running := false; !running; {
		if err := admin.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND wait_event = 'PgSleep')`).Scan(&running); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-result:
			t.Fatalf("migration ended before its long statement: %v", err)
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	err := <-result
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation migration error, got %v", err)
	}
	requireExternalMigrationFailureReason(t, err, "schema_migration_execution_failed")
	requireNoMigrationAdvisoryLocks(t, db)
}

// The migration runs once, under both locks: its own session holds one, and the
// admission session holds the other.
func TestConcurrentApplyLocking(t *testing.T) {
	for iteration := range 3 {
		t.Run(fmt.Sprintf("iteration-%d", iteration+1), func(t *testing.T) {
			db := pgtest.Start(t).EmptyMigrationDatabaseT(t).SQL()
			source := smallCatalog(t, `-- +goose StatementBegin
DO $$
BEGIN
    IF NOT pg_advisory_unlock(4097083626::bigint) THEN
        RAISE EXCEPTION 'execution lock missing';
    END IF;
    PERFORM pg_advisory_lock(4097083626::bigint);
    IF pg_try_advisory_lock(4097083627::bigint) THEN
        RAISE EXCEPTION 'admission lock missing';
    END IF;
END
$$;
-- +goose StatementEnd
SELECT pg_sleep(0.15);
CREATE TABLE migration_lock_probe (singleton boolean PRIMARY KEY);
INSERT INTO migration_lock_probe (singleton) VALUES (true);
-- +goose Down
DROP TABLE migration_lock_probe;
`)
			start, errorsByApply := make(chan struct{}), make([]error, 2)
			var wait sync.WaitGroup
			for index := range errorsByApply {
				admission := admissionHandle(t, db)
				wait.Go(func() {
					<-start
					errorsByApply[index] = postgres.Apply(t.Context(), db, admission, source, emptyCryptoDependencies)
				})
			}
			close(start)
			wait.Wait()
			if err := errors.Join(errorsByApply...); err != nil {
				t.Fatalf("concurrent apply: %v", err)
			}
			assertMigrationHead(t, db, 1)
			assertCount(t, db, `SELECT count(*) FROM migration_lock_probe`, 1)
			requireNoMigrationAdvisoryLocks(t, db)
		})
	}
}

// Another process may hold either lock. Waiting for it ends with the context,
// leaves the database as it was, and a new attempt succeeds.
func TestApplyCancellationWhileWaitingForLock(t *testing.T) {
	for name, key := range map[string]int64{"migration lock": 4097083626, "admission lock": 4097083627} {
		t.Run(name, func(t *testing.T) {
			db := pgtest.Start(t).EmptyMigrationDatabaseT(t).SQL()
			applySource(t, db, ledgerCatalog(t, 1))
			holder, err := db.Conn(t.Context())
			if err != nil {
				t.Fatalf("open lock holder: %v", err)
			}
			defer holder.Close()
			if _, err := holder.ExecContext(t.Context(), `SELECT pg_advisory_lock($1)`, key); err != nil {
				t.Fatalf("hold lock: %v", err)
			}
			unlock := migrationFixtureUnlock(holder, key)
			defer func() {
				if err := unlock(); err != nil {
					t.Errorf("settle lock holder: %v", err)
				}
			}()

			source, admission := ledgerCatalog(t, 2), admissionHandle(t, db)
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			err = postgres.Apply(ctx, db, admission, source, emptyCryptoDependencies)
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("lock wait did not retain deadline identity: %v", err)
			}
			requireExternalMigrationFailureReason(t, err, "migration_lock_acquisition_failed")
			assertMigrationHead(t, db, 1)

			if err := unlock(); err != nil {
				t.Fatalf("release lock: %v", err)
			}
			applySource(t, db, source)
			assertMigrationHead(t, db, 2)
		})
	}
}

func TestApplyExecutionFailureIsSafeAndReleasesLock(t *testing.T) {
	postgresHarness := pgtest.Start(t)
	db := postgresHarness.EmptyMigrationDatabaseT(t).SQL()
	source := smallCatalog(t, "SELECT secret_bind_payload FROM deliberately_missing_sensitive_relation;\n"+emptyDown)

	err := migrate(t, db, source)
	requireExternalMigrationFailureReason(t, err, "schema_migration_execution_failed")
	for _, forbidden := range []string{"secret_bind_payload", "deliberately_missing_sensitive_relation", "00001_first.sql"} {
		if strings.Contains(err.Error(), forbidden) {
			t.Fatalf("safe migration error disclosed %q: %q", forbidden, err.Error())
		}
	}
	requireNoMigrationAdvisoryLocks(t, db)
}

func TestApplyPreflightFailureReleasesLock(t *testing.T) {
	postgresHarness := pgtest.Start(t)
	db := postgresHarness.MigrationDatabaseT(t).SQL()
	if _, err := db.ExecContext(context.Background(), `UPDATE schema_migration_lineage SET lineage_id = 'historical.private.v1'`); err != nil {
		t.Fatalf("seed historical lineage: %v", err)
	}
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatalf("load canonical migration source: %v", err)
	}

	err = migrate(t, db, source)
	var remediation postgres.RemediationReporter
	if !errors.As(err, &remediation) {
		t.Fatalf("expected remediation reporter, got %T: %v", err, err)
	}
	if remediation.ReasonCode() != "historical_migration_lineage" {
		t.Fatalf("unexpected remediation reason: %q", remediation.ReasonCode())
	}
	requireNoMigrationAdvisoryLocks(t, db)
}

func TestApplyFailedPostconditionReleasesLock(t *testing.T) {
	postgresHarness := pgtest.Start(t)
	db := postgresHarness.EmptyMigrationDatabaseT(t).SQL()
	source := smallCatalog(t, emptyDown, `-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION suppress_migration_version() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RETURN NULL;
END
$$;
-- +goose StatementEnd
CREATE TRIGGER suppress_migration_version
BEFORE INSERT ON goose_db_version
FOR EACH ROW
WHEN (NEW.version_id = 2)
EXECUTE FUNCTION suppress_migration_version();
-- +goose Down
DROP FUNCTION suppress_migration_version();
`)

	err := migrate(t, db, source)
	requireExternalMigrationFailureReason(t, err, "schema_migration_postcondition_failed")
	requireNoMigrationAdvisoryLocks(t, db)
}

func assertMigrationHead(t testing.TB, db *sql.DB, want int64) {
	t.Helper()
	var head int64
	if err := db.QueryRowContext(t.Context(), `SELECT max(version_id) FROM public.goose_db_version WHERE is_applied`).Scan(&head); err != nil || head != want {
		t.Fatalf("migration head = %d, want %d: %v", head, want, err)
	}
}

func migrationLedger(t testing.TB, db *sql.DB) string {
	t.Helper()
	var ledger string
	if err := db.QueryRowContext(t.Context(), `SELECT jsonb_agg(to_jsonb(v) ORDER BY id)::text FROM public.goose_db_version v`).Scan(&ledger); err != nil {
		t.Fatal(err)
	}
	return ledger
}

func requireExternalMigrationFailureReason(t testing.TB, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected migration failure %q", want)
	}
	var failure postgres.MigrationFailure
	if !errors.As(err, &failure) {
		t.Fatalf("expected MigrationFailure, got %T: %v", err, err)
	}
	if failure.ReasonCode() != want || failure.Error() != want {
		t.Fatalf("migration failure = %q / %q, want %q", failure.ReasonCode(), failure.Error(), want)
	}
}

func requireNoMigrationAdvisoryLocks(t testing.TB, db *sql.DB) {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), `
SELECT COUNT(*)
FROM pg_locks
WHERE locktype = 'advisory'
  AND database = (SELECT oid FROM pg_database WHERE datname = current_database())
  AND granted
`).Scan(&count); err != nil {
		t.Fatalf("inspect migration advisory locks: %v", err)
	}
	if count != 0 {
		t.Fatalf("migration advisory locks remain: %d", count)
	}
}
