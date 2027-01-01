package database_migrations_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestCryptoAdmissionFreshConcurrentAndReadOnly_Integration(t *testing.T) {
	h := pgtest.Start(t)
	target := h.NewDatabaseT(t, "crypto-fresh")
	db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Close()
	// A one-connection work pool remains available while initializers wait on
	// the separate admission pool; there is no shared-pool exhaustion deadlock.
	db.SetMaxOpenConns(1)
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- migrations.Apply(ctx, db, guard, source, emptyCryptoDependencies)
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var count int
	var format string
	if err := db.QueryRowContext(ctx, `SELECT count(*),min(format_id) FROM public.application_crypto_format`).Scan(&count, &format); err != nil {
		t.Fatal(err)
	}
	if count != 1 || format != migrations.ApplicationCryptoFormat {
		t.Fatalf("identity %d %q", count, format)
	}
	reader, err := pgx.Connect(ctx, target.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close(ctx)
	if _, err := reader.Exec(ctx, "SET default_transaction_read_only = on"); err != nil {
		t.Fatal(err)
	}
	if err := migrations.RequireApplicationCryptoFormat(ctx, reader); err != nil {
		t.Fatalf("read-only admission: %v", err)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("borrowed database closed: %v", err)
	}
	// With identity removed, a fully applied database cannot be stamped on retry.
	if _, err := db.ExecContext(ctx, `DELETE FROM public.application_crypto_format`); err != nil {
		t.Fatal(err)
	}
	if err := migrations.RequireApplicationCryptoFormat(ctx, reader); !errors.Is(err, migrations.ErrIncompatibleCryptoState) {
		t.Fatalf("read-only missing identity: %v", err)
	}
	if err := migrations.Apply(ctx, db, guard, source, emptyCryptoDependencies); !errors.Is(err, migrations.ErrIncompatibleCryptoState) {
		t.Fatalf("missing identity = %v", err)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM public.application_crypto_format`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("rejection wrote identity: %d %v", count, err)
	}
}

func TestCryptoAdmissionExternalStateRecheck_Integration(t *testing.T) {
	h := pgtest.Start(t)
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	for _, rejectOn := range []int{1, 2} {
		t.Run(fmt.Sprint(rejectOn), func(t *testing.T) {
			target := h.NewDatabaseT(t, "external-state")
			db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer guard.Close()
			calls := 0
			inspect := func(context.Context) error {
				calls++
				if calls == rejectOn {
					return errors.New("retained storage")
				}
				return nil
			}
			if err := migrations.Apply(context.Background(), db, guard, source, inspect); !errors.Is(err, migrations.ErrIncompatibleCryptoState) {
				t.Fatalf("external rejection: %v", err)
			}
			if calls != rejectOn {
				t.Fatalf("inspections %d", calls)
			}
			var ledger bool
			if err := db.QueryRow(`SELECT to_regclass('public.goose_db_version') IS NOT NULL`).Scan(&ledger); err != nil {
				t.Fatal(err)
			}
			if rejectOn == 1 && ledger {
				t.Fatal("retained storage triggered database mutation")
			}
			if rejectOn == 2 {
				var count int
				if err := db.QueryRow(`SELECT count(*) FROM public.application_crypto_format`).Scan(&count); err != nil || count != 0 {
					t.Fatalf("published identity: %d %v", count, err)
				}
			}
		})
	}
}

func TestCryptoAdmissionRejectsRetainedState_Integration(t *testing.T) {
	h := pgtest.Start(t)
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE TABLE public.crypto_partial (id integer)`,
		`CREATE TABLE public.goose_db_version (id integer)`,
		`CREATE TABLE public.application_crypto_format (singleton boolean,format_id text); INSERT INTO public.application_crypto_format VALUES (true,'old')`,
	} {
		target := h.NewDatabaseT(t, "crypto-retained")
		db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
		if err != nil {
			t.Fatal(err)
		}
		func() {
			defer db.Close()
			guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer guard.Close()
			ctx := context.Background()
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatal(err)
			}
			if err := migrations.Apply(ctx, db, guard, source, emptyCryptoDependencies); !errors.Is(err, migrations.ErrIncompatibleCryptoState) {
				t.Fatalf("retained state = %v", err)
			}
			var lineage bool
			if err := db.QueryRowContext(ctx, `SELECT to_regclass('public.schema_migration_lineage') IS NOT NULL`).Scan(&lineage); err != nil || lineage {
				t.Fatalf("rejection mutated schema: %t %v", lineage, err)
			}
		}()
	}
}

