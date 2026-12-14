package entities_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

// TestMergeChangeSetCeiling_Integration covers Core 04 AC-669 for entity
// merge through its route. A merge rewrites every link to the loser, and each
// rewrite names its source record, so a loser that more records reference than
// the Core 02 REQ-02-277 ceiling allows fails with merge_precondition_failed
// and no effect. One between the REQ-02-276 envelope and the ceiling commits,
// and its whole-change-set rollback succeeds. One at the ceiling commits and
// rolls back too (Core 04 AC-672): the rollback change set is held to the same
// ceiling, and it holds one mutation for each mutation it reverses and names
// no other record.
func TestMergeChangeSetCeiling_Integration(t *testing.T) {
	h := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "merge-change-set-ceiling", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actor := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	incidentText := appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "merge-ceiling", "incident_key": "IR-MERGE-CEILING", "title": "Merge ceiling"})["incident_id"].(string)
	incident := uuid.MustParse(incidentText)
	call := func(method, path string, body any) *http.Response {
		return httptestx.DoJSON(t, http.DefaultClient, method, h.Server.HTTP.URL+path, body,
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	// seed makes a survivor and a loser Host, and sources Timeline records
	// that each link to the loser.
	seed := func(t *testing.T, sources int) (survivor, loser uuid.UUID) {
		t.Helper()
		survivor, loser = uuid.New(), uuid.New()
		for _, id := range []uuid.UUID{survivor, loser} {
			entitytest.SeedHostRecord(t, h.DB, incident, actor, id, "Ceiling host", id.String(), "", "")
		}
		for range sources {
			source := uuid.New()
			timelinetest.SeedTimelineRecord(t, h.DB, incident, actor, source)
			linktest.SeedRecordLink(t, h.DB, incident, actor, uuid.New(), source, loser, "observed_on_host", "manual", nil)
		}
		return survivor, loser
	}
	merge := func(survivor, loser uuid.UUID, clientTxnID string) *http.Response {
		return call(http.MethodPost, "/api/v1/records/"+survivor.String()+"/merge", map[string]any{
			"loser_record_id": loser.String(), "survivor_base_row_version": 1, "loser_base_row_version": 1, "client_txn_id": clientTxnID,
		})
	}
	linksTo := func(t *testing.T, record uuid.UUID) int {
		t.Helper()
		return storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM record_links WHERE dst_record_id=$1 AND deleted_at IS NULL`, record)
	}

	t.Run("above the ceiling", func(t *testing.T) {
		sources := revisions.MaxReversibleChangeSetAffectedRecords
		survivor, loser := seed(t, sources)
		before := workbookscenariotest.SnapshotIncidentMutationEffects(t, h.DB, incidentText)
		failure := httptestx.RequireErrorEnvelope(t, merge(survivor, loser, "merge-ceiling-above"), http.StatusConflict, "merge_precondition_failed")["error"].(map[string]any)
		if !reflect.DeepEqual(failure["details"], map[string]any{"reason_code": "reversible_change_set_limit_exceeded"}) {
			t.Fatalf("merge refusal details = %#v", failure["details"])
		}
		if after := workbookscenariotest.SnapshotIncidentMutationEffects(t, h.DB, incidentText); after != before {
			t.Fatal("the refused merge left mutation, history or idempotency effects")
		}
		if links := linksTo(t, loser); links != sources {
			t.Fatalf("the refused merge moved links: %d remain on the loser", links)
		}
		if versions := storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM records WHERE record_id=ANY($1::uuid[]) AND row_version=1`, []uuid.UUID{survivor, loser}); versions != 2 {
			t.Fatal("the refused merge advanced the survivor or the loser")
		}
	})

	affectedBy := func(t *testing.T, changeSetID string) int {
		t.Helper()
		return storesupport.QueryCount(t, h.DB, `SELECT count(DISTINCT record_id) FROM change_set_mutations, unnest(history_record_ids) AS record_id WHERE change_set_id=$1::uuid`, changeSetID)
	}
	// mergeAndRollBack merges, requires the merge's affected records to pass
	// within, and rolls the merge's change set back. It returns both change
	// set IDs.
	mergeAndRollBack := func(t *testing.T, sources int, name string, within func(affected int) bool) (merged, rolledBack string) {
		t.Helper()
		survivor, loser := seed(t, sources)
		merged = httptestx.RequireSuccessData(t, merge(survivor, loser, "merge-ceiling-"+name), http.StatusOK)["change_set_id"].(string)
		if affected := affectedBy(t, merged); !within(affected) {
			t.Fatalf("the merge named %d records", affected)
		}
		if links := linksTo(t, survivor); links != sources {
			t.Fatalf("the merge moved %d links to the survivor; want %d", links, sources)
		}
		summary := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/records/"+survivor.String()+"/rollback", map[string]any{
			"base_row_version": 2, "client_txn_id": "merge-ceiling-rollback-" + name,
			"target": map[string]any{"kind": "change_set", "change_set_id": merged},
		}), http.StatusOK)
		rolledBack, _ = summary["rollback_change_set_id"].(string)
		if rolledBack == "" {
			t.Fatalf("rollback summary = %#v", summary)
		}
		if links := linksTo(t, loser); links != sources {
			t.Fatalf("the rollback returned %d links to the loser; want %d", links, sources)
		}
		return merged, rolledBack
	}

	t.Run("above the envelope and within the ceiling", func(t *testing.T) {
		mergeAndRollBack(t, 1600, "within", func(affected int) bool {
			return affected > 1500 && affected <= revisions.MaxReversibleChangeSetAffectedRecords
		})
	})

	t.Run("at the ceiling", func(t *testing.T) {
		// The survivor, the loser and every source are the affected records.
		merged, rolledBack := mergeAndRollBack(t, revisions.MaxReversibleChangeSetAffectedRecords-2, "at", func(affected int) bool {
			return affected == revisions.MaxReversibleChangeSetAffectedRecords
		})
		mutations := func(changeSetID string) int {
			return storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM change_set_mutations WHERE change_set_id=$1::uuid`, changeSetID)
		}
		outside := storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM (
    SELECT record_id FROM change_set_mutations, unnest(history_record_ids) AS record_id WHERE change_set_id=$2::uuid
    EXCEPT
    SELECT record_id FROM change_set_mutations, unnest(history_record_ids) AS record_id WHERE change_set_id=$1::uuid
) AS named_outside`, merged, rolledBack)
		if reversed, rollback := mutations(merged), mutations(rolledBack); rollback != reversed || outside != 0 || affectedBy(t, rolledBack) != revisions.MaxReversibleChangeSetAffectedRecords {
			t.Fatalf("the rollback holds %d mutations against %d, names %d records and %d outside the merge's", rollback, reversed, affectedBy(t, rolledBack), outside)
		}
	})
}
