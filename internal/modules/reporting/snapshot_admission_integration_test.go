package reporting_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/google/uuid"
)

func TestSnapshotAdmissionAndCancellationDoNotWaitForSourceCapture_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension_profile-reporting-async-capture", TestRouteMode: appserver.TestRouteModeDisabled})
	actor, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, actor, map[string]any{"incident_key": "IR-ASYNC-SNAPSHOT", "title": "Async capture", "client_txn_id": "async-incident"})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	barrier, err := harness.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer barrier.Rollback(context.Background())
	if _, err := barrier.Exec(ctx, `LOCK TABLE timeline_events IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	post := func(path string, body map[string]any) *http.Response {
		t.Helper()
		request := httptestx.NewJSONRequest(t, http.MethodPost, harness.Server.HTTP.URL+path, body).WithContext(ctx)
		httptestx.WithCookies(actor.Session, actor.CSRF)(request)
		httptestx.WithHeader(authn.CSRFHeaderName, actor.CSRF.Value)(request)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		return response
	}
	body := map[string]any{"incident_id": incident["incident_id"], "client_txn_id": "async-snapshot"}
	job := httptestx.RequireSuccessEnvelope(t, post("/api/v1/snapshots", body), http.StatusAccepted)["data"].(map[string]any)
	id := job["job_id"].(string)
	// The worker must really be blocked in the source read. An immediate cancel
	// of a still-queued Job would not demonstrate interruptible capture.
	for {
		var waiting bool
		if err := harness.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))`, int32(barrier.Conn().PgConn().PID())).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("worker did not enter capture", ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	replay := httptestx.RequireSuccessEnvelope(t, post("/api/v1/snapshots", body), http.StatusAccepted)["data"].(map[string]any)
	if replay["job_id"] != id {
		t.Fatal("pending replay allocated another Job")
	}
	httptestx.RequireSuccessEnvelope(t, post("/api/v1/jobs/"+id+"/cancel", map[string]any{"client_txn_id": "cancel-capture"}), http.StatusOK)
	requireJobStatus(t, harness, actor, id, "canceled")
	var count int
	if err := harness.DB.QueryRow(`SELECT (SELECT count(*) FROM reporting_job_payloads WHERE job_id=$1 AND request_json IS NOT NULL)+(SELECT count(*) FROM reporting_snapshots WHERE create_job_id=$1)`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("interrupted capture published immutable state")
	}
	// The source lock is intentionally still held through all assertions.
}

