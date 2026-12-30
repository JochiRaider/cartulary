package revisions_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	assessmenttest "github.com/JochiRaider/cartulary/internal/modules/assessments/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/receipttest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	projectiontest "github.com/JochiRaider/cartulary/internal/modules/projections/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/asserttest"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/incidentwstest"
	collabtestprotocol "github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/protocoltest"
	"github.com/JochiRaider/cartulary/internal/testutil/configtest"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtures"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	workbookscenariotest "github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

func TestHistoryProjectionDependencies_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "revisions-dependent-projection-refresh", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentID, _ := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-DEPENDENT-PROJECTIONS")
	timelineID, evidenceID, _, _ := createAttachedEvidencePatchTarget(t, harness, login, incidentID, "projection-scope")
	version := countRows(t, harness.DB, `SELECT row_version FROM records WHERE record_id=$1`, evidenceID)
	patch := WorkbookPatch(t, harness, login, evidenceID, map[string]any{
		"view_schema_id": "cartulary.view.evidence.v1", "base_row_version": version, "client_txn_id": "dependent-title",
		"changes": []map[string]any{{"field_key": "evidence.title", "value": "Renamed evidence"}},
	})
	version++
	// A dependent envelope is protected before evaluating a stale version.
	lock, err := harness.DB.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lock.ExecContext(context.Background(), `SELECT record_id FROM records WHERE record_id=$1 FOR UPDATE`, timelineID); err != nil {
		t.Fatal(err)
	}
	target := map[string]any{"kind": "change_set", "change_set_id": patch["change_set_id"]}
	locked := rollbackRecord(t, harness, login, evidenceID, map[string]any{"base_row_version": version - 1, "client_txn_id": "dependent-locked", "target": target})
	httptestx.RequireErrorEnvelope(t, locked, http.StatusConflict, "record_locked")
	if err := lock.Rollback(); err != nil {
		t.Fatal(err)
	}
	// REQ-01-081/351: each history operation also publishes the refreshed
	// dependent live, naming exactly the served fields that changed. The
	// fixture's Evidence has no available upload, so evidence_count and
	// has_evidence stay unchanged; only the attached chips change.
	requireDependentInvalidate := func(response *http.Response, want ...string) string {
		t.Helper()
		data := httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"].(map[string]any)
		changeSetID, _ := data["change_set_id"].(string) // delete and restore
		if rollback, ok := data["rollback_change_set_id"].(string); ok {
			changeSetID = rollback
		}
		selector := collaborationsupport.IntentSelector{EventFamily: "record_changed", SourceChangeSetID: changeSetID, SourceRecordID: timelineID.String()}
		collaborationsupport.RequireIntentCount(t, harness.DB, selector, 1)
		var payload struct {
			ChangedFieldKeys []string `json:"changed_field_keys"`
			AffectedViews    []struct {
				ViewSchemaID string `json:"view_schema_id"`
				ChangeKind   string `json:"change_kind"`
			} `json:"affected_views"`
		}
		if err := json.Unmarshal(collaborationsupport.LoadLatestIntent(t, harness.DB, selector).CanonicalPayload, &payload); err != nil {
			t.Fatalf("decode dependent record_changed: %v", err)
		}
		if len(payload.AffectedViews) != 1 || payload.AffectedViews[0].ViewSchemaID != "cartulary.view.timeline.v2" || payload.AffectedViews[0].ChangeKind != "invalidate" {
			t.Fatalf("dependent affected views = %#v, want one Timeline invalidate", payload.AffectedViews)
		}
		if !slices.Equal(payload.ChangedFieldKeys, want) {
			t.Fatalf("dependent changed fields = %v, want %v", payload.ChangedFieldKeys, want)
		}
		return changeSetID
	}
	// Core 04 AC-181/AC-182: a tombstone transition publishes its own
	// record_changed with changed_field_keys present and empty, and changes no
	// writable value, so it stores no Revisions-private conflict facts.
	requirePrimaryTombstoneEffect := func(changeSetID, changeKind string) {
		t.Helper()
		selector := collaborationsupport.IntentSelector{EventFamily: "record_changed", SourceChangeSetID: changeSetID, SourceRecordID: evidenceID.String()}
		collaborationsupport.RequireIntentCount(t, harness.DB, selector, 1)
		var payload struct {
			ChangedFieldKeys []string `json:"changed_field_keys"`
			AffectedViews    []struct {
				ViewSchemaID string `json:"view_schema_id"`
				ChangeKind   string `json:"change_kind"`
			} `json:"affected_views"`
		}
		if err := json.Unmarshal(collaborationsupport.LoadLatestIntent(t, harness.DB, selector).CanonicalPayload, &payload); err != nil {
			t.Fatalf("decode %s record_changed: %v", changeKind, err)
		}
		if len(payload.AffectedViews) != 1 || payload.AffectedViews[0].ViewSchemaID != "cartulary.view.evidence.v1" || payload.AffectedViews[0].ChangeKind != changeKind {
			t.Errorf("%s affected views = %#v, want one Evidence %s", changeKind, payload.AffectedViews, changeKind)
		}
		if payload.ChangedFieldKeys == nil || len(payload.ChangedFieldKeys) != 0 {
			t.Errorf("%s changed_field_keys = %#v, want present and empty", changeKind, payload.ChangedFieldKeys)
		}
		if facts := countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revision_conflict_facts f JOIN record_revisions r ON r.revision_id = f.revision_id WHERE r.change_set_id::text = $1 AND r.record_id = $2`, changeSetID, evidenceID); facts != 0 {
			t.Errorf("%s stored %d private conflict facts, want none", changeKind, facts)
		}
	}
	response := rollbackRecord(t, harness, login, evidenceID, map[string]any{"base_row_version": version, "client_txn_id": "dependent-rollback", "target": target})
	requireDependentInvalidate(response, "timeline.attached_evidence_ids")
	version++
	if got := stringScalar(t, harness.DB, `SELECT attached_evidence_refs->0->>'display_text' FROM timeline_grid_projection WHERE record_id=$1`, timelineID); got != "Evidence projection-scope" {
		t.Fatalf("dependent title after rollback = %q", got)
	}
	deleteChangeSet := requireDependentInvalidate(deleteRecord(t, harness, login, evidenceID, map[string]any{"base_row_version": version, "client_txn_id": "dependent-delete"}), "timeline.attached_evidence_ids")
	requirePrimaryTombstoneEffect(deleteChangeSet, "remove")
	version++
	if got := countRows(t, harness.DB, `SELECT jsonb_array_length(attached_evidence_refs) FROM timeline_grid_projection WHERE record_id=$1`, timelineID); got != 0 {
		t.Fatalf("deleted evidence remains in dependent projection: %d", got)
	}
	// Discovery must use the retained relation, even with a deleted endpoint.
	restoreChangeSet := requireDependentInvalidate(restoreRecord(t, harness, login, evidenceID, map[string]any{"base_row_version": version, "client_txn_id": "dependent-restore"}), "timeline.attached_evidence_ids")
	requirePrimaryTombstoneEffect(restoreChangeSet, "invalidate")
	if got := stringScalar(t, harness.DB, `SELECT attached_evidence_refs->0->>'display_text' FROM timeline_grid_projection WHERE record_id=$1`, timelineID); got != "Evidence projection-scope" {
		t.Fatalf("dependent title after restore = %q", got)
	}
}

func TestDeleteRestoreRollbackAtomicConsequences_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "history_revision-i-7-01-delete-restore", TestRouteMode: appserver.TestRouteModeDisabled})
	// Keep mutations after database-created rows and within the session idle window.
	var clockBase time.Time
	if err := harness.DB.QueryRow(`SELECT clock_timestamp() + interval '5 minutes'`).Scan(&clockBase); err != nil {
		t.Fatal(err)
	}
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentID, recordID := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-P7-I701")

	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", recordID)

	indicatorID := seedIndicatorRecord(t, harness.DB, incidentID, actorID)
	// Pin the clock before connecting so the socket's last-inbound time is
	// clockBase. Later steps stay within the 45 s heartbeat timeout of it:
	// the session compares the pinned clock, not elapsed real time.
	appserver.SetClockFixed(t, harness.Server, clockBase)
	socket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), "cartulary.view.hosts.v1", login.Session.Value)
	defer socket.Close(1000, "test_complete")

	deletePayload := httptestx.RequireSuccessEnvelope(t, deleteRecord(t, harness, login, recordID, map[string]any{"base_row_version": 1, "client_txn_id": "txn-i-7-01-delete-host"}), http.StatusOK)["data"].(map[string]any)
	requireDeleteRestoreRecordChange(t, incidentwstest.RequireRecordChangedEvent(t, socket, recordID, 2), recordID, 2, "remove", "cartulary.view.hosts.v1")
	deleteChangeSetID := deletePayload["change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'records.delete' AND actor_user_id = $2`, deleteChangeSetID, actorID) != 1 {
		t.Fatalf("delete did not create attributed change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND target_kind = 'record' AND target_id = $2 AND operation_kind = 'soft_delete'`, deleteChangeSetID, recordID.String()) != 1 {
		t.Fatalf("delete did not create reversible soft_delete mutation")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND history_record_ids = ARRAY[$2::uuid] AND history_entry_record_ids = ARRAY[$2::uuid]`, deleteChangeSetID, recordID) != 1 {
		t.Fatalf("delete did not persist canonical history association facts")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1 AND record_id = $2 AND row_version = 2`, deleteChangeSetID, recordID) != 1 {
		t.Fatalf("delete did not append row revision")
	}
	if rows := workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), "cartulary.view.hosts.v1", login); len(rows) != 0 {
		t.Fatalf("deleted host remained in ordinary view rows: %#v", rows)
	}
	historyAfterDelete := historyItems(getHistory(t, harness.Server.HTTP.URL, login, recordID, ""))
	if historyAfterDelete[0].(map[string]any)["operation"] != "soft_delete" {
		t.Fatalf("latest history item must be soft_delete, got %#v", historyAfterDelete[0])
	}

	appserver.SetClockFixed(t, harness.Server, clockBase.Add(5*time.Second))
	restorePayload := httptestx.RequireSuccessEnvelope(t, restoreRecord(t, harness, login, recordID, map[string]any{"base_row_version": 2, "client_txn_id": "txn-i-7-01-restore-host"}), http.StatusOK)["data"].(map[string]any)
	requireDeleteRestoreRecordChange(t, incidentwstest.RequireRecordChangedEvent(t, socket, recordID, 3), recordID, 3, "invalidate", "cartulary.view.hosts.v1")
	restoreChangeSetID := restorePayload["change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'records.restore' AND actor_user_id = $2`, restoreChangeSetID, actorID) != 1 {
		t.Fatalf("restore did not create attributed change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND target_kind = 'record' AND target_id = $2 AND operation_kind = 'restore'`, restoreChangeSetID, recordID.String()) != 1 {
		t.Fatalf("restore did not create reversible restore mutation")
	}
	if rows := workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), "cartulary.view.hosts.v1", login); len(rows) != 1 || rows[0]["record_id"] != recordID.String() {
		t.Fatalf("restored host was not returned to ordinary view rows: %#v", rows)
	}
	historyAfterRestore := historyItems(getHistory(t, harness.Server.HTTP.URL, login, recordID, ""))
	if historyAfterRestore[0].(map[string]any)["operation"] != "restore" || historyAfterRestore[1].(map[string]any)["operation"] != "soft_delete" {
		t.Fatalf("delete/restore history was not append-only newest-first: %#v", historyAfterRestore)
	}

	rollbackRecordID := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, rollbackRecordID, "Rollback Host", "rollback-host", "", "")
	rollbackTargetChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000701")
	seedRollbackHostPatch(t, harness.DB, incidentID, rollbackRecordID, actorID, rollbackTargetChangeSet, clockBase.Add(10*time.Second), "rollback before", "rollback after")
	rollbackRef := stringField(t, historyItems(getHistory(t, harness.Server.HTTP.URL, login, rollbackRecordID, ""))[0], "history_entry_ref")
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(15*time.Second))
	beforeHistoryRefRows := countRows(t, harness.DB, `SELECT COUNT(*) FROM record_history_entry_refs WHERE record_id = $1`, rollbackRecordID)
	rollbackPayload := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, rollbackRecordID, map[string]any{
		"base_row_version": 2,
		"client_txn_id":    "txn-i-7-01-rollback-host",
		"target":           map[string]any{"kind": "history_entry", "history_entry_ref": rollbackRef},
	}), http.StatusOK)["data"].(map[string]any)
	requireRollbackRecordChange(t, incidentwstest.RequireRecordChangedEvent(t, socket, rollbackRecordID, 3), rollbackRecordID, 3, "cartulary.view.hosts.v1")
	rollbackChangeSetID := rollbackPayload["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'rollback' AND actor_user_id = $2`, rollbackChangeSetID, actorID) != 1 {
		t.Fatalf("rollback did not create attributed rollback change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND target_kind = 'host' AND target_id = $2 AND operation_kind = 'rollback'`, rollbackChangeSetID, rollbackRecordID.String()) != 1 {
		t.Fatalf("rollback did not append inverse mutation")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1 AND record_id = $2 AND row_version = 3`, rollbackChangeSetID, rollbackRecordID) != 1 {
		t.Fatalf("rollback did not append record revision")
	}
	if got := hostDisplayName(t, harness.DB, rollbackRecordID); got != "rollback before" {
		t.Fatalf("rollback did not update source row, got %q", got)
	}
	if got := hostProjectionDisplayName(t, harness.DB, rollbackRecordID); got != "rollback before" {
		t.Fatalf("rollback did not update projection row, got %q", got)
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_history_entry_refs WHERE record_id = $1`, rollbackRecordID) != beforeHistoryRefRows {
		t.Fatalf("rollback mutated prior history_entry_ref rows")
	}

	linkSrc, linkDst, linkID := seedRollbackRecordLinkCreate(t, harness.DB, incidentID, actorID, mustUUID(t, "77777777-0000-4000-8000-000000000702"))
	linkRollbackRef := historyEntryRefForTarget(t, harness, login, linkSrc, "record_link", linkID.String())
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(20*time.Second))
	linkRollbackPayload := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, linkSrc, map[string]any{
		"base_row_version": 1,
		"client_txn_id":    "txn-i-7-01-rollback-link",
		"target":           map[string]any{"kind": "history_entry", "history_entry_ref": linkRollbackRef},
	}), http.StatusOK)["data"].(map[string]any)
	requireRollbackRecordChangesAnyOrder(t,
		incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{linkSrc: 2, linkDst: 2}),
		map[uuid.UUID]int64{linkSrc: 2, linkDst: 2}, "cartulary.view.hosts.v1")
	requireAffectedRecords(t, linkRollbackPayload, linkSrc, linkDst)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NOT NULL`, linkID) != 1 {
		t.Fatalf("link rollback did not tombstone active link")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND history_record_ids @> ARRAY[$2::uuid, $3::uuid] AND cardinality(history_record_ids) = 2 AND history_entry_record_ids = history_record_ids`, linkRollbackPayload["rollback_change_set_id"], linkSrc, linkDst) != 1 {
		t.Fatalf("link rollback did not persist canonical two-record history facts")
	}
	linkRollbackChangeSetID := linkRollbackPayload["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1`, linkRollbackChangeSetID) != 2 {
		t.Fatalf("link rollback did not append revisions for both affected records")
	}

	wholeLeft, wholeRight := seedRollbackHostPair(t, harness.DB, incidentID, actorID, "Integration Whole Left", "Integration Whole Right")
	wholeChangeSetID := mustUUID(t, "77777777-0000-4000-8000-000000000704")
	seedRollbackTwoHostChangeSet(t, harness.DB, incidentID, actorID, wholeChangeSetID, wholeLeft, wholeRight)
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(25*time.Second))
	wholeRollbackPayload := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, wholeLeft, map[string]any{
		"base_row_version": 2,
		"client_txn_id":    "txn-i-7-01-rollback-whole-change-set",
		"target":           map[string]any{"kind": "change_set", "change_set_id": wholeChangeSetID.String()},
	}), http.StatusOK)["data"].(map[string]any)
	requireRollbackRecordChangesAnyOrder(t,
		incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{wholeLeft: 3, wholeRight: 3}),
		map[uuid.UUID]int64{wholeLeft: 3, wholeRight: 3}, "cartulary.view.hosts.v1")
	requireAffectedRecords(t, wholeRollbackPayload, wholeLeft, wholeRight)
	if got := hostDisplayName(t, harness.DB, wholeLeft); got != "left before" {
		t.Fatalf("whole change-set rollback did not update left source row, got %q", got)
	}
	if got := hostDisplayName(t, harness.DB, wholeRight); got != "right before" {
		t.Fatalf("whole change-set rollback did not update right source row, got %q", got)
	}
	wholeRollbackChangeSetID := wholeRollbackPayload["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'rollback' AND actor_user_id = $2`, wholeRollbackChangeSetID, actorID) != 1 {
		t.Fatalf("whole change-set rollback did not create attributed rollback change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND operation_kind = 'rollback'`, wholeRollbackChangeSetID) != 2 {
		t.Fatalf("whole change-set rollback did not append inverse mutations")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1 AND row_version = 3`, wholeRollbackChangeSetID) != 2 {
		t.Fatalf("whole change-set rollback did not append revisions for all affected records")
	}

	rowRestoreID := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, rowRestoreID, "Integration row restore seed", "integration-row-restore", "", "")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", rowRestoreID)
	rowRestoreTargetChangeSetID := mustUUID(t, "77777777-0000-4000-8000-000000000705")
	seedRollbackHostPatch(t, harness.DB, incidentID, rowRestoreID, actorID, rowRestoreTargetChangeSetID, clockBase.Add(27*time.Second), "integration row before", "integration row snapshot")
	advanceRecordFixtureWithAudit(t, harness.DB, rowRestoreID, 3, nil, &actorID)
	mustExec(t, harness.DB, `UPDATE hosts SET display_name = 'integration row current', row_version = 3, updated_by_user_id = $2 WHERE record_id = $1`, rowRestoreID, actorID)
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", rowRestoreID)
	rowRestoreLinkID := seedRecordLinkForRowRestore(t, harness.DB, incidentID, rowRestoreID, actorID)
	rowRestoreTagID := seedRecordTag(t, harness.DB, incidentID, rowRestoreID, actorID)
	beforeRowRestoreLinks := countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NULL`, rowRestoreLinkID)
	beforeRowRestoreTags := countRows(t, harness.DB, `SELECT COUNT(*) FROM record_tags WHERE record_tag_id = $1 AND deleted_at IS NULL`, rowRestoreTagID)
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(28*time.Second))
	rowRestorePayload := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, rowRestoreID, map[string]any{
		"base_row_version": 3,
		"client_txn_id":    "txn-i-7-01-row-restore",
		"target":           map[string]any{"kind": "row_restore", "restore_to_revision_no": 2},
	}), http.StatusOK)["data"].(map[string]any)
	requireRollbackRecordChange(t, incidentwstest.RequireRecordChangedEvent(t, socket, rowRestoreID, 4), rowRestoreID, 4, "cartulary.view.hosts.v1")
	requireAffectedRecords(t, rowRestorePayload, rowRestoreID)
	if got := hostDisplayName(t, harness.DB, rowRestoreID); got != "integration row snapshot" {
		t.Fatalf("row restore did not update source row, got %q", got)
	}
	if got := hostProjectionDisplayName(t, harness.DB, rowRestoreID); got != "integration row snapshot" {
		t.Fatalf("row restore did not update projection row, got %q", got)
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NULL`, rowRestoreLinkID) != beforeRowRestoreLinks {
		t.Fatalf("row restore mutated active link state")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_tags WHERE record_tag_id = $1 AND deleted_at IS NULL`, rowRestoreTagID) != beforeRowRestoreTags {
		t.Fatalf("row restore mutated active tag state")
	}
	rowRestoreRollbackChangeSetID := rowRestorePayload["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'rollback' AND actor_user_id = $2`, rowRestoreRollbackChangeSetID, actorID) != 1 {
		t.Fatalf("row restore did not create attributed rollback change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND operation_kind = 'row_restore'`, rowRestoreRollbackChangeSetID) != 1 {
		t.Fatalf("row restore did not append row_restore mutation")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1 AND record_id = $2 AND row_version = 4`, rowRestoreRollbackChangeSetID, rowRestoreID) != 1 {
		t.Fatalf("row restore did not append row revision")
	}

	attachedCreateSrc, attachedCreateEvidence, attachedCreateLink := seedRollbackAttachedEvidenceLinkCreate(t, harness.DB, harness.Pool, incidentID, actorID, mustUUID(t, "77777777-0000-4000-8000-000000000706"))
	attachedCreateRef := historyEntryRefForTarget(t, harness, login, attachedCreateSrc, "record_link", attachedCreateLink.String())
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(30*time.Second))
	attachedCreatePayload := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, attachedCreateSrc, map[string]any{
		"base_row_version": 1,
		"client_txn_id":    "txn-i-7-01-rollback-attached-evidence-create",
		"target":           map[string]any{"kind": "history_entry", "history_entry_ref": attachedCreateRef},
	}), http.StatusOK)["data"].(map[string]any)
	requireRollbackRecordChangesByRecord(t, incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{
		attachedCreateSrc: 2, attachedCreateEvidence: 2,
	}), map[uuid.UUID]rollbackRecordChangeExpectation{
		attachedCreateSrc: {
			rowVersion:       2,
			viewSchemaID:     "cartulary.view.timeline.v2",
			changedFieldKeys: []string{"timeline.attached_evidence_ids", "timeline.evidence_count", "timeline.has_evidence"},
		},
		attachedCreateEvidence: {
			rowVersion:       2,
			viewSchemaID:     "cartulary.view.evidence.v1",
			changedFieldKeys: []string{"evidence.linked_record_count"},
		},
	})
	requireAffectedRecordsCanonical(t, attachedCreatePayload, attachedCreateSrc, attachedCreateEvidence)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NOT NULL`, attachedCreateLink) != 1 {
		t.Fatalf("attached-evidence create rollback did not tombstone link")
	}
	if gotCount, gotHasEvidence := timelineProjectionEvidenceState(t, harness.DB, attachedCreateSrc); gotCount != 0 || gotHasEvidence {
		t.Fatalf("attached-evidence create rollback projection got count=%d has_evidence=%v want count=0 has_evidence=false", gotCount, gotHasEvidence)
	}
	attachedCreateRollbackChangeSetID := attachedCreatePayload["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'rollback' AND actor_user_id = $2`, attachedCreateRollbackChangeSetID, actorID) != 1 {
		t.Fatalf("attached-evidence create rollback did not create attributed rollback change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1 AND row_version = 2`, attachedCreateRollbackChangeSetID) != 2 {
		t.Fatalf("attached-evidence create rollback did not append revisions for both records")
	}

	attachedDeleteSrc, attachedDeleteEvidence, attachedDeleteLink := seedRollbackAttachedEvidenceLinkDelete(t, harness.DB, harness.Pool, incidentID, actorID, mustUUID(t, "77777777-0000-4000-8000-000000000707"))
	attachedDeleteRef := historyEntryRefForTarget(t, harness, login, attachedDeleteSrc, "record_link", attachedDeleteLink.String())
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(35*time.Second))
	attachedDeletePayload := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, attachedDeleteSrc, map[string]any{
		"base_row_version": 1,
		"client_txn_id":    "txn-i-7-01-rollback-attached-evidence-delete",
		"target":           map[string]any{"kind": "history_entry", "history_entry_ref": attachedDeleteRef},
	}), http.StatusOK)["data"].(map[string]any)
	requireRollbackRecordChangesByRecord(t, incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{
		attachedDeleteSrc: 2, attachedDeleteEvidence: 2,
	}), map[uuid.UUID]rollbackRecordChangeExpectation{
		attachedDeleteSrc: {
			rowVersion:       2,
			viewSchemaID:     "cartulary.view.timeline.v2",
			changedFieldKeys: []string{"timeline.attached_evidence_ids", "timeline.evidence_count", "timeline.has_evidence"},
		},
		attachedDeleteEvidence: {
			rowVersion:       2,
			viewSchemaID:     "cartulary.view.evidence.v1",
			changedFieldKeys: []string{"evidence.linked_record_count"},
		},
	})
	requireAffectedRecordsCanonical(t, attachedDeletePayload, attachedDeleteSrc, attachedDeleteEvidence)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NULL`, attachedDeleteLink) != 1 {
		t.Fatalf("attached-evidence delete rollback did not restore link")
	}
	if gotCount, gotHasEvidence := timelineProjectionEvidenceState(t, harness.DB, attachedDeleteSrc); gotCount != 1 || !gotHasEvidence {
		t.Fatalf("attached-evidence delete rollback projection got count=%d has_evidence=%v want count=1 has_evidence=true", gotCount, gotHasEvidence)
	}
	attachedDeleteRollbackChangeSetID := attachedDeletePayload["rollback_change_set_id"].(string)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'rollback' AND actor_user_id = $2`, attachedDeleteRollbackChangeSetID, actorID) != 1 {
		t.Fatalf("attached-evidence delete rollback did not create attributed rollback change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_revisions WHERE change_set_id::text = $1 AND row_version = 2`, attachedDeleteRollbackChangeSetID) != 2 {
		t.Fatalf("attached-evidence delete rollback did not append revisions for both records")
	}

	indicatorDelete := httptestx.RequireSuccessEnvelope(t, deleteRecord(t, harness, login, indicatorID, map[string]any{"base_row_version": 1, "client_txn_id": "txn-i-7-01-delete-indicator"}), http.StatusOK)["data"].(map[string]any)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM records WHERE record_id = $1 AND record_type = 'indicator' AND deleted_at IS NOT NULL AND deleted_by_user_id = $2`, indicatorID, actorID) != 1 {
		t.Fatalf("Indicator Records tombstone was not set")
	}
	httptestx.RequireSuccessEnvelope(t, restoreRecord(t, harness, login, indicatorID, map[string]any{"base_row_version": int64(indicatorDelete["row_version"].(float64)), "client_txn_id": "txn-i-7-01-restore-indicator"}), http.StatusOK)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM records WHERE record_id = $1 AND record_type = 'indicator' AND deleted_at IS NULL AND deleted_by_user_id IS NULL`, indicatorID) != 1 {
		t.Fatalf("Indicator Records tombstone was not cleared")
	}
}

