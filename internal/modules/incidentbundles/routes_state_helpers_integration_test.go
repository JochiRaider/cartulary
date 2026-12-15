package incidentbundles_test

// Database state: snapshots and assertions over what an import or export
// leaves behind.

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func countRows(t testing.TB, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var count int
	if err := db.QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	return count
}

type importFinalizationSideEffects struct {
	MembershipRows           int
	DefaultPreferenceRows    int
	UserPreferenceRows       int
	MembershipAuditRows      int
	MembershipProjectionRows int
}

func (s importFinalizationSideEffects) equal(other importFinalizationSideEffects) bool {
	return s == other
}

func snapshotImportFinalizationSideEffects(t testing.TB, db *sql.DB, incidentID string, userID string) importFinalizationSideEffects {
	t.Helper()
	return importFinalizationSideEffects{
		MembershipRows: countRows(t, db, `
SELECT count(*)
  FROM incident_memberships
 WHERE incident_id = $1
   AND user_id = $2
   AND role = 'admin'
   AND added_by_user_id = $2
   AND updated_by_user_id = $2
   AND membership_version = 1
`, incidentID, userID),
		DefaultPreferenceRows: countRows(t, db, `
SELECT count(*)
  FROM incident_workbook_preferences
 WHERE incident_id = $1
   AND default_sheet_ref IS NULL
   AND updated_by_user_id = $2
`, incidentID, userID),
		UserPreferenceRows: countRows(t, db, `
SELECT count(*)
  FROM user_workbook_preferences
 WHERE incident_id = $1
   AND user_id = $2
   AND home_sheet_ref IS NULL
`, incidentID, userID),
		MembershipAuditRows: countRows(t, db, `
SELECT count(*)
  FROM deployment_admin_audit_events
 WHERE incident_id = $1
   AND actor_user_id = $2
   AND target_user_id = $2
   AND event_source = 'incidents'
   AND event_kind = 'incident_membership_created'
`, incidentID, userID),
		MembershipProjectionRows: countRows(t, db, `
SELECT count(*)
  FROM administrative_audit_projections
 WHERE scope_kind = 'incident'
   AND scope_id = $1
   AND actor_user_id = $2
   AND action_code = 'membership_created'
`, incidentID, userID),
	}
}

func compareSourceTargetCount(t testing.TB, source *sql.DB, target *sql.DB, query string, incidentID string, label string) {
	t.Helper()
	sourceCount := countRows(t, source, query, incidentID)
	targetCount := countRows(t, target, query, incidentID)
	if targetCount != sourceCount {
		t.Fatalf("imported %s mismatch: target=%d source=%d", label, targetCount, sourceCount)
	}
}

func stringScalar(t testing.TB, db *sql.DB, query string, args ...any) string {
	t.Helper()
	var value string
	if err := db.QueryRow(query, args...).Scan(&value); err != nil {
		t.Fatalf("query scalar: %v", err)
	}
	return value
}