func TestCryptoAdmissionCanceledEmptyRetry_Integration(t *testing.T) {
	h := pgtest.Start(t)
	target := h.NewDatabaseT(t, "crypto-empty-retry")
	db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Close()
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := migrations.Apply(ctx, db, guard, source, emptyCryptoDependencies); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation = %v", err)
	}
	if err := migrations.Apply(context.Background(), db, guard, source, emptyCryptoDependencies); err != nil {
		t.Fatalf("empty retry = %v", err)
	}
}

// The database of every earlier release is cryptographically admitted, so this
// is the state in which the migrate command meets one.
func TestCryptoAdmissionOfAdmittedDatabase_Integration(t *testing.T) {
	h := pgtest.Start(t)
	canonical := canonicalMigrationSource(t)
	later := laterCatalog(t, reversibleLaterMigration)
	head := canonicalRepositoryHead(t)
	const earlier = `UPDATE public.schema_migration_lineage SET lineage_id = 'cartulary.prod_ddl_rebaseline.v5';`
	for _, test := range []struct {
		name, change string
		refusedFrom  int64
	}{
		{name: "current lineage", change: `SELECT 1`},
		{name: "earlier lineage at the baseline version", change: earlier, refusedFrom: head},
		{name: "earlier lineage above the head", change: earlier + `
INSERT INTO public.goose_db_version (version_id, is_applied) SELECT version, true FROM generate_series((SELECT max(version_id) + 1 FROM public.goose_db_version), 65) AS version;`, refusedFrom: 65},
	} {
		t.Run(test.name, func(t *testing.T) {
			target := h.NewDatabaseT(t, "crypto-admitted")
			db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer guard.Close()
			migrateWith := func(source *migrations.Source) error {
				return migrations.Apply(t.Context(), db, guard, source, emptyCryptoDependencies)
			}
			if err := migrateWith(canonical); err != nil {
				t.Fatal(err)
			}
			if _, err := db.ExecContext(t.Context(), test.change); err != nil {
				t.Fatal(err)
			}
			if test.refusedFrom != 0 {
				report := requireRefusedUnchanged(t, db, func() error { return migrateWith(later) })
				if report.FromVersion != test.refusedFrom || report.ToVersion != head+1 {
					t.Fatalf("unexpected remediation range: %#v", report)
				}
				return
			}
			if err := migrateWith(later); err != nil {
				t.Fatalf("pending migration refused: %v", err)
			}
			assertMigrationHead(t, db, head+1)
			assertCount(t, db, `SELECT count(*) FROM public.application_crypto_format`, 1)
			requireNoMigrationAdvisoryLocks(t, db)
		})
	}
}

func TestCryptoAdmissionInterruptedInitializationRejectsRetry_Integration(t *testing.T) {
	h := pgtest.Start(t)
	for name, failing := range map[string]*migrations.Source{
		"first statement":        smallCatalog(t, "SELECT 1 / 0;\n"+emptyDown),
		"after the whole schema": baselineFailingAtItsEnd(t),
	} {
		t.Run(name, func(t *testing.T) {
			target := h.NewDatabaseT(t, "crypto-interrupted")
			db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer guard.Close()
			ctx := context.Background()
			if err := migrations.Apply(ctx, db, guard, failing, emptyCryptoDependencies); err == nil {
				t.Fatal("failed migration admitted")
			}
			requireLedgerAlone(t, db)
			canonical, err := dbmigrations.Source()
			if err != nil {
				t.Fatal(err)
			}
			if err := migrations.Apply(ctx, db, guard, canonical, emptyCryptoDependencies); !errors.Is(err, migrations.ErrIncompatibleCryptoState) {
				t.Fatalf("interrupted retry = %v", err)
			}
			requireLedgerAlone(t, db)
			probe, err := guard.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer probe.Close()
			var unlocked bool
			if err := probe.QueryRowContext(ctx, `SELECT pg_try_advisory_lock(4097083627::bigint)`).Scan(&unlocked); err != nil || !unlocked {
				t.Fatalf("lock not released: %v", err)
			}
			unlock := migrationFixtureUnlock(probe, 4097083627)
			defer func() {
				if err := unlock(); err != nil {
					t.Errorf("settle admission lock probe: %v", err)
				}
			}()
		})
	}
}

