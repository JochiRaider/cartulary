package database_migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

const validMigrationBody = "-- +goose Up\nSELECT 1;\n-- +goose Down\nSELECT 1;\n"

func TestSourceConstructionRejectsInvalidCatalogs(t *testing.T) {
	valid := fstest.MapFS{"migrations/00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}}
	tests := []struct {
		name      string
		fsys      fs.FS
		root      string
		lineageID string
		boundary  string
	}{
		{name: "nil filesystem", root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "typed nil filesystem", fsys: (*fstest.MapFS)(nil), root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "empty root", fsys: valid, lineageID: "lineage", boundary: "boundary"},
		{name: "absolute root", fsys: valid, root: "/migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "escaping root", fsys: valid, root: "../migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "missing lineage", fsys: valid, root: "migrations", boundary: "boundary"},
		{name: "missing boundary", fsys: valid, root: "migrations", lineageID: "lineage"},
		{name: "missing root", fsys: fstest.MapFS{}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "empty catalog", fsys: fstest.MapFS{"migrations": &fstest.MapFile{Mode: fs.ModeDir}}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "unexpected entry", fsys: fstest.MapFS{"migrations/.keep": &fstest.MapFile{}}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "unexpected directory", fsys: fstest.MapFS{"migrations/nested/00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "duplicate version", fsys: fstest.MapFS{
			"migrations/00001_first.sql":  &fstest.MapFile{Data: []byte(validMigrationBody)},
			"migrations/00001_second.sql": &fstest.MapFile{Data: []byte(validMigrationBody)},
		}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "noncontiguous version", fsys: fstest.MapFS{"migrations/00002_second.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
		{name: "symbolic link", fsys: fstest.MapFS{
			"elsewhere.sql":             &fstest.MapFile{Data: []byte(validMigrationBody)},
			"migrations/00001_link.sql": &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../elsewhere.sql")},
		}, root: "migrations", lineageID: "lineage", boundary: "boundary"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := buildSource(test.fsys, test.root, test.lineageID, test.boundary); err == nil {
				t.Fatal("expected source construction failure")
			}
			if test.lineageID != "" && test.boundary != "" {
				if _, err := BuildCanonicalEmbedded(test.fsys, test.root); err == nil {
					t.Fatal("expected canonical source construction failure")
				}
			}
		})
	}
}

// TestSharedMigrationCases runs the cases that the authoring tools run too. A
// file must be refused when it is written and when it is loaded, and the two
// must name the same test databases.
func TestSharedMigrationCases(t *testing.T) {
	//cartulary:reads tools/database-migrations/shared-cases.json
	body, err := os.ReadFile(checkout.Path(t, "tools/database-migrations/shared-cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		SchemaDigest struct {
			LibraryVersion string `json:"library_version"`
			Filename       string `json:"filename"`
			Source         string `json:"source"`
			SHA256         string `json:"sha256"`
		} `json:"schema_digest"`
		AcceptedFilenames []string          `json:"accepted_filenames"`
		RefusedFilenames  []string          `json:"refused_filenames"`
		AcceptedSources   map[string]string `json:"accepted_sources"`
		RefusedSources    map[string]string `json:"refused_sources"`
	}
	if err := json.Unmarshal(body, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.AcceptedFilenames) == 0 || len(cases.RefusedFilenames) == 0 || len(cases.AcceptedSources) == 0 || len(cases.RefusedSources) == 0 {
		t.Fatal("the shared cases are incomplete")
	}
	for _, filename := range cases.AcceptedFilenames {
		if !migrationFilenamePattern.MatchString(filename) {
			t.Errorf("filename %q was refused", filename)
		}
	}
	build := func(filename, source string) (*Source, error) {
		return buildSource(fstest.MapFS{filename: &fstest.MapFile{Data: []byte(source)}}, ".", "lineage", "boundary")
	}
	for _, filename := range cases.RefusedFilenames {
		if _, err := build(filename, validMigrationBody); err == nil {
			t.Errorf("filename %q was accepted", filename)
		}
	}
	for name, source := range cases.AcceptedSources {
		if _, err := build("00001_case.sql", source); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, source := range cases.RefusedSources {
		if _, err := build("00001_case.sql", source); err == nil {
			t.Errorf("%s: the file was accepted", name)
		}
	}

	example := cases.SchemaDigest
	digest := func(version, filename, source string) string {
		built, err := build(filename, source)
		if err != nil {
			t.Fatal(err)
		}
		hash, err := SchemaHash(built, version)
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	if got := digest(example.LibraryVersion, example.Filename, example.Source); got != example.SHA256 {
		t.Fatalf("schema hash of the shared example = %s, want %s", got, example.SHA256)
	}
	for name, got := range map[string]string{
		"library version": digest(example.LibraryVersion+"-next", example.Filename, example.Source),
		"migration name":  digest(example.LibraryVersion, "00001_renamed.sql", example.Source),
		"migration bytes": digest(example.LibraryVersion, example.Filename, example.Source+"\n"),
	} {
		if got == example.SHA256 {
			t.Errorf("the schema hash does not depend on the %s", name)
		}
	}
}

func TestSourceSnapshotIsImmutable(t *testing.T) {
	input := fstest.MapFS{"migrations/00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}}
	source, err := buildSource(input, "migrations", "lineage", "boundary")
	if err != nil {
		t.Fatalf("construct source: %v", err)
	}
	input["migrations/00001_valid.sql"].Data = []byte("mutated")
	delete(input, "migrations/00001_valid.sql")

	want := []SourceFile{{Version: 1, Filename: "00001_valid.sql", SHA256: "0ff0c7582e520452d3d905c2c5233fd9800f3cca64e60210e66d395314a637d7"}}
	if got := SourceFilesOf(source); !slices.Equal(got, want) {
		t.Fatalf("source changed after input mutation: %#v", got)
	}
}

func TestApplyRejectsInvalidInputsBeforeDatabaseAccess(t *testing.T) {
	requireMigrationFailureReason(t, Apply(context.Background(), nil, nil, nil, nil), reasonMigrationSourceInvalid)
	requireMigrationFailureReason(t, Apply(context.Background(), nil, nil, &Source{}, nil), reasonMigrationSourceInvalid)
	source, err := buildSource(
		fstest.MapFS{"00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}},
		".",
		"lineage",
		"boundary",
	)
	if err != nil {
		t.Fatalf("construct valid source: %v", err)
	}
	work, admission, inspect := &sql.DB{}, &sql.DB{}, func(context.Context) error { return nil }
	for name, err := range map[string]error{
		"no work handle":      Apply(context.Background(), nil, admission, source, inspect),
		"no admission handle": Apply(context.Background(), work, nil, source, inspect),
		"one handle for both": Apply(context.Background(), work, work, source, inspect),
		"no inspection":       Apply(context.Background(), work, admission, source, nil),
	} {
		t.Run(name, func(t *testing.T) {
			requireMigrationFailureReason(t, err, reasonMigrationDatabaseUnavailable)
		})
	}
	//lint:ignore SA1012 This contract test intentionally exercises the public nil-context guard.
	requireMigrationFailureReason(t, Apply(nil, nil, nil, source, nil), reasonMigrationContextInvalid)
}

func requireMigrationFailureReason(t testing.TB, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected migration failure %q", want)
	}
	var failure MigrationFailure
	if !errors.As(err, &failure) {
		t.Fatalf("expected MigrationFailure, got %T: %v", err, err)
	}
	if failure.ReasonCode() != want || failure.Error() != want {
		t.Fatalf("migration failure = %q / %q, want %q", failure.ReasonCode(), failure.Error(), want)
	}
}

func TestSchemaReadinessRejectsInvalidSourceAndNilPool(t *testing.T) {
	for _, reader := range []LedgerReader{nil, (*pgxpool.Pool)(nil)} {
		if err := RequireApplicationCryptoFormat(context.Background(), reader); !errors.Is(err, ErrIncompatibleCryptoState) {
			t.Fatalf("unusable crypto reader = %v", err)
		}
	}
	requireMigrationFailureReason(t, EnsureSchemaReady(context.Background(), nil, nil), reasonMigrationSourceInvalid)
	requireMigrationFailureReason(t, EnsureSchemaReady(context.Background(), nil, &Source{}), reasonMigrationSourceInvalid)
	source, err := buildSource(
		fstest.MapFS{"00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}},
		".",
		"lineage",
		"boundary",
	)
	if err != nil {
		t.Fatalf("construct valid source: %v", err)
	}
	requireMigrationFailureReason(t, EnsureSchemaReady(context.Background(), (*pgxpool.Pool)(nil), source), reasonMigrationDatabaseUnavailable)
}

func TestMigrationRemediationReportContracts(t *testing.T) {
	source, err := buildSource(
		fstest.MapFS{"00001_valid.sql": &fstest.MapFile{Data: []byte(validMigrationBody)}},
		".",
		"cartulary.production.v1",
		"migration_lineage",
	)
	if err != nil {
		t.Fatalf("construct remediation source: %v", err)
	}
	tests := []struct {
		name  string
		state migrationStateSnapshot
		want  string
	}{
		{
			name:  "missing",
			state: migrationStateSnapshot{},
			want:  `{"schema_id":"cartulary.migration_remediation_report.v1","boundary":"migration_lineage","from_version":1,"to_version":1,"findings":[{"field":"schema_migration_lineage","raw_value_pair":{"current_version":1,"expected_lineage_id":"cartulary.production.v1","lineage_table_present":false,"observed_lineage_ids":[],"repository_head_version":1,"target_version":1},"reason_code":"historical_migration_lineage","remediation_hint":"Destroy and recreate this database, then apply the Production DDL Rebaseline v6 catalog from version 1."}]}`,
		},
		{
			name:  "wrong",
			state: migrationStateSnapshot{LineageTablePresent: true, LineageIDs: []string{"cartulary.legacy.v1"}},
			want:  `{"schema_id":"cartulary.migration_remediation_report.v1","boundary":"migration_lineage","from_version":1,"to_version":1,"findings":[{"field":"schema_migration_lineage","raw_value":"cartulary.legacy.v1","raw_value_pair":{"current_version":1,"expected_lineage_id":"cartulary.production.v1","lineage_table_present":true,"observed_lineage_ids":["cartulary.legacy.v1"],"repository_head_version":1,"target_version":1},"reason_code":"historical_migration_lineage","remediation_hint":"Destroy and recreate this database, then apply the Production DDL Rebaseline v6 catalog from version 1."}]}`,
		},
		{
			name: "mixed",
			state: migrationStateSnapshot{
				LineageTablePresent: true,
				LineageIDs:          []string{"cartulary.legacy.v1", "cartulary.production.v1"},
			},
			want: `{"schema_id":"cartulary.migration_remediation_report.v1","boundary":"migration_lineage","from_version":1,"to_version":1,"findings":[{"field":"schema_migration_lineage","raw_value":"cartulary.legacy.v1","raw_value_pair":{"current_version":1,"expected_lineage_id":"cartulary.production.v1","lineage_table_present":true,"observed_lineage_ids":["cartulary.legacy.v1","cartulary.production.v1"],"repository_head_version":1,"target_version":1},"reason_code":"historical_migration_lineage","remediation_hint":"Destroy and recreate this database, then apply the Production DDL Rebaseline v6 catalog from version 1."}]}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := newMigrationLineageRemediationError(source, test.state, 1)
			var reporter RemediationReporter
			if !errors.As(report, &reporter) {
				t.Fatalf("expected remediation reporter, got %T", report)
			}
			if got := reporter.RemediationReportJSON(); got != test.want {
				t.Fatalf("remediation JSON mismatch\n got: %s\nwant: %s", got, test.want)
			}
			if reporter.Error() != test.want || reporter.ReasonCode() != reasonHistoricalMigrationLineage {
				t.Fatalf("remediation error mismatch: %s", report.Error())
			}
		})
	}
}