func requireIncidentPortabilityProof(
	t testing.TB,
	db *sql.DB,
	jobID string,
	operationKind string,
	wantResult map[string]any,
) string {
	t.Helper()
	var ownerProfileID string
	var actualOperationKind string
	var finalCommitID string
	var terminalJSON, refsJSON, terminalSHA256 string
	if err := db.QueryRow(`
SELECT owner_profile_id, operation_kind, final_commit_id,
       terminal_result::text, resource_refs::text,
       terminal_result_sha256
  FROM extension_job_commit_proofs
 WHERE job_id::text = $1
`, jobID).Scan(
		&ownerProfileID,
		&actualOperationKind,
		&finalCommitID,
		&terminalJSON,
		&refsJSON,
		&terminalSHA256,
	); err != nil {
		t.Fatalf("read Incident Portability proof for job %s: %v", jobID, err)
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(terminalJSON), &result); err != nil || !reflect.DeepEqual(result, wantResult) {
		t.Fatalf("proof result=%#v want original=%#v err=%v", result, wantResult, err)
	}
	var refs []any
	if err := json.Unmarshal([]byte(refsJSON), &refs); err != nil || !reflect.DeepEqual(refs, wantResult["resource_refs"]) {
		t.Fatalf("proof references=%#v want original=%#v err=%v", refs, wantResult["resource_refs"], err)
	}
	// These owner results contain one reference and ASCII strings only, so the
	// standard encoder independently supplies their RFC-8785 canonical bytes.
	canonicalResult, err := json.Marshal(wantResult)
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256(canonicalResult)); terminalSHA256 != want {
		t.Fatalf("proof result SHA-256=%q want=%q", terminalSHA256, want)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,159}$`).MatchString(finalCommitID) {
		t.Fatalf("unsafe proof commit identity=%q", finalCommitID)
	}
	if ownerProfileID != incidentPortabilityProfileID ||
		actualOperationKind != operationKind {
		t.Fatalf(
			"unexpected Incident Portability proof: owner=%q operation=%q",
			ownerProfileID,
			actualOperationKind,
		)
	}
	return finalCommitID
}

func assertImportFailureLeavesState(t testing.TB, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, incidentID string, clientTxnID string, bundle []byte, wantReason string) map[string]any {
	t.Helper()
	before := snapshotImportFailureState(t, harness, incidentID)
	resp := postImport(t, harness.Server, login, `{"client_txn_id":"`+clientTxnID+`"}`, bundle, "bundle.zip")
	job := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
	terminal := waitFailedJob(t, harness.Server, login, job["job_id"].(string))
	if wantReason == "extension_capability_not_supported" {
		errorSummary := terminal["error_summary"].(map[string]any)
		if errorSummary["code"] != "extension_capability_not_supported" {
			t.Fatalf("capability import code mismatch: %#v", errorSummary)
		}
		details := errorSummary["details"].(map[string]any)
		if len(details) != 1 || details["profile_id"] != incidentPortabilityProfileID {
			t.Fatalf("capability import details mismatch: %#v", details)
		}
	} else {
		requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", wantReason)
	}
	if summary, present := terminal["result_summary"]; !present || summary != nil {
		t.Fatalf("failed import result_summary must be explicit null: present=%v value=%#v", present, summary)
	}
	awaitImportInputCleanup(t, harness, job["job_id"].(string))
	reclaimAbandonedBundleMembers(t, harness)
	var requestJSON string
	if err := harness.DB.QueryRow(`SELECT request_json::text FROM incident_bundle_job_payloads WHERE job_id = $1`, job["job_id"].(string)).Scan(&requestJSON); err != nil {
		t.Fatalf("query failed import request json: %v", err)
	}
	var normalized map[string]any
	if err := json.Unmarshal([]byte(requestJSON), &normalized); err != nil {
		t.Fatalf("decode failed import request json: %v", err)
	}
	fileSHA, ok := normalized["file_sha256"].(string)
	if want := fmt.Sprintf("%x", sha256.Sum256(bundle)); fileSHA != want {
		t.Fatalf("failed import retained upload SHA-256=%q want=%q", fileSHA, want)
	}
	if len(normalized) != 1 || !ok {
		t.Fatalf("failed import request payload must retain only upload hash, got %s", requestJSON)
	}
	assertNoIncidentBundleStaging(t, harness.Server)
	after := snapshotImportFailureState(t, harness, incidentID)
	if !before.equal(after) {
		t.Fatalf("failed import left partial state: before=%#v after=%#v", before, after)
	}
	return terminal
}

// Terminal publication establishes the cleanup decision. Input reclamation and
// durable member abandonment complete separately from the public job result.
func awaitImportInputCleanup(t testing.TB, harness *appsupport.ServerHarness, jobID string) {
	t.Helper()
	// Reconciliation clears the reference only after it has removed the input.
	var stagingRef sql.NullString
	if err := harness.DB.QueryRow(`SELECT bundle_staging_ref FROM incident_bundle_job_payloads WHERE job_id = $1`, jobID).Scan(&stagingRef); err != nil {
		t.Fatalf("query import staging reference: %v", err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for {
		statErr := os.ErrNotExist
		if stagingRef.Valid {
			_, statErr = os.Stat(stagedBundleTestPath(t, harness.Server, stagingRef.String))
		}
		var liveMembers int
		if err := harness.DB.QueryRow(`SELECT count(*) FROM extension_staged_objects WHERE operation_id=$1 AND state IN ('allocated','ready')`, jobID).Scan(&liveMembers); err != nil {
			t.Fatal(err)
		}
		if os.IsNotExist(statErr) && liveMembers == 0 {
			return
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("import cleanup incomplete: input_absent=%v live_members=%d", os.IsNotExist(statErr), liveMembers)
		}
		select {
		case <-t.Context().Done():
			t.Fatal(t.Context().Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

type importFailureState struct {
	IncidentRows            int
	RecordRows              int
	MembershipRows          int
	IncidentPreferenceRows  int
	UserPreferenceRows      int
	ProjectionRows          int
	ImportedActorRows       int
	ImportedAttributionRows int
	SuccessAuditRows        int
	ExportRows              int
	ExtensionStateRows      int
	PublishedStagedRows     int
	ImportedObjectKeys      []string
}

func (s importFailureState) equal(other importFailureState) bool {
	return s.IncidentRows == other.IncidentRows &&
		s.RecordRows == other.RecordRows &&
		s.MembershipRows == other.MembershipRows &&
		s.IncidentPreferenceRows == other.IncidentPreferenceRows &&
		s.UserPreferenceRows == other.UserPreferenceRows &&
		s.ProjectionRows == other.ProjectionRows &&
		s.ImportedActorRows == other.ImportedActorRows &&
		s.ImportedAttributionRows == other.ImportedAttributionRows &&
		s.SuccessAuditRows == other.SuccessAuditRows &&
		s.ExportRows == other.ExportRows &&
		s.ExtensionStateRows == other.ExtensionStateRows &&
		s.PublishedStagedRows == other.PublishedStagedRows &&
		slices.Equal(s.ImportedObjectKeys, other.ImportedObjectKeys)
}

func snapshotImportFailureState(t testing.TB, harness *appsupport.ServerHarness, incidentID string) importFailureState {
	t.Helper()
	var state importFailureState
	if err := harness.DB.QueryRow(`
