package workbook_test

import (
	"context"
	"io"
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	assessmenttest "github.com/JochiRaider/cartulary/internal/modules/assessments/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	projectiontest "github.com/JochiRaider/cartulary/internal/modules/projections/testsupport"
	envelopetest "github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestWorkbook_AllDiscoveredBaseSurfacesQueryEmptyIncident(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-all-surfaces-empty", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-all-surfaces-empty-incident",
		"incident_key":  "IR-WORKBOOK-EMPTY",
		"title":         "Workbook empty surface query",
	})
	incidentID := incident["incident_id"].(string)

	resp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/view-schemas",
		nil,
		httptestx.WithCookies(adminLogin.Session),
	)
	body := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
	rawSchemas := body["data"].(map[string]any)["view_schemas"].([]any)
	// Independent public expectations catch omissions shared by discovery and its registry.
	wantIDs := []string{
		"cartulary.view.assessments.v1",
		"cartulary.view.comm_log.v1",
		"cartulary.view.decisions.v1",
		"cartulary.view.evidence.v1",
		"cartulary.view.findings.v1",
		"cartulary.view.forensic_keywords.v1",
		"cartulary.view.handoff.v1",
		"cartulary.view.hosts.v1",
		"cartulary.view.identities.v1",
		"cartulary.view.indicators.v1",
		"cartulary.view.investigative_queries.v1",
		"cartulary.view.lesson.v1",
		"cartulary.view.notes.v1",
		"cartulary.view.parties.v1",
		"cartulary.view.status_review.v1",
		"cartulary.view.task_requests.v1",
		"cartulary.view.timeline.v2",
	}
	if len(rawSchemas) != len(wantIDs) {
		t.Fatalf("discovery returned %d view schemas, want %d", len(rawSchemas), len(wantIDs))
	}

	gotIDs := make([]string, 0, len(rawSchemas))
	for _, rawSchema := range rawSchemas {
		viewSchemaID := rawSchema.(map[string]any)["view_schema_id"].(string)
		gotIDs = append(gotIDs, viewSchemaID)

		singleResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet,
			harness.Server.HTTP.URL+"/api/v1/view-schemas/"+viewSchemaID, nil,
			httptestx.WithCookies(adminLogin.Session))
		singleData := httptestx.RequireSuccessData(t, singleResp, http.StatusOK)
		if singleData["view_schema_id"] != viewSchemaID {
			t.Fatalf("singleton for %s returned wrong identity: %#v", viewSchemaID, singleData)
		}
		if fields, ok := singleData["fields"].([]any); !ok || len(fields) == 0 {
			t.Fatalf("singleton for %s has no fields: %#v", viewSchemaID, singleData)
		}
		if viewSchemaID == "cartulary.view.parties.v1" && singleData["surface_kind"] != "system_view" {
			t.Fatalf("Parties singleton has wrong surface kind: %#v", singleData)
		}

		queryResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/views/"+viewSchemaID+"/query",
			map[string]any{},
			httptestx.WithCookies(adminLogin.Session),
		)
		queryBody := httptestx.RequireSuccessEnvelope(t, queryResp, http.StatusOK)
		data := queryBody["data"].(map[string]any)
		if data["view_schema_id"] != viewSchemaID {
			t.Fatalf("query for %s returned wrong view_schema_id: %#v", viewSchemaID, data)
		}
		if data["incident_id"] != incidentID {
			t.Fatalf("query for %s returned wrong incident_id: %#v", viewSchemaID, data)
		}
		if rows := data["rows"].([]any); len(rows) != 0 {
			t.Fatalf("expected empty %s rows, got %#v", viewSchemaID, rows)
		}
		paging := queryBody["meta"].(map[string]any)["paging"].(map[string]any)
		if paging["limit"] != float64(100) || paging["has_more"] != false || paging["next_cursor"] != nil {
			t.Fatalf("expected terminal default paging for %s, got %#v", viewSchemaID, paging)
		}
	}

	if !reflect.DeepEqual(gotIDs, wantIDs) {
		t.Fatalf("unexpected discovered ids:\ngot  %v\nwant %v", gotIDs, wantIDs)
	}
	unsupported := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/view-schemas/cartulary.view.hypotheses.v1", nil,
		httptestx.WithCookies(adminLogin.Session))
	httptestx.ReadResponseBody(t, unsupported, http.StatusNotFound)
}

