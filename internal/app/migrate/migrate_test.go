package migrate

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/platform/cryptography"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
)

func TestMigrateRunnerAcceptsOnlyExplicitUp(t *testing.T) {
	gotApply := false

	runner := newTestMigrateRunner(t)
	runner.apply = func(ctx context.Context, db, guard *sql.DB, source *database_migrations.Source, inspect func(context.Context) error) error {
		gotApply = true
		return nil
	}

	if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 0 {
		t.Fatalf("unexpected exit code: got %d want 0", exitCode)
	}
	if !gotApply {
		t.Fatal("migrate up did not invoke the typed apply operation")
	}
}

func TestMigrateRunnerRejectsUnsupportedGrammarBeforeConfiguration(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"up", "extra"},
		{"-command", "up"},
		{"up-to", "7"},
		{"down"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stderr := &bytes.Buffer{}
			runner := newTestMigrateRunner(t)
			runner.stderr = stderr
			runner.loadConfig = func() (configassembly.Loaded, error) {
				t.Fatal("invalid grammar loaded config")
				return configassembly.Loaded{}, nil
			}
			if exitCode := runner.runCLI(context.Background(), args); exitCode != 2 {
				t.Fatalf("exit code got %d want 2", exitCode)
			}
			if got := stderr.String(); got != "migrate_invocation_invalid\n" {
				t.Fatalf("invalid invocation got %q", got)
			}
		})
	}
}

func TestMigrateRunnerConfigLoadFailure(t *testing.T) {
	stderr := &bytes.Buffer{}
	runner := newTestMigrateRunner(t)
	runner.stderr = stderr
	runner.loadConfig = func() (configassembly.Loaded, error) {
		return configassembly.Loaded{}, errors.New("config unavailable")
	}

	openCalled := false
	runner.openSQL = func(context.Context, postgres.Settings) (*sql.DB, error) {
		openCalled = true
		return nil, nil
	}

	migrateCalled := false
	runner.apply = func(ctx context.Context, db, guard *sql.DB, source *database_migrations.Source, inspect func(context.Context) error) error {
		migrateCalled = true
		return nil
	}

	if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 1 {
		t.Fatalf("unexpected exit code: got %d want 1", exitCode)
	}
	if openCalled {
		t.Fatal("expected config failure to stop before opening postgres")
	}
	if migrateCalled {
		t.Fatal("expected config failure to stop before running migrations")
	}
	if output := stderr.String(); output != "migration_operation_failed\n" {
		t.Fatalf("unexpected safe config failure: %q", output)
	}
}

func TestMigrateRunnerDBOpenFailure(t *testing.T) {
	stderr := &bytes.Buffer{}
	runner := newTestMigrateRunner(t)
	runner.stderr = stderr

	migrateCalled := false
	runner.openSQL = func(context.Context, postgres.Settings) (*sql.DB, error) {
		return nil, errors.New("dsn rejected")
	}
	runner.apply = func(ctx context.Context, db, guard *sql.DB, source *database_migrations.Source, inspect func(context.Context) error) error {
		migrateCalled = true
		return nil
	}

	if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 1 {
		t.Fatalf("unexpected exit code: got %d want 1", exitCode)
	}
	if migrateCalled {
		t.Fatal("expected db-open failure to stop before running migrations")
	}
	if output := stderr.String(); output != "migration_operation_failed\n" {
		t.Fatalf("unexpected safe db-open failure: %q", output)
	}
}

func TestMigrateRunnerPrintsSafePostgresAdmissionReason(t *testing.T) {
	stderr := &bytes.Buffer{}
	runner := newTestMigrateRunner(t)
	runner.stderr = stderr
	runner.openSQL = func(ctx context.Context, _ postgres.Settings) (*sql.DB, error) {
		return postgres.OpenSQL(ctx, postgres.Settings{})
	}

	if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 1 {
		t.Fatalf("unexpected exit code: got %d want 1", exitCode)
	}
	if output := stderr.String(); output != postgres.ReasonPurposeUnknown+"\n" {
		t.Fatalf("unexpected safe admission stderr: %q", output)
	}
}

func TestMigrateRunnerPrintsMigrationRemediationReport(t *testing.T) {
	stderr := &bytes.Buffer{}
	runner := newTestMigrateRunner(t)
	runner.stderr = stderr
	want := `{"schema_id":"cartulary.migration_remediation_report.v1","boundary":"prod_ddl_rebaseline_v5","from_version":30,"to_version":29,"findings":[{"field":"schema_migration_lineage","raw_value":"cartulary.prod_ddl_rebaseline.v1","reason_code":"historical_migration_lineage","remediation_hint":"Destroy and recreate this database, then apply the Production DDL Rebaseline v5 catalog from version 1."}]}` + "\n"
	runner.apply = func(ctx context.Context, db, guard *sql.DB, source *database_migrations.Source, inspect func(context.Context) error) error {
		return fakeRemediationFailure{report: strings.TrimSuffix(want, "\n")}
	}

	if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 1 {
		t.Fatalf("unexpected exit code: got %d want 1", exitCode)
	}
	if output := stderr.String(); output != want {
		t.Fatalf("unexpected remediation stderr\n got: %q\nwant: %q", output, want)
	}
}