SELECT (SELECT count(*) FROM incidents WHERE id = $1),
       (SELECT count(*) FROM records WHERE incident_id = $1),
       (SELECT count(*) FROM incident_memberships WHERE incident_id = $1),
       (SELECT count(*) FROM incident_workbook_preferences WHERE incident_id = $1),
       (SELECT count(*) FROM user_workbook_preferences WHERE incident_id = $1),
       (SELECT count(*) FROM timeline_grid_projection WHERE incident_id = $1),
       (SELECT count(*) FROM incident_bundle_imported_actors WHERE incident_id = $1),
       (SELECT count(*) FROM incident_bundle_imported_attributions WHERE incident_id = $1),
       (SELECT count(*) FROM deployment_admin_audit_events WHERE incident_id = $1),
       (SELECT count(*) FROM incident_bundle_exports WHERE incident_id = $1),
       (SELECT count(*) FROM extension_state_metadata),
       (SELECT count(*) FROM extension_staged_objects WHERE state = 'published')
`, incidentID).Scan(
		&state.IncidentRows, &state.RecordRows, &state.MembershipRows, &state.IncidentPreferenceRows,
		&state.UserPreferenceRows, &state.ProjectionRows, &state.ImportedActorRows, &state.ImportedAttributionRows,
		&state.SuccessAuditRows, &state.ExportRows, &state.ExtensionStateRows, &state.PublishedStagedRows,
	); err != nil {
		t.Fatalf("snapshot import failure state: %v", err)
	}
	state.ImportedObjectKeys = objectKeysWithPrefix(t, harness.ObjectStore, "incidents/"+incidentID+"/object-blobs/")
	return state
}

type envelopeDurability struct {
	Jobs        int
	Payloads    int
	Idempotency int
}

func snapshotEnvelopeDurability(t testing.TB, db *sql.DB) envelopeDurability {
	t.Helper()
	return envelopeDurability{
		Jobs:        countRows(t, db, `SELECT count(*) FROM jobs`),
		Payloads:    countRows(t, db, `SELECT count(*) FROM incident_bundle_job_payloads`),
		Idempotency: countRows(t, db, `SELECT count(*) FROM route_idempotency WHERE route_key = 'incident_bundles.import'`),
	}
}

// requirePreparationStagesOnlyRows checks Core 01 REQ-01-641's staging rules
// on one import's staged objects: a preparation stream with no rows creates no
// object, and preparation never copies an opaque payload. Every zero-byte
// object and every snapshot payload digest is therefore accounted for by the
// bundle's own members.
func requirePreparationStagesOnlyRows(t testing.TB, db *sql.DB, jobID string, bundle []byte, snapshots bool) {
	t.Helper()
	if jobID == "" {
		t.Fatal("import job identity is missing")
	}
	members := zipMemberMap(t, bundle)
	wantEmpty := 0
	payloads := map[string]int{}
	for path, payload := range members {
		if len(payload) == 0 {
			wantEmpty++
		}
		if strings.HasPrefix(path, "ext/snapshots/") {
			digest := sha256.Sum256(payload)
			payloads[hex.EncodeToString(digest[:])]++
		}
	}
	if snapshots != (len(payloads) != 0) {
		t.Fatalf("bundle snapshot payloads = %d; want present=%t", len(payloads), snapshots)
	}
	rows, err := db.QueryContext(t.Context(), `SELECT expected_byte_size, expected_sha256 FROM extension_staged_objects WHERE operation_id = $1 AND owner_profile_id = $2 AND expected_byte_size IS NOT NULL`, jobID, incidentbundles.ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	empty, staged := 0, map[string]int{}
	for rows.Next() {
		var size int64
		var digest string
		if err := rows.Scan(&size, &digest); err != nil {
			t.Fatal(err)
		}
		if size == 0 {
			empty++
		}
		if _, payload := payloads[digest]; payload {
			staged[digest]++
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if empty != wantEmpty {
		t.Errorf("import staged %d zero-byte objects; the bundle accounts for %d", empty, wantEmpty)
	}
	for digest, want := range payloads {
		if staged[digest] != want {
			t.Errorf("snapshot payload %s staged %d times; the bundle holds it %d times", digest[:12], staged[digest], want)
		}
	}
}