func TestWorkbook_AllRegisteredSurfacesHaveCreateAdmission_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-all-surfaces-create-admission", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-all-surfaces-create-admission-incident",
		"incident_key":  "IR-WORKBOOK-CREATE-ADMISSION",
		"title":         "Workbook create admission coverage",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	resources := viewschema.ListPublicResources()
	if len(resources) == 0 {
		t.Fatal("machine view-schema registry is empty")
	}
	for index, resource := range resources {
		t.Run(resource.ViewSchemaID, func(t *testing.T) {
			response := doWorkbookJSON(t, harness, adminLogin, http.MethodPost, incidentID, resource.ViewSchemaID, uuid.Nil, map[string]any{
				"client_txn_id": "txn-workbook-create-admission-" + resource.ViewSchemaID + "-" + string(rune('a'+index)),
			})
			switch response.StatusCode {
			case http.StatusCreated:
				data := httptestx.RequireSuccessEnvelope(t, response, http.StatusCreated)["data"].(map[string]any)
				if data["view_schema_id"] != resource.ViewSchemaID {
					t.Fatalf("create admission for %s returned wrong surface: %#v", resource.ViewSchemaID, data)
				}
			case http.StatusBadRequest:
				body := httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_mutation_payload")
				details := httptestx.RequireErrorDetails(t, body)
				if details["reason_code"] == "unknown_view_schema" || details["reason_code"] == "unsupported_view_schema" {
					t.Fatalf("registered create surface %s reached an unmapped dispatcher: %#v", resource.ViewSchemaID, body)
				}
			default:
				t.Fatalf("registered create surface %s returned status %d body=%#v", resource.ViewSchemaID, response.StatusCode, httptestx.ReadJSONBody(t, response))
			}
		})
	}
}

func TestWorkbook_ProjectionBackedQueryRouteUsesCommonBoundaryBehavior(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-projection-query-boundary", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-projection-query-boundary-incident",
		"incident_key":  "IR-WORKBOOK-PROJECTION-QUERY",
		"title":         "Workbook projection query boundary",
	})
	incidentID := incident["incident_id"].(string)
	queryURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID + "/views/" + artifacts.NotesViewSchemaID + "/query"

	unauthenticated := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, queryURL, map[string]any{})
	httptestx.RequireErrorEnvelope(t, unauthenticated, http.StatusUnauthorized, "session_required")

	invalidSort := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		queryURL,
		map[string]any{"sort": []map[string]any{{"field_key": "timeline.date_entered", "direction": "asc"}}},
		httptestx.WithCookies(adminLogin.Session),
	)
	httptestx.RequireErrorEnvelope(t, invalidSort, http.StatusBadRequest, "invalid_view_query")

	valid := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		queryURL,
		map[string]any{"limit": 1},
		httptestx.WithCookies(adminLogin.Session),
	)
	body := httptestx.RequireSuccessEnvelope(t, valid, http.StatusOK)
	data := body["data"].(map[string]any)
	if data["view_schema_id"] != artifacts.NotesViewSchemaID || data["incident_id"] != incidentID {
		t.Fatalf("projection-backed query returned wrong route identity: %#v", data)
	}
	paging := body["meta"].(map[string]any)["paging"].(map[string]any)
	if paging["limit"] != float64(1) || paging["has_more"] != false || paging["next_cursor"] != nil {
		t.Fatalf("projection-backed query did not use common paging metadata: %#v", paging)
	}
}