type fakeRemediationFailure struct {
	report string
}

func (failure fakeRemediationFailure) Error() string {
	return "private remediation transport"
}

func (failure fakeRemediationFailure) ReasonCode() string {
	return "historical_migration_lineage"
}

func (failure fakeRemediationFailure) RemediationReportJSON() string {
	return failure.report
}

type fakeMigrationFailure struct {
	reason string
}

func (failure fakeMigrationFailure) Error() string {
	return "vendor=postgres://secret@private-host query=SELECT_sensitive bind=password path=/private/migrations"
}

func (failure fakeMigrationFailure) ReasonCode() string {
	return failure.reason
}

func TestMigrateRunnerPrintsSafeMigrationReason(t *testing.T) {
	stderr := &bytes.Buffer{}
	runner := newTestMigrateRunner(t)
	runner.stderr = stderr
	runner.apply = func(context.Context, *sql.DB, *sql.DB, *database_migrations.Source, func(context.Context) error) error {
		return fakeMigrationFailure{reason: "schema_migration_execution_failed"}
	}

	if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 1 {
		t.Fatalf("unexpected exit code: got %d want 1", exitCode)
	}
	if output := stderr.String(); output != "schema_migration_execution_failed\n" {
		t.Fatalf("unexpected safe migration stderr: %q", output)
	}

	// Core 04 REQ-04-176 lists exactly these migration reasons as code lines.
	adopted := []string{
		"migration_context_invalid",
		"migration_source_invalid",
		"migration_database_unavailable",
		"migration_lock_acquisition_failed",
		"schema_extension_prerequisite_invalid",
		"schema_migration_history_invalid",
		"schema_migration_required",
		"schema_version_ahead",
		"schema_migration_execution_failed",
		"schema_migration_cleanup_failed",
		"schema_migration_postcondition_failed",
	}
	if got := database_migrations.FailureReasons(); !slices.Equal(got, adopted) {
		t.Fatalf("migration code-line reasons\n got: %q\nwant: %q", got, adopted)
	}
	type failureCase struct {
		name string
		err  error
		want string
	}
	cases := []failureCase{
		// The lineage reason is reported only inside the remediation report.
		{"lineage outside a report", fakeMigrationFailure{reason: "historical_migration_lineage"}, "migration_operation_failed"},
		{"another module's reason", fakeMigrationFailure{reason: "network_flow_admission_rejected"}, "migration_operation_failed"},
		{"cryptographic execution", fmt.Errorf("SECRET path=/private: %w", cryptography.ErrExecutionPolicy), "cryptographic_execution_rejected"},
		{"cryptographic state", fmt.Errorf("SECRET dsn=postgres://secret@private-host: %w", database_migrations.ErrIncompatibleCryptoState), "cryptographic_state_incompatible"},
		{"unclassified cause", errors.New("SECRET query=SELECT_sensitive"), "migration_operation_failed"},
	}
	for _, reason := range adopted {
		cases = append(cases, failureCase{reason, fmt.Errorf("SECRET wrapper: %w", fakeMigrationFailure{reason: reason}), reason})
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			stderr := &bytes.Buffer{}
			runner := newTestMigrateRunner(t)
			runner.stderr = stderr
			runner.apply = func(context.Context, *sql.DB, *sql.DB, *database_migrations.Source, func(context.Context) error) error {
				return test.err
			}
			if exitCode := runner.runCLI(context.Background(), []string{"up"}); exitCode != 1 {
				t.Fatalf("exit code got %d want 1", exitCode)
			}
			if got := stderr.String(); got != test.want+"\n" {
				t.Fatalf("stderr got %q want exactly %q", got, test.want+"\n")
			}
		})
	}
}

type migrateContextMarkerKey struct{}

func TestMigrateRunnerRunPassesContextToMigration(t *testing.T) {
	runner := newTestMigrateRunner(t)
	ctx := context.WithValue(context.Background(), migrateContextMarkerKey{}, "marker")

	var gotMarker any
	runner.apply = func(ctx context.Context, db, guard *sql.DB, source *database_migrations.Source, inspect func(context.Context) error) error {
		gotMarker = ctx.Value(migrateContextMarkerKey{})
		return nil
	}

	if err := runner.run(ctx); err != nil {
		t.Fatalf("run migration: %v", err)
	}
	if gotMarker != "marker" {
		t.Fatalf("migration did not receive caller context marker: got %#v", gotMarker)
	}
}

