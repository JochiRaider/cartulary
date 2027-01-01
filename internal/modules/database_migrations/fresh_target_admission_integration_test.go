package database_migrations_test

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	platformpostgres "github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// A target with objects but no identity is refused before its history is read.
// One that carries the current identity gets the remediation report.
func TestProductionDDLContaminationFailsBeforeMutation_Integration(t *testing.T) {
	repositoryHead := canonicalRepositoryHead(t)
	harness := pgtest.Start(t)
	testDB := harness.NewDatabaseT(t, "ddl-contaminated")
	db, err := pgtest.OpenPurposeDatabase(t.Context(), testDB.DSN, platformpostgres.PurposeMigration)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(context.Background(), `
CREATE TABLE public.s18_preexisting_cartulary_object (id bigint);
CREATE TABLE public.application_crypto_format (singleton boolean PRIMARY KEY, format_id text NOT NULL);
INSERT INTO public.application_crypto_format VALUES (true, 'cartulary.application_crypto_format.v1')`); err != nil {
		t.Fatal(err)
	}
	source, err := dbmigrations.Source()
	if err != nil {
		t.Fatal(err)
	}
	err = migrate(t, db, source)
	report := requireMigrationRemediation(t, err)
	finding := report.Findings[0]
	if report.FromVersion != 0 || report.ToVersion != repositoryHead ||
		finding.RawValue != nil || finding.RawValuePair.LineageTablePresent ||
		finding.RemediationHint != "Destroy and recreate this database, then apply the Production DDL Rebaseline v6 catalog from version 1." {
		t.Fatalf("unexpected contamination remediation: %#v", report)
	}
	var contaminantPresent, ledgerPresent, lineagePresent bool
	if err := db.QueryRowContext(context.Background(), `SELECT to_regclass('public.s18_preexisting_cartulary_object') IS NOT NULL, to_regclass('public.goose_db_version') IS NOT NULL, to_regclass('public.schema_migration_lineage') IS NOT NULL`).Scan(&contaminantPresent, &ledgerPresent, &lineagePresent); err != nil {
		t.Fatal(err)
	}
	if !contaminantPresent || ledgerPresent || lineagePresent {
		t.Fatalf("contamination admission mutated database: contaminant=%t ledger=%t lineage=%t", contaminantPresent, ledgerPresent, lineagePresent)
	}
}

func TestProductionDDLExtensionPrerequisiteMatrix_Integration(t *testing.T) {
	tests := []struct {
		name   string
		mutate string
	}{
		{name: "missing", mutate: `DROP EXTENSION %s`},
		{name: "wrong schema", mutate: `ALTER EXTENSION %s SET SCHEMA information_schema`},
		{name: "wrong version", mutate: `UPDATE pg_catalog.pg_extension SET extversion = '0.0-test' WHERE extname = '%s'`},
	}
	for index := range 2 * len(tests) {
		extension, test := []string{"citext", "pgcrypto"}[index/len(tests)], tests[index%len(tests)]
		t.Run(extension+" "+test.name, func(t *testing.T) {
			harness := pgtest.Start(t)
			testDB := harness.NewDatabaseT(t, "ddl-extension-invalid")
			admin := openAdminDatabase(t, harness.AdminDSN(), testDB.Name)
			if _, err := admin.ExecContext(context.Background(), fmt.Sprintf(test.mutate, extension)); err != nil {
				t.Fatalf("establish invalid extension state: %v", err)
			}
			db, err := pgtest.OpenPurposeDatabase(t.Context(), testDB.DSN, platformpostgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			source, err := dbmigrations.Source()
			if err != nil {
				t.Fatal(err)
			}
			err = migrate(t, db, source)
			requireExternalMigrationFailureReason(t, err, "schema_extension_prerequisite_invalid")
			var ledgerPresent, lineagePresent bool
			if err := admin.QueryRowContext(context.Background(), `SELECT to_regclass('public.goose_db_version') IS NOT NULL, to_regclass('public.schema_migration_lineage') IS NOT NULL`).Scan(&ledgerPresent, &lineagePresent); err != nil {
				t.Fatal(err)
			}
			if ledgerPresent || lineagePresent {
				t.Fatalf("invalid prerequisite mutated database: ledger=%t lineage=%t", ledgerPresent, lineagePresent)
			}
			if err.Error() != "schema_extension_prerequisite_invalid" {
				t.Fatalf("unsafe extension diagnostic: %q", err.Error())
			}
			// The first migration holds the same check for itself.
			if err := moveTo(t, db, source, 1); err == nil || !strings.Contains(err.Error(), "schema_extension_prerequisite_invalid") {
				t.Fatalf("the first migration answered %v", err)
			}
		})
	}

	t.Run("correct", func(t *testing.T) {
		repositoryHead := canonicalRepositoryHead(t)
		harness := pgtest.Start(t)
		testDB := harness.NewDatabaseT(t, "ddl-extension-valid")
		db, err := pgtest.OpenPurposeDatabase(t.Context(), testDB.DSN, platformpostgres.PurposeMigration)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		source, err := dbmigrations.Source()
		if err != nil {
			t.Fatal(err)
		}
		if err := migrate(t, db, source); err != nil {
			t.Fatalf("valid extension prerequisites rejected: %v", err)
		}
		var head int
		if err := db.QueryRowContext(context.Background(), `SELECT max(version_id) FROM public.goose_db_version WHERE is_applied`).Scan(&head); err != nil || int64(head) != repositoryHead {
			t.Fatalf("valid prerequisite head = %d: %v", head, err)
		}
	})
}

func openAdminDatabase(t testing.TB, adminDSN string, databaseName string) *sql.DB {
	t.Helper()
	config, err := pgx.ParseConfig(adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	config.Database = databaseName
	db := stdlib.OpenDB(*config)
	t.Cleanup(func() { _ = db.Close() })
	return db
}
