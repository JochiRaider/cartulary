package database_migrations

import (
	"context"
	"database/sql"
	"errors"
	"path"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/pressly/goose/v3"
)

func TestApplyCanceledContextSkipsDatabaseAccess(t *testing.T) {
	source, err := buildSource(
		fstest.MapFS{"00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}},
		".",
		"lineage",
		"boundary",
	)
	if err != nil {
		t.Fatalf("construct source: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := Apply(ctx, nil, nil, source, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation error, got %v", err)
	}
}

func TestProviderSourceIsolation(t *testing.T) {
	t.Parallel()

	type providerCase struct {
		name      string
		migration string
	}
	cases := []providerCase{
		{name: "alpha", migration: "migrations/00001_alpha.sql"},
		{name: "beta", migration: "migrations/00001_beta.sql"},
	}

	var wait sync.WaitGroup
	for _, testCase := range cases {
		testCase := testCase
		wait.Add(1)
		go func() {
			defer wait.Done()

			files := fstest.MapFS{testCase.migration: &fstest.MapFile{Data: []byte(validMigrationBody)}}
			source, err := buildSource(
				files,
				"migrations",
				testCase.name+"-lineage",
				testCase.name+"-boundary",
			)
			if err != nil {
				t.Errorf("%s: construct source: %v", testCase.name, err)
				return
			}
			delete(files, testCase.migration)
			files["migrations/00001_replacement.sql"] = &fstest.MapFile{Data: []byte(validMigrationBody)}
			provider, err := ProviderFor(&sql.DB{}, source)
			if err != nil {
				t.Errorf("%s: create provider: %v", testCase.name, err)
				return
			}
			sources := provider.ListSources()
			if len(sources) != 1 || sources[0].Version != 1 ||
				sources[0].Type != goose.TypeSQL || sources[0].Path != path.Base(testCase.migration) {
				t.Errorf("%s: provider source leak: %#v", testCase.name, sources)
			}
		}()
	}
	wait.Wait()
}

func TestMigrationProviderUsesImmutableRoot(t *testing.T) {
	source, err := buildSource(
		fstest.MapFS{"nested/00001_test.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}},
		"nested",
		"lineage",
		"boundary",
	)
	if err != nil {
		t.Fatalf("construct source: %v", err)
	}
	if files := SourceFilesOf(source); len(files) != 1 || files[0].Filename != "00001_test.sql" {
		t.Fatalf("unexpected rooted source files: %#v", files)
	}
}