func assertSnapshotPublicationCandidate(t *testing.T, harness *appsupport.ServerHarness, jobID, snapshotID uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	candidate, err := reporting.ValidateSnapshotCandidate(ctx, harness.Jobs, harness.Pool, jobID)
	if err != nil {
		t.Fatal(err)
	}
	complete := func(proof reporting.SnapshotCandidate, id uuid.UUID) error {
		tx, err := harness.Pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)
		return reporting.ReplayStoreForTest(harness.Jobs).CompleteSnapshotCreateJobTx(ctx, tx, jobID, id, proof)
	}
	if err := complete(candidate, snapshotID); err != nil {
		t.Fatal("validated snapshot replay rejected", err)
	}
	if complete(reporting.SnapshotCandidate{}, snapshotID) == nil || complete(candidate, uuid.New()) == nil {
		t.Fatal("unvalidated snapshot publication accepted")
	}
	var original []byte
	if err := harness.DB.QueryRow(`SELECT request_json FROM reporting_job_payloads WHERE job_id=$1`, jobID).Scan(&original); err != nil {
		t.Fatal(err)
	}
	restore := func() {
		t.Helper()
		if _, err := harness.DB.Exec(`UPDATE reporting_job_payloads SET request_json=$2 WHERE job_id=$1`, jobID, original); err != nil {
			t.Fatal(err)
		}
	}
	defer restore()
	// Keep embedded hashes unchanged: the optimistic publication fence must
	// detect the changed row without decoding case content under the Jobs lock.
	if _, err := harness.DB.Exec(`UPDATE reporting_job_payloads SET request_json=jsonb_set(request_json,'{source_capture,incident,title}','"substituted"') WHERE job_id=$1`, jobID); err != nil {
		t.Fatal(err)
	}
	if complete(candidate, snapshotID) == nil {
		t.Fatal("capture changed after validation was published")
	}
	if _, err := reporting.ValidateSnapshotCandidate(ctx, harness.Jobs, harness.Pool, jobID); err == nil {
		t.Fatal("altered capture validated")
	}
	restore()
	if complete(candidate, snapshotID) == nil {
		t.Fatal("restored bytes revived a stale publication proof")
	}
	candidate, err = reporting.ValidateSnapshotCandidate(ctx, harness.Jobs, harness.Pool, jobID)
	if err != nil {
		t.Fatal(err)
	}
	if err := complete(candidate, snapshotID); err != nil {
		t.Fatal("fresh proof rejected", err)
	}
	if _, err := harness.DB.Exec(`UPDATE reporting_snapshots SET source_capture_sha256=repeat('0',64) WHERE snapshot_id=$1`, snapshotID); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := harness.DB.Exec(`UPDATE reporting_snapshots SET source_capture_sha256=(SELECT request_json->>'source_capture_sha256' FROM reporting_job_payloads WHERE job_id=$2) WHERE snapshot_id=$1`, snapshotID, jobID); err != nil {
			t.Fatal(err)
		}
	}()
	if complete(candidate, snapshotID) == nil {
		t.Fatal("changed independent snapshot digest accepted")
	}
}