func TestHistoryPaginationRecordBinding_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "history_revision-i-7-02-pagination", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentID, recordA := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-P7-I702A")
	incidentB, recordB := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-P7-I702B")
	base := time.Date(2026, 5, 10, 15, 0, 0, 0, time.UTC)
	firstChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000301")
	secondChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000302")
	thirdChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000303")

	seedHistoryChangeSet(t, harness.DB, historySeed{
		IncidentID: incidentID, ActorID: actorID, RecordID: recordA, ChangeSetID: firstChangeSet,
		CreatedAt: base, Source: "workbook.records.patch", SequenceNo: 1,
		TargetKind: "host", Operation: "field_update", RowVersion: 2,
	})
	seedHistoryChangeSet(t, harness.DB, historySeed{
		IncidentID: incidentID, ActorID: actorID, RecordID: recordA, ChangeSetID: secondChangeSet,
		CreatedAt: base.Add(time.Minute), Source: "workbook.records.patch", SequenceNo: 1,
		TargetKind: "host", Operation: "field_update", RowVersion: 3,
	})
	seedHistoryChangeSet(t, harness.DB, historySeed{
		IncidentID: incidentID, ActorID: actorID, RecordID: recordA, ChangeSetID: thirdChangeSet,
		CreatedAt: base.Add(2 * time.Minute), Source: "workbook.records.patch", SequenceNo: 1,
		TargetKind: "host", Operation: "field_update", RowVersion: 4,
	})
	seedHistoryChangeSet(t, harness.DB, historySeed{
		IncidentID: incidentB, ActorID: actorID, RecordID: recordB, ChangeSetID: mustUUID(t, "77777777-0000-4000-8000-000000000304"),
		CreatedAt: base.Add(3 * time.Minute), Source: "workbook.records.patch", SequenceNo: 1,
		TargetKind: "host", Operation: "field_update", RowVersion: 2,
	})

	firstPage := getHistory(t, harness.Server.HTTP.URL, login, recordA, "?limit=1")
	firstItems := historyItems(firstPage)
	if len(firstItems) != 1 || firstItems[0].(map[string]any)["change_set_id"] != thirdChangeSet.String() {
		t.Fatalf("first page did not preserve newest-first order: %#v", firstItems)
	}
	paging := firstPage["meta"].(map[string]any)["paging"].(map[string]any)
	cursor := paging["next_cursor"].(string)
	if paging["limit"] != float64(1) || paging["has_more"] != true || cursor == "" {
		t.Fatalf("unexpected first page cursor metadata: %#v", paging)
	}

	// A live continuation must remain after the retained item, even when a
	// newer committed item shifts every numeric position in the materialization.
	seedHistoryChangeSet(t, harness.DB, historySeed{
		IncidentID: incidentID, ActorID: actorID, RecordID: recordA, ChangeSetID: mustUUID(t, "77777777-0000-4000-8000-000000000305"),
		CreatedAt: base.Add(4 * time.Minute), Source: "workbook.records.patch", SequenceNo: 1,
		TargetKind: "host", Operation: "field_update", RowVersion: 5,
	})
	secondPage := getHistory(t, harness.Server.HTTP.URL, login, recordA, "?cursor_token="+cursor)
	secondItems := historyItems(secondPage)
	if len(secondItems) != 1 || secondItems[0].(map[string]any)["change_set_id"] != secondChangeSet.String() {
		t.Fatalf("second page did not preserve order: %#v", secondItems)
	}

	crossRecord := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordB.String()+"/history?cursor_token="+cursor, nil, httptestx.WithCookies(login.Session))
	errBody := httptestx.RequireErrorEnvelope(t, crossRecord, http.StatusBadRequest, "invalid_pagination_request")
	if errBody["error"].(map[string]any)["details"].(map[string]any)["reason_code"] != "invalid_cursor_token" {
		t.Fatalf("unexpected cross-record cursor reason: %#v", errBody)
	}

	for _, query := range []string{"?page=1", "?offset=1", "?page_size=1", "?block_size=1", "?limit=0"} {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordA.String()+"/history"+query, nil, httptestx.WithCookies(login.Session))
		httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_pagination_request")
	}
	for _, query := range []string{"?limit=-1", "?limit=abc", "?limit=501"} {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordA.String()+"/history"+query, nil, httptestx.WithCookies(login.Session))
		body := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_pagination_request")
		if body["error"].(map[string]any)["details"].(map[string]any)["reason_code"] != "invalid_limit" {
			t.Fatalf("unexpected invalid limit reason for %s: %#v", query, body)
		}
	}
	// Invalid pagination must be rejected before reading malformed retained facts.
	var savedAfter []byte
	if err := harness.DB.QueryRowContext(context.Background(), `SELECT after_value FROM change_set_mutations WHERE change_set_id=$1 AND sequence_no=1`, thirdChangeSet).Scan(&savedAfter); err != nil {
		t.Fatal(err)
	}
	mustExec(t, harness.DB, `UPDATE change_set_mutations SET after_value='{}' WHERE change_set_id=$1`, thirdChangeSet)
	for _, query := range []string{"?cursor_token=invalid", "?limit=0"} {
		response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordA.String()+"/history"+query, nil, httptestx.WithCookies(login.Session))
		httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_pagination_request")
	}
	mustExec(t, harness.DB, `UPDATE change_set_mutations SET after_value=$2 WHERE change_set_id=$1`, thirdChangeSet, savedAfter)
	// Every continuation observes current lifecycle and authority, even with a
	// previously valid cursor. Tombstones and closed incidents retain history.
	envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: recordA, DeletedBy: actorID})
	mustExec(t, harness.DB, `UPDATE incidents SET status = 'closed', closed_at = now() WHERE id = $1`, incidentID)
	closedPage := getHistory(t, harness.Server.HTTP.URL, login, recordA, "?cursor_token="+cursor)
	if closedPage["data"].(map[string]any)["deleted"] != true || len(historyItems(closedPage)) != 1 {
		t.Fatalf("authorized closed tombstone continuation lost history: %#v", closedPage)
	}
	unauthenticated := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordA.String()+"/history?cursor_token="+cursor, nil)
	httptestx.RequireErrorEnvelope(t, unauthenticated, http.StatusUnauthorized, "session_required")
	mustExec(t, harness.DB, `DELETE FROM incident_memberships WHERE incident_id = $1 AND user_id = $2`, incidentID, actorID)
	concealed := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordA.String()+"/history?cursor_token="+cursor, nil, httptestx.WithCookies(login.Session))
	httptestx.RequireErrorEnvelope(t, concealed, http.StatusNotFound, "incident_not_found")

}

