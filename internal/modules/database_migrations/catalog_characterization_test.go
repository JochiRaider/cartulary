package database_migrations_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	dbmigrations "github.com/JochiRaider/cartulary/db/migrations"
	database_migrations "github.com/JochiRaider/cartulary/internal/modules/database_migrations"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

type migrationHistoryManifest struct {
	SchemaID      string                          `json:"schema_id"`
	MigrationRoot string                          `json:"migration_root"`
	Entries       []migrationHistoryManifestEntry `json:"entries"`
}

type migrationHistoryManifestEntry struct {
	Version  int64  `json:"version"`
	Filename string `json:"filename"`
	SHA256   string `json:"sha256"`
}

const (
	expectedCanonicalLineageID       = "cartulary.prod_ddl_rebaseline.v6"
	expectedCanonicalLineageBoundary = "prod_ddl_rebaseline_v6"
)

func TestCanonicalEmbeddedMigrationCatalogCharacterization(t *testing.T) {
	manifest := loadMigrationHistoryManifest(t)
	if manifest.SchemaID != "cartulary.migration_history_manifest.v2" || manifest.MigrationRoot != "db/migrations" {
		t.Fatalf("unexpected migration manifest identity: schema=%q root=%q", manifest.SchemaID, manifest.MigrationRoot)
	}
	if len(manifest.Entries) == 0 {
		t.Fatal("canonical migration manifest is empty")
	}

	first, err := dbmigrations.Source()
	if err != nil {
		t.Fatalf("build first canonical source: %v", err)
	}
	var recorded []database_migrations.SourceFile
	for _, entry := range manifest.Entries {
		recorded = append(recorded, database_migrations.SourceFile(entry))
	}
	if embedded := database_migrations.SourceFilesOf(first); !slices.Equal(embedded, recorded) {
		t.Fatalf("embedded migrations = %#v, their record has %#v", embedded, recorded)
	}

	second, err := dbmigrations.Source()
	if err != nil {
		t.Fatalf("build second canonical source: %v", err)
	}
	if first != second {
		t.Fatal("repeated canonical source construction did not return the same pointer")
	}

	const libraryVersion = "v1.2.3"
	hash, err := database_migrations.SchemaHash(first, libraryVersion)
	if err != nil {
		t.Fatalf("hash canonical source: %v", err)
	}
	secondHash, err := database_migrations.SchemaHash(second, libraryVersion)
	if err != nil || hash != secondHash {
		t.Fatalf("canonical source hash is not repeatable: %q %q %v", hash, secondHash, err)
	}
	if _, err := database_migrations.SchemaHash(nil, libraryVersion); err == nil {
		t.Fatal("nil source unexpectedly produced a schema hash")
	}
	if _, err := database_migrations.SchemaHash(first, " "); err == nil {
		t.Fatal("empty library version unexpectedly produced a schema hash")
	}
}

func loadMigrationHistoryManifest(t testing.TB) migrationHistoryManifest {
	t.Helper()
	//cartulary:reads tools/migration_history_manifest.json
	manifestBytes, err := os.ReadFile(checkout.Path(t, "tools/migration_history_manifest.json"))
	if err != nil {
		t.Fatalf("read migration history manifest: %v", err)
	}
	var manifest migrationHistoryManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatalf("decode migration history manifest: %v", err)
	}
	return manifest
}

func canonicalRepositoryHead(t testing.TB) int64 {
	t.Helper()
	manifest := loadMigrationHistoryManifest(t)
	if len(manifest.Entries) == 0 {
		t.Fatal("canonical migration manifest is empty")
	}
	return manifest.Entries[len(manifest.Entries)-1].Version
}