func TestWorkbook_CoordinationDefaultQueryReturnsCreatedRows(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-coordination-default-query", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-coordination-default-query-incident",
		"incident_key":  "IR-WORKBOOK-COORD-QUERY",
		"title":         "Workbook coordination default query",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	tests := []struct {
		name          string
		viewSchemaID  string
		body          map[string]any
		wantField     string
		wantValue     any
		requireFields func(testing.TB, map[string]any)
	}{
		{
			name:         "comm_log",
			viewSchemaID: artifacts.CommLogViewSchemaID,
			body: map[string]any{
				"client_txn_id":               "txn-workbook-default-query-comm",
				"comm_log.comm_type":          "briefing",
				"comm_log.audience":           "leadership",
				"comm_log.channel_or_meeting": "Bridge",
				"comm_log.summary":            "Default query comm log",
			},
			wantField: "comm_log.summary",
			wantValue: "Default query comm log",
			requireFields: func(t testing.TB, row map[string]any) {
				t.Helper()
				requireNonEmptyCellValue(t, row, "comm_log.timestamp_utc")
				requireCollectionItemCount(t, row, "comm_log.decision_ids", 0)
				requireCollectionItemCount(t, row, "comm_log.action_task_ids", 0)
				requireCollectionItemCount(t, row, "comm_log.audience_party_ids", 0)
				requireCollectionItemCount(t, row, "comm_log.attendee_party_ids", 0)
				requireCellValue(t, row, "comm_log.next_report_at", nil)
				requireCellValue(t, row, "comm_log.privilege_tag", nil)
			},
		},
		{
			name:         "handoff",
			viewSchemaID: artifacts.HandoffViewSchemaID,
			body: map[string]any{
				"client_txn_id":                  "txn-workbook-default-query-handoff",
				"handoff.incoming_owner_user_id": adminUserID.String(),
				"handoff.current_state_summary":  "Default query handoff",
			},
			wantField: "handoff.current_state_summary",
			wantValue: "Default query handoff",
			requireFields: func(t testing.TB, row map[string]any) {
				t.Helper()
				requireNonEmptyCellValue(t, row, "handoff.timestamp_utc")
				requireCellValue(t, row, "handoff.outgoing_owner_user_id", adminUserID.String())
				requireCollectionItemCount(t, row, "handoff.open_task_ids", 0)
				requireCollectionItemCount(t, row, "handoff.open_decision_ids", 0)
				requireCollectionItemCount(t, row, "handoff.open_risk_refs", 0)
				requireCellValue(t, row, "handoff.next_checks", nil)
				requireCellValue(t, row, "handoff.acknowledged_at", nil)
			},
		},
		{
			name:         "status_review",
			viewSchemaID: artifacts.StatusReviewViewSchemaID,
			body: map[string]any{
				"client_txn_id":                       "txn-workbook-default-query-status",
				"status_review.current_state_summary": "Default query status review",
			},
			wantField: "status_review.current_state_summary",
			wantValue: "Default query status review",
			requireFields: func(t testing.TB, row map[string]any) {
				t.Helper()
				requireNonEmptyCellValue(t, row, "status_review.timestamp_utc")
				requireCellValue(t, row, "status_review.review_owner_user_id", adminUserID.String())
				requireCollectionItemCount(t, row, "status_review.blocked_task_ids", 0)
				requireCollectionItemCount(t, row, "status_review.pending_evidence_ids", 0)
				requireCollectionItemCount(t, row, "status_review.open_decision_ids", 0)
				requireCellValue(t, row, "status_review.active_risks_summary", nil)
				requireCellValue(t, row, "status_review.next_report_at", nil)
			},
		},
		{
			name:         "lesson",
			viewSchemaID: artifacts.LessonViewSchemaID,
			body: map[string]any{
				"client_txn_id":  "txn-workbook-default-query-lesson",
				"lesson.summary": "Default query lesson",
			},
			wantField: "lesson.summary",
			wantValue: "Default query lesson",
			requireFields: func(t testing.TB, row map[string]any) {
				t.Helper()
				requireNonEmptyCellValue(t, row, "lesson.timestamp_utc")
				requireCellValue(t, row, "lesson.owner_user_id", adminUserID.String())
				requireCellValue(t, row, "lesson.closure_state", "open")
				requireCollectionItemCount(t, row, "lesson.follow_up_task_ids", 0)
				requireCollectionItemCount(t, row, "lesson.evidence_refs", 0)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			created := requireWorkbookCreate(t, harness, adminLogin, incidentID, tc.viewSchemaID, tc.body)
			createdRow := created["row"].(map[string]any)
			recordID := storesupport.MustUUID(t, createdRow["record_id"].(string))
			requireCellValue(t, createdRow, tc.wantField, tc.wantValue)

			queryURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/" + tc.viewSchemaID + "/query"
			query := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{})
			data := query["data"].(map[string]any)
			if data["view_schema_id"] != tc.viewSchemaID {
				t.Fatalf("default query for %s returned wrong view_schema_id: %#v", tc.viewSchemaID, data)
			}
			row := findResponseRow(t, responseRows(query), recordID)
			requireDefaultVisibleCells(t, tc.viewSchemaID, row)
			requireCellValue(t, row, tc.wantField, tc.wantValue)
			tc.requireFields(t, row)
		})
	}
}

