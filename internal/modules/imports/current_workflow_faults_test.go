package imports_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"net/http"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func currentOutcomeBytes(t testing.TB, db *sql.DB, unit string) string {
	t.Helper()
	var raw string
	if err := db.QueryRowContext(t.Context(), `SELECT COALESCE(jsonb_agg(to_jsonb(o)),'[]'::jsonb)::text FROM import_unit_apply_outcomes o WHERE import_unit_id=$1`, unit).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func installCurrentWriteWitness(t testing.TB, db *sql.DB, family, scenario string) func() {
	t.Helper()
	table := "records"
	if family == "analytical" {
		table = "network_flow_tables"
	}
	// Cancellation blocks a row insert after the owner has staged its parent;
	// other cases witness the first owner write, including failed duplicates.
	if scenario == "precommit_cancel" {
		table = "timeline_events"
		if family == "analytical" {
			table = "network_flow_rows"
		}
	}
	body := "PERFORM nextval('current_owner_write_attempts');"
	var blocker *sql.Conn
	release := func() {
		if blocker == nil {
			return
		}
		conn := blocker
		blocker = nil
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_unlock(177,299)`); err != nil {
			t.Error(err)
			_ = conn.Raw(func(any) error { return driver.ErrBadConn })
		}
		if err := conn.Close(); err != nil && err != sql.ErrConnDone {
			t.Error(err)
		}
	}
	t.Cleanup(release)
	if scenario == "precommit_cancel" {
		var err error
		blocker, err = db.Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := blocker.ExecContext(t.Context(), `SELECT pg_advisory_lock(177,299)`); err != nil {
			t.Fatal(err)
		}
		body += " PERFORM pg_advisory_xact_lock(177,299);"
	}
	currentExec(t, db, `CREATE SEQUENCE current_owner_write_attempts; GRANT USAGE,SELECT ON SEQUENCE current_owner_write_attempts TO cartulary_runtime`)
	currentExec(t, db, `CREATE FUNCTION current_owner_write_witness() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN `+body+` RETURN NEW; END $$; CREATE TRIGGER current_owner_write_witness BEFORE INSERT ON `+table+` FOR EACH ROW EXECUTE FUNCTION current_owner_write_witness()`)
	return release
}

func installCurrentCommitFault(t testing.TB, db *sql.DB, scenario string) {
	t.Helper()
	table, condition := "import_unit_apply_outcomes", "true"
	if scenario == "after_commit_fault" {
		table, condition = "jobs", "NEW.status IN ('succeeded','failed','canceled')"
	}
	currentExec(t, db, `CREATE FUNCTION current_commit_fault() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF `+condition+` THEN RAISE EXCEPTION 'injected current workflow boundary'; END IF; RETURN NEW; END $$; CREATE TRIGGER current_commit_fault BEFORE INSERT OR UPDATE ON `+table+` FOR EACH ROW EXECUTE FUNCTION current_commit_fault()`)
}

// recoverCurrentCommitFault observes the one attempt the fault fails, stops the
// server that ran it, removes the fault and starts a successor that retries.
// clock is those servers' clock (useCurrentClock): it stood still while
// the attempt failed, so the retry is scheduled exactly one production retry
// delay after it and cannot fall due on the server that failed. Moving the
// clock to that persisted time makes the retry due when the successor starts.
func recoverCurrentCommitFault(t testing.TB, db *sql.DB, runtime *appsupport.Runtime, first *appsupport.ServerHarness, options appsupport.ServerOptions, clock *httpapi.TestClock, ids currentImportIDs, family, scenario string) *appsupport.ServerHarness {
	t.Helper()
	if got := waitForSQLCount(t, db, settleWait, 1, `SELECT count(*) FROM jobs WHERE job_id::text=$1 AND handler_failure_count=1 AND handler_attempt_id IS NULL AND handler_next_attempt_at IS NOT NULL`, ids.job); got != 1 {
		t.Fatal("worker did not reach interrupted commit boundary")
	}
	wantEffects := 0
	wantUnit := "applying"
	table := "import_unit_apply_outcomes"
	if scenario == "after_commit_fault" {
		wantEffects = 1
		wantUnit = "applied"
		table = "jobs"
	}
	if got := currentEffectCount(t, db, family, ids.incident); got != wantEffects {
		t.Fatalf("interrupted effects %d, want %d", got, wantEffects)
	}
	if scenario == "after_commit_fault" {
		assertCurrentOutcome(t, db, ids, family, 1)
	} else if currentOutcomeBytes(t, db, ids.unit) != "[]" {
		t.Fatal("failed commit retained an outcome")
	}
	// Between attempts the job is still running and its session still applying;
	// only a committed unit has left the applying state.
	if state := currentApplyState(t, db, ids); state != (currentApplyStatuses{session: "applying", unit: wantUnit, job: "running"}) {
		t.Fatalf("apply state between attempts = %+v, want unit %s", state, wantUnit)
	}
	first.Server.Close()
	currentExec(t, db, `DROP TRIGGER current_commit_fault ON `+table+`; DROP FUNCTION current_commit_fault()`)
	makeCurrentRetryDue(t, db, clock, ids.job)
	options.ObjectStore = first.ObjectStore
	return runtime.StartServer(t, options)
}

// resumeCurrentInterrupted observes the running server abandon the attempt a
// dead process left, which consumes one failure, and makes its retry due.
// clock is that server's clock (useCurrentClock): it stands still, so the retry
// cannot fall due before the test has looked. Once the clock is moved, the
// same server claims the job at its next recovery scan.
func resumeCurrentInterrupted(t testing.TB, db *sql.DB, clock *httpapi.TestClock, ids currentImportIDs, family string) {
	t.Helper()
	if got := waitForSQLCount(t, db, settleWait, 1, `SELECT count(*) FROM jobs WHERE job_id::text=$1 AND handler_failure_count=1 AND handler_attempt_id IS NULL AND handler_next_attempt_at IS NOT NULL`, ids.job); got != 1 {
		t.Fatal("server did not abandon the interrupted attempt")
	}
	// The dead attempt wrote nothing, and abandoning it changes no apply state.
	if currentEffectCount(t, db, family, ids.incident) != 0 || currentOutcomeBytes(t, db, ids.unit) != "[]" {
		t.Fatal("abandoned attempt left an owner effect or a unit outcome")
	}
	if state := currentApplyState(t, db, ids); state != (currentApplyStatuses{session: "applying", unit: "applying", job: "running"}) {
		t.Fatalf("apply state after the abandoned attempt = %+v", state)
	}
	makeCurrentRetryDue(t, db, clock, ids.job)
}

// makeCurrentRetryDue requires that the job has consumed exactly one failure
// and that its retry is scheduled exactly one production retry delay after
// clock, then moves clock to that persisted time.
func makeCurrentRetryDue(t testing.TB, db *sql.DB, clock *httpapi.TestClock, job string) {
	t.Helper()
	var failures int
	var nextAttempt time.Time
	if err := db.QueryRowContext(t.Context(), `SELECT handler_failure_count, handler_next_attempt_at FROM jobs WHERE job_id::text=$1`, job).Scan(&failures, &nextAttempt); err != nil {
		t.Fatal(err)
	}
	if want := clock.Now().Add(jobs.ProductionRuntimePolicy().RetryDelays[0]); failures != 1 || !nextAttempt.Equal(want) {
		t.Fatalf("job has %d failures and next attempt %s, want 1 and %s", failures, nextAttempt.UTC().Format(time.RFC3339Nano), want.Format(time.RFC3339Nano))
	}
	clock.SetFixed(nextAttempt)
}

func cancelCurrentBlockedUnit(t testing.TB, db *sql.DB, first *appsupport.ServerHarness, ids currentImportIDs, login authcookietest.AuthCookies) {
	t.Helper()
	if got := waitForSQLCount(t, db, settleWait, 1, `SELECT count(*) FROM pg_locks WHERE locktype='advisory' AND classid=177 AND objid=299 AND NOT granted AND `+currentDatabaseLocks); got != 1 {
		t.Fatal("current worker did not reach uncommitted owner write")
	}
	// A fresh login takes the actor's exclusive row lock, which conflicts with
	// the staged owner's reference. Use the session admitted before the gate.
	ctx, cancel := context.WithTimeout(t.Context(), settleWait)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, first.Server.HTTP.URL+"/api/v1/jobs/"+ids.job+"/cancel", bytes.NewBufferString(`{"client_txn_id":"txn-current-cancel"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(authn.CSRFHeaderName, login.CSRF.Value)
	request.AddCookie(login.Session)
	request.AddCookie(login.CSRF)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Log(databaseLockGraph(db))
		t.Fatalf("cancellation could not interrupt the blocked current unit: %v", err)
	}
	httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)
}

func assertCurrentWriteAttempts(t testing.TB, db *sql.DB, scenario string, wantEffects int) {
	t.Helper()
	want := wantEffects
	switch scenario {
	case "before_commit_fault":
		want = 2
	case "precommit_cancel":
		want = 1
	}
	var got int
	if err := db.QueryRowContext(t.Context(), `SELECT CASE WHEN is_called THEN last_value ELSE 0 END FROM current_owner_write_attempts`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("owner write attempts %d, want %d for %s", got, want, scenario)
	}
}
