package networkflow_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	. "github.com/JochiRaider/cartulary/internal/modules/networkflow"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// TestNetworkFlowSeededEntryRowsQuery_Integration issues the exact request a
// Network Analysis entry seed sends (NF-REQ-054g): one
// network_flow.endpoint_ip eq filter, the all-active-tables scope and the
// table-order sort. Above the selected-table limit the all-tables scope
// fails, and consecutive selected-table scopes in workspace order cover every
// active table, including a match only in a later table.
func TestNetworkFlowSeededEntryRowsQuery_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := claimedNetworkFlowServerWithLimitsForRouteTest(
		t, runtime, "network-flow-seeded-entry", `{"max_selected_tables_per_query":2}`,
	)
	adminLogin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-network-flow-seeded-entry-incident",
		"incident_key":  "IR-NF-SEEDED",
		"title":         "Network Flow seeded entry",
	})
	incidentID := uuid.MustParse(incident["incident_id"].(string))
	store := newTestNetworkFlowStore(t, harness.Pool, harness.Revisions.Appender())

	const seed = "198.51.100.7"
	flow := func(sourceRowNumber int64, endpointA, endpointB string) NormalizedRow {
		row := testFlowRow(sourceRowNumber)
		row.EndpointAIP, row.EndpointBIP = endpointA, endpointB
		return row
	}
	// Workspace order is creation order.
	createTable := func(sequence int, rows ...NormalizedRow) string {
		filename := fmt.Sprintf("seeded-%d.csv", sequence)
		sessionID, unitID := seedImportSessionUnitForSequence(t, harness.Pool, incidentID, adminID, filename, sequence)
		table, err := store.CreateTable(context.Background(), CreateTableParams{
			IncidentID: incidentID, ActorUserID: adminID, ImportSessionID: sessionID, ImportUnitID: unitID,
			SourceContentSHA256: testSHA1, OriginalFilename: filename,
			SourceFilenameDigest: testSHA2, SourceFilenameDigestKeyID: "route-test-key",
			MappingFingerprint: testSHA3, SourceProfileID: SourceProfileCiscoSNANetFlowCSV,
			ParserProfileID: ParserProfileRFC4180HeaderedCSV, Rows: rows,
			Now: time.Date(2026, 7, 10, 13, sequence, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatalf("create table %d: %v", sequence, err)
		}
		return table.TableID
	}
	// Endpoint A sorts before endpoint B, so the seed is endpoint A in one
	// row and endpoint B in another.
	first := createTable(1, flow(1, seed, "203.0.113.10"), flow(2, "192.0.2.10", "192.0.2.11"))
	second := createTable(2, flow(1, "192.0.2.12", "192.0.2.13"), flow(2, "192.0.2.14", seed))

	filters := []any{map[string]any{"field_key": "network_flow.endpoint_ip", "op": "eq", "value": seed}}
	sort := []any{map[string]any{"field_key": "network_flow_table_id", "direction": "asc"}}
	query := func(scope map[string]any) *http.Response {
		return httptestx.DoJSON(
			t, http.DefaultClient, http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/network-flow/rows/query",
			map[string]any{
				"schema_id":   "cartulary.network_flow.rows_query_request.v2",
				"table_scope": scope,
				"filters":     filters,
				"sort":        sort,
			},
			httptestx.WithCookies(adminLogin.Session),
		)
	}
	type match struct {
		table string
		row   float64
	}
	// Every listed row carries the seed as either endpoint; the page lists
	// exactly the wanted rows in table order and offers no further page.
	expectPage := func(response *http.Response, mode string, tables []string, want []match) {
		t.Helper()
		data := httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"].(map[string]any)
		if data["schema_id"] != "cartulary.network_flow.rows_query_result.v3" {
			t.Fatalf("result schema = %v", data["schema_id"])
		}
		scope := data["table_scope"].(map[string]any)
		if scope["mode"] != mode || !reflect.DeepEqual(scope["table_ids"], anySlice(tables)) {
			t.Fatalf("table scope = %#v; want %s over %v", scope, mode, tables)
		}
		meta := data["meta"].(map[string]any)
		echoed := meta["query"].(map[string]any)
		if !reflect.DeepEqual(echoed["filters"], filters) || !reflect.DeepEqual(echoed["table_ids"], anySlice(tables)) {
			t.Fatalf("query echo = %#v", echoed)
		}
		effective := echoed["effective_sort"].([]any)
		if len(effective) == 0 || !reflect.DeepEqual(effective[0], sort[0]) {
			t.Fatalf("effective sort = %#v; want the table-order sort first", effective)
		}
		if next := meta["paging"].(map[string]any)["next_cursor_token"]; next != nil {
			t.Fatalf("unexpected further page %v", next)
		}
		var got []match
		for _, item := range data["rows"].([]any) {
			row := item.(map[string]any)
			a := row["network_flow.endpoint_a"].(map[string]any)["ip"]
			b := row["network_flow.endpoint_b"].(map[string]any)["ip"]
			if a != seed && b != seed {
				t.Fatalf("row without the seeded endpoint: %#v", row)
			}
			got = append(got, match{row["network_flow_table_id"].(string), row["source_row_number"].(float64)})
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("rows = %v; want %v", got, want)
		}
	}
	allActive := map[string]any{"mode": "all_active_tables"}
	ordered := func(matches ...match) []match {
		// The table-order sort is the identifier's byte order.
		if len(matches) == 2 && matches[0].table > matches[1].table {
			matches[0], matches[1] = matches[1], matches[0]
		}
		return matches
	}

	// Within the limit one all-tables request lists the match of each table.
	expectPage(query(allActive), "all_active_tables", []string{first, second},
		ordered(match{first, 1}, match{second, 2}))

	// Above the limit the all-tables scope fails, as the client expects.
	third := createTable(3, flow(1, "192.0.2.15", "192.0.2.16"), flow(2, seed, "2001:db8::1"))
	body := httptestx.RequireErrorEnvelope(t, query(allActive), http.StatusBadRequest, "network_flow_invalid_table_scope")
	details := body["error"].(map[string]any)["details"].(map[string]any)
	if details["reason_code"] != "selected_table_limit_exceeded" ||
		details["limit_key"] != "network_flow.max_selected_tables_per_query" {
		t.Fatalf("all-tables scope above the limit = %#v", details)
	}
	// The first two tables in workspace order, then the rest: the third
	// table's match is reached only through its own scope.
	selected := func(tables ...string) map[string]any {
		return map[string]any{"mode": "selected_tables", "selected_table_ids": anySlice(tables)}
	}
	expectPage(query(selected(first, second)), "selected_tables", []string{first, second},
		ordered(match{first, 1}, match{second, 2}))
	expectPage(query(selected(third)), "selected_tables", []string{third}, []match{{third, 2}})
}

func anySlice(values []string) []any {
	out := make([]any, len(values))
	for index, value := range values {
		out[index] = value
	}
	return out
}
