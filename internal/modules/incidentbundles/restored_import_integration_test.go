package incidentbundles_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
)

// TestRestoredImportsWithoutTheirUploads_Integration covers Core 04 AC-676.
// Backups do not capture admitted uploads, so a restore brings back imports
// whose uploads are gone. The restore here is the deployment's database kept
// across a stop and start while the temporary work root loses two of three
// uploads: one import was queued and one running, its attempt cut off by the
// stop, its lease since expired and its last attempt left, released by the
// restore as Recovery's restore transaction does. Each ends at REQ-01-486 stage (2) with
// staged_upload_unavailable and no state; the import whose upload is still
// stored runs to the stage it reaches anyway.
func TestRestoredImportsWithoutTheirUploads_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	database := runtime.PrepareIsolatedDatabase(t, "incident-bundle-restored-imports")
	roots := map[string]string{
		"CARTULARY__ROOTS__TEMPORARY_WORK__PATH": t.TempDir(),
		"CARTULARY__ROOTS__EXPORT_OUTPUTS__PATH": t.TempDir(),
	}
	first := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "incident-bundle-restored-imports", Database: database, Env: roots, TestRouteMode: appserver.TestRouteModeDisabled})
	admin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, first.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, first.Server, admin, map[string]any{
		"client_txn_id": "txn-incident-bundle-restored-imports",
		"incident_key":  "BUNDLE-RESTORED",
		"title":         "Incident bundle restored imports",
	})
	incidentID := incident["incident_id"].(string)
	bundle := exportBundleBytes(t, first, admin, incidentID, "txn-restored-imports-export")
	before := snapshotImportFailureState(t, first, incidentID)
	// No runner may see the imports before the restore.
	first.Server.Close()

	definitions := appsupport.RecognizedJobDefinitions(t)
	catalog, err := jobs.NewCatalog(definitions)
	if err != nil {
		t.Fatal(err)
	}
	transactions := collaborationsupport.NewJobTransactionsWithTerminalEffects(catalog, reference_data.JobTerminalEffects{}, collaborationsupport.TestWorkerRuntimeContracts(definitions))
	manager, err := jobs.NewManager(jobs.ManagerOptions{Postgres: first.Pool, Transactions: transactions, Catalog: catalog, Policy: jobs.ProductionRuntimePolicy(), Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	storage, err := incidentportabilityassembly.NewRootStorage(roots["CARTULARY__ROOTS__TEMPORARY_WORK__PATH"], roots["CARTULARY__ROOTS__EXPORT_OUTPUTS__PATH"])
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(storage.Close)
	// Production admission writes the job, its payload and its idempotency
	// receipt in one transaction after the upload is staged, as the route does.
	admit := func(name string) (jobs.Resource, incidentbundles.StagedBundle) {
		t.Helper()
		staged, err := storage.Stage(t.Context(), bytes.NewReader(bundle), int64(len(bundle)))
		if err != nil {
			t.Fatal(err)
		}
		return incidentbundles.AdmitImportForTest(t, first.Pool, transactions, adminID, "txn-restored-import-"+name, staged), staged
	}
	queued, queuedInput := admit("queued")
	running, runningInput := admit("running")
	stored, _ := admit("stored")
	if _, claimed, err := manager.Claim(t.Context(), uuid.MustParse(running.JobID)); err != nil || !claimed {
		t.Fatal("claim the running import", claimed, err)
	}
	if _, err := first.DB.Exec(`UPDATE jobs SET handler_lease_expires_at = now() - interval '1 minute' WHERE job_id = $1 AND status = 'running'`, running.JobID); err != nil {
		t.Fatal(err)
	}
	// The running import is on its last attempt, as a backup can hold it.
	// Recovery's restore transaction releases its copied attempt without
	// consuming that attempt (Core 01 §3.3.9.3), so it still reaches stage (2)
	// instead of exhausting its attempts.
	if _, err := first.DB.Exec(`UPDATE jobs SET handler_failure_count = $2 WHERE job_id = $1`, running.JobID, jobs.DefaultHandlerMaxAttempts-1); err != nil {
		t.Fatal(err)
	}
	restoreTx, err := first.Pool.BeginTx(t.Context(), pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if released, err := jobs.ReleaseRestoredAttemptsTx(t.Context(), restoreTx); err != nil || released != 1 {
		_ = restoreTx.Rollback(t.Context())
		t.Fatal("release the restored attempt", released, err)
	}
	if err := restoreTx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, input := range []incidentbundles.StagedBundle{queuedInput, runningInput} {
		if err := storage.RemoveStaged(t.Context(), input.BundleStagingRef); err != nil {
			t.Fatal(err)
		}
	}

	restored := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "incident-bundle-restored-imports-after", Database: database, ObjectStore: first.ObjectStore, Env: roots, TestRouteMode: appserver.TestRouteModeDisabled, ConfigureRuntime: appsupport.ShortJobRecoveryScan})
	for _, job := range []jobs.Resource{queued, running} {
		terminal := waitFailedJob(t, restored.Server, admin, job.JobID)
		requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", "staged_upload_unavailable")
		if details := terminal["error_summary"].(map[string]any)["details"].(map[string]any); len(details) != 1 {
			t.Fatalf("a lost upload's details are not exactly its reason: %#v", details)
		}
		awaitImportInputCleanup(t, restored, job.JobID)
	}
	// The stored upload is read and verified; its incident is this
	// deployment's own, so the import ends at the duplicate check.
	terminal := waitFailedJob(t, restored.Server, admin, stored.JobID)
	requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", "duplicate_incident_id")
	awaitImportInputCleanup(t, restored, stored.JobID)
	reclaimAbandonedBundleMembers(t, restored)
	assertNoIncidentBundleStaging(t, restored.Server)
	if after := snapshotImportFailureState(t, restored, incidentID); !before.equal(after) {
		t.Fatalf("restored imports left state: before=%#v after=%#v", before, after)
	}
}