func TestMigrateRunnerClosesAcquiredResources(t *testing.T) {
	applyFailure := errors.New("apply failed")
	guardFailure := errors.New("guard acquisition failed")
	for _, test := range []struct {
		name       string
		applyError error
		guardError error
		wantError  error
		wantClosed []string
	}{
		{name: "success", wantClosed: []string{"guard", "work"}},
		{name: "apply failure", applyError: applyFailure, wantError: applyFailure, wantClosed: []string{"guard", "work"}},
		{name: "guard failure", guardError: guardFailure, wantError: guardFailure, wantClosed: []string{"work"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			runner := newTestMigrateRunner(t)
			var closed []string
			var handles []*sql.DB
			runner.openSQL = func(ctx context.Context, _ postgres.Settings) (*sql.DB, error) {
				name := "work"
				if len(handles) == 1 {
					if test.guardError != nil {
						return nil, test.guardError
					}
					name = "guard"
				}
				db := sql.OpenDB(migrateClosingConnector{close: func() { closed = append(closed, name) }})
				t.Cleanup(func() { _ = db.Close() })
				// Open a real database/sql connection so Close has an observable effect.
				if err := db.PingContext(ctx); err != nil {
					t.Fatal(err)
				}
				handles = append(handles, db)
				return db, nil
			}
			applied := false
			runner.apply = func(context.Context, *sql.DB, *sql.DB, *database_migrations.Source, func(context.Context) error) error {
				applied = true
				if len(closed) != 0 {
					t.Fatalf("resources closed before apply completed: %v", closed)
				}
				return test.applyError
			}
			if err := runner.run(t.Context()); !errors.Is(err, test.wantError) {
				t.Fatalf("run error = %v, want %v", err, test.wantError)
			}
			if applied != (test.guardError == nil) {
				t.Fatalf("apply called = %t, guard failure = %v", applied, test.guardError)
			}
			if !slices.Equal(closed, test.wantClosed) {
				t.Fatalf("closed resources = %v, want %v", closed, test.wantClosed)
			}
			for _, db := range handles {
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
			}
			if !slices.Equal(closed, test.wantClosed) {
				t.Fatalf("repeated disposal closed resources again: %v", closed)
			}
		})
	}
}

type migrateClosingConnector struct{ close func() }

func (connector migrateClosingConnector) Connect(context.Context) (driver.Conn, error) {
	return migrateClosingConnection(connector), nil
}
func (migrateClosingConnector) Driver() driver.Driver { return migrateNoConnectDriver{} }

type migrateClosingConnection struct{ close func() }

func (connection migrateClosingConnection) Close() error {
	connection.close()
	return nil
}
func (migrateClosingConnection) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("unexpected statement in facade lifetime test")
}
func (migrateClosingConnection) Begin() (driver.Tx, error) {
	return nil, errors.New("unexpected transaction in facade lifetime test")
}

func newTestMigrateRunner(t testing.TB) migrateRunner {
	t.Helper()
	roots := configtest.SetupTempRoots(t)
	configtest.BindPostgresDSNToDatabaseRoot(
		t,
		roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"],
		"postgres://fixture@db.example.test/cartulary?sslmode=verify-full&require_auth=none&sslrootcert=%2Ffixture%2Froot.pem&sslcert=%2Ffixture%2Fruntime.pem&sslkey=%2Ffixture%2Fruntime.key",
		postgres.PurposeMigration,
	)
	loaded := configtest.LoadFixture(t, []string{"config", "valid.toml"}, roots.Paths)

	source, err := database_migrations.BuildCanonicalEmbedded(
		fstest.MapFS{"00001_test.sql": &fstest.MapFile{Data: []byte("-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 1;\n")}},
		".",
	)
	if err != nil {
		t.Fatalf("construct test migration source: %v", err)
	}

	return migrateRunner{
		stderr: bytes.NewBuffer(nil),
		loadConfig: func() (configassembly.Loaded, error) {
			return loaded, nil
		},
		openSQL: func(_ context.Context, settings postgres.Settings) (*sql.DB, error) {
			return sql.OpenDB(migrateNoConnectConnector{}), nil
		},
		apply: func(ctx context.Context, db, guard *sql.DB, source *database_migrations.Source, inspect func(context.Context) error) error {
			return nil
		},
		source: func() (*database_migrations.Source, error) {
			return source, nil
		},
	}
}

// Facade unit tests exercise ownership without opening a network connection.
type migrateNoConnectConnector struct{}

func (migrateNoConnectConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, errors.New("unexpected database connection in facade unit test")
}
func (migrateNoConnectConnector) Driver() driver.Driver { return migrateNoConnectDriver{} }

type migrateNoConnectDriver struct{}

func (migrateNoConnectDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("unexpected database connection in facade unit test")
}