func TestWorkbook_QueryPaginationContract(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-query-pagination", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-query-pagination-incident",
		"incident_key":  "IR-WORKBOOK-PAGING",
		"title":         "Workbook query pagination",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	hostA := uuid.New()
	hostB := uuid.New()
	hostC := uuid.New()
	seedHostForPaging(t, harness, incidentID, adminUserID, hostA, "Alpha")
	seedHostForPaging(t, harness, incidentID, adminUserID, hostB, "Bravo")
	seedHostForPaging(t, harness, incidentID, adminUserID, hostC, "Charlie")

	queryURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/" + entitycontract.HostsViewSchemaID + "/query"
	sortByName := []map[string]any{{"field_key": "host.display_name", "direction": "asc"}}
	first := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"limit": 1,
		"sort":  sortByName,
	})
	firstRows := responseRows(first)
	if len(firstRows) != 1 || firstRows[0]["record_id"] != hostA.String() {
		t.Fatalf("expected first page host A, got %#v", firstRows)
	}
	firstPaging := responsePaging(first)
	if firstPaging["limit"] != float64(1) || firstPaging["has_more"] != true || firstPaging["next_cursor"] == nil {
		t.Fatalf("expected first page cursor, got %#v", firstPaging)
	}
	cursor := firstPaging["next_cursor"].(string)

	second := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"cursor_token": cursor,
		"sort":         sortByName,
	})
	secondPaging := responsePaging(second)
	if secondPaging["limit"] != float64(1) || secondPaging["has_more"] != true || secondPaging["next_cursor"] == nil {
		t.Fatalf("expected continuation to reuse limit 1, got %#v", secondPaging)
	}
	if rows := responseRows(second); len(rows) != 1 || rows[0]["record_id"] != hostB.String() {
		t.Fatalf("expected second page host B, got %#v", rows)
	}

	terminal := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"cursor_token": secondPaging["next_cursor"].(string),
		"sort":         sortByName,
	})
	terminalPaging := responsePaging(terminal)
	if terminalPaging["limit"] != float64(1) || terminalPaging["has_more"] != false || terminalPaging["next_cursor"] != nil {
		t.Fatalf("expected terminal continuation, got %#v", terminalPaging)
	}
	if rows := responseRows(terminal); len(rows) != 1 || rows[0]["record_id"] != hostC.String() {
		t.Fatalf("expected terminal page host C, got %#v", rows)
	}

	for name, body := range map[string]map[string]any{
		"changed limit":    {"cursor_token": cursor, "limit": 2, "sort": sortByName},
		"changed sort":     {"cursor_token": cursor, "sort": []map[string]any{{"field_key": "host.display_name", "direction": "desc"}}},
		"changed group_by": {"cursor_token": cursor, "sort": sortByName, "group_by": "host.host_state"},
	} {
		t.Run(name, func(t *testing.T) {
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, queryURL, body, httptestx.WithCookies(adminLogin.Session))
			errBody := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_view_query")
			if details := errBody["error"].(map[string]any)["details"].(map[string]any); details["reason_code"] != "cursor_query_mismatch" {
				t.Fatalf("expected cursor_query_mismatch, got %#v", details)
			}
		})
	}

	zero := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"filters": []map[string]any{{"field_key": "host.location", "op": "eq", "arg": map[string]any{"value": "missing-location"}}},
	})
	if rows := responseRows(zero); len(rows) != 0 {
		t.Fatalf("expected zero-match page, got %#v", rows)
	}
	zeroPaging := responsePaging(zero)
	if zeroPaging["limit"] != float64(100) || zeroPaging["has_more"] != false || zeroPaging["next_cursor"] != nil {
		t.Fatalf("expected zero-match terminal paging, got %#v", zeroPaging)
	}

	grouped := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"limit":    1,
		"sort":     sortByName,
		"group_by": "host.host_state",
	})
	groupedRows := responseRows(grouped)
	if len(groupedRows) != 1 {
		t.Fatalf("expected grouping page size to count rows only, got %#v", groupedRows)
	}
	if groupedRows[0]["group_values"].(map[string]any)["host.host_state"] != "canonical" {
		t.Fatalf("expected full row group_values, got %#v", groupedRows[0])
	}

	for name, sort := range map[string][]map[string]any{
		"numeric duplicate sort": {{"field_key": "host.linked_event_count", "direction": "desc"}},
		"null duplicate sort":    {{"field_key": "host.location", "direction": "asc"}},
	} {
		t.Run(name, func(t *testing.T) {
			pageOne := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{"limit": 1, "sort": sort})
			pageOneRows := responseRows(pageOne)
			pageOneCursor, ok := responsePaging(pageOne)["next_cursor"].(string)
			if len(pageOneRows) != 1 || !ok {
				t.Fatalf("first duplicate-value page = %#v, paging=%#v", pageOneRows, responsePaging(pageOne))
			}
			pageTwo := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{"cursor_token": pageOneCursor, "sort": sort})
			pageTwoRows := responseRows(pageTwo)
			if len(pageTwoRows) != 1 || pageTwoRows[0]["record_id"] == pageOneRows[0]["record_id"] {
				t.Fatalf("duplicate-value keyset did not advance: first=%#v second=%#v", pageOneRows, pageTwoRows)
			}
		})
	}
}

