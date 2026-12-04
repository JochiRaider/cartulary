package networkflow_test

import (
	"bytes"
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
// network_flow_table_order sort. Table identifiers here sort in the reverse
// of creation order, so the rows follow workspace order (NF-REQ-119), not
// identifier or flow time order: each table's matches are contiguous, and
// continuation pages cross a table boundary with no duplicate or gap
// (NF-AC-129). Above the selected-table limit the all-tables scope fails, and
// consecutive selected-table scopes in workspace order cover every active
// table, including a match only in a later table.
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
	// Each table reads 16 bytes of identifier entropy; descending blocks give
	// identifiers that sort in the reverse of creation order.
	var entropy []byte
	for _, fill := range []byte{0xf0, 0x80, 0x10} {
		entropy = append(entropy, bytes.Repeat([]byte{fill}, 16)...)
	}
	store := newTestNetworkFlowStore(t, harness.Pool, harness.Revisions.Appender(), WithTableIDEntropy(bytes.NewReader(entropy)))

	const seed = "198.51.100.7"
	// A row's flow start is minute sourceRowNumber, so time order would
	// interleave the tables below.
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
	// Endpoint A sorts before endpoint B, so the seed is endpoint A in some
	// rows and endpoint B in others.
	first := createTable(1, flow(1, seed, "203.0.113.10"), flow(2, "192.0.2.10", "192.0.2.11"), flow(3, "192.0.2.20", seed))
	second := createTable(2, flow(1, "192.0.2.12", "192.0.2.13"), flow(2, "192.0.2.14", seed))
	if !(second < first) {
		t.Fatalf("table identifiers %s, %s must sort against creation order", first, second)
	}

	filters := []any{map[string]any{"field_key": "network_flow.endpoint_ip", "op": "eq", "value": seed}}
	sort := []any{map[string]any{"field_key": "network_flow_table_order", "direction": "asc"}}
	post := func(body map[string]any) *http.Response {
		return httptestx.DoJSON(
			t, http.DefaultClient, http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/network-flow/rows/query",
			body, httptestx.WithCookies(adminLogin.Session),
		)
	}
	query := func(scope map[string]any, limit int) *http.Response {
		body := map[string]any{
			"schema_id":   "cartulary.network_flow.rows_query_request.v3",
			"table_scope": scope,
			"filters":     filters,
			"sort":        sort,
		}
		if limit > 0 {
			body["limit"] = limit
		}
		return post(body)
	}
	continuation := func(token any) *http.Response {
		return post(map[string]any{"schema_id": "cartulary.network_flow.rows_query_continuation.v3", "cursor_token": token})
	}
	type match struct {
		table string
		row   float64
	}
	// Every listed row carries the seed as either endpoint; the page echoes
	// the scope in workspace order and the table-order sort first.
	page := func(response *http.Response, mode string, tables []string) ([]match, any) {
		t.Helper()
		data := httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"].(map[string]any)
		if data["schema_id"] != "cartulary.network_flow.rows_query_result.v4" {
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
		return got, meta["paging"].(map[string]any)["next_cursor_token"]
	}
	expectRows := func(response *http.Response, mode string, tables []string, want []match) {
		t.Helper()
		got, next := page(response, mode, tables)
		if next != nil {
			t.Fatalf("unexpected further page %v", next)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("rows = %v; want %v", got, want)
		}
	}
	allActive := map[string]any{"mode": "all_active_tables"}

	// Within the limit one all-tables request lists the first table's matches
	// in flow order, then the second table's.
	workspaceOrder := []match{{first, 1}, {first, 3}, {second, 2}}
	expectRows(query(allActive, 0), "all_active_tables", []string{first, second}, workspaceOrder)

	// Continuation keeps the order: pages of one row continue inside the
	// first table and then across the boundary into the second; pages of two
	// end at the boundary. Neither repeats nor skips a row.
	for _, limit := range []int{1, 2} {
		var listed []match
		response := query(allActive, limit)
		for pages := 0; ; pages++ {
			if pages > len(workspaceOrder) {
				t.Fatalf("limit %d: continuation did not end", limit)
			}
			rows, next := page(response, "all_active_tables", []string{first, second})
			if len(rows) == 0 || len(rows) > limit {
				t.Fatalf("limit %d: page of %d rows", limit, len(rows))
			}
			listed = append(listed, rows...)
			if next == nil {
				break
			}
			response = continuation(next)
		}
		if !reflect.DeepEqual(listed, workspaceOrder) {
			t.Fatalf("limit %d: continued rows = %v; want %v", limit, listed, workspaceOrder)
		}
	}

	// Above the limit the all-tables scope fails, as the client expects.
	third := createTable(3, flow(1, "192.0.2.15", "192.0.2.16"), flow(2, seed, "2001:db8::1"))
	body := httptestx.RequireErrorEnvelope(t, query(allActive, 0), http.StatusBadRequest, "network_flow_invalid_table_scope")
	details := body["error"].(map[string]any)["details"].(map[string]any)
	if details["reason_code"] != "selected_table_limit_exceeded" ||
		details["limit_key"] != "network_flow.max_selected_tables_per_query" {
		t.Fatalf("all-tables scope above the limit = %#v", details)
	}
	// The first two tables in workspace order, then the rest: the third
	// table's match is reached only through its own scope. A selection named
	// in another order still resolves to workspace order.
	selected := func(tables ...string) map[string]any {
		return map[string]any{"mode": "selected_tables", "selected_table_ids": anySlice(tables)}
	}
	expectRows(query(selected(second, first), 0), "selected_tables", []string{first, second}, workspaceOrder)
	expectRows(query(selected(third), 0), "selected_tables", []string{third}, []match{{third, 2}})
}

func anySlice(values []string) []any {
	out := make([]any, len(values))
	for index, value := range values {
		out[index] = value
	}
	return out
}
