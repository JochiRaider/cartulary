package database_migrations_test

import (
	"database/sql"
	"fmt"
	"os"
	"path"
	"strings"
	"testing"
	"testing/fstest"

	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/modules/database_migrations/sourcecatalog"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// A test that needs a version the canonical source does not hold builds that
// source here, through the owner's own validation. No such source is embedded.

// ledgerCatalog is a small catalog of the current lineage. Version 1 records
// the lineage, and each later version adds one table. It serves the tests that
// judge a migration history and not a schema.
func ledgerCatalog(t testing.TB, versions int) *database_migrations.Source {
	t.Helper()
	files := fstest.MapFS{"00001_lineage.sql": {Data: []byte(`-- +goose Up
CREATE TABLE public.schema_migration_lineage (
    lineage_id text PRIMARY KEY,
    applied_at timestamp with time zone DEFAULT now() NOT NULL,
    description text NOT NULL
);
INSERT INTO public.schema_migration_lineage (lineage_id, description) VALUES ('` + expectedCanonicalLineageID + `', 'Synthetic history.');
-- +goose Down
DROP TABLE public.schema_migration_lineage;
`)}}
	for version := 2; version <= versions; version++ {
		addMigration(files, version, fmt.Sprintf("-- +goose Up\nCREATE TABLE public.step_%[1]d (id bigint);\n-- +goose Down\nDROP TABLE public.step_%[1]d;\n", version))
	}
	return syntheticSource(t, files)
}

// laterCatalog is the canonical catalog followed by synthetic later versions.
func laterCatalog(t testing.TB, bodies ...string) *database_migrations.Source {
	t.Helper()
	files := canonicalFiles(t)
	for _, body := range bodies {
		addMigration(files, len(files)+1, body)
	}
	return syntheticSource(t, files)
}

// baselineFailingAtItsEnd is the canonical first migration with one statement
// that fails after all the others have run.
func baselineFailingAtItsEnd(t testing.TB) *database_migrations.Source {
	t.Helper()
	const name = "00001_initial_schema.sql"
	const down = "-- +goose Down\n"
	baseline, ok := canonicalFiles(t)[name]
	if !ok || strings.Count(string(baseline.Data), down) != 1 {
		t.Fatalf("%s has no single Down section", name)
	}
	body := strings.Replace(string(baseline.Data), down, "SELECT 1 / 0;\n"+down, 1)
	return syntheticSource(t, fstest.MapFS{name: {Data: []byte(body)}})
}

func canonicalFiles(t testing.TB) fstest.MapFS {
	t.Helper()
	//cartulary:reads db/migrations
	root := checkout.Path(t, "db/migrations")
	files := fstest.MapFS{}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		body, err := os.ReadFile(path.Join(root, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[entry.Name()] = &fstest.MapFile{Data: body}
	}
	return files
}

func addMigration(files fstest.MapFS, version int, body string) {
	files[fmt.Sprintf("%05d_synthetic.sql", version)] = &fstest.MapFile{Data: []byte(body)}
}

func syntheticSource(t testing.TB, files fstest.MapFS) *database_migrations.Source {
	t.Helper()
	source, err := database_migrations.BuildCanonicalEmbedded(files, ".")
	if err != nil {
		t.Fatalf("construct synthetic migration source: %v", err)
	}
	return source
}

func applySource(t testing.TB, db *sql.DB, source *database_migrations.Source) {
	t.Helper()
	if err := database_migrations.Apply(t.Context(), db, source); err != nil {
		t.Fatalf("apply migration source: %v", err)
	}
}

// moveTo runs a source up or down to one version. The product has no such
// operation, and no other test helper moves a database to a chosen version.
func moveTo(t testing.TB, db *sql.DB, source *database_migrations.Source, version int64) error {
	t.Helper()
	locker, err := sourcecatalog.NewSessionLocker()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := sourcecatalog.NewProvider(db, source, locker)
	if err != nil {
		t.Fatal(err)
	}
	current, err := provider.GetDBVersion(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if version < current {
		_, err = provider.DownTo(t.Context(), version)
	} else {
		_, err = provider.UpTo(t.Context(), version)
	}
	return err
}