func TestWorkbook_QueryCursorContinuationUsesLiveRows(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-query-live-cursor", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-query-live-cursor-incident",
		"incident_key":  "IR-WORKBOOK-LIVE-CURSOR",
		"title":         "Workbook query live cursor",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	hostA := uuid.New()
	hostC := uuid.New()
	hostD := uuid.New()
	seedHostForPaging(t, harness, incidentID, adminUserID, hostA, "Alpha")
	seedHostForPaging(t, harness, incidentID, adminUserID, hostC, "Charlie")
	seedHostForPaging(t, harness, incidentID, adminUserID, hostD, "Delta")

	queryURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/" + entitycontract.HostsViewSchemaID + "/query"
	sortByName := []map[string]any{{"field_key": "host.display_name", "direction": "asc"}}
	pageOne := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"limit": 1,
		"sort":  sortByName,
	})
	cursor := responsePaging(pageOne)["next_cursor"].(string)

	hostB := uuid.New()
	seedHostForPaging(t, harness, incidentID, adminUserID, hostB, "Bravo")
	updateHostDisplayNameForPaging(t, harness, hostC, "Zulu", 2)

	pageTwo := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"cursor_token": cursor,
		"sort":         sortByName,
	})
	pageTwoRows := responseRows(pageTwo)
	if len(pageTwoRows) != 1 || pageTwoRows[0]["record_id"] != hostB.String() {
		t.Fatalf("expected live continuation to include inserted host B as second row, got %#v", pageTwoRows)
	}
	if got := pageTwoRows[0]["cells"].(map[string]any)["host.display_name"].(map[string]any)["value"]; got != "Bravo" {
		t.Fatalf("expected live display name Bravo, got %#v", pageTwoRows[0])
	}

	pageThree := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"cursor_token": responsePaging(pageTwo)["next_cursor"].(string),
		"sort":         sortByName,
	})
	pageThreeRows := responseRows(pageThree)
	if len(pageThreeRows) != 1 || pageThreeRows[0]["record_id"] != hostD.String() {
		t.Fatalf("expected live continuation to return host D as third row, got %#v", pageThreeRows)
	}
	if responsePaging(pageThree)["has_more"] != true {
		t.Fatalf("expected cursor chain to continue to updated host C, got %#v", responsePaging(pageThree))
	}

	pageFour := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"cursor_token": responsePaging(pageThree)["next_cursor"].(string),
		"sort":         sortByName,
	})
	pageFourRows := responseRows(pageFour)
	if len(pageFourRows) != 1 || pageFourRows[0]["record_id"] != hostC.String() {
		t.Fatalf("expected live continuation to return updated host C as final row, got %#v", pageFourRows)
	}
	if responsePaging(pageFour)["has_more"] != false {
		t.Fatalf("expected cursor chain to terminate, got %#v", responsePaging(pageFour))
	}

	fresh := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{"sort": sortByName})
	freshIDs := rowIDs(responseRows(fresh))
	wantFresh := []string{hostA.String(), hostB.String(), hostD.String(), hostC.String()}
	if !reflect.DeepEqual(freshIDs, wantFresh) {
		t.Fatalf("fresh query did not reflect live ordering:\ngot  %v\nwant %v", freshIDs, wantFresh)
	}
	freshC := findResponseRow(t, responseRows(fresh), hostC)
	if freshC["row_version"] != float64(2) {
		t.Fatalf("expected fresh host C row_version 2, got %#v", freshC)
	}
}

func TestWorkbook_QueryCursorRejectsTampering(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-query-cursor-tamper", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-query-cursor-tamper-incident",
		"incident_key":  "IR-WORKBOOK-CURSOR-TAMPER",
		"title":         "Workbook query cursor tamper",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	hostA := uuid.New()
	hostB := uuid.New()
	seedHostForPaging(t, harness, incidentID, adminUserID, hostA, "Alpha")
	seedHostForPaging(t, harness, incidentID, adminUserID, hostB, "Bravo")

	queryURL := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/views/" + entitycontract.HostsViewSchemaID + "/query"
	sortByName := []map[string]any{{"field_key": "host.display_name", "direction": "asc"}}
	pageOne := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{
		"limit": 1,
		"sort":  sortByName,
	})
	cursor := responsePaging(pageOne)["next_cursor"].(string)

	tamperedCursor := tamperCursor(t, cursor)
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, queryURL, map[string]any{
		"cursor_token": tamperedCursor,
		"sort":         sortByName,
	}, httptestx.WithCookies(adminLogin.Session))
	errBody := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_view_query")
	if details := errBody["error"].(map[string]any)["details"].(map[string]any); details["reason_code"] != "invalid_cursor_token" {
		t.Fatalf("expected invalid_cursor_token, got %#v", details)
	}

	fresh := queryWorkbook(t, harness, adminLogin, queryURL, map[string]any{"sort": sortByName})
	if rows := responseRows(fresh); len(rows) != 2 {
		t.Fatalf("expected fresh query after expiry to succeed, got %#v", rows)
	}
}

