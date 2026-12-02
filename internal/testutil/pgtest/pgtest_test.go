package pgtest

import (
	"context"
	"database/sql"
	"errors"
	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescleanup"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"strings"
	"testing"
)

func TestPrepareIsolatedDatabaseTReturnsMigratedDatabase(t *testing.T) {
	harness := Start(t)
	testDB := harness.PrepareIsolatedDatabaseT(t, "bootstrap_t")
	// The test services ask the cleanup package how many sessions hold
	// a fixture's database before they remove it (G133): one held session
	// counts, the asking session does not, and an absent database has none.
	held, err := sql.Open("pgx", testDB.DSN)
	if err != nil {
		t.Fatalf("open held session: %v", err)
	}
	if err := held.PingContext(context.Background()); err != nil {
		t.Fatalf("hold a session: %v", err)
	}
	counts, err := postgrescleanup.ActiveConnections(context.Background(), harness.AdminDSN(), []string{testDB.Name, "cartulary_absent_database"})
	_ = held.Close()
	if err != nil || counts[testDB.Name] < 1 || len(counts) != 1 {
		t.Fatalf("active connections = %v, %v; want the held session of %s only", counts, err, testDB.Name)
	}

	db, err := sql.Open("pgx", testDB.DSN)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	var exists bool
	if err := db.QueryRowContext(context.Background(), `
SELECT EXISTS (
    SELECT 1
    FROM information_schema.tables
    WHERE table_schema = 'public' AND table_name = 'users'
)`).Scan(&exists); err != nil {
		t.Fatalf("query users table: %v", err)
	}
	if !exists {
		t.Fatal("expected PrepareIsolatedDatabaseT to return a migrated database")
	}
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatalf("load canonical migration source: %v", err)
	}
	inspection, err := database_migrations.InspectSource(source)
	if err != nil {
		t.Fatalf("inspect canonical migration source: %v", err)
	}
	var applied int64
	if err := db.QueryRowContext(context.Background(), `SELECT max(version_id) FROM public.goose_db_version WHERE is_applied`).Scan(&applied); err != nil || applied != inspection.MaxVersion {
		t.Fatalf("applied migration version = %d, %v; want canonical %d", applied, err, inspection.MaxVersion)
	}
	var format string
	if err := db.QueryRowContext(context.Background(), `SELECT format_id FROM public.application_crypto_format WHERE singleton`).Scan(&format); err != nil || format != database_migrations.ApplicationCryptoFormat {
		t.Fatalf("fresh fixture format admission = %q, %v", format, err)
	}
}

func TestBeginRollbackDBTIsolatesRowsPerTransaction(t *testing.T) {
	harness := Start(t)
	var originalRole, originalReplicationRole string

	t.Run("insert rows inside rollback fixture", func(t *testing.T) {
		db := harness.BeginRollbackDBT(t, "rollback-db")
		if err := db.QueryRow(context.Background(), `SELECT current_user, current_setting('session_replication_role')`).Scan(&originalRole, &originalReplicationRole); err != nil {
			t.Fatalf("read initial transaction roles: %v", err)
		}
		if _, err := db.Exec(context.Background(), `INSERT INTO users (email, display_name, password_hash, mfa_required) VALUES ($1, $2, $3, false)`, "rollback@example.test", "Rollback", "hash"); err != nil {
			t.Fatalf("seed rollback transaction: %v", err)
		}
		// A committed nested transaction is only a released savepoint. Its writes
		// and transaction-local roles must not survive the outer fixture rollback.
		nested, err := db.BeginTx(context.Background(), pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin nested transaction: %v", err)
		}
		if _, err := nested.Exec(context.Background(), `INSERT INTO users (email, display_name, password_hash, mfa_required) VALUES ($1, $2, $3, false)`, "nested-rollback@example.test", "Nested rollback", "hash"); err != nil {
			t.Fatalf("seed nested transaction: %v", err)
		}
		if err := nested.Commit(context.Background()); err != nil {
			t.Fatalf("commit nested savepoint: %v", err)
		}
		for _, statement := range []string{`SET LOCAL ROLE cartulary_recovery`, `SET LOCAL session_replication_role = replica`} {
			if _, err := db.Exec(context.Background(), statement); err != nil {
				t.Fatalf("set transaction-local state: %v", err)
			}
		}
	})

	t.Run("next rollback fixture starts clean", func(t *testing.T) {
		db := harness.BeginRollbackDBT(t, "rollback-db")
		var count int
		if err := db.QueryRow(context.Background(), `SELECT COUNT(*) FROM users WHERE email IN ($1, $2)`, "rollback@example.test", "nested-rollback@example.test").Scan(&count); err != nil {
			t.Fatalf("count rollback rows: %v", err)
		}
		if count != 0 {
			t.Fatalf("expected rollback fixture to discard rows, got %d", count)
		}
		var role, replicationRole string
		if err := db.QueryRow(context.Background(), `SELECT current_user, current_setting('session_replication_role')`).Scan(&role, &replicationRole); err != nil {
			t.Fatalf("read next borrower's transaction roles: %v", err)
		}
		if role != originalRole || replicationRole != originalReplicationRole {
			t.Fatalf("transaction-local state leaked: role=%q replication=%q", role, replicationRole)
		}
	})

	scope, ok, err := suiteservices.Summarize(nil)
	if err != nil {
		t.Fatalf("summarize suite service events: %v", err)
	}
	if !ok {
		t.Fatal("expected suite service summary")
	}
	transactionCount := 0
	for _, activity := range scope.Fixture.ByTest {
		if !strings.HasPrefix(activity.TestName, t.Name()+"/") {
			continue
		}
		if activity.Operation == "database-reset" {
			t.Fatalf("rollback fixture must not emit database-reset activity: %#v", activity)
		}
		if activity.Operation == "transaction" && activity.FixturePolicy == postgresFixturePolicyTransaction {
			transactionCount += activity.Count
		}
	}
	if transactionCount != 2 {
		t.Fatalf("expected two attributed rollback transaction events, got %d", transactionCount)
	}
}

