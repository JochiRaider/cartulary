package revisions_test

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/contractperformance"
	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// envelopeMergeContract is the part of the history predicate contract that
// defines the Core 04 AC-668 envelope merge workload.
type envelopeMergeContract struct {
	Envelope struct {
		Limits struct {
			ChangedRows     int `json:"changed_rows"`
			AffectedRecords int `json:"affected_records"`
			Mutations       int `json:"mutations"`
		} `json:"limits"`
		MaxPasteRows int `json:"max_paste_rows"`
		EntityMerge  struct {
			SurvivorDisplayName string `json:"survivor_display_name"`
			LoserDisplayName    string `json:"loser_display_name"`
			LoserAlias          string `json:"loser_alias"`
			LinkFieldKey        string `json:"link_field_key"`
			Links               int    `json:"links"`
			ChangedRows         int    `json:"changed_rows"`
			AffectedRecords     int    `json:"affected_records"`
			Mutations           int    `json:"mutations"`
		} `json:"entity_merge"`
	} `json:"envelope"`
}

// envelopeMergeCounts are a merge change set's sizes in the terms of the Core
// 02 REQ-02-276 envelope.
type envelopeMergeCounts struct {
	ChangedRows     int
	AffectedRecords int
	Mutations       int
}

// TestEntityMergeEnvelopeLinkLimit fixes the link count L of the Core 04
// AC-668 envelope merge workload, which the rendered measurement cannot
// observe. Through the clipboard-paste and merge routes the workload uses, it
// merges a loser that L auto-resolved Timeline mentions link to, then one that
// L + 1 do. The first change set must have the counts the contract records and
// stay within REQ-02-276; the second must exceed it.
func TestEntityMergeEnvelopeLinkLimit(t *testing.T) {
	artifact, ok := contractperformance.Index["contracts/performance/history.v3.json"]
	if !ok {
		t.Fatal("history predicate contract is not generated")
	}
	var contract envelopeMergeContract
	if err := json.Unmarshal([]byte(artifact.JSON), &contract); err != nil {
		t.Fatal(err)
	}
	limits, workload := contract.Envelope.Limits, contract.Envelope.EntityMerge

	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "revisions-envelope-merge-limit", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	call := func(method, path string, body any) *http.Response {
		return httptestx.DoJSON(t, http.DefaultClient, method, harness.Server.HTTP.URL+path, body,
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	// paste creates one row per line.
	paste := func(incidentID, view, clientTxnID string, columns, lines []string) []any {
		t.Helper()
		targets := make([]map[string]any, len(lines))
		for index := range targets {
			targets[index] = map[string]any{"kind": "create"}
		}
		data := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/incidents/"+incidentID+"/views/"+view+"/clipboard-paste", map[string]any{
			"view_schema_id": view, "client_txn_id": clientTxnID, "clipboard_text": strings.Join(lines, "\n"), "format": "tsv",
			"start_field_key": columns[0], "columns": columns, "targets": targets,
		}), http.StatusOK)
		if conflicts, _ := data["conflicts"].([]any); len(conflicts) != 0 {
			t.Fatalf("%s paste conflicts: %#v", view, conflicts[0])
		}
		return data["rows"].([]any)
	}
	// merge links the loser from the given number of Timeline mentions and
	// merges it into the survivor, returning the merge change set's counts.
	merge := func(links int) envelopeMergeCounts {
		t.Helper()
		key := fmt.Sprintf("IR-ENV-MERGE-LIMIT-%d", links)
		incidentID := appsupport.CreateIncident(t, harness.Server, login, map[string]any{"client_txn_id": key, "incident_key": key, "title": key})["incident_id"].(string)
		survivor := paste(incidentID, "cartulary.view.hosts.v1", key+"-survivor", []string{"host.display_name"}, []string{workload.SurvivorDisplayName})[0].(map[string]any)
		loser := paste(incidentID, "cartulary.view.hosts.v1", key+"-loser", []string{"host.display_name", "host.aliases"}, []string{workload.LoserDisplayName + "\t" + workload.LoserAlias})[0].(map[string]any)
		for first := 0; first < links; first += contract.Envelope.MaxPasteRows {
			lines := make([]string, min(contract.Envelope.MaxPasteRows, links-first))
			for index := range lines {
				lines[index] = fmt.Sprintf("Envelope link %04d\t%s", first+index+1, workload.LoserAlias)
			}
			paste(incidentID, "cartulary.view.timeline.v2", fmt.Sprintf("%s-links-%d", key, first), []string{"timeline.activity_synopsis_text", workload.LinkFieldKey}, lines)
		}
		merged := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/records/"+survivor["record_id"].(string)+"/merge", map[string]any{
			"loser_record_id": loser["record_id"], "survivor_base_row_version": survivor["row_version"], "loser_base_row_version": loser["row_version"], "client_txn_id": key + "-merge",
		}), http.StatusOK)
		summary := merged["merge_summary"].(map[string]any)
		if summary["repointed_link_count"] != float64(links) || summary["repointed_mention_resolution_count"] != float64(links) {
			t.Fatalf("merge of %d mention-backed links repointed %v links and %v mentions", links, summary["repointed_link_count"], summary["repointed_mention_resolution_count"])
		}
		changeSetID := merged["change_set_id"].(string)
		return envelopeMergeCounts{
			ChangedRows:     storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM record_revisions WHERE change_set_id=$1::uuid`, changeSetID),
			AffectedRecords: storesupport.QueryCount(t, harness.DB, `SELECT count(DISTINCT record_id) FROM change_set_mutations, unnest(history_record_ids) AS record_id WHERE change_set_id=$1::uuid`, changeSetID),
			Mutations:       storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM change_set_mutations WHERE change_set_id=$1::uuid`, changeSetID),
		}
	}
	within := func(counts envelopeMergeCounts) bool {
		return counts.ChangedRows <= limits.ChangedRows && counts.AffectedRecords <= limits.AffectedRecords && counts.Mutations <= limits.Mutations
	}

	atLimit, beyond := merge(workload.Links), merge(workload.Links+1)
	t.Logf("envelope merge: L=%d counts=%+v; L+1 counts=%+v", workload.Links, atLimit, beyond)
	if within(atLimit) && !within(beyond) {
		want := envelopeMergeCounts{ChangedRows: workload.ChangedRows, AffectedRecords: workload.AffectedRecords, Mutations: workload.Mutations}
		if atLimit != want {
			t.Fatalf("contract records merge counts %+v, the routes produce %+v", want, atLimit)
		}
		return
	}
	// Each link adds the same records and mutations, so the two merges give
	// the largest link count the envelope admits.
	largest := math.MaxInt
	for _, bound := range []struct{ limit, at, next int }{
		{limits.ChangedRows, atLimit.ChangedRows, beyond.ChangedRows},
		{limits.AffectedRecords, atLimit.AffectedRecords, beyond.AffectedRecords},
		{limits.Mutations, atLimit.Mutations, beyond.Mutations},
	} {
		if perLink := bound.next - bound.at; perLink > 0 {
			largest = min(largest, workload.Links+int(math.Floor(float64(bound.limit-bound.at)/float64(perLink))))
		}
	}
	t.Fatalf("contract records L=%d, but the largest link count within REQ-02-276 is %d (L counts %+v, L+1 counts %+v)", workload.Links, largest, atLimit, beyond)
}