func TestCoordinationProjectionQueries_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook-seeded-surfaces", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-workbook-seeded-surfaces-incident",
		"incident_key":  "IR-WORKBOOK-SEEDED",
		"title":         "Workbook seeded surface query",
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))

	seeds := []struct {
		viewSchemaID string
		recordType   string
		createBody   func() map[string]any
		insertChild  func(recordID uuid.UUID)
		filter       map[string]any
		sortField    string
		groupBy      string
		wantField    string
		wantValue    any
	}{
		{
			viewSchemaID: "cartulary.view.evidence.v1",
			recordType:   "evidence",
			insertChild: func(recordID uuid.UUID) {
				execSeed(t, harness, `
INSERT INTO evidence (record_id, incident_id, title, lifecycle_state, upload_state, requested_at)
VALUES ($1, $2, 'Endpoint triage image', 'received', 'complete', '2026-04-24T10:00:00Z')
`, recordID, incidentID)
				projectiontest.RefreshRows(t, harness.DB, "cartulary.view.evidence.v1", recordID)
			},
			filter:    eqFilter("evidence.lifecycle_state", "received"),
			wantField: "evidence.title",
			wantValue: "Endpoint triage image",
		},
		{
			viewSchemaID: "cartulary.view.notes.v1",
			recordType:   "artifact",
			insertChild: func(recordID uuid.UUID) {
				execSeed(t, harness, `
INSERT INTO artifacts (record_id, incident_id, artifact_type, title, body, created_by_user_id)
VALUES ($1, $2, 'note', 'Analyst note', 'needle appears here', $3)
`, recordID, incidentID, adminUserID)
				projectiontest.RefreshRows(t, harness.DB, "cartulary.view.notes.v1", recordID)
			},
			filter:    map[string]any{"field_key": "note.full_text", "op": "full_text", "arg": map[string]any{"query": "needle"}},
			wantField: "note.title",
			wantValue: "Analyst note",
		},
		{
			viewSchemaID: "cartulary.view.assessments.v1",
			recordType:   "assessment",
			insertChild: func(recordID uuid.UUID) {
				subjectID := uuid.New()
				envelopetest.SeedRecordEnvelope(t, harness.DB, incidentID, adminUserID, subjectID, "host")
				execSeed(t, harness, `
INSERT INTO hosts (
    record_id, incident_id, display_name, host_state, row_version,
    created_at, updated_at, created_by_user_id, updated_by_user_id
)
SELECT r.record_id, r.incident_id, 'Assessment subject', 'canonical', r.row_version,
       r.created_at, r.updated_at, r.created_by_user_id, r.updated_by_user_id
  FROM records r
 WHERE r.record_id = $1
`, subjectID)
				confidence := 80
				assessmenttest.InsertAssessment(t, harness.DB, assessmenttest.Assessment{
					RecordID: recordID, IncidentID: incidentID, SubjectID: subjectID, SubjectType: "host",
					State: "confirmed", Confidence: &confidence, Rationale: "Seeded test assessment rationale.", AssessedBy: adminUserID,
				})
				projectiontest.RefreshRows(t, harness.DB, "cartulary.view.assessments.v1", recordID)
			},
			filter:    eqFilter("assessment.assessment_state", "confirmed"),
			wantField: "assessment.confidence_band",
			wantValue: "high",
		},
		{
			viewSchemaID: "cartulary.view.task_requests.v1",
			recordType:   "task_request",
			insertChild: func(recordID uuid.UUID) {
				execSeed(t, harness, `
INSERT INTO task_requests (record_id, incident_id, title, status, priority, updated_at)
VALUES ($1, $2, 'Collect firewall logs', 'open', 'high', '2026-04-24T11:00:00Z')
`, recordID, incidentID)
				projectiontest.RefreshRows(t, harness.DB, "cartulary.view.task_requests.v1", recordID)
			},
			filter:    eqFilter("task.status", "open"),
			wantField: "task.title",
			wantValue: "Collect firewall logs",
		},
		{
			viewSchemaID: "cartulary.view.decisions.v1",
			recordType:   "decision",
			insertChild: func(recordID uuid.UUID) {
				execSeed(t, harness, `
INSERT INTO decisions (record_id, incident_id, summary, status, decision_type, decided_at)
VALUES ($1, $2, 'Contain workstation', 'approved', 'containment', '2026-04-24T12:00:00Z')
`, recordID, incidentID)
				projectiontest.RefreshRows(t, harness.DB, "cartulary.view.decisions.v1", recordID)
			},
			filter:    eqFilter("decision.status", "approved"),
			wantField: "decision.summary",
			wantValue: "Contain workstation",
		},
		{
			viewSchemaID: "cartulary.view.parties.v1",
			recordType:   "party",
			createBody: func() map[string]any {
				return map[string]any{
					"client_txn_id":      "txn-workbook-query-parties-create",
					"party.display_name": "Acme Legal",
					"party.party_kind":   "organization",
				}
			},
			filter:    prefixFilter("party.display_name", "acme"),
			wantField: "party.party_kind",
			wantValue: "organization",
		},
		{
			viewSchemaID: "cartulary.view.comm_log.v1",
			recordType:   "artifact",
			createBody: func() map[string]any {
				return map[string]any{
					"client_txn_id":               "txn-workbook-query-comm-create",
					"comm_log.comm_type":          "briefing",
					"comm_log.audience":           "leadership",
					"comm_log.channel_or_meeting": "Bridge",
					"comm_log.summary":            "Initial update",
				}
			},
			filter:    eqFilter("comm_log.comm_type", "briefing"),
			sortField: "comm_log.timestamp_day",
			groupBy:   "comm_log.comm_type",
			wantField: "comm_log.summary",
			wantValue: "Initial update",
		},
		{
			viewSchemaID: "cartulary.view.handoff.v1",
			recordType:   "artifact",
			createBody: func() map[string]any {
				return map[string]any{
					"client_txn_id":                  "txn-workbook-query-handoff-create",
					"handoff.incoming_owner_user_id": adminUserID.String(),
					"handoff.current_state_summary":  "Night shift takes containment",
				}
			},
			filter:    eqFilter("handoff.ack_state", "pending"),
			sortField: "handoff.timestamp_day",
			groupBy:   "handoff.incoming_owner_user_id",
			wantField: "handoff.current_state_summary",
			wantValue: "Night shift takes containment",
		},
		{
			viewSchemaID: "cartulary.view.status_review.v1",
			recordType:   "artifact",
			createBody: func() map[string]any {
				return map[string]any{
					"client_txn_id":                       "txn-workbook-query-status-create",
					"status_review.current_state_summary": "Containment in progress",
					"status_review.timestamp_utc":         "2026-04-24T15:00:00Z",
				}
			},
			filter:    map[string]any{"field_key": "status_review.timestamp_day", "op": "eq", "arg": map[string]any{"value": "2026-04-24"}},
			sortField: "status_review.next_report_day",
			groupBy:   "status_review.review_owner_user_id",
			wantField: "status_review.current_state_summary",
			wantValue: "Containment in progress",
		},
		{
			viewSchemaID: "cartulary.view.lesson.v1",
			recordType:   "artifact",
			createBody: func() map[string]any {
				return map[string]any{
					"client_txn_id":  "txn-workbook-query-lesson-create",
					"lesson.summary": "Preserve VPN logs earlier",
				}
			},
			filter:    eqFilter("lesson.closure_state", "open"),
			sortField: "lesson.timestamp_day",
			groupBy:   "lesson.closure_state",
			wantField: "lesson.summary",
			wantValue: "Preserve VPN logs earlier",
		},
	}

	for _, seed := range seeds {
		t.Run(seed.viewSchemaID, func(t *testing.T) {
			recordID := uuid.New()
			if seed.createBody == nil {
				seedRecordEnvelope(t, harness, incidentID, adminUserID, recordID, seed.recordType)
				seed.insertChild(recordID)
			} else {
				resp := httptestx.DoJSON(t, http.DefaultClient,
					http.MethodPost,
					harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/"+seed.viewSchemaID+"/rows",
					seed.createBody(),
					httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
					httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
				)
				data := httptestx.RequireSuccessEnvelope(t, resp, http.StatusCreated)["data"].(map[string]any)
				recordID = storesupport.MustUUID(t, data["row"].(map[string]any)["record_id"].(string))
			}

			queryBody := map[string]any{"filters": []map[string]any{seed.filter}}
			if seed.sortField != "" {
				queryBody["sort"] = []map[string]any{{"field_key": seed.sortField, "direction": "asc"}}
			}
			if seed.groupBy != "" {
				queryBody["group_by"] = seed.groupBy
			}
			resp := httptestx.DoJSON(t, http.DefaultClient,
				http.MethodPost,
				harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/"+seed.viewSchemaID+"/query",
				queryBody,
				httptestx.WithCookies(adminLogin.Session),
			)
			if resp.StatusCode != http.StatusOK {
				payload, _ := io.ReadAll(resp.Body)
				t.Fatalf("unexpected status for %s: %d %s", seed.viewSchemaID, resp.StatusCode, string(payload))
			}
			body := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
			rows := body["data"].(map[string]any)["rows"].([]any)
			if len(rows) != 1 {
				t.Fatalf("expected one %s row, got %#v", seed.viewSchemaID, rows)
			}
			row := rows[0].(map[string]any)
			if row["record_id"] != recordID.String() {
				t.Fatalf("unexpected record_id for %s: %#v", seed.viewSchemaID, row)
			}
			cells := row["cells"].(map[string]any)
			if got := cells[seed.wantField].(map[string]any)["value"]; got != seed.wantValue {
				t.Fatalf("unexpected %s value: got %#v want %#v", seed.wantField, got, seed.wantValue)
			}
			if seed.groupBy != "" {
				groupValues := row["group_values"].(map[string]any)
				if _, ok := groupValues[seed.groupBy]; !ok {
					t.Fatalf("expected group_values to include %s, got %#v", seed.groupBy, groupValues)
				}
			}
		})
	}
}

