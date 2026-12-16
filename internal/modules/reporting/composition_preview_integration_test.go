package reporting_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	referencehttp "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport/fixturehttp"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCompositionPreviewDelegatesToReportingAndRemainsInternalDraft_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	assetPack, templates := declaredTemplateImageRegistry(t)
	// The preview binds whichever pack set is current; it reads no pack content.
	// A small canonical dataset (Entra app IDs, about 1 MB) proves the same
	// binding as the 95 MB ATT&CK corpus at a fraction of the import cost.
	keys, err := referencepackfixture.NewSigningContext("fixture.entra.dataset.v1", "enrichment.entra_app_ids")
	if err != nil {
		t.Fatal(err)
	}
	fixture := referencefixture.EntraFixture(t, "fixture-a", time.Now().UTC(), keys, 3)
	fixtureSetSHA256 := referencefixture.EntraSetDigest(t, fixture)
	bootstrap := filepath.Join(t.TempDir(), "bootstrap.json")
	if err = os.WriteFile(bootstrap, fixture.Bootstrap, 0600); err != nil {
		t.Fatal(err)
	}
	var manager *jobs.Manager
	var transactions *jobs.TransactionService
	var runner *jobs.Runner
	var jobsPool *pgxpool.Pool
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension-profile-reporting-composition-preview", Env: map[string]string{"CARTULARY__REFERENCE_PACKS__TRUST_BOOTSTRAP_PATH": bootstrap, "CARTULARY__REFERENCE_PACKS__CLOCK_TRUSTED": "true"}, TestRouteMode: appserver.TestRouteModeDisabled, ConfigureRuntime: func(options *server.Options) {
		options.ReportingTemplatePacks = templates
		observeJobs := options.ObserveJobs
		options.ObserveJobs = func(m *jobs.Manager, txs *jobs.TransactionService, r *jobs.Runner, pool *pgxpool.Pool) {
			manager, transactions, runner, jobsPool = m, txs, r, pool
			if observeJobs != nil {
				observeJobs(m, txs, r, pool)
			}
		}
	}})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	referencehttp.ImportPackFixture(t, harness.Server, adminLogin, fixture.PortablePackFixture, "preview-reference-pack-import")
	httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/reference-packs/"+fixture.Key+"/"+fixture.Version+"/activate", map[string]any{"client_txn_id": "preview-reference-pack-activate"}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusOK)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-preview-incident",
		"incident_key":  "IR-PREVIEW-01",
		"title":         "Preview Incident",
		"severity":      "medium",
		"current_phase": "analysis",
	})
	incidentID := incident["incident_id"].(string)
	partyID := querySeedID(t, harness.DB, `
WITH rec AS (
    INSERT INTO records (incident_id, record_type, created_by_user_id, updated_by_user_id)
    VALUES ($1, 'party', $2, $2)
    RETURNING record_id
), party AS (
    INSERT INTO parties (record_id, incident_id, display_name, party_kind)
    SELECT record_id, $1, 'External recipient', 'organization' FROM rec
    RETURNING record_id
)
SELECT record_id::text FROM party
`, incidentID, adminUserID.String())

	snapshotJob := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/snapshots",
		map[string]any{"incident_id": incidentID, "client_txn_id": "txn-preview-snapshot"},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	), http.StatusAccepted)["data"].(map[string]any)
	snapshotID := requireSucceededJobResourceID(t, harness, adminLogin, snapshotJob, "snapshot")
	if requireSnapshotExportModel(t, harness.DB, snapshotID)["reference_packs"].(map[string]any)["pack_set_id"] != "rpset_"+fixtureSetSHA256 {
		t.Fatal("preview authentic reference binding")
	}

	composition := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/report-compositions",
		map[string]any{
			"client_txn_id":    "txn-preview-composition",
			"template_id":      reporting.DefaultTemplateID,
			"template_version": reporting.DefaultTemplateVersion,
			"deck_ops":         []any{},
			"diagram_decls":    []any{},
			"authored_texts":   []any{map[string]any{"authored_text_id": "ordinary-text", "text_role": "authored_text", "body": "R&D <review> \u2028 separator \u2029", "disclosure_partition_ref": "internal_only"}},
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	), http.StatusCreated)["data"].(map[string]any)
	compositionID := composition["composition_id"].(string)
	profileID := reporting.InternalRedactionProfileID
	snapshotBytes, err := json.Marshal(requireSnapshotExportModel(t, harness.DB, snapshotID))
	if err != nil {
		t.Fatal(err)
	}
	var retained reporting.SnapshotModel
	if err := json.Unmarshal(snapshotBytes, &retained); err != nil {
		t.Fatal(err)
	}
	_, profileSHA, err := reporting.ResolveRedactionProfile(profileID, reporting.DefaultRedactionProfileVersion, nil, retained.SnapshotContent)
	if err != nil {
		t.Fatalf("resolve preview redaction profile: %v", err)
	}
	previewURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID + "/report-compositions/" + compositionID + "/preview"
	previewRequest := func(clientTxnID string, sourceKind string, compositionVersion any) map[string]any {
		t.Helper()
		body := map[string]any{
			"client_txn_id":                 clientTxnID,
			"source_kind":                   sourceKind,
			"snapshot_id":                   snapshotID,
			"derivation_version":            reporting.DerivationVersion,
			"template_id":                   reporting.DefaultTemplateID,
			"template_version":              reporting.DefaultTemplateVersion,
			"redaction_profile_id":          profileID,
			"redaction_profile_version":     "5",
			"redaction_profile_sha256":      profileSHA,
			"render_environment_profile_id": "cartulary.reporting.local.v1",
			"output_kind":                   reporting.OutputKindSlidev,
			"output_options":                map[string]any{},
			"recipient_partition_refs":      []any{},
			"graph_projection_refs":         []any{},
		}
		if compositionVersion != nil {
			body["composition_version"] = compositionVersion
		}
		return body
	}
	createPreview := func(clientTxnID string, sourceKind string, compositionVersion any) map[string]any {
		t.Helper()
		body := previewRequest(clientTxnID, sourceKind, compositionVersion)
		return httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
			t, http.DefaultClient,
			http.MethodPost,
			previewURL,
			body,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		), http.StatusAccepted)["data"].(map[string]any)
	}

	for _, field := range []string{"snapshot_id", "redaction_profile_id", "redaction_profile_sha256", "render_environment_profile_id"} {
		t.Run("unsupported preview "+field, func(t *testing.T) {
			body := previewRequest("txn-preview-invalid-"+field, "draft", nil)
			body[field] = "unsupported"
			if field == "snapshot_id" {
				body[field] = "71000000-0000-4000-8000-000000000999"
			}
			if field == "redaction_profile_sha256" {
				body[field] = strings.Repeat("0", 64)
			}
			beforeJobs := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`)
			beforeSources := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`)
			response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, previewURL, body, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
			if field == "redaction_profile_sha256" {
				admitted := httptestx.RequireSuccessEnvelope(t, response, http.StatusAccepted)["data"].(map[string]any)
				id := admitted["render_attempt_id"].(string)
				failed := requireJobStatus(t, harness, adminLogin, id, "failed")
				if failed["error_summary"].(map[string]any)["code"] != "release_render_failed" {
					t.Fatal("profile mismatch was not a render preparation failure")
				}
				if dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM reporting_job_payloads WHERE job_id=$1 AND render_preparation_json IS NOT NULL`, id) != 0 || dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM reporting_composition_preview_outputs WHERE render_attempt_id=$1`, id) != 0 {
					t.Fatal("failed preparation published derived state")
				}
				if dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`) != beforeJobs+1 || dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`) != beforeSources+1 {
					t.Fatal("preparation failure lost its admission")
				}
				return
			}
			denied := httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_request")
			if denied["error"].(map[string]any)["details"].(map[string]any)["validation_code"] != "composition_preview_input_invalid" {
				t.Fatal("unsafe preview denial", denied)
			}
			if dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`) != beforeJobs || dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`) != beforeSources {
				t.Fatal("rejected preview committed admission")
			}
		})
	}

	draftPreview := createPreview("txn-preview-draft", "draft", nil)
	draftJobID := draftPreview["render_attempt_id"].(string)
	var retainedOptions []byte
	if err := harness.DB.QueryRow(`SELECT output_options FROM report_composition_preview_attempts WHERE render_attempt_id::text = $1`, draftJobID).Scan(&retainedOptions); err != nil {
		t.Fatal("read admitted preview options", err)
	}
	var options map[string]any
	if err := json.Unmarshal(retainedOptions, &options); err != nil || len(options) != 7 || options["schema_id"] != reporting.OutputOptionsSchemaID || options["pdf"] != true || options["source_only"] != false {
		t.Fatal("preview persisted incomplete output defaults", err)
	}
	draftJob := requireJobStatus(t, harness, adminLogin, draftJobID, "succeeded")
	if draftJob["result_summary"].(map[string]any)["code"] != "composition_preview_rendered" {
		t.Fatalf("draft preview terminal result = %#v", draftJob["result_summary"])
	}
	if refs, present := draftJob["result_summary"].(map[string]any)["resource_refs"]; present && refs != nil {
		if values, ok := refs.([]any); !ok || len(values) != 0 {
			t.Fatalf("preview must not publish a resource identity: %#v", refs)
		}
	}
	if got := dbassert.CountSQL(t, harness.DB, `
SELECT COUNT(*)
  FROM reporting_composition_preview_outputs
 WHERE render_attempt_id::text = $1
   AND release_scope = 'internal_draft'
`, draftJobID); got != 1 {
		t.Fatalf("draft preview internal output rows = %d want 1", got)
	}
	if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM reporting_releases WHERE create_job_id::text = $1`, draftJobID); got != 0 {
		t.Fatalf("preview must not create a release, got %d rows", got)
	}
	retainedBinding := func(jobID string) string {
		t.Helper()
		var binding string
		if err := harness.DB.QueryRow(`
