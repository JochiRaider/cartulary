package revisions_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
)

// rollbackLockBoundaryRunner runs a concurrent commit just before a rollback
// takes its first fail-fast record lock, after the pre-lock plan was made.
type rollbackLockBoundaryRunner struct {
	dbport.DB
	beforeFirstLock func()
	fired           int
	committed       int
}

type rollbackLockBoundaryTx struct {
	pgx.Tx
	owner *rollbackLockBoundaryRunner
}

func (r *rollbackLockBoundaryRunner) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	tx, err := r.DB.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	return &rollbackLockBoundaryTx{Tx: tx, owner: r}, nil
}

func (tx *rollbackLockBoundaryTx) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if tx.owner.fired == 0 && strings.Contains(sql, "FOR UPDATE NOWAIT") {
		tx.owner.fired++
		tx.owner.beforeFirstLock()
	}
	return tx.Tx.QueryRow(ctx, sql, args...)
}

func (tx *rollbackLockBoundaryTx) Commit(ctx context.Context) error {
	tx.owner.committed++
	return tx.Tx.Commit(ctx)
}

func TestRollbackTransactionalFailureInjection_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "revisions-rollback-failure-injection", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	// A trigger rejects any write to an unrelated row. This proves bounded
	// maintenance without relying on machine speed or a timing tolerance.
	for _, kind := range []string{"history_entry", "change_set", "row_restore"} {
		t.Run("unrelated projection is untouched/"+kind, func(t *testing.T) {
			incidentID, recordID := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-SCOPED-"+kind)
			changeSetID := uuid.New()
			seedRollbackHostPatch(t, harness.DB, incidentID, recordID, actorID, changeSetID, time.Date(2026, 8, 3, 16, 0, 0, 0, time.UTC), "scoped before", "scoped after")
			baseVersion := 2
			wantName := "scoped before"
			if kind == "row_restore" {
				WorkbookPatch(t, harness, login, recordID, map[string]any{
					"view_schema_id": "cartulary.view.hosts.v1", "base_row_version": 2, "client_txn_id": "prepare-row-restore",
					"changes": []map[string]any{{"field_key": "host.display_name", "value": "scoped latest"}},
				})
				baseVersion = 3
				wantName = "scoped after"
			}
			unrelatedID := uuid.New()
			entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, unrelatedID, "Unrelated", "unrelated", "", "")
			seedHostProjection(t, harness.DB, incidentID, unrelatedID)
			mustExec(t, harness.DB, fmt.Sprintf(`
CREATE FUNCTION reject_unrelated_projection() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF COALESCE(NEW.record_id, OLD.record_id) = '%s'::uuid THEN
  RAISE EXCEPTION 'unrelated projection was written';
 END IF;
 RETURN COALESCE(NEW, OLD);
END $$;
CREATE TRIGGER reject_unrelated_projection_trigger BEFORE INSERT OR UPDATE OR DELETE
 ON host_grid_projection FOR EACH ROW EXECUTE FUNCTION reject_unrelated_projection();`, unrelatedID))
			t.Cleanup(func() {
				mustExec(t, harness.DB, "DROP TRIGGER reject_unrelated_projection_trigger ON host_grid_projection; DROP FUNCTION reject_unrelated_projection()")
			})
			// An unrelated envelope remains locked throughout the mutation too.
			lock, err := harness.DB.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Rollback()
			if _, err := lock.ExecContext(context.Background(), "SELECT record_id FROM records WHERE record_id=$1 FOR UPDATE", unrelatedID); err != nil {
				t.Fatal(err)
			}
			target := map[string]any{"kind": kind}
			switch kind {
			case "history_entry":
				target["history_entry_ref"] = historyEntryRefForTarget(t, harness, login, recordID, "host", recordID.String())
			case "change_set":
				target["change_set_id"] = changeSetID.String()
			case "row_restore":
				target["restore_to_revision_no"] = 2
			}
			response := rollbackRecord(t, harness, login, recordID, map[string]any{"base_row_version": baseVersion, "client_txn_id": "scoped-" + kind, "target": target})
			httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)
			if got := hostProjectionDisplayName(t, harness.DB, recordID); got != wantName {
				t.Fatalf("restored projection = %q", got)
			}
		})
	}
	stages := []struct {
		name   string
		table  string
		events string
	}{
		{name: "projection", table: "host_grid_projection", events: "DELETE OR INSERT OR UPDATE"},
		{name: "mutation_history", table: "change_set_mutations", events: "INSERT"},
		{name: "revision_history", table: "record_revisions", events: "INSERT"},
		{name: "idempotency_result", table: "route_idempotency", events: "INSERT"},
	}
	for index, stage := range stages {
		t.Run(stage.name, func(t *testing.T) {
			incidentID, recordID := seedRecord(t, harness.DB, harness.Server, login, actorID, fmt.Sprintf("IR-ROLLBACK-FAILURE-%d", index))
			setMembershipRole(t, harness.DB, incidentID, actorID, "reviewer")
			changeSetID := uuid.New()
			seedRollbackHostPatch(t, harness.DB, incidentID, recordID, actorID, changeSetID, time.Date(2026, 8, 3, 17, index, 0, 0, time.UTC), "failure before", "failure after")
			historyEntryRef := historyEntryRefForTarget(t, harness, login, recordID, "host", recordID.String())
			before := StateCounts(t, harness.DB, recordID)

			functionName := "revisions_rollback_fail_" + stage.name
			triggerName := functionName + "_trigger"
			mustExec(t, harness.DB, fmt.Sprintf(`
CREATE FUNCTION %s() RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    RAISE EXCEPTION 'injected rollback failure at %s';
END
$$
`, functionName, stage.name))
			mustExec(t, harness.DB, fmt.Sprintf(`
CREATE TRIGGER %s
BEFORE %s ON %s
FOR EACH ROW EXECUTE FUNCTION %s()
`, triggerName, stage.events, stage.table, functionName))
			t.Cleanup(func() {
				mustExec(t, harness.DB, fmt.Sprintf("DROP TRIGGER IF EXISTS %s ON %s", triggerName, stage.table))
				mustExec(t, harness.DB, fmt.Sprintf("DROP FUNCTION IF EXISTS %s()", functionName))
			})

			clientTxnID := "txn-rollback-failure-" + stage.name
			response := rollbackRecord(t, harness, login, recordID, map[string]any{
				"base_row_version": 2,
				"client_txn_id":    clientTxnID,
				"target":           map[string]any{"kind": "history_entry", "history_entry_ref": historyEntryRef},
			})
			if response.StatusCode != http.StatusInternalServerError {
				t.Fatalf("injected %s status = %d, want %d", stage.name, response.StatusCode, http.StatusInternalServerError)
			}
			_ = response.Body.Close()

			after := StateCounts(t, harness.DB, recordID)
			if after != before {
				t.Fatalf("%s failure left partial state: before=%+v after=%+v", stage.name, before, after)
			}
			if got := hostDisplayName(t, harness.DB, recordID); got != "failure after" {
				t.Fatalf("%s failure changed source row to %q", stage.name, got)
			}
			if got := hostProjectionDisplayName(t, harness.DB, recordID); got != "failure after" {
				t.Fatalf("%s failure changed projection row to %q", stage.name, got)
			}
			if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE source = 'rollback' AND client_txn_id = $1`, clientTxnID); got != 0 {
				t.Fatalf("%s failure retained %d rollback change sets", stage.name, got)
			}
		})
	}
	// A provider failure that is neither a SQL error nor a rollback
	// precondition is a server failure (AC-614), never a missing target. An
	// imported-attribution sidecar whose source actors are absent makes actor
	// resolution fail while the link target is described.
	t.Run("provider_failure", func(t *testing.T) {
		incidentID, _ := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-ROLLBACK-PROVIDER-FAILURE")
		changeSetID := uuid.New()
		src, dst, linkID := seedRollbackRecordLinkCreate(t, harness.DB, incidentID, actorID, changeSetID)
		historyEntryRef := historyEntryRefForTarget(t, harness, login, src, "record_link", linkID.String())
		before := []MutationState{StateCounts(t, harness.DB, src), StateCounts(t, harness.DB, dst)}
		mustExec(t, harness.DB, `
INSERT INTO incident_bundle_imported_attributions (
    incident_id, source_table, source_row_id, source_column, source_actor_id, local_user_id
)
VALUES ($1, 'change_sets', $2, 'actor_user_id', 'unavailable-source-actor', $3)
`, incidentID, changeSetID.String(), actorID)

		clientTxnID := "txn-rollback-failure-provider"
		httptestx.RequireErrorEnvelope(t, rollbackRecord(t, harness, login, src, map[string]any{
			"base_row_version": 1,
			"client_txn_id":    clientTxnID,
			"target":           map[string]any{"kind": "history_entry", "history_entry_ref": historyEntryRef},
		}), http.StatusInternalServerError, "internal_error")

		for index, recordID := range []uuid.UUID{src, dst} {
			if after := StateCounts(t, harness.DB, recordID); after != before[index] {
				t.Fatalf("provider failure left partial state on %s: before=%+v after=%+v", recordID, before[index], after)
			}
		}
		if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NULL`, linkID); got != 1 {
			t.Fatalf("provider failure changed the link: %d active rows", got)
		}
		if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE source = 'rollback' AND client_txn_id = $1`, clientTxnID); got != 0 {
			t.Fatalf("provider failure retained %d rollback change sets", got)
		}
	})
	// Identifier claims are prepared before the record locks, from a plan made
	// without them. Here that plan fails on a stale link, a concurrent commit
	// restores the link before the first lock, and the locked plan then needs a
	// Host claim restore that was never prepared. The rollback must fail as
	// stale rather than commit without it.
	t.Run("claims_prepared_before_locks_match_the_locked_plan", func(t *testing.T) {
		ctx := context.Background()
		incidentID, _ := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-ROLLBACK-CLAIM-RACE")
		changeSetID := uuid.New()
		src, dst, linkID := seedRollbackRecordLinkCreate(t, harness.DB, incidentID, actorID, changeSetID)
		seedRollbackHostPatchEntry(t, harness.DB, incidentID, actorID, changeSetID, src, 2, time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC), "claim race before", "claim race after")
		mustExec(t, harness.DB, `UPDATE record_links SET deleted_at = $2, deleted_by_user_id = $3 WHERE record_link_id = $1`, linkID, time.Date(2026, 5, 10, 12, 5, 0, 0, time.UTC), actorID)
		before := []MutationState{StateCounts(t, harness.DB, src), StateCounts(t, harness.DB, dst)}

		composition := revisionsupport.MustComposition(t)
		projections, err := projectionassembly.Build(harness.Pool)
		if err != nil {
			t.Fatal(err)
		}
		runner := &rollbackLockBoundaryRunner{DB: harness.Pool, beforeFirstLock: func() {
			mustExec(t, harness.DB, `UPDATE record_links SET deleted_at = NULL, deleted_by_user_id = NULL WHERE record_link_id = $1`, linkID)
		}}
		service, err := composition.Runtime.NewCommandService(harness.Pool, runner, rollbackNoImportedAttribution{}, projections.RevisionRows(), projections.RevisionLiveRecords(), time.Now, composition.RecordChanges)
		if err != nil {
			t.Fatal(err)
		}
		clientTxnID := "txn-rollback-claim-race"
		_, err = service.RollbackRecord(ctx, revisions.RollbackCommand{
			Actor:       revisions.NewActorID(actorID),
			RecordID:    src,
			RequestHash: []byte("rollback-claim-race-hash"),
			Request: revisions.RollbackRequest{
				BaseRowVersion: 2,
				ClientTxnID:    clientTxnID,
				Target:         revisions.RollbackTarget{Kind: "change_set", ChangeSetID: changeSetID.String()},
			},
		})
		var precondition *revisions.RollbackPreconditionError
		if !errors.As(err, &precondition) || precondition.ReasonCode != "stale_target" {
			t.Fatalf("rollback after a changed pre-lock plan = %v, want stale_target", err)
		}
		if runner.fired != 1 || runner.committed != 0 {
			t.Fatalf("lock boundary fired %d times; rollback committed %d times", runner.fired, runner.committed)
		}
		for index, recordID := range []uuid.UUID{src, dst} {
			if after := StateCounts(t, harness.DB, recordID); after != before[index] {
				t.Fatalf("stale claim plan left partial state on %s: before=%+v after=%+v", recordID, before[index], after)
			}
		}
		if got := hostDisplayName(t, harness.DB, src); got != "claim race after" {
			t.Fatalf("stale claim plan changed the Host to %q", got)
		}
		if got := countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE source = 'rollback' AND client_txn_id = $1`, clientTxnID); got != 0 {
			t.Fatalf("stale claim plan retained %d rollback change sets", got)
		}
	})
}