func seedRecordEnvelope(t testing.TB, harness *appsupport.ServerHarness, incidentID uuid.UUID, actorID uuid.UUID, recordID uuid.UUID, recordType string) {
	t.Helper()
	envelopetest.InsertEnvelope(t, harness.DB, envelopetest.Envelope{RecordID: recordID, IncidentID: incidentID, RecordType: recordType, CreatedBy: actorID})
}

func execSeed(t testing.TB, harness *appsupport.ServerHarness, sql string, args ...any) {
	t.Helper()
	if _, err := harness.DB.ExecContext(context.Background(), sql, args...); err != nil {
		t.Fatalf("seed query failed: %v", err)
	}
}

func eqFilter(fieldKey string, value any) map[string]any {
	return map[string]any{"field_key": fieldKey, "op": "eq", "arg": map[string]any{"value": value}}
}

func prefixFilter(fieldKey string, value string) map[string]any {
	return map[string]any{"field_key": fieldKey, "op": "prefix", "arg": map[string]any{"value": value}}
}

func seedHostForPaging(t testing.TB, harness *appsupport.ServerHarness, incidentID uuid.UUID, actorID uuid.UUID, recordID uuid.UUID, displayName string) {
	t.Helper()
	envelopetest.InsertEnvelope(t, harness.DB, envelopetest.Envelope{RecordID: recordID, IncidentID: incidentID, RecordType: "host", CreatedBy: actorID})
	execSeed(t, harness, `
INSERT INTO hosts (
    record_id, incident_id, display_name, hostname, host_state, row_version,
    created_at, updated_at, created_by_user_id, updated_by_user_id
)
SELECT r.record_id, r.incident_id, $2, lower($2), 'canonical', r.row_version,
       r.created_at, r.updated_at, r.created_by_user_id, r.updated_by_user_id
  FROM records r
 WHERE r.record_id = $1
`, recordID, displayName)
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", recordID)
}