SELECT jsonb_build_object('attempt', to_jsonb(a), 'bundle', o.bundle_manifest_json)::text
  FROM report_composition_preview_attempts a
  JOIN reporting_composition_preview_outputs o USING (preview_attempt_id)
 WHERE a.render_attempt_id::text = $1
`, jobID).Scan(&binding); err != nil {
			t.Fatal(err)
		}
		return binding
	}
	draftBinding := retainedBinding(draftJobID)
	replayedDraft := createPreview("txn-preview-draft", "draft", nil)
	if !reflect.DeepEqual(replayedDraft, draftPreview) {
		t.Fatal("preview replay changed the original committed preview view")
	}
	assertPreviewReceiptIntegrity(t, harness, draftJobID, "txn-preview-draft")
	// G-58: the retained admission takes its client_txn_id and normalized
	// request from the request Composition admitted, the bytes the receipt's
	// request hash covers.
	var admittedTxn, admittedNormalized string
	if err := harness.DB.QueryRow(`SELECT request_json->>'client_txn_id', request_json->>'normalized_request' FROM reporting_job_payloads WHERE job_id::text = $1`, draftJobID).Scan(&admittedTxn, &admittedNormalized); err != nil {
		t.Fatal("read the retained preview admission", err)
	}
	var receiptHash []byte
	if err := harness.DB.QueryRow(`SELECT request_hash FROM route_idempotency WHERE route_key = $1 AND scope_key = $2 AND client_txn_id = $3`, reportcomposition.PreviewRouteKey, compositionID, "txn-preview-draft").Scan(&receiptHash); err != nil {
		t.Fatal("read the preview receipt", err)
	}
	normalized, err := base64.StdEncoding.DecodeString(admittedNormalized)
	if sum := sha256.Sum256(normalized); err != nil || admittedTxn != "txn-preview-draft" || !bytes.Equal(sum[:], receiptHash) {
		t.Fatalf("retained admission %q with normalized request %s is not the admitted request", admittedTxn, normalized)
	}
	if retainedBinding(draftJobID) != draftBinding {
		t.Fatal("preview replay changed admitted identity, time or snapshot binding")
	}
	// Table 6-A2: the committed key with another normalized body is a Core
	// conflict, decided before any Reporting admission.
	conflicting := previewRequest("txn-preview-draft", "draft", nil)
	conflicting["snapshot_id"] = "71000000-0000-4000-8000-000000000999"
	beforeConflictJobs := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`)
	beforeConflictSources := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`)
	httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, previewURL, conflicting,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusConflict, "client_txn_conflict")
	if dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`) != beforeConflictJobs || dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`) != beforeConflictSources {
		t.Fatal("a conflicting preview key admitted state")
	}

	version := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/report-compositions/"+compositionID+"/versions",
		map[string]any{"client_txn_id": "txn-preview-freeze", "base_draft_version": 1},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	), http.StatusCreated)["data"].(map[string]any)
	versionPreview := createPreview("txn-preview-version", "version", version["composition_version"])
	versionJobID := versionPreview["render_attempt_id"].(string)
	requireJobStatus(t, harness, adminLogin, versionJobID, "succeeded")
	if got := dbassert.CountSQL(t, harness.DB, `
