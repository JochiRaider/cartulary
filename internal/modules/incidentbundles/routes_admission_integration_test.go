package incidentbundles_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/blobref"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	timelineroutetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/routetest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

func TestExportJobIdempotencyAndDescriptor_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	database := runtime.PrepareIsolatedDatabase(t, "extension_profile-incident-bundle-export")
	retainedRoots := map[string]string{"CARTULARY__ROOTS__REFERENCE_PACK_STORAGE__PATH": t.TempDir()}
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension_profile-incident-bundle-export", Database: database, Env: retainedRoots, TestRouteMode: appserver.TestRouteModeDisabled})
	admin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "txn-incident-bundle-source",
		"incident_key":  "BUNDLE-EXPORT",
		"title":         "Incident bundle export",
	})
	incidentID := incident["incident_id"].(string)
	timelineroutetest.CreateRow(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id":                   "txn-incident-bundle-row",
		"timeline.activity_synopsis_text": "Portable event",
	})

	first := postExport(t, harness.Server, admin, map[string]any{
		"incident_id":           incidentID,
		"client_txn_id":         "txn-export-bundle",
		"optional_sections":     []string{"snapshots", "reference_packs", "snapshots"},
		"reference_pack_mode":   "refs_only",
		"required_capabilities": []string{},
	})
	job := httptestx.RequireSuccessEnvelope(t, first, http.StatusAccepted)["data"].(map[string]any)
	replay := postExport(t, harness.Server, admin, map[string]any{
		"incident_id":           incidentID,
		"client_txn_id":         "txn-export-bundle",
		"optional_sections":     []string{"reference_packs", "snapshots"},
		"reference_pack_mode":   "refs_only",
		"required_capabilities": []string{},
	})
	replayedJob := httptestx.RequireSuccessEnvelope(t, replay, http.StatusAccepted)["data"].(map[string]any)
	if replayedJob["job_id"] != job["job_id"] {
		t.Fatalf("exact replay returned different job: first=%v replay=%v", job["job_id"], replayedJob["job_id"])
	}
	var storedStatus int
	var storedResponse []byte
	if err := harness.DB.QueryRow(`
SELECT status_code, response_json
  FROM route_idempotency
 WHERE route_key = 'incident_bundles.export'
   AND actor_user_id = $1
   AND scope_key = $2
   AND client_txn_id = 'txn-export-bundle'
`, adminID.String(), incidentID).Scan(&storedStatus, &storedResponse); err != nil {
		t.Fatalf("read shared Auth idempotency record: %v", err)
	}
	var storedJob map[string]any
	if err := json.Unmarshal(storedResponse, &storedJob); err != nil || storedStatus != http.StatusAccepted || storedJob["job_id"] != job["job_id"] {
		t.Fatalf("stored idempotency response changed: status=%d response=%s err=%v", storedStatus, storedResponse, err)
	}
	divergent := postExport(t, harness.Server, admin, map[string]any{
		"incident_id":         incidentID,
		"client_txn_id":       "txn-export-bundle",
		"reference_pack_mode": "embedded",
	})
	httptestx.RequireErrorEnvelope(t, divergent, http.StatusConflict, "client_txn_conflict")
	if countRows(t, harness.DB, `SELECT count(*) FROM route_idempotency WHERE route_key = 'incident_bundles.export' AND actor_user_id = $1 AND scope_key = $2 AND client_txn_id = 'txn-export-bundle'`, adminID.String(), incidentID) != 1 {
		t.Fatal("conflicting replay changed the shared idempotency row count")
	}
	for index, capabilities := range [][]string{{"snapshots"}, {"unknown/hostile capability"}} {
		beforeJobs := countRows(t, harness.DB, `SELECT count(*) FROM jobs`)
		beforePayloads := countRows(t, harness.DB, `SELECT count(*) FROM incident_bundle_job_payloads`)
		beforeIdempotency := countRows(t, harness.DB, `SELECT count(*) FROM route_idempotency WHERE route_key = 'incident_bundles.export'`)
		unsupportedRequired := postExport(t, harness.Server, admin, map[string]any{
			"incident_id":           incidentID,
			"client_txn_id":         "txn-export-required-capability-" + fmt.Sprint(index),
			"required_capabilities": capabilities,
		})
		body := httptestx.RequireErrorEnvelope(t, unsupportedRequired, http.StatusConflict, "extension_capability_not_supported")
		details := httptestx.RequireErrorDetails(t, body)
		if len(details) != 1 || details["profile_id"] != incidentPortabilityProfileID || strings.Contains(string(jsonRaw(t, details)), capabilities[0]) {
			t.Fatalf("required capability details were not exact and value-free: %#v", details)
		}
		if countRows(t, harness.DB, `SELECT count(*) FROM jobs`) != beforeJobs ||
			countRows(t, harness.DB, `SELECT count(*) FROM incident_bundle_job_payloads`) != beforePayloads ||
			countRows(t, harness.DB, `SELECT count(*) FROM route_idempotency WHERE route_key = 'incident_bundles.export'`) != beforeIdempotency {
			t.Fatal("capability rejection created a job, payload, or idempotency row")
		}
	}
	rejectedReplay := postExport(t, harness.Server, admin, map[string]any{
		"incident_id":           incidentID,
		"client_txn_id":         "txn-export-required-capability-0",
		"required_capabilities": []string{"different-value-same-terminal-result"},
	})
	replayBody := httptestx.RequireErrorEnvelope(t, rejectedReplay, http.StatusConflict, "extension_capability_not_supported")
	if details := httptestx.RequireErrorDetails(t, replayBody); len(details) != 1 || details["profile_id"] != incidentPortabilityProfileID {
		t.Fatalf("replayed capability rejection details mismatch: %#v", details)
	}
	if countRows(t, harness.DB, `SELECT count(*) FROM route_idempotency WHERE route_key = 'incident_bundles.export' AND client_txn_id = 'txn-export-required-capability-0'`) != 0 {
		t.Fatal("replayed capability rejection created idempotency state")
	}

	terminal := waitJob(t, harness.Server, admin, job["job_id"].(string))
	summary := terminal["result_summary"].(map[string]any)
	if summary["code"] != incidentBundleExportedCode {
		t.Fatalf("unexpected export summary: %#v", summary)
	}
	refs := summary["resource_refs"].([]any)
	if len(refs) != 1 || refs[0].(map[string]any)["kind"] != "incident_bundle" {
		t.Fatalf("export summary must contain one incident_bundle ref: %#v", refs)
	}
	requireIncidentPortabilityProof(
		t,
		harness.DB,
		job["job_id"].(string),
		"incident_portability.export",
		summary,
	)
	descriptorRoute := refs[0].(map[string]any)["route"].(string)
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+descriptorRoute, nil, httptestx.WithCookies(admin.Session))
	descriptor := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)["data"].(map[string]any)
	if descriptor["history_mode"] != "full" || descriptor["blob_mode"] != "full" || descriptor["manifest_sha256"] == "" {
		t.Fatalf("descriptor missing fixed modes or manifest hash: %#v", descriptor)
	}

	var recordedBundle, describedBundle uuid.UUID
	if err := harness.DB.QueryRow(`
SELECT p.bundle_id, e.bundle_id
  FROM incident_bundle_job_payloads p
  JOIN incident_bundle_exports e ON e.export_job_id = p.job_id
 WHERE p.job_id = $1
`, job["job_id"].(string)).Scan(&recordedBundle, &describedBundle); err != nil || recordedBundle != describedBundle {
		t.Fatalf("export attempt recorded bundle %s, descriptor names %s: %v", recordedBundle, describedBundle, err)
	}
	// The descriptor commits and reads back with no manifest table, actor or
	// creation column, and the runtime role cannot rewrite it; retention may
	// still remove it.
	t.Run("the descriptor stands without the dropped manifest table and columns", func(t *testing.T) {
		var manifestTables, droppedColumns int
		var canUpdate, canDelete bool
		if err := harness.DB.QueryRow(`
SELECT (SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
         WHERE n.nspname = 'public' AND c.relname = 'incident_bundle_manifest_files'),
       (SELECT count(*) FROM information_schema.columns
         WHERE table_schema = 'public' AND table_name = 'incident_bundle_exports'
           AND column_name IN ('exported_by_user_id', 'created_at')),
       has_table_privilege('cartulary_runtime', 'public.incident_bundle_exports', 'UPDATE'),
       has_table_privilege('cartulary_runtime', 'public.incident_bundle_exports', 'DELETE')
`).Scan(&manifestTables, &droppedColumns, &canUpdate, &canDelete); err != nil {
			t.Fatal(err)
		}
		if manifestTables != 0 || droppedColumns != 0 || canUpdate || !canDelete {
			t.Fatalf("export storage = manifest tables %d, dropped columns %d, runtime update %v, runtime delete %v", manifestTables, droppedColumns, canUpdate, canDelete)
		}
		if descriptor["bundle_id"] != describedBundle.String() || descriptor["incident_id"] != incidentID {
			t.Fatalf("descriptor read back %#v, want bundle %s of incident %s", descriptor, describedBundle, incidentID)
		}
	})
	// Migration 00049: each export and payload constraint refuses the row it
	// names. Every statement edits this export's own rows inside a transaction
	// that is rolled back.
	t.Run("each export and payload constraint refuses its bad row", func(t *testing.T) {
		const asImport = `UPDATE incident_bundle_job_payloads
   SET job_kind = 'import', incident_id = NULL, uploaded_sha256 = repeat('a', 64), %s
 WHERE job_id = $1`
		// A second descriptor of the same archive, and one that omits its
		// bundle, which has no default to take.
		const sharedArchive = `INSERT INTO incident_bundle_exports (bundle_id, incident_id, export_job_id, exported_at,
    manifest_sha256, reference_pack_mode, bundle_sha256, bundle_byte_size, bundle_storage_ref)
SELECT gen_random_uuid(), incident_id, gen_random_uuid(), exported_at,
       manifest_sha256, reference_pack_mode, bundle_sha256, bundle_byte_size, bundle_storage_ref
  FROM incident_bundle_exports WHERE export_job_id = $1`
		const omittedBundle = `INSERT INTO incident_bundle_exports (incident_id, export_job_id, exported_at,
    manifest_sha256, reference_pack_mode, bundle_sha256, bundle_byte_size, bundle_storage_ref)
SELECT incident_id, gen_random_uuid(), exported_at,
       manifest_sha256, reference_pack_mode, bundle_sha256, bundle_byte_size, bundle_storage_ref || '.other'
  FROM incident_bundle_exports WHERE export_job_id = $1`
		for _, tc := range []struct {
			name, statement, code, constraint, column string
		}{
			{"an empty archive", `UPDATE incident_bundle_exports SET bundle_byte_size = 0 WHERE export_job_id = $1`, "23514", "incident_bundle_exports_bundle_byte_size_check", ""},
			{"a required capability", `UPDATE incident_bundle_exports SET required_capabilities = '{snapshots}' WHERE export_job_id = $1`, "23514", "incident_bundle_exports_required_capabilities_check", ""},
			{"an unknown optional section", `UPDATE incident_bundle_exports SET optional_sections = '{snapshots,unknown}' WHERE export_job_id = $1`, "23514", "incident_bundle_exports_optional_sections_check", ""},
			{"a shared archive", sharedArchive, "23505", "incident_bundle_exports_bundle_storage_ref_key", ""},
			{"an omitted bundle", omittedBundle, "23502", "", "bundle_id"},
			{"an export holding a staged upload", `UPDATE incident_bundle_job_payloads SET bundle_staging_ref = 'incident-bundles/staged.bundle' WHERE job_id = $1`, "23514", "incident_bundle_payload_kind_ck", ""},
			{"an export without its request", `UPDATE incident_bundle_job_payloads SET request_json = NULL WHERE job_id = $1`, "23514", "incident_bundle_payload_kind_ck", ""},
			{"an import naming a bundle", fmt.Sprintf(asImport, "request_json = NULL"), "23514", "incident_bundle_payload_kind_ck", ""},
			{"an import keeping a request copy", fmt.Sprintf(asImport, "bundle_id = NULL"), "23514", "incident_bundle_payload_kind_ck", ""},
		} {
			t.Run(tc.name, func(t *testing.T) {
				tx, err := harness.DB.BeginTx(t.Context(), nil)
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = tx.Rollback() }()
				_, err = tx.ExecContext(t.Context(), tc.statement, job["job_id"].(string))
				var pgerr *pgconn.PgError
				if !errors.As(err, &pgerr) || pgerr.Code != tc.code || pgerr.ConstraintName != tc.constraint && tc.constraint != "" || pgerr.ColumnName != tc.column && tc.column != "" {
					t.Fatalf("got %v, want SQLSTATE %s on %s%s", err, tc.code, tc.constraint, tc.column)
				}
			})
		}
	})
	t.Run("queued export recovers through the named runner", func(t *testing.T) {
		testQueuedExportRecoveryThroughNamedRunner(
			t,
			harness,
			admin,
			adminID,
			uuid.MustParse(incidentID),
			func() *appsupport.ServerHarness {
				return runtime.StartServer(t, appsupport.ServerOptions{Prefix: "incident-bundle-named-runner-recovery", Database: database, ObjectStore: harness.ObjectStore, Env: retainedRoots, TestRouteMode: appserver.TestRouteModeDisabled, ConfigureRuntime: appsupport.ShortJobRecoveryScan})
			},
		)
	})
}

