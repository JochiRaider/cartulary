package networkflow_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/receipttest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	. "github.com/JochiRaider/cartulary/internal/modules/networkflow"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/extensionstore"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/jobs/testsupport/jobtest"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSavedGraphCutoverAdmission_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := claimedNetworkFlowServerForRouteTest(t, runtime, "network-flow-saved-graph-cutover")
	adminLogin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)

	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-network-flow-saved-graph-incident",
		"incident_key":  "IR-NF-SAVED-GRAPH",
		"title":         "Network Flow saved graph",
	})
	incidentID := uuid.MustParse(incident["incident_id"].(string))
	store := newTestNetworkFlowStore(t, harness.Pool, harness.Revisions.Appender())
	sessionID, unitID := seedImportSessionUnit(t, harness.Pool, incidentID, adminID, "saved-graph.csv")
	approved := mustJSON(t, map[string]any{
		"target_kind": "network_flow_table", "extension_profile_id": ProfileID,
		"owner_mapping_schema_id": "cartulary.network_flow.approved_mapping.v2",
		"owner_mapping":           json.RawMessage(DeclaredApprovedMappingFixture()),
	})
	if _, err := harness.Pool.Exec(t.Context(), `UPDATE import_units SET approved_mapping_json=$2 WHERE import_unit_id=$1`, unitID, approved); err != nil {
		t.Fatal(err)
	}
	table, err := store.CreateTable(context.Background(), CreateTableParams{
		IncidentID: incidentID, ActorUserID: adminID, ImportSessionID: sessionID, ImportUnitID: unitID,
		SourceContentSHA256: testSHA1, OriginalFilename: "saved-graph.csv",
		SourceFilenameDigest: testSHA2, SourceFilenameDigestKeyID: "route-test-key",
		MappingFingerprint: testSHA3, SourceProfileID: SourceProfileCiscoSNANetFlowCSV,
		ParserProfileID: ParserProfileRFC4180HeaderedCSV, Rows: []NormalizedRow{testFlowRow(1)},
		Now: time.Date(2026, 7, 10, 12, 30, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create saved-graph source table: %v", err)
	}

	collectionPath := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/network-flow/graph-views"
	createBody := map[string]any{
		"schema_id": "cartulary.network_flow.graph_view_create_request.v5", "refresh_scope": "selected_tables",
		"client_txn_id": "txn-network-flow-graph-create",
		"display_name":  "Shared flow graph",
		"semantic_query": map[string]any{
			"schema_id":          "cartulary.network_flow.graph_semantic_query.v3",
			"selected_table_ids": []string{table.TableID}, "filters": []any{},
			"time_range":  map[string]any{"start_utc": nil, "end_utc": nil},
			"aggregation": map[string]any{"mode": "default_flow_edge_v1", "include_example_row_refs": true},
		},
	}
	mutationOptions := []func(*http.Request){
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	}
	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, collectionPath, createBody, mutationOptions...)
	created := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusAccepted)["data"].(map[string]any)
	graphView := created["graph_view"].(map[string]any)
	graphViewID := graphView["graph_view_id"].(string)
	jobID := created["job"].(map[string]any)["job_id"].(string)
	if graphView["graph_view_version"] != float64(1) || graphView["materialization_generation"] != float64(1) || graphView["latest_job_id"] != jobID || created["job"].(map[string]any)["status_route"] != "/api/v1/jobs/"+jobID {
		t.Fatalf("unexpected created graph view: %#v", graphView)
	}

	waitForNetworkFlowJob(t, harness.Server.HTTP.URL, adminLogin, jobID, "succeeded")
	definitions := appsupport.RecognizedJobDefinitions(t)
	var definition jobs.Definition
	for _, candidate := range definitions {
		if candidate.JobKind == GraphViewMaterializationJobKind {
			definition = candidate
		}
	}
	physical, err := extensionstore.New(harness.Pool, ExtensionStateFamilyCounters())
	if err != nil {
		t.Fatal(err)
	}
	check := func(wantError bool) {
		t.Helper()
		before := savedGraphCutoverBytes(t, harness.Pool)
		err := physical.WithAdmissionRead(context.Background(), func(reader extensionstore.Querier) error {
			return ValidateSavedGraphAdmission(context.Background(), reader, definition)
		})
		if (err != nil) != wantError {
			t.Fatalf("cutover error=%v want rejected=%v", err, wantError)
		}
		if wantError && !errors.Is(err, ErrSavedGraphCutoverIncompatible) {
			t.Fatalf("unsafe or unexpected failure: %v", err)
		}
		after := savedGraphCutoverBytes(t, harness.Pool)
		if !reflect.DeepEqual(before, after) {
			t.Fatal("read-only admission changed retained state")
		}
	}
	check(false)
	t.Run("admission after structural restore", func(t *testing.T) {
		tx, err := harness.Pool.BeginTx(t.Context(), pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(context.Background())
		if _, err := tx.Exec(t.Context(), `DELETE FROM graph_projection_result_edges;
DELETE FROM graph_projection_result_vertices;
DELETE FROM graph_projection_results;`); err != nil {
			t.Fatal(err)
		}
		if err := ValidateSavedGraphAdmission(t.Context(), tx, definition); err != nil {
			t.Fatalf("valid authoritative declaration requires absent derived state: %v", err)
		}
	})
	// Failed fixtures are installed explicitly by the test and restored after
	// checking. The admission algorithm itself never receives a write capability.
	receipt := receipttest.Key{ClientTxnID: createBody["client_txn_id"].(string)}
	fixtureJobID := uuid.MustParse(jobID)
	owned := func(statement string, args ...any) func(testing.TB) {
		return func(t testing.TB) {
			t.Helper()
			execCutoverFixture(t, harness.Pool, statement, args)
		}
	}
	var proofDigest string
	if err := harness.Pool.QueryRow(context.Background(), `SELECT terminal_result_sha256 FROM extension_job_commit_proofs WHERE job_id=$1`, fixtureJobID).Scan(&proofDigest); err != nil {
		t.Fatal(err)
	}
	for _, fixture := range []struct {
		name            string
		change, restore func(testing.TB)
	}{
		{"old receipt", func(t testing.TB) {
			receipttest.SetResponseMember(t, harness.Pool, receipt, "schema_id", "cartulary.network_flow.graph_view_accepted.v3")
		}, func(t testing.TB) { receipttest.SetResponse(t, harness.Pool, receipt, mustJSON(t, created)) }},
		{"overlong display name", owned(`UPDATE network_flow_graph_views SET display_name=$2 WHERE graph_view_id=$1`, graphViewID, strings.Repeat("é", 33)), owned(`UPDATE network_flow_graph_views SET display_name='Shared flow graph' WHERE graph_view_id=$1`, graphViewID)},
		{"selected binding identity mismatch", owned(`UPDATE network_flow_graph_views SET selected_canonical_output_sha256=repeat('a',64) WHERE graph_view_id=$1`, graphViewID), owned(`UPDATE network_flow_graph_views SET selected_canonical_output_sha256=(SELECT canonical_output_sha256 FROM graph_projection_results WHERE projection_result_id=selected_projection_result_id) WHERE graph_view_id=$1`, graphViewID)},
		{"invalid failure", owned(`UPDATE network_flow_graph_views SET last_failure_code='network_flow_unsupported_failure',last_failed_at=updated_at WHERE graph_view_id=$1`, graphViewID), owned(`UPDATE network_flow_graph_views SET last_failure_code=NULL,last_failed_at=NULL WHERE graph_view_id=$1`, graphViewID)},
		{"unknown payload member", func(t testing.TB) { jobtest.SetPayloadMember(t, harness.Pool, fixtureJobID, "unknown", true) },
			func(t testing.TB) { jobtest.RemovePayloadMember(t, harness.Pool, fixtureJobID, "unknown") }},
		{"contradictory worker", func(t testing.TB) {
			jobtest.SetHandlerName(t, harness.Pool, fixtureJobID, "network_flow_activity.unknown_worker")
		}, func(t testing.TB) { jobtest.SetHandlerName(t, harness.Pool, fixtureJobID, GraphViewWorkerKind) }},
		{"invalid proof", owned(`UPDATE extension_job_commit_proofs SET terminal_result_sha256=repeat('a',64) WHERE job_id=$1`, fixtureJobID), owned(`UPDATE extension_job_commit_proofs SET terminal_result_sha256=$2 WHERE job_id=$1`, fixtureJobID, proofDigest)},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			fixture.change(t)
			defer fixture.restore(t)
			check(true)
		})
	}
	check(false)
	resourcePath := collectionPath + "/" + graphViewID
	for index, name := range []string{"Renamed", "  Renamed  "} {
		base := 1
		if index == 1 {
			base = 2
		}
		httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPatch, resourcePath, map[string]any{"schema_id": "cartulary.network_flow.graph_view_rename_request.v2", "client_txn_id": []string{"cutover-rename", "cutover-noop"}[index], "base_graph_view_version": base, "display_name": name}, mutationOptions...), http.StatusOK)
		check(false)
	}
	refreshed := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, resourcePath+"/refresh", map[string]any{"schema_id": "cartulary.network_flow.graph_view_refresh_request.v1", "client_txn_id": "cutover-refresh", "base_graph_view_version": 2}, mutationOptions...), http.StatusAccepted)["data"].(map[string]any)
	waitForNetworkFlowJob(t, harness.Server.HTTP.URL, adminLogin, refreshed["job"].(map[string]any)["job_id"].(string), "succeeded")
	check(false)
	httptestx.RequireNoContent(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodDelete, resourcePath, map[string]any{"schema_id": "cartulary.network_flow.graph_view_retire_request.v1", "client_txn_id": "cutover-retire", "base_graph_view_version": 3}, mutationOptions...))
	check(false)
	// This is the exact owner-defined compacted tombstone shape, including erased
	// handler payload and idempotency metadata. Proofs and route receipts remain.
	jobtest.CompactJob(t, harness.Pool, fixtureJobID)
	check(false)
	receipttest.SetResponseMember(t, harness.Pool, receipt, "schema_id", "cartulary.network_flow.graph_view_accepted.v3")
	check(true)
}

func mustJSON(t testing.TB, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
func execCutoverFixture(t testing.TB, pool *pgxpool.Pool, query string, args []any) {
	t.Helper()
	count := 1
	if strings.Contains(query, "$2") {
		count = 2
	}
	if _, err := pool.Exec(context.Background(), query, args[:count]...); err != nil {
		t.Fatal(err)
	}
}
func savedGraphCutoverBytes(t testing.TB, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	result := map[string]string{}
	for _, table := range []string{"network_flow_graph_views", "graph_projection_results", "graph_projection_result_vertices", "graph_projection_result_edges", "route_idempotency", "jobs", "extension_job_commit_proofs", "extension_state_metadata", "extension_migration_ledger"} {
		var raw string
		query := `SELECT COALESCE(jsonb_agg(row ORDER BY row::text),'[]'::jsonb)::text FROM (SELECT to_jsonb(t) AS row FROM ` + pgx.Identifier{table}.Sanitize() + ` t) rows`
		if err := pool.QueryRow(context.Background(), query).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		result[table] = raw
	}
	return result
}