SELECT COUNT(*)
  FROM reporting_composition_preview_outputs
 WHERE render_attempt_id::text IN ($1, $2)
   AND release_scope = 'internal_draft'
`, draftJobID, versionJobID); got != 2 {
		t.Fatalf("draft and immutable-version preview outputs = %d want 2", got)
	}
	for _, jobID := range []string{draftJobID, versionJobID} {
		if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM extension_job_commit_proofs WHERE job_id::text = $1`, jobID); got != 1 {
			t.Fatalf("preview job %s proof rows = %d want 1", jobID, got)
		}
		if got := dbassert.CountSQL(t, harness.DB, `
SELECT count(*)
  FROM report_composition_preview_attempts a
  JOIN reporting_composition_preview_outputs o USING (preview_attempt_id)
  JOIN reporting_snapshots s ON s.snapshot_id::text = a.snapshot_id
 WHERE a.render_attempt_id::text = $1
   AND o.bundle_manifest_json->>'preview_attempt_id' = a.preview_attempt_id::text
   AND o.bundle_manifest_json->>'release_id' IS NULL
   AND (o.bundle_manifest_json->>'render_admitted_at')::timestamptz = a.created_at
   AND o.bundle_manifest_json->>'snapshot_id' = a.snapshot_id
   AND o.bundle_manifest_json->'reference_packs' = (SELECT p.request_json->'source_capture'->'reference_packs' FROM reporting_job_payloads p WHERE p.job_id=s.create_job_id)
`, jobID); got != 1 {
			t.Fatal("preview lost admitted render or pack-set binding", jobID)
		}
		if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM reporting_releases WHERE create_job_id::text = $1`, jobID); got != 0 {
			t.Fatal("preview created a release or approval", jobID)
		}
	}
	// A release consumes the same immutable version through the retained job
	// codec, while keeping its release identity separate from both previews.
	releaseJob := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
		t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/releases",
		map[string]any{
			"snapshot_id": snapshotID, "client_txn_id": "txn-preview-version-release",
			"template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion,
			"redaction_profile_id": reporting.InternalRedactionProfileID, "redaction_profile_version": "5",
			"output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeInternalDraft,
			"composition_id": compositionID, "composition_version": version["composition_version"], "composition_sha256": version["composition_sha256"],
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	), http.StatusAccepted)["data"].(map[string]any)
	releaseID := requireSucceededJobResourceID(t, harness, adminLogin, releaseJob, "release")
	release := requireRelease(t, harness, adminLogin, releaseID)
	if release["composition_id"] != compositionID || release["composition_version"] != version["composition_version"] || release["composition_sha256"] != version["composition_sha256"] {
		t.Fatal("release lost its admitted immutable composition tuple")
	}
	_, bundle := requireReleaseBundle(t, harness.DB, releaseID)
	if bundle["release_id"] != releaseID || bundle["preview_attempt_id"] != nil {
		t.Fatal("composition release inherited preview identity")
	}
	// Internal preview/release success cannot authorize the same authored text
	// for external publication. The current external profile denies it.
	externalJob := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
		t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/releases",
		map[string]any{
			"snapshot_id": snapshotID, "client_txn_id": "txn-preview-external-text-denied",
			"template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion,
			"redaction_profile_id": reporting.ExternalRedactionProfileID, "redaction_profile_version": "5",
			"output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeExternal,
			"recipient_partition_refs": []string{"party:" + partyID},
			"composition_id":           compositionID, "composition_version": version["composition_version"], "composition_sha256": version["composition_sha256"],
		},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	), http.StatusAccepted)["data"].(map[string]any)
	deniedID := requireFailedReleaseJob(t, harness, adminLogin, externalJob, "authored_text_not_permitted")
	denied := requireRelease(t, harness, adminLogin, deniedID)
	if denied["release_state"] != reporting.ReleaseStateRenderFailed || denied["output_sha256"] != nil || denied["redaction_manifest_sha256"] != nil || denied["output_media_type"] != nil {
		t.Fatal("denied composition published render artifacts", denied)
	}
	profileID = reporting.TokenizedRedactionProfileID
	_, profileSHA, err = reporting.ResolveRedactionProfile(profileID, reporting.DefaultRedactionProfileVersion, nil, retained.SnapshotContent)
	if err != nil {
		t.Fatal(err)
	}
	tokenized := createPreview("txn-preview-tokenized", "version", version["composition_version"])
	tokenizedJob := tokenized["render_attempt_id"].(string)
	requireJobStatus(t, harness, adminLogin, tokenizedJob, "succeeded")
	var tokenizedID string
	if err := harness.DB.QueryRow(`SELECT preview_attempt_id::text FROM reporting_composition_preview_outputs WHERE render_attempt_id::text=$1`, tokenizedJob).Scan(&tokenizedID); err != nil {
		t.Fatal(err)
	}
	assertPrivateRevealReadiness(t, harness, tokenizedID, true)
	assertNativePreviewReadiness(t, harness, tokenizedID)
	if got := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM reporting_composition_preview_output_files WHERE preview_attempt_id::text=$1 AND (role='sensitive_reveal_map' OR bundle_path LIKE 'internal/%')`, tokenizedID); got != 0 {
		t.Fatal("preview leaked private adjunct")
	}

	tokenReleaseJob := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
		t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/releases",
		map[string]any{"snapshot_id": snapshotID, "client_txn_id": "txn-preview-tokenized-release", "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion, "redaction_profile_id": profileID, "redaction_profile_version": "5", "output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeInternalReview},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	), http.StatusAccepted)["data"].(map[string]any)
	tokenReleaseID := requireSucceededJobResourceID(t, harness, adminLogin, tokenReleaseJob, "release")
	assertConcurrentReportingAdmissions(t, harness, adminLogin, incidentID)
	assertRetainedReadinessPaging(t, harness, "composition_preview", "release_create", "reporting_composition_preview_outputs")
	assertDeclaredTemplateImageAdmissions(t, harness, adminLogin, snapshotID, incidentID, assetPack)
	assertReportingPrivateBackupRestore(t, runtime, harness, tokenReleaseID, tokenizedID)
	assertUnfinishedPreviewReadiness(t, harness, manager, transactions, runner, adminUserID.String(), func(txn string) map[string]any { return createPreview(txn, "draft", nil) })
	assertUnfinishedReleaseReadiness(t, harness, manager, transactions, adminUserID.String(), func(txn string) map[string]any {
		return httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
			t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/releases",
			map[string]any{"snapshot_id": snapshotID, "client_txn_id": txn, "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion, "redaction_profile_id": reporting.InternalRedactionProfileID, "redaction_profile_version": "5", "output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeInternalReview},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		), http.StatusAccepted)["data"].(map[string]any)
	})
	// REQ-RC-034b: with the runner closed, the previews still queued or
	// running count against the incident's cap. Fill it, and the next preview
	// is refused with nothing admitted. Closing is idempotent, so this case
	// holds whatever ran before it.
	closeCtx, cancelClose := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelClose()
	if err := runner.Close(closeCtx); err != nil {
		t.Fatal(err)
	}
	nonterminal := `SELECT count(*) FROM jobs WHERE scope_kind='incident' AND incident_id::text=$1 AND job_kind=$2 AND status IN ('queued','running','cancel_requested')`
	assertConcurrentPreviewsKeepTheCap(t, harness, jobsPool, incidentID, compositionID, nonterminal, previewURL, adminLogin.Session, adminLogin.CSRF, previewRequest, createPreview)
	for held := dbassert.CountSQL(t, harness.DB, nonterminal, incidentID, reporting.CompositionPreviewJobKind); held < reportcomposition.DefaultPreviewJobLimit; held++ {
		createPreview("txn-preview-cap-"+strconv.Itoa(held), "draft", nil)
	}
	beforeJobs := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`)
	beforeSources := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`)
	beforeReceipts := dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM route_idempotency`)
	overCap := httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, previewURL, previewRequest("txn-preview-over-cap", "draft", nil),
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusConflict, "conflict")
	if overCap["error"].(map[string]any)["details"].(map[string]any)["validation_code"] != "composition_preview_limit_exceeded" {
		t.Fatal("a preview over the cap", overCap)
	}
	if dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM jobs`) != beforeJobs || dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM report_composition_preview_attempts`) != beforeSources ||
		dbassert.CountSQL(t, harness.DB, `SELECT count(*) FROM route_idempotency`) != beforeReceipts {
		t.Fatal("a preview over the cap admitted state")
	}
}

// assertConcurrentPreviewsKeepTheCap shows that REQ-RC-034b's cap holds for
// previews admitted at the same moment. With one place left under the cap,
// the test holds the composition row FOR UPDATE while two previews arrive.
// Each takes that row FOR SHARE before the incident's admission step, so both
// wait there and are released together. With the step, one counts after the
// other has committed: exactly one is admitted and the other refused. Without
// it, both count the same committed Jobs at once and both are admitted.
func assertConcurrentPreviewsKeepTheCap(
	t *testing.T,
	harness *appsupport.ServerHarness,
	pool *pgxpool.Pool,
	incidentID string,
	compositionID string,
	nonterminal string,
	previewURL string,
	session *http.Cookie,
	csrf *http.Cookie,
	previewRequest func(string, string, any) map[string]any,
	createPreview func(string, string, any) map[string]any,
) {
	t.Helper()
	ctx := context.Background()
	for held := dbassert.CountSQL(t, harness.DB, nonterminal, incidentID, reporting.CompositionPreviewJobKind); held < reportcomposition.DefaultPreviewJobLimit-1; held++ {
		createPreview("txn-preview-race-fill-"+strconv.Itoa(held), "draft", nil)
	}
	holder, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Rollback(ctx) }()
	var holderPID int
	if err := holder.QueryRow(ctx, `SELECT pg_backend_pid() FROM report_compositions WHERE composition_id=$1 FOR UPDATE`, compositionID).Scan(&holderPID); err != nil {
		t.Fatal(err)
	}
	type answer struct {
		status int
		code   any
		err    error
	}
	answers := make(chan answer, 2)
	for _, clientTxnID := range []string{"txn-preview-race-a", "txn-preview-race-b"} {
		body, err := json.Marshal(previewRequest(clientTxnID, "draft", nil))
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			request, err := http.NewRequestWithContext(ctx, http.MethodPost, previewURL, bytes.NewReader(body))
			if err != nil {
				answers <- answer{err: err}
				return
			}
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set(authn.CSRFHeaderName, csrf.Value)
			request.AddCookie(session)
			request.AddCookie(csrf)
			response, err := http.DefaultClient.Do(request)
			if err != nil {
				answers <- answer{err: err}
				return
			}
			defer func() { _ = response.Body.Close() }()
			var envelope map[string]any
			if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
				answers <- answer{status: response.StatusCode, err: err}
				return
			}
			var code any
			if failure, ok := envelope["error"].(map[string]any); ok {
				if details, ok := failure["details"].(map[string]any); ok {
					code = details["validation_code"]
				}
			}
			answers <- answer{status: response.StatusCode, code: code}
		}()
	}
	// Both previews wait on the held row. Neither can answer first: each
	// takes the row before anything it could answer with.
	waiting := `SELECT count(*) FROM pg_stat_activity WHERE $1::int = ANY(pg_blocking_pids(pid))`
	for deadline := time.Now().Add(15 * time.Second); dbassert.CountSQL(t, harness.DB, waiting, holderPID) < 2; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) || len(answers) > 0 {
			t.Fatal("two concurrent previews did not both wait on the held composition row")
		}
	}
	if err := holder.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	admitted, refused := 0, 0
	for range 2 {
		got := <-answers
		switch {
		case got.err != nil:
			t.Fatal("concurrent preview", got.err)
		case got.status == http.StatusAccepted:
			admitted++
		case got.status == http.StatusConflict && got.code == "composition_preview_limit_exceeded":
			refused++
		default:
			t.Fatalf("concurrent preview answered %d %v", got.status, got.code)
		}
	}
	if admitted != 1 || refused != 1 {
		t.Fatalf("two previews for the last place under the cap: %d admitted, %d refused; want 1 and 1", admitted, refused)
	}
	if held := dbassert.CountSQL(t, harness.DB, nonterminal, incidentID, reporting.CompositionPreviewJobKind); held != reportcomposition.DefaultPreviewJobLimit {
		t.Fatalf("incident holds %d non-terminal previews; want the cap, %d", held, reportcomposition.DefaultPreviewJobLimit)
	}
}