// requireLedgerAlone fails unless the public schema holds the empty migration
// ledger and nothing that a migration made. The ledger stays on purpose: it is
// what tells a later attempt that this database is not fresh.
func requireLedgerAlone(t *testing.T, db *sql.DB) {
	t.Helper()
	var ledger bool
	var applied, others int
	if err := db.QueryRowContext(t.Context(), `
SELECT to_regclass('public.goose_db_version') IS NOT NULL,
       (SELECT count(*) FROM pg_catalog.pg_class AS relation
         WHERE relation.relnamespace = 'public'::regnamespace AND relation.relname NOT LIKE 'goose_db_version%')
     + (SELECT count(*) FROM pg_catalog.pg_proc AS routine
         WHERE routine.pronamespace = 'public'::regnamespace
           AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_depend AS member
                            WHERE member.classid = 'pg_catalog.pg_proc'::regclass AND member.objid = routine.oid AND member.deptype = 'e'))`).Scan(&ledger, &others); err != nil {
		t.Fatal(err)
	}
	if !ledger || others != 0 {
		t.Fatalf("interrupted state ledger=%t, other objects=%d", ledger, others)
	}
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM public.goose_db_version WHERE version_id > 0`).Scan(&applied); err != nil || applied != 0 {
		t.Fatalf("interrupted ledger records %d versions: %v", applied, err)
	}
}

func TestCryptoAdmissionConnectionLossNeverPublishesIdentity_Integration(t *testing.T) {
	h := pgtest.Start(t)
	target := h.NewDatabaseT(t, "crypto-lost-admission")
	db, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	guard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Close()
	guard.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var pid int
	if err := guard.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	admin := openAdminDatabase(t, h.AdminDSN(), target.Name)
	holder, err := admin.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_lock(4097083626::bigint)`); err != nil {
		t.Fatal(err)
	}
	unlock := migrationFixtureUnlock(holder, 4097083626)
	defer func() {
		if err := unlock(); err != nil {
			t.Errorf("settle migration lock holder: %v", err)
		}
	}()
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- migrations.Apply(ctx, db, guard, source, emptyCryptoDependencies) }()
	settled := false
	defer func() {
		cancel()
		if err := unlock(); err != nil {
			t.Errorf("release lock before initializer settlement: %v", err)
		}
		if !settled {
			// Allow the owner's detached 30-second unlock budget to finish.
			timer := time.NewTimer(35 * time.Second)
			defer timer.Stop()
			select {
			case <-result:
			case <-timer.C:
				t.Error("initializer did not settle after cancellation")
			}
		}
	}()
	for {
		var present bool
		if err := admin.QueryRowContext(ctx, `SELECT to_regclass('public.goose_db_version') IS NOT NULL`).Scan(&present); err != nil {
			t.Fatal(err)
		}
		if present {
			break
		}
		select {
		case err := <-result:
			settled = true
			t.Fatalf("initialization ended before ledger: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if _, err := admin.ExecContext(ctx, `SELECT pg_terminate_backend($1)`, pid); err != nil {
		t.Fatal(err)
	}
	// The current attempt may finish schema work, but its lost admission session
	// cannot commit identity. Another initializer rejects before migration work.
	retryGuard, err := pgtest.OpenPurposeDatabase(t.Context(), target.DSN, postgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer retryGuard.Close()
	if err := migrations.Apply(ctx, db, retryGuard, source, emptyCryptoDependencies); !errors.Is(err, migrations.ErrIncompatibleCryptoState) {
		t.Fatalf("lost-session retry = %v", err)
	}
	if err := unlock(); err != nil {
		t.Fatal(err)
	}
	err = <-result
	settled = true
	if err == nil {
		t.Fatal("lost session published success")
	}
	var count int
	if err := admin.QueryRowContext(ctx, `SELECT count(*) FROM public.application_crypto_format`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("lost admission session published format identity")
	}
}

// The admission session writes the ledger, so a target stops looking empty while
// it is still excluded. Here the work pool has no free session at that time.
func TestCryptoAdmissionOwnsTheLedger_Integration(t *testing.T) {
	h := pgtest.Start(t)
	db := h.EmptyMigrationDatabaseT(t).SQL()
	db.SetMaxOpenConns(1)
	admin := openAdminDatabase(t, h.AdminDSN(), migrationScratchDatabaseName(t, db))
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	admission, source, result := admissionHandle(t, db), ledgerCatalog(t, 1), make(chan error, 1)
	taken := make(chan *sql.Conn, 1)
	takeWorkSession := sync.OnceValue(func() error {
		session, err := db.Conn(ctx)
		taken <- session
		return err
	})
	go func() {
		result <- migrations.Apply(ctx, db, admission, source, func(context.Context) error { return takeWorkSession() })
	}()
	session := <-taken
	if session == nil {
		t.Fatal(<-result)
	}
	defer session.Close()
	for present := false; !present; time.Sleep(10 * time.Millisecond) {
		if err := admin.QueryRowContext(ctx, `SELECT to_regclass('public.goose_db_version') IS NOT NULL`).Scan(&present); err != nil {
			t.Fatalf("the admission session wrote no ledger: %v", err)
		}
	}
	if err := session.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	assertMigrationHead(t, db, 1)
}

// A migration that waits for its own lock has been admitted already. What
// happens to the database or to the admission session in the meantime must
// still decide the result.
func TestApplyWhileItsTargetChanges_Integration(t *testing.T) {
	for _, test := range []struct {
		name, interfere string
		reason          string
		head            int64
	}{
		{"lineage changed", `UPDATE public.schema_migration_lineage SET lineage_id = 'cartulary.prod_ddl_rebaseline.v5'`, "historical_migration_lineage", 1},
		{"admission session lost", `SELECT pg_terminate_backend(pid) FROM pg_locks WHERE locktype = 'advisory' AND granted AND objid = 4097083627 AND database = (SELECT oid FROM pg_database WHERE datname = current_database())`, "migration_database_unavailable", 2},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := pgtest.Start(t)
			db := h.EmptyMigrationDatabaseT(t).SQL()
			applySource(t, db, ledgerCatalog(t, 1))
			admin := openAdminDatabase(t, h.AdminDSN(), migrationScratchDatabaseName(t, db))
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			holder, err := admin.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer holder.Close()
			if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_lock(4097083626::bigint)`); err != nil {
				t.Fatal(err)
			}
			source, admission, result := ledgerCatalog(t, 2), admissionHandle(t, db), make(chan error, 1)
			go func() { result <- migrations.Apply(ctx, db, admission, source, emptyCryptoDependencies) }()
			// The session that asks for the migration lock is not the one that
			// holds the admission lock.
			for waiting := false; !waiting; {
				if err := admin.QueryRowContext(ctx, `
SELECT EXISTS (SELECT 1 FROM pg_stat_activity AS session
                WHERE session.datname = current_database() AND session.pid <> pg_backend_pid()
                  AND session.query LIKE '%pg_try_advisory_lock%'
                  AND EXISTS (SELECT 1 FROM pg_locks AS held
                               WHERE held.locktype = 'advisory' AND held.granted AND held.objid = 4097083627
                                 AND held.database = session.datid AND held.pid <> session.pid))`).Scan(&waiting); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-result:
					t.Fatalf("migration did not wait: %v", err)
				case <-time.After(10 * time.Millisecond):
				}
			}
			if _, err := admin.ExecContext(ctx, test.interfere); err != nil {
				t.Fatal(err)
			}
			if err := migrationFixtureUnlock(holder, 4097083626)(); err != nil {
				t.Fatal(err)
			}
			var failure migrations.MigrationFailure
			if err := <-result; !errors.As(err, &failure) || failure.ReasonCode() != test.reason {
				t.Fatalf("migration answered %v, want %s", err, test.reason)
			}
			assertMigrationHead(t, db, test.head)
			requireNoMigrationAdvisoryLocks(t, db)
		})
	}
}

func emptyCryptoDependencies(context.Context) error { return nil }