func TestSnapshotCurrentExecutionAuthority_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	for _, phase := range []string{"before retained input after restore", "during source capture"} {
		for _, fault := range []string{"membership removed", "actor inactive", "viewer role"} {
			t.Run(phase+"/"+fault, func(t *testing.T) {
				harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "snapshot-authority", TestRouteMode: appserver.TestRouteModeDisabled})
				defer harness.Server.Close()
				actor, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
				incident := scenariotest.CreateIncident(t, harness.Server, actor, map[string]any{"incident_key": "IR-SNAPSHOT-AUTHORITY", "title": "Snapshot authority", "client_txn_id": "authority-incident"})
				ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
				defer cancel()
				barrier, err := harness.Pool.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer barrier.Rollback(t.Context())
				if _, err := barrier.Exec(ctx, `LOCK TABLE timeline_events IN ACCESS EXCLUSIVE MODE`); err != nil {
					t.Fatal(err)
				}
				request := httptestx.NewJSONRequest(t, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/snapshots", map[string]any{"incident_id": incident["incident_id"], "client_txn_id": "authority-snapshot"}).WithContext(ctx)
				httptestx.WithCookies(actor.Session, actor.CSRF)(request)
				httptestx.WithHeader(authn.CSRFHeaderName, actor.CSRF.Value)(request)
				response, err := http.DefaultClient.Do(request)
				if err != nil {
					t.Fatal(err)
				}
				job := httptestx.RequireSuccessEnvelope(t, response, http.StatusAccepted)["data"].(map[string]any)
				id := job["job_id"].(string)
				for {
					var waiting bool
					if err := harness.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))`, int32(barrier.Conn().PgConn().PID())).Scan(&waiting); err != nil {
						t.Fatal(err)
					}
					if waiting {
						break
					}
					select {
					case <-ctx.Done():
						t.Fatal("worker did not enter capture", ctx.Err())
					case <-time.After(10 * time.Millisecond):
					}
				}
				if phase == "before retained input after restore" {
					harness.Server.Close()
					if err := barrier.Rollback(ctx); err != nil {
						t.Fatal(err)
					}
					if _, err := harness.Pool.Exec(ctx, `UPDATE jobs SET handler_next_attempt_at=clock_timestamp()+interval '1 hour' WHERE job_id=$1`, id); err != nil {
						t.Fatal(err)
					}
					harness = runtime.CaptureRestoreServer(t, harness, appsupport.ServerOptions{Prefix: "snapshot-authority-restored", TestRouteMode: appserver.TestRouteModeDisabled})
					defer harness.Server.Close()
				}
				// These bounded fixture mutations must complete while late capture is
				// blocked: authority locks cannot span source materialization.
				tx, err := harness.Pool.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer tx.Rollback(t.Context())
				switch fault {
				case "membership removed":
					_, err = tx.Exec(ctx, `DELETE FROM incident_memberships WHERE (incident_id,user_id) IN (SELECT incident_id,submitted_by_user_id FROM jobs WHERE job_id=$1)`, id)
				case "actor inactive":
					_, err = tx.Exec(ctx, `UPDATE users SET is_active=false WHERE id=(SELECT submitted_by_user_id FROM jobs WHERE job_id=$1)`, id)
				case "viewer role":
					_, err = tx.Exec(ctx, `UPDATE incident_memberships SET role='viewer' WHERE (incident_id,user_id) IN (SELECT incident_id,submitted_by_user_id FROM jobs WHERE job_id=$1)`, id)
				}
				if err != nil {
					t.Fatal(err)
				}
				if phase == "before retained input after restore" {
					var captures int
					if err := tx.QueryRow(ctx, `SELECT count(*) FROM reporting_job_payloads WHERE job_id=$1 AND request_json IS NOT NULL`, id).Scan(&captures); err != nil || captures != 0 {
						t.Fatalf("restored deferred snapshot already captured: count=%d err=%v", captures, err)
					}
					if _, err := tx.Exec(ctx, `UPDATE jobs SET handler_next_attempt_at=NULL WHERE job_id=$1`, id); err != nil {
						t.Fatal(err)
					}
				}
				if err := tx.Commit(ctx); err != nil {
					t.Fatal(err)
				}
				if phase == "during source capture" {
					if err := barrier.Rollback(ctx); err != nil {
						t.Fatal(err)
					}
				}
				for {
					var status, code, message string
					var retryable, detailsAbsent bool
					if err := harness.Pool.QueryRow(ctx, `SELECT status,COALESCE(error_summary_json->>'code',''),COALESCE(error_summary_json->>'message',''),COALESCE((error_summary_json->>'retryable')::boolean,false),error_summary_json->'details' IS NULL FROM jobs WHERE job_id=$1`, id).Scan(&status, &code, &message, &retryable, &detailsAbsent); err != nil {
						t.Fatal(err)
					}
					if status == "failed" || status == "succeeded" || status == "canceled" {
						if status != "failed" || code != "authorization_denied" || message != "Initiating actor is no longer authorized." || retryable || !detailsAbsent {
							t.Fatalf("snapshot authority outcome: status=%s code=%s retryable=%t detailsAbsent=%t", status, code, retryable, detailsAbsent)
						}
						break
					}
					select {
					case <-ctx.Done():
						t.Fatal("snapshot authority outcome did not complete", ctx.Err())
					case <-time.After(10 * time.Millisecond):
					}
				}
				var published int
				if err := harness.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM reporting_snapshots WHERE create_job_id=$1)+(SELECT count(*) FROM extension_job_commit_proofs WHERE job_id=$1)`, id).Scan(&published); err != nil || published != 0 {
					t.Fatalf("unauthorized snapshot published output or proof: count=%d err=%v", published, err)
				}
				if phase == "before retained input after restore" {
					var captured int
					if err := harness.Pool.QueryRow(ctx, `SELECT count(*) FROM reporting_job_payloads WHERE job_id=$1 AND request_json IS NOT NULL`, id).Scan(&captured); err != nil || captured != 0 {
						t.Fatalf("unauthorized restored snapshot captured private input: count=%d err=%v", captured, err)
					}
				}
			})
		}
	}
}
