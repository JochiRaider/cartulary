package reporting_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/jackc/pgx/v5"
)

// Hold an owner write, not the receipt lookup. Both requests must reach the
// database before either can commit, independently of scheduler timing.
func concurrentReportingMutation(t *testing.T, harness *appsupport.ServerHarness, actor authcookietest.AuthCookies, table, method, path string, body map[string]any, status int, identity string) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// The barrier is the test's own lock, taken on the harness's privileged
	// connection: SHARE mode needs UPDATE, DELETE or TRUNCATE, and the runtime
	// holds only INSERT and SELECT on append-only tables.
	barrier, err := harness.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = barrier.Rollback() }()
	if _, err := barrier.ExecContext(ctx, "LOCK TABLE "+pgx.Identifier{table}.Sanitize()+" IN SHARE MODE"); err != nil {
		t.Fatal(err)
	}
	var pid int32
	if err := barrier.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		response *http.Response
		err      error
	}
	results := make(chan outcome, 2)
	for range 2 {
		request := httptestx.NewJSONRequest(t, method, harness.Server.HTTP.URL+path, body).WithContext(ctx)
		httptestx.WithCookies(actor.Session, actor.CSRF)(request)
		httptestx.WithHeader(authn.CSRFHeaderName, actor.CSRF.Value)(request)
		go func() { response, err := http.DefaultClient.Do(request); results <- outcome{response, err} }()
	}
	for {
		var waiting int
		err := harness.Pool.QueryRow(ctx, `WITH RECURSIVE blocked(pid) AS (
SELECT pid FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid))
UNION SELECT a.pid FROM pg_stat_activity a JOIN blocked b ON b.pid=ANY(pg_blocking_pids(a.pid))
) SELECT count(DISTINCT pid) FROM blocked`, pid).Scan(&waiting)
		if err != nil {
			t.Fatal("observe concurrent admission", err)
		}
		if waiting >= 2 {
			break
		}
		select {
		case early := <-results:
			if early.response != nil {
				_ = early.response.Body.Close()
			}
			t.Fatal("request settled before reaching the held owner mutation", early.err)
		case <-ctx.Done():
			t.Fatal("concurrent requests did not reach the owner mutation", ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := barrier.Commit(); err != nil {
		t.Fatal(err)
	}
	var first map[string]any
	for range 2 {
		select {
		case result := <-results:
			if result.err != nil {
				t.Fatal(result.err)
			}
			data := httptestx.RequireSuccessEnvelope(t, result.response, status)["data"].(map[string]any)
			if first == nil {
				first = data
				continue
			}
			if identity == "" {
				if !reflect.DeepEqual(first, data) {
					t.Fatal("concurrent exact replay changed the committed response")
				}
			} else if first[identity] == nil || first[identity] != data[identity] {
				t.Fatal("concurrent admission allocated distinct identities")
			}
		case <-ctx.Done():
			t.Fatal("concurrent admission did not settle", ctx.Err())
		}
	}
	return first
}

func assertConcurrentReportingAdmissions(t *testing.T, harness *appsupport.ServerHarness, actor authcookietest.AuthCookies, incidentID string) {
	t.Helper()
	snapshotJob := concurrentReportingMutation(t, harness, actor, "reporting_job_payloads", http.MethodPost, "/api/v1/snapshots", map[string]any{"incident_id": incidentID, "client_txn_id": "concurrent-snapshot"}, http.StatusAccepted, "job_id")
	snapshotID := requireSucceededJobResourceID(t, harness, actor, snapshotJob, "snapshot")
	releaseJob := concurrentReportingMutation(t, harness, actor, "reporting_job_payloads", http.MethodPost, "/api/v1/releases", map[string]any{"client_txn_id": "concurrent-release", "snapshot_id": snapshotID, "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion, "output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeInternalReview}, http.StatusAccepted, "job_id")
	releaseID := requireSucceededJobResourceID(t, harness, actor, releaseJob, "release")
	concurrentReportingMutation(t, harness, actor, "reporting_releases", http.MethodPost, "/api/v1/releases/"+releaseID+"/invalidate", map[string]any{"client_txn_id": "concurrent-invalidate", "reason": "review complete"}, http.StatusOK, "")
}