// A clone that fails belongs to the harness that tried it. Ownership is
// confirmed before any statement follows the creation, so the harness removes
// exactly the database it created: a peer keeps serving, an existing database
// is never replaced, and a copy that never existed grants no ownership.
func TestFailedClonePreparationSettlesOnlyItsOwnDatabase(t *testing.T) {
	shared := Start(t)
	ctx := t.Context()
	// Each fault below quarantines the harness it is injected into. A private
	// admission of the process binding keeps the fault, and that quarantine,
	// out of the attachment other tests in this process borrow.
	private := func(t *testing.T) *Harness {
		t.Helper()
		h, err := newAttachmentRegistry().attach(ctx, processFixtureInputs())
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	// A private harness counts its databases from one, so a tag keeps its
	// names apart from those of every other harness on the generation.
	tag := strings.ReplaceAll(uuid.NewString(), "-", "")[:8]
	admin, err := sql.Open("pgx", shared.AdminDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	exists := func(t *testing.T, name string) bool {
		t.Helper()
		var present bool
		if err := admin.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=$1)`, name).Scan(&present); err != nil {
			t.Fatal(err)
		}
		return present
	}
	peer, err := shared.PrepareDatabase(ctx, "clone_failure_peer_"+tag)
	if err != nil {
		t.Fatal(err)
	}
	shared.registerDatabaseCleanupT(t, peer.Name, suiteservices.FixtureReusePerTest, fixtureAttributionFor(t, "pgtest"))
	peerDB, err := sql.Open("pgx", peer.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peerDB.Close() })
	if err := peerDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}

	t.Run("failed_finalization_removes_only_its_created_database", func(t *testing.T) {
		failed := private(t)
		dbOps := defaultDatabaseOperations()
		failed.operations = &dbOps
		injected := errors.New("injected clone finalization failure")
		dbOps.create = func(ctx context.Context, adminDSN, name, template string, confirmed func() error) (bool, error) {
			return cloneDatabase(ctx, adminDSN, name, template, func(ctx context.Context, connection *sql.Conn, target string) error {
				if err := confirmed(); err != nil {
					return err
				}
				if !failed.ownsDatabase(target) {
					t.Fatal("provisioning preceded confirmed ownership")
				}
				var connects bool
				if err := connection.QueryRowContext(ctx, `SELECT datallowconn FROM pg_database WHERE datname=$1`, target).Scan(&connects); err != nil || connects {
					t.Fatal("unpublished clone allowed connections", connects, err)
				}
				return injected
			})
		}
		name := failed.nextDatabaseName("failed_preparation_" + tag)
		err := failed.createDatabase(ctx, name, failed.templateDB, suiteservices.FixtureReusePerTest, fixtureAttribution{})
		if !errors.Is(err, injected) {
			t.Fatalf("lost preparation failure: %v", err)
		}
		if exists(t, name) {
			t.Fatal("failed preparation leaked its created database")
		}
		if err := peerDB.PingContext(ctx); err != nil {
			t.Fatalf("failed acquisition removed an existing peer: %v", err)
		}
	})
	t.Run("existing_database_is_not_replaced", func(t *testing.T) {
		existing := private(t)
		if err := existing.createDatabase(ctx, peer.Name, existing.templateDB, suiteservices.FixtureReusePerTest, fixtureAttribution{}); err == nil {
			t.Fatal("template copy replaced an existing database")
		}
		if existing.ownsDatabase(peer.Name) {
			t.Fatal("failed copy acquired ownership of an existing database")
		}
		if err := peerDB.PingContext(ctx); err != nil {
			t.Fatalf("failed copy disturbed the existing database: %v", err)
		}
	})
	t.Run("missing_template_grants_no_ownership", func(t *testing.T) {
		// A failed copy must not publish a database or acquire ownership of it.
		missing := private(t)
		name := missing.nextDatabaseName("failed_copy_" + tag)
		if err := missing.createDatabase(ctx, name, "ct_missing_preparation_template", suiteservices.FixtureReusePerTest, fixtureAttribution{}); err == nil {
			t.Fatal("missing template was accepted")
		}
		if present, owned := exists(t, name), missing.ownsDatabase(name); present || owned {
			t.Fatalf("failed template copy was published: exists=%v owned=%v", present, owned)
		}
	})
}
