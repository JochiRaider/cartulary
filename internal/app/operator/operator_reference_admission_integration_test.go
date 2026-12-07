package operator

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/contractadmission"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	admissionfixture "github.com/JochiRaider/cartulary/internal/testutil/referenceadmissionfixture"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestOperatorReferencePackRetainedAdmission_Integration(t *testing.T) {
	harness := pgtest.Start(t)
	for _, kind := range admissionfixture.Cases {
		t.Run(kind, func(t *testing.T) {
			database := harness.PrepareIsolatedDatabaseT(t, "operator-reference-admission")
			db, err := pgtest.OpenPurposeDatabase(t.Context(), database.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			admissionfixture.Seed(t, db, kind)
			roots := configtest.SetupTempRoots(t)
			configtest.BindPostgresDSNToDatabaseRoot(t, roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"], database.DSN, postgres.PurposeRuntime)
			loaded := configtest.LoadFixture(t, []string{"config", "valid.toml"}, roots.Paths)
			cfg := loaded.Deployment()
			admissionfixture.Sentinels(t, cfg.Roots.TemporaryWork.Path, cfg.Roots.ReferencePackStorage.Path)
			state, files := admissionfixture.State(t, db), admissionfixture.Files(t, roots.Base)
			port, close, failure := openReferencePackLocalRuntime(t.Context(), loaded, io.Discard)
			if close != nil {
				close()
			}
			if port != nil || failure == nil || !contractadmission.IsIncompatible(failure.err) {
				t.Fatalf("retained %s reached mutable runtime: %v", kind, failure)
			}
			var stdout, stderr bytes.Buffer
			executor := referencePackExecutor{transport: operatorTransport{stdout: &stdout, stderr: &stderr}, newOperationID: uuid.New, now: time.Now, loadConfig: func(string) (configassembly.Loaded, error) { return loaded, nil }, open: referencePackRuntimeOpener(&stderr)}
			if exit := executor.runCommand(t.Context(), []string{"reference-pack", "import", "retained.pack"}); exit != 3 {
				t.Fatal("exit", exit)
			}
			result := requireReferencePackResult(t, stdout.Bytes())
			if referencePackTestCode(result.ErrorCode) != "reference_pack_operation_rejected" || referencePackTestCode(result.ReasonCode) != "contract_incompatible" || result.JobID != nil || result.PackKey != nil || result.PackVersion != nil || result.ContainerSHA256 != nil || stderr.Len() != 0 {
				t.Fatal("unsafe or misattributed rejection", stdout.String(), stderr.String())
			}
			if after := admissionfixture.State(t, db); after != state {
				t.Fatal("rejection changed database, leases, Jobs or migration ledger")
			}
			if after := admissionfixture.Files(t, roots.Base); after != files {
				t.Fatal("rejection changed retained storage")
			}
		})
	}
	for _, mode := range append([]string{"current", "unavailable portable", "cancelled", "profile not claimed", "query failure", "binding query failure", "reference table missing", "reporting table missing"}, admissionfixture.SchemaCases...) {
		t.Run(mode, func(t *testing.T) {
			database := harness.PrepareIsolatedDatabaseT(t, "operator-admission-outcome")
			db, err := pgtest.OpenPurposeDatabase(t.Context(), database.DSN, postgres.PurposeMigration)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if mode == "unavailable portable" {
				//cartulary:reads contracts/reference-pack-fixtures/fixtures/portable-references.v1.json
				raw, err := os.ReadFile(checkout.Path(t, "contracts/reference-pack-fixtures/fixtures/portable-references.v1.json"))
				if err != nil {
					t.Fatal(err)
				}
				admissionfixture.SeedPortable(t, db, raw)
			}
			if slices.Contains(admissionfixture.SchemaCases, mode) {
				admissionfixture.SeedSchemaFailure(t, db, mode)
			}
			if mode == "query failure" {
				if _, err := db.ExecContext(t.Context(), `ALTER TABLE reference_pack_sets RENAME COLUMN canonical_set TO unavailable_column`); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "binding query failure" {
				admissionfixture.SeedBindingQueryFailure(t, db)
			}
			if mode == "reference table missing" || mode == "reporting table missing" {
				admissionfixture.SeedMissingTable(t, db, mode)
			}
			roots := configtest.SetupTempRoots(t)
			configtest.BindPostgresDSNToDatabaseRoot(t, roots.Paths["CARTULARY__ROOTS__DATABASE_STORAGE__PATH"], database.DSN, postgres.PurposeRuntime)
			overlays := maps.Clone(roots.Paths)
			if mode == "profile not claimed" {
				overlays["CARTULARY__REFERENCE_PACK__CLAIMED"] = "false"
			}
			loaded := configtest.LoadFixture(t, []string{"config", "valid.toml"}, overlays)
			cfg := loaded.Deployment()
			admissionfixture.Sentinels(t, cfg.Roots.TemporaryWork.Path, cfg.Roots.ReferencePackStorage.Path)
			state, files := admissionfixture.State(t, db), admissionfixture.Files(t, roots.Base)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			if mode == "cancelled" {
				cancel()
			}
			port, close, failure := openReferencePackLocalRuntime(ctx, loaded, io.Discard)
			if close != nil {
				close()
			}
			if mode == "current" || mode == "unavailable portable" {
				if failure != nil || port == nil || close == nil {
					t.Fatal("current state rejected", failure)
				}
				collected := filepath.Join(cfg.Roots.ReferencePackStorage.Path, "reference-packs/objects", strings.Repeat("a", 64)+"-00000000-0000-4000-8000-000000000001")
				if _, err := os.Stat(collected); !os.IsNotExist(err) {
					t.Fatal("published sentinel was not collectible", err)
				}
				return
			}
			// A deployment that does not claim the profile is refused from its
			// claims alone, before the database, the lease and storage: the
			// sentinels that the sweep of the current mode collects stay. A
			// cancelled command and a schema case stop at schema readiness.
			// Every other mode fails a retained-state read after the schema
			// was found ready, which is a step of its own (RP-REQ-182).
			wantStep := referencePackRetainedStateUnavailable
			switch {
			case mode == "profile not claimed":
				wantStep = referencePackAdmissionFailed
			case mode == "cancelled" || slices.Contains(admissionfixture.SchemaCases, mode):
				wantStep = referencePackSchemaNotReady
			}
			if failure == nil || port != nil || contractadmission.IsIncompatible(failure.err) || failure.step != wantStep {
				t.Fatal("operational failure classification", failure)
			}
			if mode == "profile not claimed" && !errors.Is(failure.err, referenceassembly.ErrImportNotAdmitted) {
				t.Fatal("unclaimed profile is not the typed refusal", failure.err)
			}
			err = failure.err
			if slices.Contains(admissionfixture.SchemaCases, mode) {
				admissionfixture.RequireSchemaFailure(t, err, mode)
			}
			if mode == "query failure" || mode == "binding query failure" || mode == "reference table missing" || mode == "reporting table missing" {
				code := "42703"
				if mode == "reference table missing" || mode == "reporting table missing" {
					code = "42P01"
				}
				var databaseError *pgconn.PgError
				if !errors.As(err, &databaseError) || databaseError.Code != code {
					t.Fatal("did not reach the query fault", err)
				}
			}
			var stdout, stderr bytes.Buffer
			executor := referencePackExecutor{transport: operatorTransport{stdout: &stdout, stderr: &stderr}, newOperationID: uuid.New, now: time.Now, loadConfig: func(string) (configassembly.Loaded, error) { return loaded, nil }, open: referencePackRuntimeOpener(&stderr)}
			// Caller cancellation is its own outcome with exit 4, and an
			// unclaimed profile is a typed refusal with no reason. Every other
			// failure is an internal error that names its step.
			wantExit, wantCode, wantReason := 3, "internal_error", wantStep
			switch mode {
			case "cancelled":
				wantExit, wantCode, wantReason = 4, "operation_cancelled", "caller_cancelled"
			case "profile not claimed":
				wantCode, wantReason = "extension_profile_not_claimed", "<null>"
			}
			if exit := executor.runCommand(ctx, []string{"reference-pack", "import", "retained.pack"}); exit != wantExit {
				t.Fatal("operational failure exit", exit)
			}
			result := requireReferencePackResult(t, stdout.Bytes())
			if result.Result != "failed" || referencePackTestCode(result.ErrorCode) != wantCode || referencePackTestCode(result.ReasonCode) != wantReason || result.JobID != nil || result.PackKey != nil || result.PackVersion != nil || result.ContainerSHA256 != nil || stderr.Len() != 0 {
				t.Fatal("unsafe or misclassified operational result", stdout.String(), stderr.String())
			}
			if admissionfixture.State(t, db) != state || admissionfixture.Files(t, roots.Base) != files {
				t.Fatal("operational rejection mutated state")
			}
		})
	}
}