func testQueuedExportRecoveryThroughNamedRunner(
	t *testing.T,
	first *appsupport.ServerHarness,
	admin authcookietest.AuthCookies,
	adminID uuid.UUID,
	incidentID uuid.UUID,
	restart func() *appsupport.ServerHarness,
) {
	// Stop the first process before admitting the job so no in-process Notify
	// hint can participate. The second process must discover the durable queued
	// job during the named runner's activation scan.
	first.Server.Close()

	// Production admission writes the queued job, its payload and its
	// idempotency receipt in one transaction, as the route does.
	definitions := appsupport.RecognizedJobDefinitions(t)
	catalog, err := jobs.NewCatalog(definitions)
	if err != nil {
		t.Fatal(err)
	}
	transactions := collaborationsupport.NewJobTransactionsWithTerminalEffects(catalog, reference_data.JobTerminalEffects{}, collaborationsupport.TestWorkerRuntimeContracts(definitions))
	queued := incidentbundles.AdmitExportForTest(t, first.Pool, transactions, adminID, incidentID, "txn-incident-bundle-recovery")
	jobID := uuid.MustParse(queued.JobID)

	second := restart()
	terminal := waitJob(t, second.Server, admin, queued.JobID)
	if summary := terminal["result_summary"].(map[string]any); summary["code"] != incidentBundleExportedCode {
		t.Fatalf("recovered export summary = %#v", summary)
	}
	if countRows(t, second.DB, `SELECT count(*) FROM incident_bundle_exports WHERE export_job_id = $1`, jobID) != 1 {
		t.Fatal("named recovery produced missing or duplicate Incident Bundle descriptors")
	}
	if countRows(t, second.DB, `SELECT count(*) FROM extension_job_commit_proofs WHERE job_id = $1`, jobID) != 1 {
		t.Fatal("named recovery produced missing or duplicate terminal commit proofs")
	}
	storageRef := stringScalar(t, second.DB, `SELECT bundle_storage_ref FROM incident_bundle_exports WHERE export_job_id=$1`, jobID)
	artifact, readErr := os.ReadFile(exportedBundleTestPath(t, second.Server, storageRef))
	if readErr != nil {
		t.Fatal(readErr)
	}
	var manifest incidentBundleManifestMirror
	if err := json.Unmarshal(portabilitysupport.ZipFile(t, artifact, "manifest.json"), &manifest); err != nil || manifest.BundleVersion != 8 {
		t.Fatalf("previously queued export did not generate the current bundle version 8: version=%d err=%v", manifest.BundleVersion, err)
	}
}