func updateHostDisplayNameForPaging(t testing.TB, harness *appsupport.ServerHarness, recordID uuid.UUID, displayName string, rowVersion int64) {
	t.Helper()
	ctx := context.Background()
	tx, err := harness.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin host paging update: %v", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()
	envelopetest.AdvanceRecord(t, tx, envelopetest.Advance{RecordID: recordID, RowVersion: rowVersion})
	if _, err := tx.ExecContext(ctx, `
UPDATE hosts h
   SET display_name = $2,
       row_version = r.row_version,
       updated_at = r.updated_at,
       updated_by_user_id = r.updated_by_user_id
  FROM records r
 WHERE h.record_id = $1
   AND r.record_id = h.record_id
`, recordID, displayName); err != nil {
		t.Fatalf("update host paging source: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit host paging update: %v", err)
	}
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", recordID)
}

func queryWorkbook(t testing.TB, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, queryURL string, body map[string]any) map[string]any {
	t.Helper()
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, queryURL, body, httptestx.WithCookies(login.Session))
	return httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
}

func responseRows(envelope map[string]any) []map[string]any {
	rawRows := envelope["data"].(map[string]any)["rows"].([]any)
	rows := make([]map[string]any, 0, len(rawRows))
	for _, rawRow := range rawRows {
		rows = append(rows, rawRow.(map[string]any))
	}
	return rows
}

func responsePaging(envelope map[string]any) map[string]any {
	return envelope["meta"].(map[string]any)["paging"].(map[string]any)
}

func rowIDs(rows []map[string]any) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row["record_id"].(string))
	}
	return ids
}

func findResponseRow(t testing.TB, rows []map[string]any, recordID uuid.UUID) map[string]any {
	t.Helper()
	for _, row := range rows {
		if row["record_id"] == recordID.String() {
			return row
		}
	}
	t.Fatalf("row %s not found in %#v", recordID, rows)
	return nil
}

func requireDefaultVisibleCells(t testing.TB, viewSchemaID string, row map[string]any) {
	t.Helper()
	resource, ok := viewschema.LookupPublicResource(viewSchemaID)
	if !ok {
		t.Fatalf("missing public view schema resource %s", viewSchemaID)
	}
	cells := row["cells"].(map[string]any)
	for _, field := range resource.Fields {
		if field.DefaultHidden {
			continue
		}
		if _, ok := cells[field.FieldKey]; !ok {
			t.Fatalf("%s default-visible field %s missing from row %#v", viewSchemaID, field.FieldKey, row)
		}
	}
}
