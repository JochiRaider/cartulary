package incidentbundles_test

import (
	"bytes"
	"context"
	"database/sql"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	timelineroutetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/routetest"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func TestImportFinalPublicationRechecksSubmitterAvailability_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	sourceHarness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension_profile-incident-bundle-finalize-source", TestRouteMode: appserver.TestRouteModeDisabled})
	sourceAdmin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, sourceHarness.Server.HTTP.URL)
	exportIncident := func(key string) (string, []byte) {
		t.Helper()
		created := scenariotest.CreateIncident(t, sourceHarness.Server, sourceAdmin, map[string]any{
			"client_txn_id": "txn-incident-bundle-finalize-source-" + key,
			"incident_key":  key,
			"title":         "Incident bundle finalization " + key,
		})
		id := created["incident_id"].(string)
		timelineroutetest.CreateRow(t, sourceHarness.Server, sourceAdmin, id, map[string]any{
			"client_txn_id":                   "txn-incident-bundle-finalize-row-" + key,
			"timeline.activity_synopsis_text": "Portable finalization event",
		})
		return id, exportBundleBytes(t, sourceHarness, sourceAdmin, id, "txn-export-finalize-fixture-"+key)
	}
	// One target serves every case, each with a fresh submitter. The
	// submitter rechecks and the race leave the first incident unimported;
	// the two cases that import an incident each have their own.
	incidentID, bundleBytes := exportIncident("BUNDLE-FINALIZE")
	twiceID, twiceBundle := exportIncident("BUNDLE-FINALIZE-TWICE")
	duringID, duringBundle := exportIncident("BUNDLE-FINALIZE-DURING")
	keyID, keyBundle := exportIncident("BUNDLE-FINALIZE-KEY")
	target := startIsolatedIncidentBundleServer(t, runtime, "extension_profile-incident-bundle-finalize-target")
	observer, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, target.Server.HTTP.URL)
	submitter := func(t *testing.T, name string) (authcookietest.AuthCookies, uuid.UUID) {
		t.Helper()
		const password = "ExtensionProfileImportSubmitterPass!"
		user := flowtest.SeedLocalUserRecord(t, target.DB, "extension_profile-import-submitter-"+name+"@example.test", "Import Submitter "+name, password, false, true, true)
		return flowtest.LoginLocalUser(t, http.DefaultClient, target.Server.HTTP.URL, user.Email, password, nil), user.ID
	}

	cases := []struct {
		name     string
		mutation string
	}{
		{name: "submitter demoted", mutation: `UPDATE users SET is_deployment_admin = false WHERE id = $1`},
		{name: "submitter inactive", mutation: `UPDATE users SET is_active = false WHERE id = $1`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			targetHarness, observerLogin := target, observer
			targetAdmin, targetAdminID := submitter(t, strings.ReplaceAll(tc.name, " ", "-"))
			sequenceBefore := snapshotRecordRevisionSequence(t, targetHarness.DB)

			barrierCtx, stopBarrier := context.WithTimeout(t.Context(), 20*time.Second)
			defer stopBarrier()
			gate, err := targetHarness.DB.BeginTx(barrierCtx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer gate.Rollback()
			// Key-share reads used by admission remain available. Only the final
			// owner's eligibility FOR UPDATE must wait for this held user row.
			var lockedUser string
			var blockerPID int
			if err := gate.QueryRowContext(barrierCtx, `SELECT id::text, pg_backend_pid() FROM users WHERE id=$1 FOR NO KEY UPDATE`, targetAdminID).Scan(&lockedUser, &blockerPID); err != nil || lockedUser != targetAdminID.String() {
				t.Fatalf("hold submitter=%q: %v", lockedUser, err)
			}
			request := newImportEnvelopeRequest(t, targetHarness.Server, targetAdmin, []uploadPart{
				jsonUploadPart("metadata", "", `{"client_txn_id":"txn-import-finalize-`+strings.ReplaceAll(tc.name, " ", "-")+`"}`),
				fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, bundleBytes),
			})
			resp, err := http.DefaultClient.Do(request.WithContext(barrierCtx))
			if err != nil {
				t.Fatalf("admit import while submitter row is held: %v", err)
			}
			job := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
			waitImportsAtGate(t, barrierCtx, targetHarness.DB, blockerPID, incidentID, true, 1)
			changed, err := gate.ExecContext(barrierCtx, tc.mutation, targetAdminID)
			if err != nil {
				t.Fatal(err)
			}
			if count, err := changed.RowsAffected(); err != nil || count != 1 {
				t.Fatalf("submitter mutation changed %d rows: %v", count, err)
			}
			if err := gate.Commit(); err != nil {
				t.Fatal(err)
			}
			stopBarrier()
			terminal := waitFailedJob(t, targetHarness.Server, observerLogin, job["job_id"].(string))
			requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", "initial_admin_unavailable")
			if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents WHERE id = $1`, incidentID) != 0 {
				t.Fatalf("initial-admin-unavailable import must not make incident visible")
			}
			if sideEffects := snapshotImportFinalizationSideEffects(t, targetHarness.DB, incidentID, targetAdminID.String()); sideEffects != (importFinalizationSideEffects{}) {
				t.Fatalf("initial-admin-unavailable import left finalization side effects: %#v", sideEffects)
			}
			if sequenceAfter := snapshotRecordRevisionSequence(t, targetHarness.DB); sequenceAfter != sequenceBefore {
				t.Fatalf("failed import changed record revision sequence: before=%#v after=%#v", sequenceBefore, sequenceAfter)
			}
			assertNoIncidentBundleStaging(t, targetHarness.Server)
		})
	}

	// The pre-preparation check can pass while another writer creates the same
	// incident. The final transaction's Write, under the incident serialization
	// lock, is the authority and must report the duplicate as such rather than
	// as a validation failure.
	t.Run("incident created while the import waits for its serialization lock", func(t *testing.T) {
		targetHarness := target
		targetAdmin, targetAdminID := submitter(t, "race")
		barrierCtx, stopBarrier := context.WithTimeout(t.Context(), 20*time.Second)
		defer stopBarrier()
		gate, err := targetHarness.DB.BeginTx(barrierCtx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer gate.Rollback()
		blockerPID := holdImportSerialization(t, barrierCtx, gate, incidentID)
		request := newImportEnvelopeRequest(t, targetHarness.Server, targetAdmin, []uploadPart{
			jsonUploadPart("metadata", "", `{"client_txn_id":"txn-import-finalize-duplicate-race"}`),
			fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, bundleBytes),
		})
		resp, err := http.DefaultClient.Do(request.WithContext(barrierCtx))
		if err != nil {
			t.Fatalf("admit import while the incident lock is held: %v", err)
		}
		job := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
		waitImportsAtGate(t, barrierCtx, targetHarness.DB, blockerPID, incidentID, false, 1)
		if _, err := gate.ExecContext(barrierCtx, `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id, created_at, updated_at
) VALUES (
    $1, 'BUNDLE-RACE', 'BUNDLE-RACE', 'Created during import', 'active',
    $2, $2, '2026-07-02T09:30:00Z', '2026-07-02T09:30:00Z'
)`, incidentID, targetAdminID); err != nil {
			t.Fatalf("create the incident while the import waits: %v", err)
		}
		if err := gate.Commit(); err != nil {
			t.Fatal(err)
		}
		stopBarrier()
		terminal := waitFailedJob(t, targetHarness.Server, targetAdmin, job["job_id"].(string))
		requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", "duplicate_incident_id")
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents WHERE id = $1 AND incident_key = 'BUNDLE-RACE'`, incidentID) != 1 {
			t.Fatal("the rejected import changed the incident created during its wait")
		}
		assertNoIncidentBundleStaging(t, targetHarness.Server)
	})

	// A key another incident holds collides as an ID does. Taken while the
	// import waits for its final transaction, the incident family finds it
	// when it writes the incident, through the incidents key constraint.
	t.Run("an incident key taken while the import waits fails in the final transaction", func(t *testing.T) {
		targetHarness := target
		targetAdmin, targetAdminID := submitter(t, "key-race")
		barrierCtx, stopBarrier := context.WithTimeout(t.Context(), 20*time.Second)
		defer stopBarrier()
		gate, err := targetHarness.DB.BeginTx(barrierCtx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer gate.Rollback()
		blockerPID := holdImportSerialization(t, barrierCtx, gate, keyID)
		resp, err := http.DefaultClient.Do(newImportEnvelopeRequest(t, targetHarness.Server, targetAdmin, []uploadPart{
			jsonUploadPart("metadata", "", `{"client_txn_id":"txn-import-finalize-key-race"}`),
			fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, keyBundle),
		}).WithContext(barrierCtx))
		if err != nil {
			t.Fatalf("admit import while the incident lock is held: %v", err)
		}
		job := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
		waitImportsAtGate(t, barrierCtx, targetHarness.DB, blockerPID, keyID, false, 1)
		if _, err := gate.ExecContext(barrierCtx, `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id, created_at, updated_at
) VALUES (
    $1, 'BUNDLE-FINALIZE-KEY', 'BUNDLE-FINALIZE-KEY', 'Took the key during import', 'active',
    $2, $2, '2026-07-02T09:30:00Z', '2026-07-02T09:30:00Z'
)`, uuid.NewString(), targetAdminID); err != nil {
			t.Fatalf("take the incident key while the import waits: %v", err)
		}
		if err := gate.Commit(); err != nil {
			t.Fatal(err)
		}
		stopBarrier()
		terminal := waitFailedJob(t, targetHarness.Server, targetAdmin, job["job_id"].(string))
		requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", "duplicate_incident_key")
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents WHERE id = $1`, keyID) != 0 {
			t.Fatal("the rejected import created its incident")
		}
		assertNoIncidentBundleStaging(t, targetHarness.Server)
	})

	// A key already held fails at the early check, before preparation. The
	// gate holds the incident lock throughout, so an import that reached its
	// final transaction would wait on it: a job that fails while the gate is
	// still open failed early.
	t.Run("an incident key already held fails before preparation", func(t *testing.T) {
		targetHarness := target
		targetAdmin, _ := submitter(t, "key-held")
		barrierCtx, stopBarrier := context.WithTimeout(t.Context(), 20*time.Second)
		defer stopBarrier()
		gate, err := targetHarness.DB.BeginTx(barrierCtx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer gate.Rollback()
		holdImportSerialization(t, barrierCtx, gate, keyID)
		resp, err := http.DefaultClient.Do(newImportEnvelopeRequest(t, targetHarness.Server, targetAdmin, []uploadPart{
			jsonUploadPart("metadata", "", `{"client_txn_id":"txn-import-finalize-key-held"}`),
			fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, keyBundle),
		}).WithContext(barrierCtx))
		if err != nil {
			t.Fatalf("admit import while the incident lock is held: %v", err)
		}
		job := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
		terminal := waitFailedJob(t, targetHarness.Server, targetAdmin, job["job_id"].(string))
		requireFailedJobReason(t, terminal, "incident_bundle_import_rejected", "duplicate_incident_key")
		var open int
		if err := gate.QueryRowContext(barrierCtx, `SELECT 1`).Scan(&open); err != nil {
			t.Fatalf("the import failed only once the incident lock was released: %v", err)
		}
		if err := gate.Rollback(); err != nil {
			t.Fatal(err)
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents WHERE id = $1`, keyID) != 0 {
			t.Fatal("the rejected import created its incident")
		}
		assertNoIncidentBundleStaging(t, targetHarness.Server)
	})

	// Two imports of one bundle both prepare and pass the early duplicate check
	// while the gate holds the incident serialization lock. Every cross-owner
	// transaction begins by locking Reference Data's registry assignment, so
	// the second waits inside its final transaction's begin, behind the first,
	// which waits for the incident lock. Once the gate releases, the first
	// imports the incident and the second's Write finds it and fails as a
	// duplicate, leaving nothing of its own.
	t.Run("two imports of one bundle at once import it once", func(t *testing.T) {
		targetHarness, targetAdmin := target, observer
		incidentID, bundleBytes := twiceID, twiceBundle
		barrierCtx, stopBarrier := context.WithTimeout(t.Context(), 30*time.Second)
		defer stopBarrier()
		gate, err := targetHarness.DB.BeginTx(barrierCtx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer gate.Rollback()
		blockerPID := holdImportSerialization(t, barrierCtx, gate, incidentID)
		var jobIDs []string
		for _, clientTxnID := range []string{"txn-import-finalize-twice-a", "txn-import-finalize-twice-b"} {
			resp, err := http.DefaultClient.Do(newImportEnvelopeRequest(t, targetHarness.Server, targetAdmin, []uploadPart{
				jsonUploadPart("metadata", "", `{"client_txn_id":"`+clientTxnID+`"}`),
				fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, bundleBytes),
			}).WithContext(barrierCtx))
			if err != nil {
				t.Fatalf("admit import %s: %v", clientTxnID, err)
			}
			jobIDs = append(jobIDs, httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)["job_id"].(string))
		}
		waitImportsAtGate(t, barrierCtx, targetHarness.DB, blockerPID, incidentID, false, 1)
		waitBehindGate(t, barrierCtx, targetHarness.DB, blockerPID, 2)
		if err := gate.Rollback(); err != nil {
			t.Fatal(err)
		}
		stopBarrier()
		var succeeded, duplicates int
		for _, job := range waitTerminalJobs(t, targetHarness.Server, targetAdmin, jobIDs...) {
			switch job["status"] {
			case "succeeded":
				succeeded++
			case "failed":
				requireFailedJobReason(t, job, "incident_bundle_import_rejected", "duplicate_incident_id")
				duplicates++
			default:
				t.Fatalf("an import ended %v", job["status"])
			}
		}
		if succeeded != 1 || duplicates != 1 {
			t.Fatalf("imports: %d succeeded and %d duplicates, want one of each", succeeded, duplicates)
		}
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM incidents WHERE id = $1`, incidentID) != 1 {
			t.Fatal("two imports of one bundle left other than one incident")
		}
		assertNoIncidentBundleStaging(t, targetHarness.Server)
	})

	// An export never sees an import's incident before the import commits: held
	// inside its final transaction after writing the incident, the import's
	// incident is missing to an export, which creates no job; once the import
	// commits, the same export succeeds.
	t.Run("an export during an import sees no incident until it commits", func(t *testing.T) {
		targetHarness := target
		targetAdmin, targetAdminID := submitter(t, "export")
		incidentID, bundleBytes := duringID, duringBundle
		barrierCtx, stopBarrier := context.WithTimeout(t.Context(), 30*time.Second)
		defer stopBarrier()
		gate, err := targetHarness.DB.BeginTx(barrierCtx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer gate.Rollback()
		var blockerPID int
		if err := gate.QueryRowContext(barrierCtx, `SELECT pg_backend_pid() FROM users WHERE id=$1 FOR NO KEY UPDATE`, targetAdminID).Scan(&blockerPID); err != nil {
			t.Fatalf("hold the submitter: %v", err)
		}
		resp, err := http.DefaultClient.Do(newImportEnvelopeRequest(t, targetHarness.Server, targetAdmin, []uploadPart{
			jsonUploadPart("metadata", "", `{"client_txn_id":"txn-import-finalize-export"}`),
			fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, bundleBytes),
		}).WithContext(barrierCtx))
		if err != nil {
			t.Fatalf("admit import while the submitter is held: %v", err)
		}
		importJob := httptestx.RequireSuccessEnvelope(t, resp, http.StatusAccepted)["data"].(map[string]any)
		waitImportsAtGate(t, barrierCtx, targetHarness.DB, blockerPID, incidentID, true, 1)
		if countRows(t, targetHarness.DB, `SELECT count(*) FROM pg_locks l JOIN pg_class c ON c.oid = l.relation WHERE c.relname = 'incidents' AND l.mode = 'RowExclusiveLock' AND l.granted AND l.pid <> $1`, blockerPID) == 0 {
			t.Fatal("the held import has not written its incident")
		}
		export := map[string]any{"incident_id": incidentID, "client_txn_id": "txn-export-during-import"}
		effects := incidentBundleRouteEffects(t, targetHarness)
		httptestx.RequireErrorEnvelope(t, postExport(t, targetHarness.Server, targetAdmin, export), http.StatusNotFound, "incident_bundle_not_found")
		if after := incidentBundleRouteEffects(t, targetHarness); after != effects {
			t.Fatalf("an export of an incident not yet imported committed an effect: before=%s after=%s", effects, after)
		}
		if err := gate.Rollback(); err != nil {
			t.Fatal(err)
		}
		stopBarrier()
		waitJob(t, targetHarness.Server, targetAdmin, importJob["job_id"].(string))
		export["client_txn_id"] = "txn-export-after-import"
		exportJob := httptestx.RequireSuccessEnvelope(t, postExport(t, targetHarness.Server, targetAdmin, export), http.StatusAccepted)["data"].(map[string]any)
		waitJob(t, targetHarness.Server, targetAdmin, exportJob["job_id"].(string))
	})
}

// holdImportSerialization takes, in gate, the advisory lock the application
// transaction backend derives for an import of incidentID: from the
// participant, key kind and key, separated by U+001F. It returns the gate's
// backend.
func holdImportSerialization(t testing.TB, ctx context.Context, gate *sql.Tx, incidentID string) int {
	t.Helper()
	var blockerPID int
	if err := gate.QueryRowContext(ctx, `SELECT pg_backend_pid() FROM (SELECT pg_advisory_xact_lock(hashtextextended($1, 0))) held`, importSerializationIdentity(incidentID)).Scan(&blockerPID); err != nil {
		t.Fatalf("hold the incident serialization lock: %v", err)
	}
	return blockerPID
}

func importSerializationIdentity(incidentID string) string {
	return incidentbundles.ImportTransactionParticipantID + "\x1f" + "incident_portability.incident" + "\x1f" + incidentID
}

// waitImportsAtGate waits until exactly want import transactions of
// incidentID are blocked by the gate's backend. An import is known by its
// incident serialization lock: one that holds it is past its duplicate check
// and inside its final transaction; one still waiting for it has prepared and
// queued on the lock.
func waitImportsAtGate(t testing.TB, ctx context.Context, db *sql.DB, gatePID int, incidentID string, holding bool, want int) {
	t.Helper()
	waitAtGate(t, ctx, db, gatePID, want, "imports at the incident lock", `
SELECT count(DISTINCT a.pid) FROM pg_stat_activity a JOIN pg_locks l ON l.pid = a.pid
WHERE a.datname = current_database() AND $1 = ANY(pg_blocking_pids(a.pid))
  AND l.locktype = 'advisory' AND l.objsubid = 1 AND l.granted = $3
  AND ((l.classid::bigint << 32) | l.objid::bigint) = hashtextextended($2, 0)`, gatePID, importSerializationIdentity(incidentID), holding)
}

// waitBehindGate waits until exactly want backends wait on the gate's backend,
// directly or behind another waiter.
func waitBehindGate(t testing.TB, ctx context.Context, db *sql.DB, gatePID int, want int) {
	t.Helper()
	waitAtGate(t, ctx, db, gatePID, want, "backends behind the gate", `
WITH RECURSIVE behind(pid) AS (
    SELECT pid FROM pg_stat_activity WHERE datname = current_database() AND $1 = ANY(pg_blocking_pids(pid))
    UNION
    SELECT a.pid FROM pg_stat_activity a JOIN behind b ON b.pid = ANY(pg_blocking_pids(a.pid))
     WHERE a.datname = current_database()
)
SELECT count(*) FROM behind`, gatePID)
}

// waitAtGate polls a count of backends at the gate until it equals want. It
// gives up while the gate still holds, so the report shows where each import
// stands.
func waitAtGate(t testing.TB, ctx context.Context, db *sql.DB, gatePID int, want int, what string, query string, args ...any) {
	t.Helper()
	deadline, bounded := ctx.Deadline()
	if !bounded {
		t.Fatal("the gate wait needs a deadline")
	}
	deadline = deadline.Add(-3 * time.Second)
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		var waiting int
		if err := db.QueryRowContext(ctx, query, args...).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting == want {
			return
		}
		if waiting > want {
			t.Fatalf("%d %s, want %d; %s", waiting, what, want, gateReport(t, ctx, db))
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("%d of %d %s held by %d; %s", waiting, want, what, gatePID, gateReport(t, ctx, db))
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-tick.C:
		}
	}
}

// gateReport renders the Incident Portability jobs and every active backend:
// its state, what it waits for, who blocks it, and the start of its statement.
func gateReport(t testing.TB, ctx context.Context, db *sql.DB) string {
	t.Helper()
	var jobs, backends sql.NullString
	if err := db.QueryRowContext(ctx, `
SELECT (SELECT string_agg(format('%s %s', job_kind, status), ', ' ORDER BY submitted_at) FROM jobs WHERE job_kind LIKE 'incident_portability.%'),
       (SELECT string_agg(format('pid %s %s waiting %s/%s blocked by %s: %s', pid, state, wait_event_type, wait_event, pg_blocking_pids(pid), left(regexp_replace(query, '\s+', ' ', 'g'), 160)), '; ' ORDER BY pid)
          FROM pg_stat_activity WHERE datname = current_database() AND state <> 'idle' AND pid <> pg_backend_pid())`).Scan(&jobs, &backends); err != nil {
		return err.Error()
	}
	return "jobs: " + jobs.String + "; backends: " + backends.String
}

// waitTerminalJobs polls each job until it ends, whatever its outcome.
func waitTerminalJobs(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies, jobIDs ...string) []map[string]any {
	t.Helper()
	ended := make([]map[string]any, 0, len(jobIDs))
	deadline := time.Now().Add(60 * time.Second)
	for _, jobID := range jobIDs {
		for {
			job := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/jobs/"+jobID, nil, httptestx.WithCookies(login.Session)), http.StatusOK)["data"].(map[string]any)
			if status := job["status"]; status != "queued" && status != "running" && status != "cancel_requested" {
				ended = append(ended, job)
				break
			}
			if !time.Now().Before(deadline) {
				t.Fatalf("job %s did not end: %v", jobID, job["status"])
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
	return ended
}

type recordRevisionSequenceState struct {
	LastValue int64
	IsCalled  bool
}

func snapshotRecordRevisionSequence(t testing.TB, db *sql.DB) recordRevisionSequenceState {
	t.Helper()
	var state recordRevisionSequenceState
	if err := db.QueryRow(`
SELECT last_value, is_called
  FROM public.record_revisions_revision_id_seq
`).Scan(&state.LastValue, &state.IsCalled); err != nil {
		t.Fatalf("snapshot record revision sequence: %v", err)
	}
	return state
}

func TestImportEnvelopeFailuresCreateNoDurableState_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension_profile-incident-bundle-envelope-failures", TestRouteMode: appserver.TestRouteModeDisabled})
	t.Run("a lost admission COMMIT resolves by its receipt", func(t *testing.T) { testLostAdmissionCommit(t, runtime) })
	// An upload past the stored-archive ceiling is refused while it streams,
	// before admission: 409 with its reason, and no job, receipt, payload or
	// staged file. The ceiling is the extracted-byte limit and 64 MiB of
	// archive overhead.
	t.Run("an upload past the archive ceiling is refused before admission", func(t *testing.T) {
		limited := startIsolatedIncidentBundleServerWithEnv(t, runtime, "extension_profile-incident-bundle-upload-ceiling", map[string]string{
			"CARTULARY__LIMITS__INCIDENT_BUNDLES__MAX_EXTRACTED_BYTES": "1",
		})
		limitedAdmin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, limited.Server.HTTP.URL)
		before := snapshotEnvelopeDurability(t, limited.DB)
		resp := httptestx.Do(t, http.DefaultClient, newImportEnvelopeRequest(t, limited.Server, limitedAdmin, []uploadPart{
			jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-oversized"}`),
			fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, make([]byte, 1+64<<20+1)),
		}))
		body := httptestx.RequireErrorEnvelope(t, resp, http.StatusConflict, "incident_bundle_import_rejected")
		if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"reason_code": "archive_bytes_exceeded"}) {
			t.Fatalf("oversized upload details = %#v", details)
		}
		if after := snapshotEnvelopeDurability(t, limited.DB); after != before {
			t.Fatalf("an oversized upload created durable rows: before=%#v after=%#v", before, after)
		}
		assertNoIncidentBundleStaging(t, limited.Server)
	})
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	validFile := []byte("not a bundle but parser-valid bytes")
	cases := []struct {
		name           string
		build          func(testing.TB, *appserver.Server, authcookietest.AuthCookies) *http.Request
		wantReason     string
		wantPart       string
		wantContentErr bool
	}{
		{
			name: "missing boundary",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				req, err := http.NewRequest(http.MethodPost, server.HTTP.URL+"/api/v1/incident-bundles/import", strings.NewReader("not multipart"))
				if err != nil {
					t.Fatalf("create missing-boundary request: %v", err)
				}
				req.Header.Set("Content-Type", "multipart/form-data")
				addImportAuth(req, login)
				return req
			},
			wantReason: "unsupported_upload_envelope",
		},
		{
			name: "duplicate file after streamed input",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					fileUploadPart("file", "first.zip", incidentBundleZIPMediaType, validFile),
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-late-duplicate"}`),
					fileUploadPart("file", "second.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "duplicate_part", wantPart: "file",
		},
		{
			name: "malformed metadata after streamed input",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					fileUploadPart("file", "first.zip", incidentBundleZIPMediaType, validFile),
					jsonUploadPart("metadata", "", `{"client_txn_id":`),
				})
			},
			wantReason: "malformed_metadata_json", wantPart: "metadata",
		},
		{
			name: "duplicate metadata part",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-duplicate-metadata"}`),
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-duplicate-metadata"}`),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "duplicate_part",
			wantPart:   "metadata",
		},
		{
			name: "unexpected part",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-unexpected-part"}`),
					fileUploadPart("extra", "extra.txt", "text/plain", []byte("extra")),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "unexpected_part",
		},
		{
			name: "malformed metadata json",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":`),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "malformed_metadata_json",
			wantPart:   "metadata",
		},
		{
			name: "duplicate metadata json key",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-a","client_txn_id":"txn-b"}`),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "malformed_metadata_json",
			wantPart:   "metadata",
		},
		{
			name: "non-object metadata",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `[]`),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "request_not_object",
			wantPart:   "metadata",
		},
		{
			name: "invalid file content type",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-file-content-type"}`),
					fileUploadPart("file", "bundle.txt", "text/plain", validFile),
				})
			},
			wantReason:     "invalid_part_content_type",
			wantPart:       "file",
			wantContentErr: true,
		},
		{
			// The client stops sending inside the file part: a failed read of
			// the request body, not a server fault.
			name: "file part cut off before its boundary",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				req := newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-cut-file"}`),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, bytes.Repeat(validFile, 2048)),
				})
				full, err := io.ReadAll(req.Body)
				if err != nil {
					t.Fatalf("read import request: %v", err)
				}
				cut := full[:len(full)/2]
				req.Body = io.NopCloser(bytes.NewReader(cut))
				req.GetBody = nil
				req.ContentLength = int64(len(cut))
				return req
			},
			wantReason: "unsupported_upload_envelope", wantPart: "file",
		},
		{
			name: "forbidden import mode field",
			build: func(t testing.TB, server *appserver.Server, login authcookietest.AuthCookies) *http.Request {
				return newImportEnvelopeRequest(t, server, login, []uploadPart{
					jsonUploadPart("metadata", "", `{"client_txn_id":"txn-envelope-forbidden-mode","clone_mode":"copy"}`),
					fileUploadPart("file", "bundle.zip", incidentBundleZIPMediaType, validFile),
				})
			},
			wantReason: "unknown_field",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := snapshotEnvelopeDurability(t, harness.DB)
			resp := httptestx.Do(t, http.DefaultClient, tc.build(t, harness.Server, admin))
			body := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_incident_bundle_request")
			details := httptestx.RequireErrorDetails(t, body)
			if details["reason_code"] != tc.wantReason {
				t.Fatalf("reason mismatch: got %#v want %s", details, tc.wantReason)
			}
			if tc.wantPart != "" && details["part_name"] != tc.wantPart {
				t.Fatalf("part_name mismatch: got %#v want %s", details, tc.wantPart)
			}
			if tc.wantContentErr {
				if details["received_content_type"] != "text/plain" {
					t.Fatalf("received content type missing: %#v", details)
				}
				if len(stringArray(t, details["allowed_content_types"])) == 0 {
					t.Fatalf("allowed content types missing: %#v", details)
				}
			}
			after := snapshotEnvelopeDurability(t, harness.DB)
			if after != before {
				t.Fatalf("early envelope failure created durable rows: before=%#v after=%#v", before, after)
			}
			assertNoIncidentBundleStaging(t, harness.Server)
		})
	}
}