func TestMergeChangeSetRollback_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "history_revision-i-7-05-merge-rollback", TestRouteMode: appserver.TestRouteModeDisabled})
	var mergeAt time.Time
	if err := harness.DB.QueryRow(`SELECT clock_timestamp() + interval '5 minutes'`).Scan(&mergeAt); err != nil {
		t.Fatal(err)
	}
	rollbackAt := mergeAt.Add(time.Minute)
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-history_revision-i-7-05-incident",
		"incident_key":  "IR-P7-I705",
		"title":         "History Merge Rollback",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	survivor := uuid.New()
	loser := uuid.New()
	timeline := uuid.New()
	outgoingTarget := uuid.New()
	mentionID := uuid.New()
	linkID := uuid.New()
	outgoingLinkID := uuid.New()
	survivorTag := uuid.New()
	loserTag := uuid.New()
	uniqueLoserTag := uuid.New()
	assessment := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, survivor, "Survivor Host", "survivor-host", "", "")
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, loser, "Loser Host", "loser-host", "loser.example.test", "")
	entitytest.SeedEntityAlias(t, harness.DB, incidentID, actorID, loser, "host", "Loser Alias")
	timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, actorID, timeline)
	timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, actorID, outgoingTarget)
	entitytest.SeedResolvedMention(t, harness.DB, actorID, mentionID, timeline, loser, "timeline.host_refs", "host", "loser-host")
	linktest.SeedRecordLink(t, harness.DB, incidentID, actorID, linkID, timeline, loser, "observed_on_host", "system", nil)
	linktest.SeedRecordLink(t, harness.DB, incidentID, actorID, outgoingLinkID, loser, outgoingTarget, "references_record", "rollback", nil)
	linktest.SeedRecordTag(t, harness.DB, incidentID, actorID, survivorTag, survivor, "duplicate-merge-tag")
	linktest.SeedRecordTag(t, harness.DB, incidentID, actorID, loserTag, loser, "duplicate-merge-tag")
	linktest.SeedRecordTag(t, harness.DB, incidentID, actorID, uniqueLoserTag, loser, "unique-merge-tag")
	mergeFixtureCreatedAt := mergeAt.Add(-time.Minute)
	for _, id := range []uuid.UUID{linkID, outgoingLinkID} {
		linktest.SetLinkClock(t, harness.DB, id, mergeFixtureCreatedAt, mergeFixtureCreatedAt.Add(time.Minute))
	}
	for _, id := range []uuid.UUID{survivorTag, loserTag, uniqueLoserTag} {
		linktest.SetTagClock(t, harness.DB, id, mergeFixtureCreatedAt)
	}
	originalLinks := stringScalar(t, harness.DB, `SELECT jsonb_agg(to_jsonb(l) ORDER BY record_link_id)::text FROM record_links l WHERE record_link_id IN ($1,$2)`, linkID, outgoingLinkID)
	var uniqueTagCreatedAt, uniqueTagUpdatedAt time.Time
	if err := harness.DB.QueryRow(`SELECT created_at, updated_at FROM record_tags WHERE record_tag_id = $1`, uniqueLoserTag).Scan(&uniqueTagCreatedAt, &uniqueTagUpdatedAt); err != nil {
		t.Fatalf("load unique loser tag timestamps: %v", err)
	}
	assessmenttest.SeedAssessment(t, harness.DB, incidentID, actorID, assessment, loser, "host", "suspected")
	originalAssessment := stringScalar(t, harness.DB, `SELECT (to_jsonb(a) - 'updated_at')::text FROM assessments a WHERE record_id = $1`, assessment)
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", survivor)
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", loser)
	appserver.SetClockFixed(t, harness.Server, mergeAt)

	mergeResponse := mergeRecords(t, harness, login, survivor, map[string]any{
		"loser_record_id":           loser.String(),
		"survivor_base_row_version": 1,
		"loser_base_row_version":    1,
		"client_txn_id":             "txn-history_revision-i-7-05-merge-hosts",
		"reason":                    "merge rollback fixture",
	})
	if mergeResponse.StatusCode != http.StatusOK {
		t.Fatalf("merge status=%d body=%#v", mergeResponse.StatusCode, httptestx.ReadJSONBody(t, mergeResponse))
	}
	mergeData := httptestx.RequireSuccessEnvelope(t, mergeResponse, http.StatusOK)["data"].(map[string]any)
	mergeChangeSetID := mergeData["change_set_id"].(string)
	if countRows(t, harness.DB, `
SELECT COUNT(*)
  FROM change_set_mutations
 WHERE change_set_id::text = $1
   AND target_kind IN ('host', 'record_link', 'record_tag', 'entity_mention', 'entity_preserved_identifier', 'entity_alias', 'assessment')
`, mergeChangeSetID) < 8 {
		t.Fatalf("merge did not record complete reversible mutation families")
	}
	mergeHistory := historyItemForChangeSetTarget(t, harness, login, survivor, mustUUID(t, mergeChangeSetID), "host", survivor.String())
	requireHistoryActionContains(t, mergeHistory, "change_set")

	requireHostState(t, harness.DB, survivor, "canonical", nil, 2, "loser.example.test")
	requireHostState(t, harness.DB, loser, "merged", &survivor, 2, "loser.example.test")
	if got := stringScalar(t, harness.DB, `SELECT resolved_record_id::text FROM entity_mentions WHERE entity_mention_id = $1`, mentionID); got != survivor.String() {
		t.Fatalf("merge did not repoint mention to survivor, got %s", got)
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE src_record_id = $1 AND dst_record_id = $2 AND link_type = 'observed_on_host' AND deleted_at IS NULL`, timeline, survivor) != 1 {
		t.Fatalf("merge did not repoint active link to survivor")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE src_record_id = $1 AND dst_record_id = $2 AND link_type = 'references_record' AND deleted_at IS NULL`, survivor, outgoingTarget) != 1 {
		t.Fatalf("merge did not repoint loser-sourced active link to survivor")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND deleted_at IS NULL`, outgoingLinkID) != 0 {
		t.Fatalf("merge did not tombstone original loser-sourced link")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_tags WHERE record_tag_id = $1 AND deleted_at IS NOT NULL`, loserTag) != 1 {
		t.Fatalf("merge did not dedupe loser tag")
	}
	deletedTagTarget := "record_tag:" + loser.String() + ":" + loserTag.String()
	movedTagTarget := "record_tag:" + loser.String() + ":" + uniqueLoserTag.String()
	if countRows(t, harness.DB, `
SELECT COUNT(*)
  FROM change_set_mutations
 WHERE change_set_id::text = $1
   AND target_kind = 'record_tag'
   AND target_id = $2
   AND operation_kind = 'delete'
`, mergeChangeSetID, deletedTagTarget) != 1 {
		t.Fatalf("merge tag delete did not retain the canonical pre-mutation target")
	}
	if countRows(t, harness.DB, `
SELECT COUNT(*)
  FROM change_set_mutations
 WHERE change_set_id::text = $1
   AND target_kind = 'record_tag'
   AND target_id = $2
   AND operation_kind = 'patch'
   AND before_value ->> 'record_id' = $3
   AND after_value ->> 'record_id' = $4
`, mergeChangeSetID, movedTagTarget, loser.String(), survivor.String()) != 1 {
		t.Fatalf("merge tag patch did not retain the canonical pre-mutation target")
	}
	if got := stringScalar(t, harness.DB, `SELECT subject_record_id::text FROM assessments WHERE record_id = $1`, assessment); got != survivor.String() {
		t.Fatalf("merge did not repoint assessment subject, got %s", got)
	}
	requireAssessmentRepointMutation(t, harness.DB, mergeChangeSetID, assessment, loser, survivor, mergeAt)
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM entity_aliases WHERE incident_id = $1 AND record_id = $2 AND normalized_text = 'Loser Alias' AND deleted_at IS NULL`, incidentID, survivor) != 1 {
		t.Fatalf("merge did not carry loser alias to survivor")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM entity_preserved_identifiers WHERE incident_id = $1 AND record_id = $2 AND identifier_type = 'fqdn' AND normalized_value = 'loser.example.test' AND deleted_at IS NULL`, incidentID, survivor) != 1 {
		t.Fatalf("merge did not preserve loser fqdn for survivor")
	}

	var preservedID uuid.UUID
	if err := harness.DB.QueryRow(`SELECT entity_preserved_identifier_id FROM entity_preserved_identifiers WHERE record_id=$1 AND identifier_type='fqdn' AND normalized_value='loser.example.test' AND deleted_at IS NULL`, survivor).Scan(&preservedID); err != nil {
		t.Fatal(err)
	}
	requirePreservedIdentifierHistory(t, harness.DB, mergeChangeSetID, preservedID, incidentID, survivor, actorID, mergeAt, rollbackAt, false)
	var aliasID uuid.UUID
	if err := harness.DB.QueryRow(`SELECT entity_alias_id FROM entity_aliases WHERE record_id=$1 AND raw_text='Loser Alias' AND deleted_at IS NULL`, survivor).Scan(&aliasID); err != nil {
		t.Fatal(err)
	}
	aliasActive := expectedAliasHistory(aliasID, incidentID, survivor, actorID, "host", "Loser Alias", mergeAt)
	requireAliasHistory(t, harness.DB, mergeChangeSetID, "create", aliasID, nil, aliasActive)

	appserver.SetClockFixed(t, harness.Server, rollbackAt)
	rollbackBody := map[string]any{
		"base_row_version": 2,
		"client_txn_id":    "txn-history_revision-i-7-05-rollback-merge",
		"target":           map[string]any{"kind": "change_set", "change_set_id": mergeChangeSetID},
	}
	driftOwner := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, driftOwner, "Currentness Owner", "currentness-owner", "", "")
	requireNonRowCurrentness(t, harness.DB, incidentID, survivor, aliasID, "entity_aliases", "entity_alias_id", map[string]map[string]any{
		"text":     {"raw_text": "Changed Alias", "normalized_text": "Changed Alias"},
		"owner":    {"record_id": driftOwner.String()},
		"creation": {"created_at": mergeAt.Add(-time.Second).UTC().Format(time.RFC3339Nano)},
	}, func() *http.Response { return rollbackRecord(t, harness, login, survivor, rollbackBody) })
	requireNonRowCurrentness(t, harness.DB, incidentID, survivor, preservedID, "entity_preserved_identifiers", "entity_preserved_identifier_id", map[string]map[string]any{
		"raw":            {"raw_value": "LOSER.EXAMPLE.TEST"},
		"value":          {"raw_value": "changed.example.test", "normalized_value": "changed.example.test"},
		"classification": {"classification": "suggestion_only"},
		"creation":       {"created_at": mergeAt.Add(-time.Second).UTC().Format(time.RFC3339Nano)},
	}, func() *http.Response { return rollbackRecord(t, harness, login, survivor, rollbackBody) })
	requireNonRowCurrentness(t, harness.DB, incidentID, survivor, outgoingLinkID, "record_links", "record_link_id", map[string]map[string]any{
		"endpoint": {"dst_record_id": driftOwner.String()},
	}, func() *http.Response { return rollbackRecord(t, harness, login, survivor, rollbackBody) })
	requireNonRowCurrentness(t, harness.DB, incidentID, survivor, uniqueLoserTag, "record_tags", "record_tag_id", map[string]map[string]any{
		"record":   {"record_id": driftOwner.String()},
		"name":     {"tag_name": "changed-current-tag", "normalized_tag_name": "changed-current-tag"},
		"creation": {"created_at": uniqueTagCreatedAt.Add(-time.Second).UTC().Format(time.RFC3339Nano)},
		"update":   {"updated_at": mergeAt.Add(time.Second).UTC().Format(time.RFC3339Nano)},
	}, func() *http.Response { return rollbackRecord(t, harness, login, survivor, rollbackBody) })
	requireNonRowCurrentness(t, harness.DB, incidentID, survivor, loserTag, "record_tags", "record_tag_id", map[string]map[string]any{
		"deletion_clock": {"deleted_at": mergeAt.Add(time.Second).UTC().Format(time.RFC3339Nano), "updated_at": mergeAt.Add(time.Second).UTC().Format(time.RFC3339Nano)},
	}, func() *http.Response { return rollbackRecord(t, harness, login, survivor, rollbackBody) })
	rollbackData := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, survivor, rollbackBody), http.StatusOK)["data"].(map[string]any)
	requireAffectedRecords(t, rollbackData, survivor, loser, timeline, outgoingTarget, assessment)
	rollbackChangeSetID := rollbackData["rollback_change_set_id"].(string)
	requirePreservedIdentifierHistory(t, harness.DB, rollbackChangeSetID, preservedID, incidentID, survivor, actorID, mergeAt, rollbackAt, true)
	aliasDeleted := expectedAliasHistory(aliasID, incidentID, survivor, actorID, "host", "Loser Alias", mergeAt)
	aliasDeleted["deleted_at"] = rollbackAt.UTC().Format(time.RFC3339Nano)
	requireAliasHistory(t, harness.DB, rollbackChangeSetID, "rollback", aliasID, aliasActive, aliasDeleted)

	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE change_set_id::text = $1 AND source = 'rollback' AND client_txn_id = 'txn-history_revision-i-7-05-rollback-merge'`, rollbackChangeSetID) != 1 {
		t.Fatalf("merge rollback did not append rollback change_set")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations WHERE change_set_id::text = $1 AND operation_kind = 'rollback'`, rollbackChangeSetID) < 8 {
		t.Fatalf("merge rollback did not record inverse mutation families")
	}
	// Both inverses keep the loser's address, even when the current tag is on the survivor.
	for _, target := range []string{deletedTagTarget, movedTagTarget} {
		if got := countRows(t, harness.DB, `
SELECT COUNT(*)
  FROM change_set_mutations original
  JOIN change_set_mutations inverse
    ON inverse.target_kind = original.target_kind
   AND inverse.target_id = original.target_id
 WHERE original.change_set_id::text = $1
   AND original.target_kind = 'record_tag'
   AND original.target_id = $2
   AND inverse.change_set_id::text = $3
   AND inverse.operation_kind = 'rollback'
   AND inverse.before_value = original.after_value
   AND inverse.after_value = original.before_value
`, mergeChangeSetID, target, rollbackChangeSetID); got != 1 {
			t.Fatalf("merge rollback for %s recorded %d exact inverses, want 1", target, got)
		}
	}

	requireHostState(t, harness.DB, survivor, "canonical", nil, 3, "")
	requireHostState(t, harness.DB, loser, "canonical", nil, 3, "loser.example.test")
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM host_grid_projection WHERE record_id IN ($1, $2)`, survivor, loser) != 2 {
		t.Fatalf("merge rollback did not rebuild active host projections")
	}
	if got := stringScalar(t, harness.DB, `SELECT resolved_record_id::text FROM entity_mentions WHERE entity_mention_id = $1`, mentionID); got != loser.String() {
		t.Fatalf("merge rollback did not restore mention target, got %s", got)
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND dst_record_id = $2 AND deleted_at IS NULL`, linkID, loser) != 1 {
		t.Fatalf("merge rollback did not restore original active link target")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_links WHERE record_link_id = $1 AND src_record_id = $2 AND dst_record_id = $3 AND deleted_at IS NULL`, outgoingLinkID, loser, outgoingTarget) != 1 {
		t.Fatalf("merge rollback did not restore original loser-sourced active link")
	}
	if restored := stringScalar(t, harness.DB, `SELECT jsonb_agg(to_jsonb(l) ORDER BY record_link_id)::text FROM record_links l WHERE record_link_id IN ($1,$2)`, linkID, outgoingLinkID); restored != originalLinks {
		t.Fatal("merge inverse did not restore exact retained link metadata")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM record_tags WHERE record_tag_id IN ($1, $2, $3) AND deleted_at IS NULL`, survivorTag, loserTag, uniqueLoserTag) != 3 {
		t.Fatalf("merge rollback did not restore all retained tags")
	}
	if countRows(t, harness.DB, `
SELECT COUNT(*)
  FROM record_tags
 WHERE record_tag_id = $1
   AND record_id = $2
   AND created_by_user_id = $3
   AND created_at = $4
   AND updated_at = $5
   AND deleted_at IS NULL
   AND deleted_by_user_id IS NULL
`, uniqueLoserTag, loser, actorID, uniqueTagCreatedAt, uniqueTagUpdatedAt) != 1 {
		t.Fatalf("merge rollback did not restore the tag target, attribution, and timestamps exactly")
	}
	if got := stringScalar(t, harness.DB, `SELECT subject_record_id::text FROM assessments WHERE record_id = $1`, assessment); got != loser.String() {
		t.Fatalf("merge rollback did not restore assessment subject, got %s", got)
	}
	// The restore writes every restored column from the retained value, so
	// the row is the one the merge found, apart from the time of the write.
	if got := stringScalar(t, harness.DB, `SELECT (to_jsonb(a) - 'updated_at')::text FROM assessments a WHERE record_id = $1`, assessment); got != originalAssessment {
		t.Fatalf("merge rollback restored assessment %s, want %s", got, originalAssessment)
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM entity_aliases WHERE incident_id = $1 AND record_id = $2 AND normalized_text = 'Loser Alias' AND deleted_at IS NULL`, incidentID, survivor) != 0 {
		t.Fatalf("merge rollback did not tombstone carried survivor alias")
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM entity_preserved_identifiers WHERE incident_id = $1 AND record_id = $2 AND identifier_type = 'fqdn' AND normalized_value = 'loser.example.test' AND deleted_at IS NULL`, incidentID, survivor) != 0 {
		t.Fatalf("merge rollback did not tombstone carried survivor preserved identifier")
	}

	replayData := httptestx.RequireSuccessEnvelope(t, rollbackRecord(t, harness, login, survivor, rollbackBody), http.StatusOK)["data"].(map[string]any)
	if !reflect.DeepEqual(replayData, rollbackData) || countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE source = 'rollback' AND client_txn_id = 'txn-history_revision-i-7-05-rollback-merge'`) != 1 {
		t.Fatalf("merge rollback replay was not idempotent: first=%#v replay=%#v", rollbackData, replayData)
	}
	survivorVersion := stringScalar(t, harness.DB, `SELECT row_version::text FROM records WHERE record_id = $1`, survivor)
	receipttest.SetResponseMember(t, harness.DB, receipttest.Key{
		ClientTxnID: "txn-history_revision-i-7-05-rollback-merge", RouteKey: "records.rollback",
	}, "rollback_change_set_id", "not-a-uuid")
	httptestx.RequireErrorEnvelope(t, rollbackRecord(t, harness, login, survivor, rollbackBody), http.StatusInternalServerError, "internal_error")
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE source = 'rollback' AND client_txn_id = 'txn-history_revision-i-7-05-rollback-merge'`) != 1 || stringScalar(t, harness.DB, `SELECT row_version::text FROM records WHERE record_id = $1`, survivor) != survivorVersion {
		t.Fatal("a corrupt rollback receipt changed the record or its history")
	}

	staleSurvivor := uuid.New()
	staleLoser := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, staleSurvivor, "Stale Survivor", "stale-survivor", "", "")
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, staleLoser, "Stale Loser", "stale-loser", "stale.example.test", "")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", staleSurvivor)
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", staleLoser)
	staleMerge := httptestx.RequireSuccessEnvelope(t, mergeRecords(t, harness, login, staleSurvivor, map[string]any{
		"loser_record_id":           staleLoser.String(),
		"survivor_base_row_version": 1,
		"loser_base_row_version":    1,
		"client_txn_id":             "txn-history_revision-i-7-05-stale-merge-hosts",
	}), http.StatusOK)["data"].(map[string]any)
	staleRollback := rollbackRecord(t, harness, login, staleSurvivor, map[string]any{
		"base_row_version": 1,
		"client_txn_id":    "txn-history_revision-i-7-05-stale-rollback-merge",
		"target":           map[string]any{"kind": "change_set", "change_set_id": staleMerge["change_set_id"].(string)},
	})
	httptestx.RequireErrorEnvelope(t, staleRollback, http.StatusConflict, "row_version_conflict")

	t.Run("a merge carries the loser's soft-deleted assessments", func(t *testing.T) {
		exerciseMergeOfSoftDeletedAssessments(t, harness, login, rollbackAt)
	})
}