func TestExportJobAuthorizationReDerivesIncidentMembership_Integration(t *testing.T) {
	harness := appsupport.StartRuntime(t).StartServer(t, appsupport.ServerOptions{Prefix: "extension_profile-incident-bundle-export-auth", TestRouteMode: appserver.TestRouteModeDisabled})
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "txn-incident-bundle-export-auth-source",
		"incident_key":  "BUNDLE-EXPORT-AUTH",
		"title":         "Incident bundle export auth",
	})
	incidentID := incident["incident_id"].(string)
	timelineroutetest.CreateRow(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id":                   "txn-incident-bundle-export-auth-row",
		"timeline.activity_synopsis_text": "Portable event for auth",
	})

	submitterPassword := "BundleSubmitterPassphrase11!"
	memberAdminPassword := "BundleMemberAdminPassphrase11!"
	memberOnlyPassword := "BundleMemberOnlyPassphrase11!"
	nonmemberAdminPassword := "BundleNonmemberAdminPassphrase11!"
	submitterUser := flowtest.SeedLocalUserRecord(t, harness.DB, "extension_profile-bundle-submitter@example.test", "ExtensionProfile Bundle Submitter", submitterPassword, false, true, true)
	memberAdminUser := flowtest.SeedLocalUserRecord(t, harness.DB, "extension_profile-bundle-member-admin@example.test", "ExtensionProfile Bundle Member Admin", memberAdminPassword, false, true, true)
	memberOnlyUser := flowtest.SeedLocalUserRecord(t, harness.DB, "extension_profile-bundle-member-only@example.test", "ExtensionProfile Bundle Member Only", memberOnlyPassword, false, false, true)
	nonmemberAdminUser := flowtest.SeedLocalUserRecord(t, harness.DB, "extension_profile-bundle-nonmember-admin@example.test", "ExtensionProfile Bundle Nonmember Admin", nonmemberAdminPassword, false, true, true)
	submitterAuth := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, submitterUser.Email, submitterPassword, nil)
	memberAdminAuth := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, memberAdminUser.Email, memberAdminPassword, nil)
	memberOnlyLogin := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, memberOnlyUser.Email, memberOnlyPassword, nil)
	nonmemberAdminAuth := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, nonmemberAdminUser.Email, nonmemberAdminPassword, nil)
	submitterLogin := submitterAuth
	memberAdminLogin := memberAdminAuth
	nonmemberAdminLogin := nonmemberAdminAuth

	scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id": "txn-incident-bundle-export-auth-submitter-membership",
		"user_id":       submitterUser.ID.String(),
		"role":          "viewer",
	})
	memberAdminMembership := scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id": "txn-incident-bundle-export-auth-member-admin-membership",
		"user_id":       memberAdminUser.ID.String(),
		"role":          "viewer",
	})
	scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id": "txn-incident-bundle-export-auth-member-only-membership",
		"user_id":       memberOnlyUser.ID.String(),
		"role":          "admin",
	})
	capabilityProbe := postExport(t, harness.Server, nonmemberAdminLogin, map[string]any{
		"incident_id":           incidentID,
		"client_txn_id":         "txn-export-capability-nonmember",
		"required_capabilities": []string{"membership-oracle-probe"},
	})
	capabilityProbeBody := httptestx.RequireErrorEnvelope(t, capabilityProbe, http.StatusNotFound, "incident_bundle_not_found")
	if strings.Contains(string(jsonRaw(t, capabilityProbeBody)), "membership-oracle-probe") {
		t.Fatal("membership-first capability rejection echoed the submitted value")
	}

	// Keep the real worker inside its source read until the authorization
	// transitions finish. Cancellation must not race a tiny export's completion.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	sourceReadBarrier, err := harness.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sourceReadBarrier.Rollback() }()
	if _, err := sourceReadBarrier.ExecContext(ctx, `LOCK TABLE timeline_events IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatalf("hold export source read: %v", err)
	}

	exportJob := httptestx.RequireSuccessEnvelope(t, postExport(t, harness.Server, submitterLogin, map[string]any{
		"incident_id":   incidentID,
		"client_txn_id": "txn-export-auth-blocked",
	}), http.StatusAccepted)["data"].(map[string]any)
	jobID := exportJob["job_id"].(string)
	waitJobWithStatus(t, harness.Server, submitterLogin, jobID, "running")

	submitterRead := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID, nil, httptestx.WithCookies(submitterAuth.Session))
	httptestx.RequireSuccessEnvelope(t, submitterRead, http.StatusOK)
	memberAdminRead := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID, nil, httptestx.WithCookies(memberAdminAuth.Session))
	httptestx.RequireSuccessEnvelope(t, memberAdminRead, http.StatusOK)
	memberOnlyRead := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID, nil, httptestx.WithCookies(memberOnlyLogin.Session))
	httptestx.RequireErrorEnvelope(t, memberOnlyRead, http.StatusNotFound, "job_not_found")
	nonmemberAdminRead := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID, nil, httptestx.WithCookies(nonmemberAdminAuth.Session))
	httptestx.RequireErrorEnvelope(t, nonmemberAdminRead, http.StatusNotFound, "job_not_found")
	nonmemberAdminCancel := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID+"/cancel", map[string]any{
		"client_txn_id": "txn-export-auth-nonmember-cancel",
	}, httptestx.WithCookies(nonmemberAdminAuth.Session, nonmemberAdminAuth.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, nonmemberAdminAuth.CSRF.Value))
	httptestx.RequireErrorEnvelope(t, nonmemberAdminCancel, http.StatusNotFound, "job_not_found")
	memberViewerCancel := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID+"/cancel", map[string]any{
		"client_txn_id": "txn-export-auth-member-viewer-cancel",
	}, httptestx.WithCookies(memberAdminAuth.Session, memberAdminAuth.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, memberAdminAuth.CSRF.Value))
	// Core 01 §3.3.9.1 / REQ-01-704: a member who neither submitted the job
	// nor administers its incident receives the missing job's response.
	httptestx.RequireErrorEnvelope(t, memberViewerCancel, http.StatusNotFound, "job_not_found")

	scenariotest.PatchMembership(t, harness.Server, admin, incidentID, memberAdminUser.ID.String(), map[string]any{
		"base_membership_version": memberAdminMembership["membership_version"],
		"role":                    "admin",
	})
	memberAdminCancel := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID+"/cancel", map[string]any{
		"client_txn_id": "txn-export-auth-member-admin-cancel",
	}, httptestx.WithCookies(memberAdminAuth.Session, memberAdminAuth.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, memberAdminAuth.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, memberAdminCancel, http.StatusOK)
	if err := sourceReadBarrier.Rollback(); err != nil {
		t.Fatalf("release export source read: %v", err)
	}

	terminal := waitJobWithStatus(t, harness.Server, memberAdminLogin, jobID, "canceled")
	if terminal["status"] != "canceled" {
		t.Fatalf("export job must stop at canceled after authorized cancel: %#v", terminal)
	}
	if countRows(t, harness.DB, `SELECT count(*) FROM extension_job_cancellation_observations WHERE job_id = $1`, jobID) != 1 {
		t.Fatal("accepted Incident Portability cancellation must retain one observation")
	}
	if countRows(t, harness.DB, `SELECT count(*) FROM extension_job_commit_proofs WHERE job_id = $1`, jobID) != 0 {
		t.Fatal("canceled Incident Portability job must not publish a success proof")
	}
}

func TestImportEnvelopeIdempotencyAndImportedIncidentOpen_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	sourceHarness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension_profile-incident-bundle-source", TestRouteMode: appserver.TestRouteModeDisabled})
	targetHarness := startIsolatedIncidentBundleServer(t, runtime, "extension_profile-incident-bundle-target")
	sourceAdmin, sourceAdminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, sourceHarness.Server.HTTP.URL)
	targetAdmin, targetAdminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, targetHarness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, sourceHarness.Server, sourceAdmin, map[string]any{
		"client_txn_id": "txn-incident-bundle-import-source",
		"incident_key":  "BUNDLE-IMPORT",
		"title":         "Incident bundle import",
	})
	incidentID := incident["incident_id"].(string)
	row := timelineroutetest.CreateRow(t, sourceHarness.Server, sourceAdmin, incidentID, map[string]any{
		"client_txn_id":                   "txn-incident-bundle-import-row",
		"timeline.activity_synopsis_text": "Imported portable event",
	})
	recordID := row["row"].(map[string]any)["record_id"].(string)
	seededState := seedIncidentBundlePortableState(t, sourceHarness, incidentID, recordID, sourceAdminID.String())
	deletedTagID, deletedTagChangeSet := seedPortableDeletedTagHistory(t, sourceHarness, incidentID, seededState.HistoryHostRecordID, sourceAdminID)
	sourceViewerID := flowtest.SeedActor(t, sourceHarness.DB, flowtest.ActorAttributes{Email: "extension_profile-import-source-viewer@example.test", DisplayName: "Enterprise integration Import Source Viewer"}).ID.String()
	scenariotest.CreateMembership(t, sourceHarness.Server, sourceAdmin, incidentID, map[string]any{
		"client_txn_id": "txn-incident-bundle-source-viewer",
		"user_id":       sourceViewerID,
		"role":          "viewer",
	})
	if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents`) != 0 {
		t.Fatalf("target deployment must start empty before incident bundle import")
	}
	// Each step builds on the steps before it, so a failed step ends the test.
	step := func(name string, f func(t *testing.T)) {
		t.Helper()
		if !t.Run(name, f) {
			t.FailNow()
		}
	}
	var (
		importJob, summary                                      map[string]any
		importCommitID, importedStorageKey, rollbackChangeSetID string
		finalization                                            importFinalizationSideEffects
	)
	exportJob := httptestx.RequireSuccessEnvelope(t, postExport(t, sourceHarness.Server, sourceAdmin, map[string]any{
		"incident_id":   incidentID,
		"client_txn_id": "txn-export-for-import",
	}), http.StatusAccepted)["data"].(map[string]any)
	exportTerminal := waitJob(t, sourceHarness.Server, sourceAdmin, exportJob["job_id"].(string))
	exportRef := exportTerminal["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)
	bundleID := exportRef["id"].(string)
	var bundleStorageRef string
	if err := sourceHarness.DB.QueryRow(`SELECT bundle_storage_ref FROM incident_bundle_exports WHERE bundle_id = $1`, bundleID).Scan(&bundleStorageRef); err != nil {
		t.Fatalf("query exported bundle reference: %v", err)
	}
	bundleBytes, err := os.ReadFile(exportedBundleTestPath(t, sourceHarness.Server, bundleStorageRef))
	if err != nil {
		t.Fatalf("read exported bundle: %v", err)
	}
	step("identical source state exports identical members", func(t *testing.T) {
		secondExportJob := httptestx.RequireSuccessEnvelope(t, postExport(t, sourceHarness.Server, sourceAdmin, map[string]any{
			"incident_id":   incidentID,
			"client_txn_id": "txn-export-for-import-determinism",
		}), http.StatusAccepted)["data"].(map[string]any)
		secondExportTerminal := waitJob(t, sourceHarness.Server, sourceAdmin, secondExportJob["job_id"].(string))
		secondExportRef := secondExportTerminal["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)
		var secondBundleStorageRef string
		if err := sourceHarness.DB.QueryRow(`SELECT bundle_storage_ref FROM incident_bundle_exports WHERE bundle_id = $1`, secondExportRef["id"].(string)).Scan(&secondBundleStorageRef); err != nil {
			t.Fatalf("query second exported bundle reference: %v", err)
		}
		secondBundleBytes, err := os.ReadFile(exportedBundleTestPath(t, sourceHarness.Server, secondBundleStorageRef))
		if err != nil {
			t.Fatalf("read second exported bundle: %v", err)
		}
		for _, memberPath := range []string{
			"integrity/checksums.sha256",
			"data/record_tags.ndjson",
			"data/timeline_time_profiles.ndjson",
			"data/parties.ndjson",
			"data/entity_preserved_identifiers.ndjson",
			"data/artifact_findings.ndjson",
			"data/artifact_investigative_queries.ndjson",
			"data/artifact_forensic_keywords.ndjson",
			"data/handoff_risk_refs.ndjson",
			"data/change_sets.ndjson",
			"data/record_revisions.ndjson",
		} {
			if !bytes.Equal(portabilitysupport.ZipFile(t, bundleBytes, memberPath), portabilitysupport.ZipFile(t, secondBundleBytes, memberPath)) {
				t.Fatalf("source-state export member %s changed across identical DB exports", memberPath)
			}
		}

	})
	step("a corrupt bundle fails closed", func(t *testing.T) {
		corruptBytes := corruptZipMember(t, bundleBytes, "data/records.ndjson")
		failed := postImport(t, targetHarness.Server, targetAdmin, `{"client_txn_id":"txn-import-bundle-corrupt"}`, corruptBytes, "bundle-corrupt.zip")
		failedJob := httptestx.RequireSuccessEnvelope(t, failed, http.StatusAccepted)["data"].(map[string]any)
		failedTerminal := waitFailedJob(t, targetHarness.Server, targetAdmin, failedJob["job_id"].(string))
		errorSummary := failedTerminal["error_summary"].(map[string]any)
		if errorSummary["code"] != "incident_bundle_import_rejected" {
			t.Fatalf("corrupt import must fail closed with incident_bundle_import_rejected: %#v", errorSummary)
		}
		details := errorSummary["details"].(map[string]any)
		if details["reason_code"] != "checksum_mismatch" {
			t.Fatalf("corrupt import reason mismatch: %#v", details)
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents WHERE id = $1`, incidentID) != 0 {
			t.Fatalf("failed import must not make incident visible")
		}
		awaitImportInputCleanup(t, targetHarness, failedJob["job_id"].(string))

	})
	step("an exact replay returns the job and a divergent one conflicts", func(t *testing.T) {
		first := postImport(t, targetHarness.Server, targetAdmin, `{"client_txn_id":"txn-import-bundle"}`, bundleBytes, "bundle.zip")
		importJob = httptestx.RequireSuccessEnvelope(t, first, http.StatusAccepted)["data"].(map[string]any)
		replay := postImport(t, targetHarness.Server, targetAdmin, `{"client_txn_id":"txn-import-bundle"}`, bundleBytes, "bundle-renamed.zip")
		replayedJob := httptestx.RequireSuccessEnvelope(t, replay, http.StatusAccepted)["data"].(map[string]any)
		if replayedJob["job_id"] != importJob["job_id"] {
			t.Fatalf("exact import replay returned different job: first=%v replay=%v", importJob["job_id"], replayedJob["job_id"])
		}
		divergent := postImport(t, targetHarness.Server, targetAdmin, `{"client_txn_id":"txn-import-bundle"}`, append(bundleBytes, 0), "bundle.zip")
		httptestx.RequireErrorEnvelope(t, divergent, http.StatusConflict, "client_txn_conflict")

		terminal := waitJob(t, targetHarness.Server, targetAdmin, importJob["job_id"].(string))
		summary = terminal["result_summary"].(map[string]any)
		if summary["code"] != incidentBundleImportedCode {
			t.Fatalf("unexpected import summary: %#v", summary)
		}
		ref := summary["resource_refs"].([]any)[0].(map[string]any)
		if ref["kind"] != "incident" || ref["id"] != incidentID {
			t.Fatalf("import summary must reference imported incident: %#v", ref)
		}
	})
	t.Run("membership audit carries the import's client transaction", func(t *testing.T) {
		var clientTxnID sql.NullString
		if err := targetHarness.DB.QueryRow(`
SELECT client_txn_id
  FROM deployment_admin_audit_events
 WHERE incident_id = $1
   AND actor_user_id = $2
   AND target_user_id = $2
   AND event_source = 'incidents'
   AND event_kind = 'incident_membership_created'
`, incidentID, targetAdminID.String()).Scan(&clientTxnID); err != nil {
			t.Fatalf("query imported membership audit: %v", err)
		}
		if !clientTxnID.Valid || clientTxnID.String != "txn-import-bundle" {
			t.Fatalf("imported membership audit client_txn_id = %#v, want txn-import-bundle", clientTxnID)
		}
	})
	step("the import reproduces every family and admits only the importer", func(t *testing.T) {
		importCommitID = requireIncidentPortabilityProof(
			t,
			targetHarness.DB,
			importJob["job_id"].(string),
			"incident_portability.import",
			summary,
		)
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM change_sets WHERE incident_id = $1`, incidentID, "change_set count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM record_revisions rr JOIN records r ON r.record_id = rr.record_id WHERE r.incident_id = $1`, incidentID, "revision count")
		if got := collaborationsupport.CountIntents(t, targetHarness.DB, collaborationsupport.IntentSelector{
			IncidentID: incidentID, EventFamily: "record_changed",
		}); got != 0 {
			t.Fatalf("historical revision import emitted %d live record_changed intents, want 0", got)
		}
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM record_links WHERE incident_id = $1`, incidentID, "record-link count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM record_tags WHERE incident_id = $1`, incidentID, "record-tag attachment count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM evidence_custody_events WHERE incident_id = $1`, incidentID, "evidence custody count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM entity_mentions em JOIN records r ON r.record_id = em.source_record_id WHERE r.incident_id = $1`, incidentID, "entity mention count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM timeline_time_conversion_profiles WHERE incident_id = $1`, incidentID, "timeline time conversion profile count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM parties WHERE incident_id = $1`, incidentID, "party count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM identities WHERE incident_id = $1`, incidentID, "identity count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM assessments WHERE incident_id = $1`, incidentID, "assessment count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM task_requests WHERE incident_id = $1`, incidentID, "task-request count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM decisions WHERE incident_id = $1`, incidentID, "decision count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM entity_preserved_identifiers WHERE incident_id = $1`, incidentID, "entity preserved identifier count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM artifact_findings WHERE incident_id = $1`, incidentID, "artifact finding count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM artifact_investigative_queries WHERE incident_id = $1`, incidentID, "artifact investigative query count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM artifact_forensic_keywords WHERE incident_id = $1`, incidentID, "artifact forensic keyword count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM handoff_risk_refs WHERE incident_id = $1`, incidentID, "handoff risk ref count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM saved_views WHERE incident_id = $1`, incidentID, "saved view count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM indicator_observations WHERE incident_id = $1`, incidentID, "indicator observation count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM indicator_state_intervals WHERE incident_id = $1`, incidentID, "indicator lifecycle interval count")
		compareSourceTargetCount(t, sourceHarness.DB, targetHarness.DB, `SELECT count(*) FROM records WHERE incident_id = $1 AND row_version = 2`, incidentID, "row_version=2 record count")
		if got := stringScalar(t, targetHarness.DB, `SELECT local_label FROM timeline_time_conversion_profiles WHERE incident_id = $1`, incidentID); got != "America/New_York" {
			t.Fatalf("imported time conversion profile changed: got %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT display_name FROM parties WHERE record_id = $1`, seededState.PartyRecordID); got != "Portable Party" {
			t.Fatalf("imported party display name changed: got %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT normalized_value FROM entity_preserved_identifiers WHERE record_id = $1`, seededState.HistoryHostRecordID); got != "portable-host" {
			t.Fatalf("imported preserved identifier changed: got %q", got)
		}
		if countRows(t, targetHarness.DB, `SELECT COUNT(*) FROM indicator_observations WHERE incident_id = $1 AND deleted_at IS NOT NULL AND deleted_by_user_id IS NOT NULL`, uuid.MustParse(incidentID)) != 1 {
			t.Fatal("import did not retain the Indicator observation tombstone")
		}
		if countRows(t, targetHarness.DB, `SELECT COUNT(*) FROM indicator_state_intervals WHERE incident_id = $1 AND deleted_at IS NOT NULL AND deleted_by_user_id IS NOT NULL`, uuid.MustParse(incidentID)) != 1 {
			t.Fatal("import did not retain the Indicator lifecycle tombstone")
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT finding_statement FROM artifact_grid_projection WHERE record_id = $1`, seededState.FindingArtifactRecordID); got != "Portable finding statement" {
			t.Fatalf("imported finding projection changed: got %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT investigative_query_query_text FROM artifact_grid_projection WHERE record_id = $1`, seededState.QueryArtifactRecordID); got != "SecurityEvent | take 10" {
			t.Fatalf("imported investigative query projection changed: got %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT forensic_keyword_pattern FROM artifact_grid_projection WHERE record_id = $1`, seededState.KeywordArtifactRecordID); got != "PortableKeyword" {
			t.Fatalf("imported forensic keyword projection changed: got %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT risk_ref_text FROM handoff_risk_refs WHERE handoff_record_id = $1`, seededState.HandoffArtifactRecordID); got != "Portable Risk" {
			t.Fatalf("imported handoff risk ref changed: got %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT layout_json->>'frozen_through_field_key' FROM saved_views WHERE saved_view_id=$1`, seededState.SavedViewID); got != "timeline.activity_synopsis_text" {
			t.Fatalf("current-format import lost frozen configuration: %q", got)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT layout_json->>'layout_schema_id' FROM saved_views WHERE saved_view_id=$1`, seededState.SavedViewID); got != "cartulary.layout.v2" {
			t.Fatalf("import persisted old layout: %q", got)
		}

		if got := stringScalar(t, targetHarness.DB, `SELECT display_name FROM saved_views WHERE saved_view_id = $1 AND owner_user_id = $2`, seededState.SavedViewID, targetAdminID.String()); got != "Portable saved view" {
			t.Fatalf("imported saved view owner/display changed: got %q", got)
		}
		openResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, targetHarness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/workbook-startup", nil, httptestx.WithCookies(targetAdmin.Session))
		httptestx.RequireSuccessEnvelope(t, openResp, http.StatusOK)
		var projectionCount int
		if err := targetHarness.DB.QueryRow(`SELECT count(*) FROM timeline_grid_projection WHERE record_id = $1`, recordID).Scan(&projectionCount); err != nil {
			t.Fatalf("query imported projection: %v", err)
		}
		if projectionCount != 1 {
			t.Fatalf("imported timeline projection missing, count=%d", projectionCount)
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incident_memberships WHERE incident_id = $1`, incidentID) != 1 {
			t.Fatalf("import should create only local importer membership")
		}
		finalization = snapshotImportFinalizationSideEffects(t, targetHarness.DB, incidentID, targetAdminID.String())
		if finalization.MembershipRows != 1 || finalization.DefaultPreferenceRows != 1 || finalization.UserPreferenceRows != 1 || finalization.MembershipAuditRows != 1 || finalization.MembershipProjectionRows != 1 {
			t.Fatalf("import finalization side effects mismatch: %#v", finalization)
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incident_memberships WHERE incident_id = $1 AND user_id = $2`, incidentID, sourceViewerID) != 0 {
			t.Fatalf("import must not recreate source deployment-local membership")
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incident_bundle_imported_actors WHERE incident_id = $1 AND source_actor_id = $2`, incidentID, sourceAdminID.String()) == 0 {
			t.Fatalf("import must preserve historical attribution as inert actor descriptors")
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incident_bundle_imported_attributions WHERE incident_id = $1 AND source_table = 'change_sets' AND source_column = 'actor_user_id' AND source_actor_id = $2 AND local_user_id = $3`, incidentID, sourceAdminID.String(), targetAdminID.String()) == 0 {
			t.Fatalf("import must retain source actor attribution sidecars")
		}
	})
	step("a re-export keeps source attribution", func(t *testing.T) {
		reexportedBundle := exportBundleBytes(
			t,
			targetHarness,
			targetAdmin,
			incidentID,
			"txn-reexport-imported-record-attribution",
		)
		if !bytes.Equal(
			portabilitysupport.ZipFile(t, bundleBytes, "data/records.ndjson"),
			portabilitysupport.ZipFile(t, reexportedBundle, "data/records.ndjson"),
		) {
			t.Fatal("re-export changed portable Records source attribution or envelope fields")
		}
		for _, exported := range [][]byte{bundleBytes, reexportedBundle} {
			rows := decodeNDJSONRows(t, portabilitysupport.ZipFile(t, exported, "data/evidence_records.ndjson"))
			if len(rows) != 1 || rows[0]["record_id"] != seededState.EvidenceRecordID || rows[0]["owner_user_id"] != sourceAdminID.String() {
				t.Fatalf("portable Evidence assignment=%#v", rows)
			}
		}
		for _, table := range []string{"evidence", "evidence_grid_projection"} {
			if got := stringScalar(t, targetHarness.DB, "SELECT owner_user_id::text FROM "+table+" WHERE record_id=$1", seededState.EvidenceRecordID); got != targetAdminID.String() {
				t.Fatalf("%s runtime owner=%q", table, got)
			}
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incident_bundle_imported_attributions WHERE incident_id=$1 AND source_table='evidence' AND source_column='owner_user_id' AND source_actor_id=$2 AND local_user_id=$3`, incidentID, sourceAdminID.String(), targetAdminID.String()) != 1 {
			t.Fatal("Evidence owner historical attribution missing")
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM users WHERE id=$1`, sourceAdminID.String()) != 0 {
			t.Fatal("portable Evidence owner created a source user")
		}
	})
	step("tags, custody and blob bytes import under a target identity", func(t *testing.T) {
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM record_tags WHERE incident_id = $1 AND record_id = $2 AND normalized_tag_name = 'extensionprofile portability'`, incidentID, recordID) != 1 {
			t.Fatalf("import must preserve record tag attachments")
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM evidence_custody_events WHERE incident_id = $1 AND evidence_record_id = $2`, incidentID, seededState.EvidenceRecordID) != 1 {
			t.Fatalf("import must preserve evidence custody events")
		}
		var importedSHA string
		if err := targetHarness.DB.QueryRow(`SELECT storage_key, observed_sha256_hex FROM object_blobs WHERE incident_id = $1 AND object_blob_id = $2`, incidentID, seededState.ObjectBlobID).Scan(&importedStorageKey, &importedSHA); err != nil {
			t.Fatalf("query imported object blob: %v", err)
		}
		if importedSHA != seededState.BlobSHA {
			t.Fatalf("imported blob hash mismatch: got %s want %s", importedSHA, seededState.BlobSHA)
		}
		keyParts, err := blobref.ParseObjectBlobStorageKey(importedStorageKey)
		if err != nil || keyParts.IncidentID.String() != incidentID || keyParts.ObjectBlobID.String() != seededState.ObjectBlobID {
			t.Fatalf("imported blob has invalid target-owned identity: %s %v", importedStorageKey, err)
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM extension_staged_objects s JOIN extension_staged_object_references r USING(staging_id) WHERE s.storage_identity=$1 AND s.state='published' AND s.owner_profile_id='evidence' AND r.owner_resource_kind='object_blob' AND r.owner_resource_id=$2`, importedStorageKey, incidentID+":"+seededState.ObjectBlobID) != 1 {
			t.Fatal("blob ownership was not published atomically")
		}
		rc, _, err := targetHarness.ObjectStore.ReadObject(context.Background(), importedStorageKey, objectstore.ReadOptions{})
		if err != nil {
			t.Fatalf("read imported blob: %v", err)
		}
		importedBytes, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read imported blob bytes: %v", err)
		}
		if !bytes.Equal(importedBytes, seededState.BlobBytes) {
			t.Fatalf("imported blob bytes changed: got %q want %q", importedBytes, seededState.BlobBytes)
		}
	})
	step("imported history reads stably and rolls back", func(t *testing.T) {
		historyResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, targetHarness.Server.HTTP.URL+"/api/v1/records/"+recordID+"/history", nil, httptestx.WithCookies(targetAdmin.Session))
		historyData := httptestx.RequireSuccessEnvelope(t, historyResp, http.StatusOK)["data"].(map[string]any)
		historyItems := historyData["items"].([]any)
		foundSourceActor := false
		for _, raw := range historyItems {
			item := raw.(map[string]any)
			if item["source_actor_id"] == sourceAdminID.String() {
				foundSourceActor = true
				break
			}
		}
		if !foundSourceActor {
			t.Fatalf("imported history must expose source_actor_id=%s, got %#v", sourceAdminID.String(), historyItems)
		}
		firstImportedHistory := getRecordHistoryItems(t, targetHarness.Server, targetAdmin, seededState.HistoryHostRecordID)
		secondImportedHistory := getRecordHistoryItems(t, targetHarness.Server, targetAdmin, seededState.HistoryHostRecordID)
		if pages := getRecordHistoryPages(t, targetHarness.Server, targetAdmin, seededState.HistoryHostRecordID, 1); !reflect.DeepEqual(pages, firstImportedHistory) {
			t.Fatal("pagination changed imported semantic events, attribution, selectors or eligibility")
		}

		reversibleFirst := requireHistoryItemForChangeSet(t, firstImportedHistory, seededState.ReversibleChangeSetID)
		reversibleSecond := requireHistoryItemForChangeSet(t, secondImportedHistory, seededState.ReversibleChangeSetID)
		nonreversibleFirst := requireHistoryItemForChangeSet(t, firstImportedHistory, seededState.NonReversibleChangeSetID)
		nonreversibleSecond := requireHistoryItemForChangeSet(t, secondImportedHistory, seededState.NonReversibleChangeSetID)
		reversibleRef, _ := reversibleFirst["history_entry_ref"].(string)
		reversibleSecondRef, _ := reversibleSecond["history_entry_ref"].(string)
		nonreversibleRef, _ := nonreversibleFirst["history_entry_ref"].(string)
		nonreversibleSecondRef, _ := nonreversibleSecond["history_entry_ref"].(string)
		if reversibleRef == "" || reversibleRef != reversibleSecondRef {
			t.Fatalf("imported reversible history selector must be stable across reads: first=%#v second=%#v", reversibleFirst, reversibleSecond)
		}
		if nonreversibleRef == "" || nonreversibleRef != nonreversibleSecondRef {
			t.Fatalf("imported nonreversible history selector must be stable across reads: first=%#v second=%#v", nonreversibleFirst, nonreversibleSecond)
		}
		if actions, _ := nonreversibleFirst["available_rollback_actions"].([]any); len(actions) != 2 || nonreversibleFirst["reversible"] != true {
			t.Fatalf("canonical imported record-tag create history should remain reversible: %#v", nonreversibleFirst)
		}
		reversibleRollback := postRollback(t, targetHarness.Server, targetAdmin, seededState.HistoryHostRecordID, map[string]any{
			"base_row_version": 2,
			"client_txn_id":    "txn-imported-reversible-rollback",
			"target":           map[string]any{"kind": "history_entry", "history_entry_ref": reversibleRef},
		})
		if reversibleRollback.StatusCode != http.StatusOK {
			t.Fatalf("imported reversible rollback failed: status=%d body=%#v", reversibleRollback.StatusCode, httptestx.ReadJSONBody(t, reversibleRollback))
		}
		rollbackData := httptestx.RequireSuccessEnvelope(t, reversibleRollback, http.StatusOK)["data"].(map[string]any)
		var rollbackIDIsString bool
		rollbackChangeSetID, rollbackIDIsString = rollbackData["rollback_change_set_id"].(string)
		parsedRollbackID, rollbackIDErr := uuid.Parse(rollbackChangeSetID)
		if !rollbackIDIsString || rollbackIDErr != nil || parsedRollbackID == uuid.Nil || parsedRollbackID.String() != rollbackChangeSetID {
			t.Fatalf("rollback change-set identity must be a canonical nonzero UUID: %#v", rollbackData)
		}
		committedRollbackID := stringScalar(t, targetHarness.DB, `
SELECT cs.change_set_id::text
  FROM change_sets cs
  JOIN record_revisions rr ON rr.change_set_id = cs.change_set_id
 WHERE rr.record_id = $1 AND rr.row_version = 3
   AND cs.incident_id = $2 AND cs.actor_user_id = $3
   AND cs.source = 'rollback'
   AND cs.client_txn_id = 'txn-imported-reversible-rollback'
`, seededState.HistoryHostRecordID, incidentID, targetAdminID.String())
		if rollbackChangeSetID != committedRollbackID {
			t.Fatalf("rollback receipt change set=%q committed=%q", rollbackChangeSetID, committedRollbackID)
		}
		if rollbackData["row_version"] != float64(3) {
			t.Fatalf("imported reversible rollback returned unexpected payload: %#v", rollbackData)
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT display_name FROM hosts WHERE record_id = $1`, seededState.HistoryHostRecordID); got != "portable host before" {
			t.Fatalf("imported rollback did not restore host display_name: got %q", got)
		}

	})
	step("a replay after the terminal state changes nothing", func(t *testing.T) {
		replayAfterTerminal := postImport(t, targetHarness.Server, targetAdmin, `{"client_txn_id":"txn-import-bundle"}`, bundleBytes, "bundle-replay.zip")
		replayedTerminalJob := httptestx.RequireSuccessEnvelope(t, replayAfterTerminal, http.StatusAccepted)["data"].(map[string]any)
		if replayedTerminalJob["job_id"] != importJob["job_id"] {
			t.Fatalf("terminal import replay returned different job: first=%v replay=%v", importJob["job_id"], replayedTerminalJob["job_id"])
		}
		if afterReplay := snapshotImportFinalizationSideEffects(t, targetHarness.DB, incidentID, targetAdminID.String()); !afterReplay.equal(finalization) {
			t.Fatalf("terminal import replay duplicated finalization side effects: before=%#v after=%#v", finalization, afterReplay)
		}
	})
	step("inverse changes keep the imported actors", func(t *testing.T) {
		exerciseImportedInverseActors(t, targetHarness, targetAdmin, targetAdminID, sourceAdminID, incidentID, seededState.HistoryHostRecordID, deletedTagID, deletedTagChangeSet, seededState.NonReversibleChangeSetID, rollbackChangeSetID)
	})
	step("a duplicate import leaves the committed incident", func(t *testing.T) {
		duplicateResponse := postImport(t, targetHarness.Server, targetAdmin, `{"client_txn_id":"duplicate-incident-fresh-attempt"}`, bundleBytes, "duplicate.zip")
		duplicate := httptestx.RequireSuccessEnvelope(t, duplicateResponse, http.StatusAccepted)["data"].(map[string]any)
		duplicateTerminal := waitFailedJob(t, targetHarness.Server, targetAdmin, duplicate["job_id"].(string))
		requireFailedJobReason(t, duplicateTerminal, "incident_bundle_import_rejected", "duplicate_incident_id")
		// A separately admitted failed import must never overwrite the winner's
		// generation or transfer its ownership to the failed operation.
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM extension_staged_objects WHERE operation_id=$1 AND owner_profile_id='evidence' AND state='published'`, duplicate["job_id"]) != 0 {
			t.Fatal("duplicate import published evidence")
		}
		if got := stringScalar(t, targetHarness.DB, `SELECT storage_key FROM object_blobs WHERE object_blob_id=$1`, seededState.ObjectBlobID); got != importedStorageKey {
			t.Fatal("duplicate import changed committed storage identity")
		}
	})
	step("job expiry keeps the incident and its outputs", func(t *testing.T) {
		// Job retention is independent of the committed incident and its durable outputs.
		if _, err := targetHarness.DB.Exec(`
UPDATE jobs SET submitted_at = now() - interval '8 days',
       started_at = now() - interval '8 days', finished_at = now() - interval '8 days',
       updated_at = now() - interval '8 days', retained_until = now() - interval '1 second'
 WHERE job_id = $1
`, importJob["job_id"]); err != nil {
			t.Fatal(err)
		}
		expired := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, targetHarness.Server.HTTP.URL+"/api/v1/jobs/"+importJob["job_id"].(string), nil, httptestx.WithCookies(targetAdmin.Session))
		httptestx.RequireErrorEnvelope(t, expired, http.StatusNotFound, "job_not_found")
		retainedStartup := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, targetHarness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/workbook-startup", nil, httptestx.WithCookies(targetAdmin.Session))
		httptestx.RequireSuccessEnvelope(t, retainedStartup, http.StatusOK)
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM timeline_grid_projection WHERE record_id = $1`, recordID) != 1 {
			t.Fatal("expiry removed imported projection")
		}
		retainedObject, _, err := targetHarness.ObjectStore.ReadObject(context.Background(), importedStorageKey, objectstore.ReadOptions{})
		if err != nil {
			t.Fatal(err)
		}
		retainedBytes, err := io.ReadAll(retainedObject)
		_ = retainedObject.Close()
		if err != nil || !bytes.Equal(retainedBytes, seededState.BlobBytes) {
			t.Fatal("expiry changed imported object bytes")
		}
		if retainedCommitID := requireIncidentPortabilityProof(t, targetHarness.DB, importJob["job_id"].(string), "incident_portability.import", summary); retainedCommitID != importCommitID {
			t.Fatalf("Job expiry changed commit proof identity: got=%q want=%q", retainedCommitID, importCommitID)
		}
	})
	step("a mutated imported history round trips", func(t *testing.T) {
		exerciseMutatedImportedHistoryRoundTrip(t, runtime, targetHarness, targetAdmin, incidentID, seededState.HistoryHostRecordID)
	})
}

// TestIncidentBundleRouteAdmissionOrder_Integration covers Core 01 REQ-01-707
// and AC-617 for the Incident Portability routes: route resolution rejects
// undeclared methods and HEAD with registered envelopes; authentication
// precedes path parameters; a malformed or encoded-slash bundle_id receives
// the missing bundle's response and never reaches another operation; and a
// caller who cannot see the bundle's incident still receives that response
// before the role gate and the singleton-query check (REQ-01-704).
func TestIncidentBundleRouteAdmissionOrder_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "incident-bundle-admission-order", TestRouteMode: appserver.TestRouteModeDisabled})
	base := harness.Server.HTTP.URL
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, base)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "txn-incident-bundle-admission-order",
		"incident_key":  "BUNDLE-ADMISSION-ORDER",
		"title":         "Incident bundle admission order",
	})
	incidentID := incident["incident_id"].(string)
	outsiderPassword := "BundleAdmissionOutsider11!"
	outsider := flowtest.SeedLocalUserRecord(t, harness.DB, "incident-bundle-admission-outsider@example.test", "Bundle Admission Outsider", outsiderPassword, false, true, true)
	outsiderLogin := flowtest.LoginLocalUser(t, http.DefaultClient, base, outsider.Email, outsiderPassword, nil)
	memberPassword := "BundleAdmissionMember11!"
	member := flowtest.SeedLocalUserRecord(t, harness.DB, "incident-bundle-admission-member@example.test", "Bundle Admission Member", memberPassword, false, false, true)
	memberLogin := flowtest.LoginLocalUser(t, http.DefaultClient, base, member.Email, memberPassword, nil)
	scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
		"client_txn_id": "txn-incident-bundle-admission-member",
		"user_id":       member.ID.String(),
		"role":          "admin",
	})
	job := httptestx.RequireSuccessEnvelope(t, postExport(t, harness.Server, admin, map[string]any{
		"incident_id":   incidentID,
		"client_txn_id": "txn-incident-bundle-admission-export",
	}), http.StatusAccepted)["data"].(map[string]any)
	bundleID := waitJob(t, harness.Server, admin, job["job_id"].(string))["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	bundleURL := base + "/api/v1/incident-bundles/" + bundleID
	missingURL := base + "/api/v1/incident-bundles/" + uuid.NewString()
	malformedURL := base + "/api/v1/incident-bundles/not-a-bundle-id"
	// A redirect is never followed, so a 3xx would surface as itself.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get := func(url string, login authcookietest.AuthCookies) *http.Response {
		t.Helper()
		return httptestx.DoJSON(t, client, http.MethodGet, url, nil, httptestx.WithCookies(login.Session))
	}
	send := func(method string, url string, login authcookietest.AuthCookies, body any) *http.Response {
		t.Helper()
		return httptestx.DoJSON(t, client, method, url, body, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	requireMethodNotAllowed := func(response *http.Response, allow ...string) {
		t.Helper()
		if got, want := response.Header.Get("Allow"), strings.Join(allow, ", "); got != want {
			t.Fatalf("Allow = %q, want %q", got, want)
		}
		methods := make([]any, 0, len(allow))
		for _, method := range allow {
			methods = append(methods, method)
		}
		body := httptestx.RequireErrorEnvelope(t, response, http.StatusMethodNotAllowed, "method_not_allowed")
		if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"allowed_methods": methods}) {
			t.Fatalf("details = %#v, want allowed_methods %v", details, allow)
		}
	}
	httptestx.RequireSuccessEnvelope(t, get(bundleURL, admin), http.StatusOK)
	httptestx.RequireSuccessEnvelope(t, get(base+"/api/v1/incident-bundles/"+strings.ToUpper(bundleID), admin), http.StatusOK)
	before := incidentBundleRouteEffects(t, harness)

	t.Run("authentication precedes path parameters", func(t *testing.T) {
		for _, url := range []string{malformedURL, malformedURL + "/content", bundleURL + "%2Fcontent"} {
			httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, client, http.MethodGet, url, nil), http.StatusUnauthorized, "session_required")
		}
		httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, client, http.MethodPost, base+"/api/v1/incident-bundles/export", map[string]any{
			"incident_id": incidentID, "client_txn_id": "txn-incident-bundle-admission-anonymous",
		}), http.StatusUnauthorized, "session_required")
		withoutCSRF := httptestx.DoJSON(t, client, http.MethodPost, base+"/api/v1/incident-bundles/export", map[string]any{
			"incident_id": incidentID, "client_txn_id": "txn-incident-bundle-admission-without-csrf",
		}, httptestx.WithCookies(admin.Session))
		httptestx.RequireErrorEnvelope(t, withoutCSRF, http.StatusForbidden, "csrf_verification_failed")
	})
	t.Run("a malformed bundle_id is a missing bundle", func(t *testing.T) {
		// GET /incident-bundles/export resolves to the descriptor template, whose
		// bundle_id is then malformed.
		for _, malformed := range []string{
			malformedURL,
			base + "/api/v1/incident-bundles/" + strings.ReplaceAll(bundleID, "-", ""),
			base + "/api/v1/incident-bundles/%7B" + bundleID + "%7D",
			base + "/api/v1/incident-bundles/export",
		} {
			requireIncidentBundleResponsesAlike(t, get(malformed, admin), get(missingURL, admin))
			requireIncidentBundleResponsesAlike(t, get(malformed+"/content", admin), get(missingURL+"/content", admin))
		}
	})
	t.Run("an encoded slash stays inside bundle_id", func(t *testing.T) {
		requireIncidentBundleResponsesAlike(t, get(bundleURL+"%2Fcontent", admin), get(missingURL, admin))
		requireIncidentBundleResponsesAlike(t, get(bundleURL+"%2Fx/content", admin), get(missingURL+"/content", admin))
		// POST on the descriptor template: the encoded slash never selects export.
		requireMethodNotAllowed(send(http.MethodPost, base+"/api/v1/incident-bundles/"+bundleID+"%2Fexport", admin, map[string]any{
			"incident_id": incidentID, "client_txn_id": "txn-incident-bundle-admission-encoded-export",
		}), http.MethodGet)
	})
	t.Run("route resolution rejections are enveloped", func(t *testing.T) {
		for _, url := range []string{bundleURL, bundleURL + "/content"} {
			head := httptestx.DoJSON(t, client, http.MethodHead, url, nil, httptestx.WithCookies(admin.Session))
			body, err := io.ReadAll(head.Body)
			_ = head.Body.Close()
			if err != nil || head.StatusCode != http.StatusMethodNotAllowed || head.Header.Get("Allow") != http.MethodGet || len(body) != 0 {
				t.Fatalf("HEAD %s = %d Allow=%q body=%q err=%v, want 405 Allow GET without a body", url, head.StatusCode, head.Header.Get("Allow"), body, err)
			}
		}
		requireMethodNotAllowed(send(http.MethodDelete, bundleURL, admin, nil), http.MethodGet)
		requireMethodNotAllowed(send(http.MethodPut, bundleURL+"/content", admin, nil), http.MethodGet)
		requireMethodNotAllowed(send(http.MethodPatch, base+"/api/v1/incident-bundles/export", admin, map[string]any{}), http.MethodGet, http.MethodPost)
		httptestx.RequireErrorEnvelope(t, get(bundleURL+"/unknown", admin), http.StatusNotFound, "route_not_found")
	})
	t.Run("visibility precedes the role gate and route handling", func(t *testing.T) {
		for _, suffix := range []string{"", "?limit=1"} {
			requireIncidentBundleResponsesAlike(t, get(bundleURL+suffix, outsiderLogin), get(missingURL+suffix, outsiderLogin))
			requireIncidentBundleResponsesAlike(t, get(bundleURL+"/content"+suffix, outsiderLogin), get(missingURL+"/content"+suffix, outsiderLogin))
		}
		httptestx.RequireErrorEnvelope(t, get(bundleURL+"?limit=1", memberLogin), http.StatusForbidden, "authorization_denied")
		httptestx.RequireErrorEnvelope(t, get(bundleURL+"/content?limit=1", admin), http.StatusBadRequest, "invalid_pagination_request")
	})
	// Export and import need deployment_admin, decided after visibility
	// (REQ-01-608, REQ-01-704): an incident admin who is no deployment admin
	// is denied both, and a deployment admin outside the incident sees no
	// incident to export. None of them stages an upload.
	t.Run("export and import need deployment_admin after visibility", func(t *testing.T) {
		export := map[string]any{"incident_id": incidentID, "client_txn_id": "txn-incident-bundle-admission-role"}
		requireDeploymentAdminDenied := func(response *http.Response) {
			t.Helper()
			body := httptestx.RequireErrorEnvelope(t, response, http.StatusForbidden, "authorization_denied")
			if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"required_capability": "deployment_admin"}) {
				t.Fatalf("denial details = %#v, want the deployment_admin capability", details)
			}
		}
		requireDeploymentAdminDenied(send(http.MethodPost, base+"/api/v1/incident-bundles/export", memberLogin, export))
		httptestx.RequireErrorEnvelope(t, send(http.MethodPost, base+"/api/v1/incident-bundles/export", outsiderLogin, export), http.StatusNotFound, "incident_bundle_not_found")
		requireDeploymentAdminDenied(httptestx.Do(t, client, newImportEnvelopeRequest(t, harness.Server, memberLogin, []uploadPart{
			jsonUploadPart("metadata", "", `{"client_txn_id":"txn-incident-bundle-admission-import"}`),
			fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, []byte("never staged")),
		})))
		assertNoIncidentBundleStaging(t, harness.Server)
	})
	if after := incidentBundleRouteEffects(t, harness); after != before {
		t.Fatalf("rejected requests committed an effect: before=%s after=%s", before, after)
	}
	// A deployment admin reads an incident's bundles only while a member:
	// once the membership goes, both reads answer as for a missing bundle.
	t.Run("bundle reads end with incident membership", func(t *testing.T) {
		const readerPassword = "BundleAdmissionReader11!"
		reader := flowtest.SeedLocalUserRecord(t, harness.DB, "incident-bundle-admission-reader@example.test", "Bundle Admission Reader", readerPassword, false, true, true)
		readerLogin := flowtest.LoginLocalUser(t, http.DefaultClient, base, reader.Email, readerPassword, nil)
		membership := scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
			"client_txn_id": "txn-incident-bundle-admission-reader",
			"user_id":       reader.ID.String(),
			"role":          "viewer",
		})
		httptestx.RequireSuccessEnvelope(t, get(bundleURL, readerLogin), http.StatusOK)
		if content := httptestx.ReadResponseBody(t, get(bundleURL+"/content", readerLogin), http.StatusOK); len(content) == 0 {
			t.Fatal("a member's content read returned no archive")
		}
		scenariotest.DeleteMembership(t, harness.Server, admin, incidentID, reader.ID.String(), map[string]any{"base_membership_version": membership["membership_version"]})
		requireIncidentBundleResponsesAlike(t, get(bundleURL, readerLogin), get(missingURL, readerLogin))
		requireIncidentBundleResponsesAlike(t, get(bundleURL+"/content", readerLogin), get(missingURL+"/content", readerLogin))
	})
	// With Incident Portability unclaimed, the runtime reserves its route
	// family: every bundle route answers that the profile is not claimed, and
	// nothing is staged or committed.
	t.Run("an unclaimed profile serves no bundle route", func(t *testing.T) {
		unclaimed := runtime.StartServer(t, appsupport.ServerOptions{
			Prefix: "incident-bundle-admission-unclaimed", TestRouteMode: appserver.TestRouteModeDisabled,
			Env: map[string]string{"CARTULARY__INCIDENT_PORTABILITY__CLAIMED": "false"},
		})
		unclaimedBase := unclaimed.Server.HTTP.URL
		unclaimedAdmin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, unclaimedBase)
		effects := incidentBundleRouteEffects(t, unclaimed)
		for _, response := range []*http.Response{
			send(http.MethodPost, unclaimedBase+"/api/v1/incident-bundles/export", unclaimedAdmin, map[string]any{"incident_id": incidentID, "client_txn_id": "txn-incident-bundle-unclaimed"}),
			httptestx.Do(t, client, newImportEnvelopeRequest(t, unclaimed.Server, unclaimedAdmin, []uploadPart{
				jsonUploadPart("metadata", "", `{"client_txn_id":"txn-incident-bundle-unclaimed-import"}`),
				fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, []byte("never staged")),
			})),
			get(unclaimedBase+"/api/v1/incident-bundles/"+bundleID, unclaimedAdmin),
			get(unclaimedBase+"/api/v1/incident-bundles/"+bundleID+"/content", unclaimedAdmin),
		} {
			body := httptestx.RequireErrorEnvelope(t, response, http.StatusNotFound, "extension_profile_not_claimed")
			if details := httptestx.RequireErrorDetails(t, body); details["profile_id"] != incidentPortabilityProfileID {
				t.Fatalf("unclaimed route details = %#v, want profile %s", details, incidentPortabilityProfileID)
			}
		}
		if after := incidentBundleRouteEffects(t, unclaimed); after != effects {
			t.Fatalf("an unclaimed route committed an effect: before=%s after=%s", effects, after)
		}
		assertNoIncidentBundleStaging(t, unclaimed.Server)
	})
}

// requireIncidentBundleResponsesAlike requires a response to match a missing
// bundle's in everything but its request identity (REQ-01-704, REQ-01-707).
func requireIncidentBundleResponsesAlike(t testing.TB, existing, missing *http.Response) {
	t.Helper()
	bodies := make([]map[string]any, 0, 2)
	for _, response := range []*http.Response{existing, missing} {
		body := httptestx.RequireErrorEnvelope(t, response, http.StatusNotFound, "incident_bundle_not_found")
		delete(body["error"].(map[string]any), "request_id")
		bodies = append(bodies, body)
	}
	if !reflect.DeepEqual(bodies[0], bodies[1]) {
		t.Fatalf("response %v differs from the missing bundle's %v", bodies[0], bodies[1])
	}
}

// incidentBundleRouteEffects renders the jobs, export descriptors, payloads,
// idempotency receipts and Collaboration intents a bundle route could commit.
func incidentBundleRouteEffects(t testing.TB, harness *appsupport.ServerHarness) string {
	t.Helper()
	var effects string
	if err := harness.DB.QueryRowContext(context.Background(), `SELECT jsonb_build_object(
 'jobs',(SELECT count(*) FROM jobs WHERE job_kind LIKE 'incident_portability.%'),
 'exports',(SELECT count(*) FROM incident_bundle_exports),
 'payloads',(SELECT count(*) FROM incident_bundle_job_payloads),
 'receipts',(SELECT count(*) FROM route_idempotency WHERE route_key LIKE 'incident_bundles.%')
 )::text`).Scan(&effects); err != nil {
		t.Fatal(err)
	}
	return effects + fmt.Sprintf(" collaboration_intents=%d", collaborationsupport.CountIntents(t, harness.DB, collaborationsupport.IntentSelector{}))
}
