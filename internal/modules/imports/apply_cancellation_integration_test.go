package imports_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/imports"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/networkflow"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func TestCancellationInterruptsUncommittedImportUnit_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "imports-uncommitted-cancellation", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-uncommitted-cancel-incident",
		"incident_key":  "IR-UNCOMMITTED-CANCEL", "title": "Uncommitted import cancellation",
	})
	incidentID := incident["incident_id"].(string)
	sessionID, unitID := prepareReadyTimelineImport(t, harness, login, incidentID, "uncommitted-cancel")
	ctx, cancel := context.WithTimeout(context.Background(), settleWait)
	defer cancel()
	blocker, err := harness.DB.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer closeImportAdvisoryGate(t, blocker)
	var pid, namespace, key int32
	if err := blocker.QueryRowContext(ctx, "SELECT pg_backend_pid(), hashtext($1), hashtext($2)", "imports-cancel-test", t.Name()).Scan(&pid, &namespace, &key); err != nil {
		t.Fatal(err)
	}
	if _, err := blocker.ExecContext(ctx, "SELECT pg_advisory_lock($1, $2)", namespace, key); err != nil {
		t.Fatal(err)
	}
	// Stop actual owner SQL before its first effect. Cancellation must complete
	// and interrupt this query without the test releasing the blocker.
	fixtureSQL := fmt.Sprintf(`
CREATE FUNCTION public.block_uncommitted_import_row() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(%d, %d);
    RETURN NEW;
END;
$$;
CREATE TRIGGER block_uncommitted_import_row BEFORE INSERT ON timeline_events
FOR EACH ROW EXECUTE FUNCTION public.block_uncommitted_import_row();
`, namespace, key)
	if _, err := harness.DB.ExecContext(ctx, fixtureSQL); err != nil {
		t.Fatal(err)
	}
	response := doImportJSON(t, harness.Server.HTTP.URL, login, http.MethodPost,
		"/api/v1/import-sessions/"+sessionID+"/apply", map[string]any{"client_txn_id": "txn-uncommitted-cancel-apply"})
	job := httptestx.RequireSuccessEnvelope(t, response, http.StatusAccepted)["data"].(map[string]any)
	jobID := job["job_id"].(string)
	waiting := false
	deadline := time.Now().Add(settleWait)
	for time.Now().Before(deadline) {
		if err := harness.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname=current_database() AND $1::integer=ANY(pg_blocking_pids(pid)))`, pid).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !waiting {
		t.Fatal("import owner did not reach the controlled uncommitted boundary")
	}
	// The test holds the blocker until it ends, so a cancellation that waited
	// behind the owner's uncommitted insert would wait on the blocker too. The
	// request needs no bound of its own: the test's context ends a blocked one.
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/jobs/"+jobID+"/cancel", bytes.NewBufferString(`{"client_txn_id":"txn-uncommitted-cancel"}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(authn.CSRFHeaderName, login.CSRF.Value)
	request.AddCookie(login.Session)
	request.AddCookie(login.CSRF)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("cancellation was blocked by uncommitted owner work: %v", err)
	}
	canceled := httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"].(map[string]any)
	if canceled["status"] != "cancel_requested" {
		t.Fatalf("cancellation status = %v", canceled["status"])
	}
	terminal := waitImportJobTerminal(t, harness.Server.HTTP.URL, login, jobID)
	if terminal["status"] != "canceled" {
		t.Fatalf("terminal status = %v", terminal["status"])
	}
	if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM timeline_events WHERE incident_id::text=$1`, incidentID); got != 0 {
		t.Fatalf("canceled owner rows = %d", got)
	}
	if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM import_apply_journal WHERE import_unit_id::text=$1`, unitID); got != 0 {
		t.Fatalf("canceled journal rows = %d", got)
	}
	if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM import_unit_apply_outcomes WHERE import_unit_id::text=$1 AND outcome_status='canceled'`, unitID); got != 1 {
		t.Fatalf("durable canceled outcomes = %d", got)
	}
}

// unitCommitHoldComposition holds a view-schema unit transaction's COMMIT
// until the attempt context that began the transaction ends, as when the job
// runner stops or loses the execution while the commit is issued.
type unitCommitHoldComposition struct {
	entered chan struct{}
	once    *sync.Once
}

func (c unitCommitHoldComposition) WrapDatabase(db dbport.DB) dbport.DB {
	return unitCommitHoldDB{DB: db, composition: c}
}
func (unitCommitHoldComposition) ConfigureNetworkFlow(deps networkflow.ModuleDependencies) networkflow.ModuleDependencies {
	return deps
}
func (unitCommitHoldComposition) WrapImportFacade(f imports.ExtensionImportFacade) imports.ExtensionImportFacade {
	return f
}

type unitCommitHoldDB struct {
	dbport.DB
	composition unitCommitHoldComposition
}

func (d unitCommitHoldDB) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	tx, err := d.DB.BeginTx(ctx, options)
	if err != nil {
		return tx, err
	}
	return &unitCommitHoldTx{Tx: tx, begun: ctx, composition: d.composition}, nil
}

type unitCommitHoldTx struct {
	pgx.Tx
	begun       context.Context
	composition unitCommitHoldComposition
	unitOutcome bool
}

func (t *unitCommitHoldTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	if strings.Contains(sql, "INSERT INTO import_unit_apply_outcomes") {
		t.unitOutcome = true
	}
	return t.Tx.Exec(ctx, sql, arguments...)
}

func (t *unitCommitHoldTx) Commit(ctx context.Context) error {
	if t.unitOutcome {
		t.composition.once.Do(func() { close(t.composition.entered) })
		<-t.begun.Done()
	}
	return t.Tx.Commit(ctx)
}

// The job runner stops while the unit transaction's COMMIT is issued: it
// cancels the attempt and conditionally releases the execution. The unit
// transaction's Jobs-locked validation already decided that race, so the
// issued commit is awaited and its applied outcome is retained (REQ-01-620c).
func assertIssuedUnitCommitSurvivesAttemptCancellation(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	database := runtime.PrepareIsolatedDatabase(t, "imports-issued-unit-commit")
	durableObjects, err := objectstore.NewFilesystemStore(t.TempDir())
	if err != nil {
		t.Fatalf("create durable import object store: %v", err)
	}
	hold := unitCommitHoldComposition{entered: make(chan struct{}), once: &sync.Once{}}
	h := runtime.StartServer(t, appsupport.ServerOptions{
		Prefix: "imports-issued-unit-commit", Database: database, ObjectStore: durableObjects, TestRouteMode: appserver.TestRouteModeDisabled,
		ConfigureRuntime: func(options *server.Options) { options.NetworkFlowComposition = hold },
	})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, h.Server, login, map[string]any{
		"client_txn_id": "txn-imports-issued-commit-incident", "incident_key": "IR-IMPORT-ISSUED-COMMIT", "title": "Issued unit commit",
	})
	sessionID, unitID := prepareReadyTimelineImport(t, h, login, incident["incident_id"].(string), "imports-issued-commit")
	applied := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, h.Server.HTTP.URL, login, http.MethodPost, "/api/v1/import-sessions/"+sessionID+"/apply", map[string]any{"client_txn_id": "txn-imports-issued-commit-apply"}), http.StatusAccepted)["data"].(map[string]any)
	select {
	case <-hold.entered:
	case <-time.After(30 * time.Second):
		t.Fatalf("apply job %v never issued its unit commit", applied["job_id"])
	}
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		h.Server.Close()
	}()
	select {
	case <-closed:
	case <-time.After(60 * time.Second):
		t.Fatal("server did not stop after the unit commit was released")
	}
	if got := dbassert.CountSQL(t, h.DB, `
SELECT count(*)
  FROM import_unit_apply_outcomes o
  JOIN import_units u USING (import_session_id, import_unit_id)
 WHERE o.import_session_id::text = $1 AND o.import_unit_id::text = $2
   AND o.outcome_status = 'applied' AND u.unit_status = 'applied'`, sessionID, unitID); got != 1 {
		t.Fatalf("issued unit commit lost to attempt cancellation: applied outcomes = %d", got)
	}
}