func TestStaleRestoreRollbackFailsClosed_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "history_revision-i-7-03-stale-restore", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentID, recordID := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-P7-I703")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", recordID)

	deletePayload := httptestx.RequireSuccessEnvelope(t, deleteRecord(t, harness, login, recordID, map[string]any{"base_row_version": 1, "client_txn_id": "txn-i-7-03-delete"}), http.StatusOK)["data"].(map[string]any)
	if deletePayload["row_version"] != float64(2) {
		t.Fatalf("unexpected delete payload: %#v", deletePayload)
	}
	asserttest.AwaitIncidentStreamIdle(t, asserttest.SQLDatabase(harness.DB), incidentID.String())
	before := StateCounts(t, harness.DB, recordID)
	socket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), "cartulary.view.hosts.v1", login.Session.Value)
	defer socket.Close(1000, "test_complete")
	stale := restoreRecord(t, harness, login, recordID, map[string]any{"base_row_version": 1, "client_txn_id": "txn-i-7-03-stale-restore"})
	httptestx.RequireErrorEnvelope(t, stale, http.StatusConflict, "row_version_conflict")
	incidentwstest.ExpectNoReplayableMessage(t, socket)
	after := StateCounts(t, harness.DB, recordID)
	if before != after {
		t.Fatalf("stale restore mutated state: before=%+v after=%+v", before, after)
	}

	rollbackRecordID := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, rollbackRecordID, "Stale Rollback Host", "stale-rollback-host", "", "")
	rollbackTargetChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000703")
	seedRollbackHostPatch(t, harness.DB, incidentID, rollbackRecordID, actorID, rollbackTargetChangeSet, time.Date(2026, 5, 10, 15, 2, 0, 0, time.UTC), "stale rollback before", "stale rollback after")
	rollbackRef := stringField(t, historyItems(getHistory(t, harness.Server.HTTP.URL, login, rollbackRecordID, ""))[0], "history_entry_ref")
	beforeRollback := StateCounts(t, harness.DB, rollbackRecordID)
	staleRollback := rollbackRecord(t, harness, login, rollbackRecordID, map[string]any{
		"base_row_version": 1,
		"client_txn_id":    "txn-i-7-03-stale-rollback",
		"target":           map[string]any{"kind": "history_entry", "history_entry_ref": rollbackRef},
	})
	httptestx.RequireErrorEnvelope(t, staleRollback, http.StatusConflict, "row_version_conflict")
	incidentwstest.ExpectNoReplayableMessage(t, socket)
	afterRollback := StateCounts(t, harness.DB, rollbackRecordID)
	if beforeRollback != afterRollback {
		t.Fatalf("stale rollback mutated state: before=%+v after=%+v", beforeRollback, afterRollback)
	}

	rowRestoreRecordID := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, rowRestoreRecordID, "Stale Row Restore Host", "stale-row-restore", "", "")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", rowRestoreRecordID)
	rowRestoreTargetChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000708")
	seedRollbackHostPatch(t, harness.DB, incidentID, rowRestoreRecordID, actorID, rowRestoreTargetChangeSet, time.Date(2026, 5, 10, 15, 2, 30, 0, time.UTC), "stale row before", "stale row snapshot")
	advanceRecordFixtureWithAudit(t, harness.DB, rowRestoreRecordID, 3, nil, &actorID)
	mustExec(t, harness.DB, `UPDATE hosts SET display_name = 'stale row current', row_version = 3, updated_by_user_id = $2 WHERE record_id = $1`, rowRestoreRecordID, actorID)
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", rowRestoreRecordID)
	beforeRowRestore := StateCounts(t, harness.DB, rowRestoreRecordID)
	staleRowRestore := rollbackRecord(t, harness, login, rowRestoreRecordID, map[string]any{
		"base_row_version": 2,
		"client_txn_id":    "txn-i-7-03-stale-row-restore",
		"target":           map[string]any{"kind": "row_restore", "restore_to_revision_no": 2},
	})
	httptestx.RequireErrorEnvelope(t, staleRowRestore, http.StatusConflict, "row_version_conflict")
	incidentwstest.ExpectNoReplayableMessage(t, socket)
	afterRowRestore := StateCounts(t, harness.DB, rowRestoreRecordID)
	if beforeRowRestore != afterRowRestore {
		t.Fatalf("stale row restore mutated state: before=%+v after=%+v", beforeRowRestore, afterRowRestore)
	}
	if got := hostDisplayName(t, harness.DB, rowRestoreRecordID); got != "stale row current" {
		t.Fatalf("stale row restore changed host display name to %q", got)
	}

	wholeLeft, wholeRight := seedRollbackHostPair(t, harness.DB, incidentID, actorID, "Stale Whole Left", "Stale Whole Right")
	wholeChangeSetID := mustUUID(t, "77777777-0000-4000-8000-000000000704")
	seedRollbackTwoHostChangeSet(t, harness.DB, incidentID, actorID, wholeChangeSetID, wholeLeft, wholeRight)
	beforeWholeLeft := StateCounts(t, harness.DB, wholeLeft)
	beforeWholeRight := StateCounts(t, harness.DB, wholeRight)
	staleWhole := rollbackRecord(t, harness, login, wholeLeft, map[string]any{
		"base_row_version": 1,
		"client_txn_id":    "txn-i-7-03-stale-whole-rollback",
		"target":           map[string]any{"kind": "change_set", "change_set_id": wholeChangeSetID.String()},
	})
	httptestx.RequireErrorEnvelope(t, staleWhole, http.StatusConflict, "row_version_conflict")
	incidentwstest.ExpectNoReplayableMessage(t, socket)
	if afterWholeLeft := StateCounts(t, harness.DB, wholeLeft); beforeWholeLeft != afterWholeLeft {
		t.Fatalf("stale whole rollback mutated left state: before=%+v after=%+v", beforeWholeLeft, afterWholeLeft)
	}
	if afterWholeRight := StateCounts(t, harness.DB, wholeRight); beforeWholeRight != afterWholeRight {
		t.Fatalf("stale whole rollback mutated right state: before=%+v after=%+v", beforeWholeRight, afterWholeRight)
	}

	unsupportedRecordID := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, unsupportedRecordID, "Unsupported after", "unsupported-after", "", "")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", unsupportedRecordID)
	unsupportedChangeSetID := mustUUID(t, "77777777-0000-4000-8000-000000000705")
	seedRollbackHostAndTagChangeSet(t, harness.DB, incidentID, actorID, unsupportedChangeSetID, unsupportedRecordID)
	beforeUnsupported := StateCounts(t, harness.DB, unsupportedRecordID)
	unsupported := rollbackRecord(t, harness, login, unsupportedRecordID, map[string]any{
		"base_row_version": 2,
		"client_txn_id":    "txn-i-7-03-unsupported-whole-rollback",
		"target":           map[string]any{"kind": "change_set", "change_set_id": unsupportedChangeSetID.String()},
	})
	requireRollbackReasonCode(t, unsupported, "target_not_reversible")
	incidentwstest.ExpectNoReplayableMessage(t, socket)
	afterUnsupported := StateCounts(t, harness.DB, unsupportedRecordID)
	if beforeUnsupported != afterUnsupported {
		t.Fatalf("unsupported whole rollback mutated state: before=%+v after=%+v", beforeUnsupported, afterUnsupported)
	}
	if countRows(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE source = 'rollback' AND client_txn_id = 'txn-i-7-03-unsupported-whole-rollback'`) != 0 {
		t.Fatalf("unsupported whole rollback inserted idempotent rollback state")
	}
}

func requireDeleteRestoreRecordChange(t testing.TB, change collabtestprotocol.RecordChangedEvent, recordID uuid.UUID, rowVersion int64, changeKind string, viewSchemaID string) {
	t.Helper()
	view := requireSingleAffectedView(t, change)
	if change.RecordID != recordID || change.RowVersion != rowVersion || view.ChangeKind != changeKind || view.ViewSchemaID != viewSchemaID {
		t.Fatalf("unexpected record_changed event: %+v", change)
	}
	if len(change.ChangedFieldKeys) != 0 {
		t.Fatalf("delete/restore changed_field_keys must be present and empty, got %#v", change.ChangedFieldKeys)
	}
}

func requireRollbackRecordChange(t testing.TB, change collabtestprotocol.RecordChangedEvent, recordID uuid.UUID, rowVersion int64, viewSchemaID string) {
	t.Helper()
	view := requireSingleAffectedView(t, change)
	if change.RecordID != recordID || change.RowVersion != rowVersion || view.ChangeKind != "invalidate" || view.ViewSchemaID != viewSchemaID {
		t.Fatalf("unexpected rollback record_changed event: %+v", change)
	}
}

func requireRollbackRecordChangesAnyOrder(t testing.TB, changes map[uuid.UUID]collabtestprotocol.RecordChangedEvent, expected map[uuid.UUID]int64, viewSchemaID string) {
	t.Helper()
	seen := map[uuid.UUID]bool{}
	for _, change := range changes {
		wantVersion, ok := expected[change.RecordID]
		if !ok {
			t.Fatalf("unexpected rollback changed record: %+v", change)
		}
		requireRollbackRecordChange(t, change, change.RecordID, wantVersion, viewSchemaID)
		seen[change.RecordID] = true
	}
	if len(seen) != len(expected) {
		t.Fatalf("rollback changed records got %v want %v", seen, expected)
	}
}

type rollbackRecordChangeExpectation struct {
	rowVersion       int64
	viewSchemaID     string
	changedFieldKeys []string
}

func requireRollbackRecordChangesByRecord(t testing.TB, changes map[uuid.UUID]collabtestprotocol.RecordChangedEvent, expected map[uuid.UUID]rollbackRecordChangeExpectation) {
	t.Helper()
	seen := map[uuid.UUID]bool{}
	for _, change := range changes {
		want, ok := expected[change.RecordID]
		if !ok {
			t.Fatalf("unexpected rollback changed record: %+v", change)
		}
		view := requireSingleAffectedView(t, change)
		if change.RowVersion != want.rowVersion || view.ChangeKind != "invalidate" || view.ViewSchemaID != want.viewSchemaID {
			t.Fatalf("unexpected rollback record_changed event: got %+v want row_version=%d view_schema_id=%s", change, want.rowVersion, want.viewSchemaID)
		}
		if !slices.Equal(change.ChangedFieldKeys, want.changedFieldKeys) {
			t.Fatalf("rollback changed_field_keys got %v want %v for %s", change.ChangedFieldKeys, want.changedFieldKeys, change.RecordID)
		}
		seen[change.RecordID] = true
	}
	if len(seen) != len(expected) {
		t.Fatalf("rollback changed records got %v want %v", seen, expected)
	}
}

func requireSingleAffectedView(t testing.TB, change collabtestprotocol.RecordChangedEvent) collabtestprotocol.RecordChangedView {
	t.Helper()
	if len(change.AffectedViews) != 1 {
		t.Fatalf("record_changed affected views = %#v, want one", change.AffectedViews)
	}
	return change.AffectedViews[0]
}

func requireHostState(t testing.TB, db *sql.DB, recordID uuid.UUID, wantState string, wantMergedInto *uuid.UUID, wantRowVersion int64, wantFQDN string) {
	t.Helper()
	var (
		state     string
		mergedRaw sql.NullString
		row       int64
		fqdn      sql.NullString
	)
	if err := db.QueryRowContext(context.Background(), `
SELECT host_state, merged_into_record_id::text, row_version, fqdn
  FROM hosts
 WHERE record_id = $1
`, recordID).Scan(&state, &mergedRaw, &row, &fqdn); err != nil {
		t.Fatalf("load host state: %v", err)
	}
	if state != wantState || row != wantRowVersion || fqdn.String != wantFQDN || fqdn.Valid != (wantFQDN != "") {
		t.Fatalf("host %s state got state=%q row=%d fqdn=%q valid=%v", recordID, state, row, fqdn.String, fqdn.Valid)
	}
	if wantMergedInto == nil {
		if mergedRaw.Valid {
			t.Fatalf("host %s merged_into got %s want null", recordID, mergedRaw.String)
		}
		return
	}
	if !mergedRaw.Valid || mergedRaw.String != wantMergedInto.String() {
		t.Fatalf("host %s merged_into got %q valid=%v want %s", recordID, mergedRaw.String, mergedRaw.Valid, wantMergedInto)
	}
}

func requireHistoryActionContains(t testing.TB, item map[string]any, want string) {
	t.Helper()
	raw, ok := item["available_rollback_actions"].([]any)
	if !ok {
		t.Fatalf("history item actions missing or invalid: %#v", item)
	}
	for _, value := range raw {
		if text, ok := value.(string); ok && text == want {
			return
		}
	}
	t.Fatalf("history item actions %#v do not contain %q in item %#v", raw, want, item)
}

func TestRetainedHistoryAcrossRestartAndClosure_Integration(t *testing.T) {
	server, db, env := startReusableServer(t, "history_revision-i-7-04-restart")
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, server.HTTP.URL)
	incidentID, recordID := seedRecord(t, db, server, login, actorID, "IR-P7-I704")
	base := time.Date(2026, 5, 10, 16, 0, 0, 0, time.UTC)
	originalChangeSet := mustUUID(t, "77777777-0000-4000-8000-000000000401")

	seedHistoryChangeSet(t, db, historySeed{
		IncidentID: incidentID, ActorID: actorID, RecordID: recordID, ChangeSetID: originalChangeSet,
		CreatedAt: base, Source: "workbook.records.patch", SequenceNo: 1,
		TargetKind: "host", Operation: "field_update", RowVersion: 2,
	})
	beforeItem := historyItems(getHistory(t, server.HTTP.URL, login, recordID, ""))[0]
	refBefore := stringField(t, beforeItem, "history_entry_ref")
	itemRefBefore := stringField(t, beforeItem, "history_item_ref")
	server.Close()

	restarted := appserver.StartServer(t, appserver.ServerOptions{Env: env, TestRouteMode: appserver.TestRouteModeDisabled})
	afterRestartItem := historyItems(getHistory(t, restarted.HTTP.URL, login, recordID, ""))[0]
	refAfterRestart := stringField(t, afterRestartItem, "history_entry_ref")
	if refAfterRestart != refBefore {
		t.Fatalf("history_entry_ref changed across restart: before=%q after=%q", refBefore, refAfterRestart)
	}
	if itemRefAfterRestart := stringField(t, afterRestartItem, "history_item_ref"); itemRefAfterRestart != itemRefBefore {
		t.Fatalf("history_item_ref changed across restart: before=%q after=%q", itemRefBefore, itemRefAfterRestart)
	}
	if _, err := db.Exec(`
	UPDATE incidents
	   SET status = 'closed',
	       closed_at = now()
	 WHERE id = $1
	`, incidentID); err != nil {
		t.Fatalf("seed incident closure: %v", err)
	}
	seedHistoryChangeSet(t, db, historySeed{
		IncidentID: incidentID, ActorID: actorID, RecordID: recordID, ChangeSetID: mustUUID(t, "77777777-0000-4000-8000-000000000402"),
		CreatedAt: base.Add(2 * time.Minute), Source: "rollback", SequenceNo: 1,
		TargetKind: "host", Operation: "rollback", RowVersion: 3,
	})
	items := collectHistoryPages(t, restarted.HTTP.URL, login, recordID, 1)
	if len(items) != 2 {
		t.Fatalf("expected full retained history after restart and later change: %#v", items)
	}
	if stringField(t, items[1], "history_entry_ref") != refBefore {
		t.Fatalf("older selector changed after closure and later change: %#v", items[1])
	}
	if stringField(t, items[1], "history_item_ref") != itemRefBefore {
		t.Fatalf("older display selector changed after closure and later change: %#v", items[1])
	}
}

func startReusableServer(t testing.TB, prefix string) (*appserver.Server, *sql.DB, map[string]string) {
	t.Helper()
	postgresHarness := pgtest.Start(t)
	testDB := postgresHarness.PrepareIsolatedDatabaseT(t, prefix)
	s3Harness := s3test.Start(t)
	bucket := s3Harness.PreparePackageBucketT(t, prefix)

	env := testDB.Env()
	env["CARTULARY__ROOTS__REFERENCE_PACK_STORAGE__PATH"] = configtest.SetupTempRoots(t).Paths["CARTULARY__ROOTS__REFERENCE_PACK_STORAGE__PATH"]
	for key, value := range s3Harness.Env(bucket) {
		env[key] = value
	}
	env["CARTULARY__BOOTSTRAP__FIRST_ADMIN_MANIFEST_PATH"] = fixtures.Path("bootstrap-admin", "canonical.json")

	server := appserver.StartServer(t, appserver.ServerOptions{Env: env, TestRouteMode: appserver.TestRouteModeDisabled})
	db, err := sql.Open("pgx", testDB.DSN)
	if err != nil {
		t.Fatalf("open reusable sql db: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return server, db, env
}

// requireAssessmentRepointMutation pins what a merge retains for a repointed
// assessment: one patch mutation on the record whose two values are the
// record's snapshots, alike except for the subject and the source row's
// update instant.
// requireAssessmentRepointMutation requires what a merge retains for one
// assessment it repointed, read straight after the merge (Core 01 REQ-01-191):
// one row mutation that names both row versions and holds both snapshots, and
// one revision at the record's new row version that holds the same two. The
// snapshots differ in the subject, the row version and the update attribution.
func requireAssessmentRepointMutation(t testing.TB, db *sql.DB, changeSetID string, assessmentID, loserID, survivorID uuid.UUID, mergedAt time.Time) {
	t.Helper()
	var count int
	var exact bool
	var stored sql.NullString
	if err := db.QueryRow(`
SELECT count(*),
       coalesce(bool_and(
           operation_kind = 'patch'
           AND before_version_id = 'assessment:' || $2 || ':' || (before_value -> 'record' ->> 'row_version')
           AND after_version_id = 'assessment:' || $2 || ':' || (after_value -> 'record' ->> 'row_version')
           AND (after_value -> 'record' ->> 'row_version')::bigint = (before_value -> 'record' ->> 'row_version')::bigint + 1
           AND (after_value -> 'record' ->> 'updated_at')::timestamptz = $5
           AND (before_value -> 'record') - '{row_version,updated_at,updated_by_user_id}'::text[]
               = (after_value -> 'record') - '{row_version,updated_at,updated_by_user_id}'::text[]
           AND before_value - '{record,source}'::text[] = after_value - '{record,source}'::text[]
           AND before_value ->> 'snapshot_schema_id' <> ''
           AND before_value -> 'record' ->> 'record_id' = $2
           AND before_value -> 'record' ->> 'record_type' = 'assessment'
           AND (SELECT count(*) FROM jsonb_object_keys(before_value)) = 3
           AND (SELECT count(*) FROM jsonb_object_keys(before_value -> 'source')) = 13
           AND before_value -> 'source' ->> 'record_id' = $2
           AND before_value -> 'source' ->> 'subject_record_id' = $3
           AND after_value -> 'source' ->> 'subject_record_id' = $4
           AND (after_value -> 'source' ->> 'updated_at')::timestamptz = $5
           AND (before_value -> 'source') - '{subject_record_id,updated_at}'::text[]
               = (after_value -> 'source') - '{subject_record_id,updated_at}'::text[]
       ), false),
       string_agg(operation_kind || ' ' || coalesce(before_value::text, 'null') || ' -> ' || coalesce(after_value::text, 'null'), '; ')
  FROM change_set_mutations
 WHERE change_set_id::text = $1
   AND target_kind = 'assessment'
   AND target_id = $2
`, changeSetID, assessmentID.String(), loserID.String(), survivorID.String(), mergedAt).Scan(&count, &exact, &stored); err != nil {
		t.Fatal(err)
	}
	if count != 1 || !exact {
		t.Fatalf("assessment repoint mutation: count=%d exact=%v stored=%s", count, exact, stored.String)
	}
	if got := countRows(t, db, `
SELECT COUNT(*)
  FROM record_revisions revision
  JOIN records record ON record.record_id = revision.record_id
  JOIN change_set_mutations mutation
    ON mutation.change_set_id = revision.change_set_id
   AND mutation.target_kind = 'assessment'
   AND mutation.target_id = revision.record_id::text
 WHERE revision.change_set_id::text = $1
   AND revision.record_id::text = $2
   AND revision.row_version = record.row_version
   AND revision.row_version = (mutation.after_value -> 'record' ->> 'row_version')::bigint
   AND revision.before_json = mutation.before_value
   AND revision.after_json = mutation.after_value
`, changeSetID, assessmentID.String()); got != 1 {
		t.Fatalf("the merge left %d revisions of the repointed assessment at its new row version with the mutation's two snapshots, want 1", got)
	}
}
