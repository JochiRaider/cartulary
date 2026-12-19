package savedviews_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/storetest"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/savedviews"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	timelineroutetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/routetest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/viewquery"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestSavedViewCreateDefaults_Unit(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "saved_view_query-savedviews-u-8-02", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-saved_view_query-u-8-02-incident",
		"incident_key":  "IR-U802",
		"title":         "Workbook query saved views",
	})
	incidentID := incident["incident_id"].(string)

	viewerID := flowtest.SeedLocalUserFlags(t, harness.DB, "saved_view_query-u802-viewer@example.test", "SavedViewQuery U802 Viewer", "SavedViewQueryU802Viewer1!", false, false, true)
	viewerLogin := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "saved_view_query-u802-viewer@example.test", "SavedViewQueryU802Viewer1!", nil)
	otherID := flowtest.SeedActor(t, harness.DB, flowtest.ActorAttributes{Email: "saved_view_query-u802-other@example.test", DisplayName: "SavedViewQuery U802 Other"}).ID.String()
	scenariotest.CreateMembership(t, harness.Server, adminLogin, incidentID, map[string]any{
		"client_txn_id": "txn-saved_view_query-u-8-02-viewer-membership",
		"user_id":       viewerID,
		"role":          "viewer",
	})

	emptyList := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views",
		nil,
		httptestx.WithCookies(viewerLogin.Session),
	)
	emptyBody := httptestx.RequireSuccessEnvelope(t, emptyList, http.StatusOK)
	if views := emptyBody["data"].(map[string]any)["saved_views"].([]any); len(views) != 0 {
		t.Fatalf("fresh incident must list no saved views, got %#v", views)
	}

	createResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views",
		map[string]any{
			"view_schema_id": timeline.TimelineViewSchemaID,
			"display_name":   "  My triage view  ",
			"query_json": map[string]any{
				"filters": []any{
					map[string]any{
						"field_key": "timeline.tags",
						"op":        "contains_any",
						"arg": map[string]any{
							"values": []any{"beta", "alpha", "alpha"},
						},
					},
				},
			},
			"layout_json": map[string]any{},
		},
		httptestx.WithCookies(viewerLogin.Session, viewerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, viewerLogin.CSRF.Value),
	)
	created := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	if created["scope"] != "private" {
		t.Fatalf("omitted scope must default to private, got %#v", created)
	}
	if created["owner_user_id"] != viewerID || created["view_schema_id"] != timeline.TimelineViewSchemaID {
		t.Fatalf("unexpected saved-view identity binding: %#v", created)
	}
	requireCanonicalQueryJSON(t, created["query_json"].(map[string]any), nil)
	requireDefaultLayoutJSON(t, created["layout_json"].(map[string]any))
	requireStoredSavedViewMatchesResource(t, harness.DB, created)
	requireScalarViewSchemaIDColumn(t, harness.DB)
	if _, err := harness.DB.ExecContext(
		context.Background(),
		`UPDATE saved_views SET created_at = $2::timestamptz, updated_at = $2::timestamptz WHERE saved_view_id = $1::uuid`,
		created["saved_view_id"].(string),
		"2026-05-14T14:00:00Z",
	); err != nil {
		t.Fatalf("set created saved-view ordering timestamp: %v", err)
	}

	systemResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views",
		map[string]any{
			"view_schema_id": timeline.TimelineViewSchemaID,
			"display_name":   "System through ordinary route",
			"scope":          "system",
			"query_json":     map[string]any{},
		},
		httptestx.WithCookies(viewerLogin.Session, viewerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, viewerLogin.CSRF.Value),
	)
	errBody := httptestx.RequireErrorEnvelope(t, systemResp, http.StatusBadRequest, "invalid_mutation_payload")
	requireSavedViewErrorDetails(t, errBody, "scope", "system_scope_forbidden")
	if got := countSavedViewsByName(t, harness.DB, incidentID, "System through ordinary route"); got != 0 {
		t.Fatalf("ordinary system create must not persist a saved view, got %d rows", got)
	}

	seedSavedView(t, harness.DB, "00000000-0000-0000-0000-000000008201", incidentID, timeline.TimelineViewSchemaID, "shared", "Shared newest", adminID.String(), "2026-05-14T16:00:00Z")
	seedSavedView(t, harness.DB, "00000000-0000-0000-0000-000000008202", incidentID, timeline.TimelineViewSchemaID, "system", "System same time A", "", "2026-05-14T15:00:00Z")
	seedSavedView(t, harness.DB, "00000000-0000-0000-0000-000000008203", incidentID, timeline.TimelineViewSchemaID, "shared", "Shared same time B", adminID.String(), "2026-05-14T15:00:00Z")
	seedSavedView(t, harness.DB, "00000000-0000-0000-0000-000000008204", incidentID, timeline.TimelineViewSchemaID, "private", "Other private hidden", otherID, "2026-05-14T17:00:00Z")

	firstPage := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views?limit=2",
		nil,
		httptestx.WithCookies(viewerLogin.Session),
	)
	firstBody := httptestx.RequireSuccessEnvelope(t, firstPage, http.StatusOK)
	firstData := firstBody["data"].(map[string]any)
	firstViews := firstData["saved_views"].([]any)
	if got := savedViewNames(firstViews); !reflect.DeepEqual(got, []string{"Shared newest", "System same time A"}) {
		t.Fatalf("unexpected first page ordering/visibility: got %v views=%#v", got, firstViews)
	}
	paging := firstBody["meta"].(map[string]any)["paging"].(map[string]any)
	cursor, _ := paging["next_cursor"].(string)
	if paging["has_more"] != true || strings.TrimSpace(cursor) == "" {
		t.Fatalf("expected bounded first page cursor, got %#v", paging)
	}

	nextPage := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views?cursor_token="+url.QueryEscape(cursor),
		nil,
		httptestx.WithCookies(viewerLogin.Session),
	)
	nextBody := httptestx.RequireSuccessEnvelope(t, nextPage, http.StatusOK)
	nextViews := nextBody["data"].(map[string]any)["saved_views"].([]any)
	if got := savedViewNames(nextViews); !reflect.DeepEqual(got, []string{"Shared same time B", "My triage view"}) {
		t.Fatalf("unexpected second page ordering/visibility: got %v views=%#v", got, nextViews)
	}

	adminList := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views?limit=10",
		nil,
		httptestx.WithCookies(adminLogin.Session),
	)
	adminBody := httptestx.RequireSuccessEnvelope(t, adminList, http.StatusOK)
	if got := savedViewNames(adminBody["data"].(map[string]any)["saved_views"].([]any)); !reflect.DeepEqual(got, []string{"Other private hidden", "Shared newest", "System same time A", "Shared same time B", "My triage view"}) {
		t.Fatalf("admin list must include incident private saved views in deterministic order, got %v", got)
	}

	replayDifferentIncident := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/incidents/00000000-0000-0000-0000-000000008299/saved-views?cursor_token="+url.QueryEscape(cursor),
		nil,
		httptestx.WithCookies(viewerLogin.Session),
	)
	// REQ-01-704 / REQ-01-707: an incident the caller cannot see conceals the
	// replay before the cursor is read; a visible incident classifies the
	// foreign cursor binding (AC-151).
	httptestx.RequireErrorEnvelope(t, replayDifferentIncident, http.StatusNotFound, "saved_view_not_found")
	otherIncidentID := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-saved_view_query-u-8-02-other-incident",
		"incident_key":  "IR-U802-OTHER",
		"title":         "Workbook query saved views other",
	})["incident_id"].(string)
	scenariotest.CreateMembership(t, harness.Server, adminLogin, otherIncidentID, map[string]any{
		"client_txn_id": "txn-saved_view_query-u-8-02-other-viewer-membership",
		"user_id":       viewerID,
		"role":          "viewer",
	})
	replayVisibleIncident := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+otherIncidentID+"/saved-views?cursor_token="+url.QueryEscape(cursor),
		nil,
		httptestx.WithCookies(viewerLogin.Session),
	)
	httptestx.RequireErrorEnvelope(t, replayVisibleIncident, http.StatusBadRequest, "invalid_pagination_request")

	emptyDefaultsResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views",
		map[string]any{
			"view_schema_id": timeline.TimelineViewSchemaID,
			"display_name":   "Empty query defaults",
			"query_json":     map[string]any{},
		},
		httptestx.WithCookies(viewerLogin.Session, viewerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, viewerLogin.CSRF.Value),
	)
	emptyCreated := httptestx.RequireSuccessEnvelope(t, emptyDefaultsResp, http.StatusCreated)["data"].(map[string]any)
	requireEmptyCanonicalQueryJSON(t, emptyCreated["query_json"].(map[string]any))
	requireDefaultLayoutJSON(t, emptyCreated["layout_json"].(map[string]any))
	requireStoredSavedViewMatchesResource(t, harness.DB, emptyCreated)

	invalidCases := map[string]struct {
		displayName string
		queryJSON   map[string]any
		layoutJSON  map[string]any
		field       string
		reasonCode  string
	}{
		"group by null": {
			displayName: "Invalid group by null",
			queryJSON:   map[string]any{"group_by": nil},
			field:       "query_json.group_by",
			reasonCode:  "invalid_group_by",
		},
		"query sort record id": {
			displayName: "Invalid query sort record id",
			queryJSON: map[string]any{
				"sort": []any{map[string]any{"field_key": "record_id", "direction": "asc"}},
			},
			field:      "query_json.sort[0].field_key",
			reasonCode: "forbidden_field",
		},
		"query filter row version": {
			displayName: "Invalid query filter row version",
			queryJSON: map[string]any{
				"filters": []any{map[string]any{"field_key": "row_version", "op": "eq", "arg": map[string]any{"value": 1}}},
			},
			field:      "query_json.filters[0].field_key",
			reasonCode: "forbidden_field",
		},
		"query group by record id": {
			displayName: "Invalid query group by record id",
			queryJSON:   map[string]any{"group_by": "record_id"},
			field:       "query_json.group_by",
			reasonCode:  "forbidden_field",
		},
		"layout column order record id": {
			displayName: "Invalid layout column order record id",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["column_order"] = []any{"record_id"} }),
			field:       "layout_json.column_order[0]",
			reasonCode:  "forbidden_field",
		},
		"layout hidden row version": {
			displayName: "Invalid layout hidden row version",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["hidden_field_keys"] = []any{"row_version"} }),
			field:       "layout_json.hidden_field_keys[0]",
			reasonCode:  "forbidden_field",
		},
		"layout width record id": {
			displayName: "Invalid layout width record id",
			queryJSON:   map[string]any{},
			layoutJSON: savedViewLayoutWith(t, func(layout map[string]any) {
				layout["column_widths"] = []any{map[string]any{"field_key": "record_id", "width_px": 160}}
			}),
			field:      "layout_json.column_widths[0].field_key",
			reasonCode: "forbidden_field",
		},
		"layout width row version": {
			displayName: "Invalid layout width row version",
			queryJSON:   map[string]any{},
			layoutJSON: savedViewLayoutWith(t, func(layout map[string]any) {
				layout["column_widths"] = []any{map[string]any{"field_key": "row_version", "width_px": 160}}
			}),
			field:      "layout_json.column_widths[0].field_key",
			reasonCode: "forbidden_field",
		},
		"layout inspector open state": {
			displayName: "Invalid layout inspector open state",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["inspector_open"] = true }),
			field:       "layout_json.inspector_open",
			reasonCode:  "unknown_field",
		},
		"layout inspector active panel": {
			displayName: "Invalid layout inspector active panel",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["active_panel"] = "history" }),
			field:       "layout_json.active_panel",
			reasonCode:  "unknown_field",
		},
		"layout inspector preview state": {
			displayName: "Invalid layout inspector preview state",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["preview_state"] = map[string]any{"record_id": "row-1"} }),
			field:       "layout_json.preview_state",
			reasonCode:  "unknown_field",
		},
		"layout inspector local form state": {
			displayName: "Invalid layout inspector local form state",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["local_form_state"] = map[string]any{"dirty": true} }),
			field:       "layout_json.local_form_state",
			reasonCode:  "unknown_field",
		},
		"layout inspector stale confirmation state": {
			displayName: "Invalid layout inspector stale confirmation state",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["stale_confirmation_state"] = map[string]any{"delete": true} }),
			field:       "layout_json.stale_confirmation_state",
			reasonCode:  "unknown_field",
		},
		"layout inspector rollback previews": {
			displayName: "Invalid layout inspector rollback previews",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["rollback_previews"] = []any{"row-1"} }),
			field:       "layout_json.rollback_previews",
			reasonCode:  "unknown_field",
		},
		"layout inspector merge plans": {
			displayName: "Invalid layout inspector merge plans",
			queryJSON:   map[string]any{},
			layoutJSON:  savedViewLayoutWith(t, func(layout map[string]any) { layout["merge_plans"] = []any{"row-1"} }),
			field:       "layout_json.merge_plans",
			reasonCode:  "unknown_field",
		},
	}
	for name, testCase := range invalidCases {
		t.Run(name, func(t *testing.T) {
			body := map[string]any{
				"view_schema_id": timeline.TimelineViewSchemaID,
				"display_name":   testCase.displayName,
				"query_json":     testCase.queryJSON,
			}
			if testCase.layoutJSON != nil {
				body["layout_json"] = testCase.layoutJSON
			}
			resp := httptestx.DoJSON(
				t, http.DefaultClient,
				http.MethodPost,
				harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views",
				body,
				httptestx.WithCookies(viewerLogin.Session, viewerLogin.CSRF),
				httptestx.WithHeader(authn.CSRFHeaderName, viewerLogin.CSRF.Value),
			)
			errBody := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_mutation_payload")
			requireSavedViewErrorDetails(t, errBody, testCase.field, testCase.reasonCode)
			if got := countSavedViewsByName(t, harness.DB, incidentID, testCase.displayName); got != 0 {
				t.Fatalf("invalid saved-view create must not persist %q, got %d rows", testCase.displayName, got)
			}
		})
	}
}

func TestSavedViewCreateEvolvesAdditiveHiddenFields_Unit(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "saved_view_query-savedviews-layout-evolution-u-8-02", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-saved_view_query-layout-evolution-incident",
		"incident_key":  "IR-U802-LAYOUT-EVOLUTION",
		"title":         "Workbook query saved-view layout evolution",
	})
	incidentID := incident["incident_id"].(string)

	testCases := []struct {
		name         string
		viewSchemaID string
		fieldKey     string
	}{
		{
			name:         "Legacy host layout",
			viewSchemaID: "cartulary.view.hosts.v1",
			fieldKey:     "host.reusable_identifiers",
		},
		{
			name:         "Legacy identity layout",
			viewSchemaID: "cartulary.view.identities.v1",
			fieldKey:     "identity.reusable_identifiers",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			legacyLayout := savedViewLayoutForSchemaWith(t, testCase.viewSchemaID, func(layout map[string]any) {
				layout["column_order"] = removeLayoutField(t, layout["column_order"], testCase.fieldKey)
				layout["hidden_field_keys"] = removeLayoutField(t, layout["hidden_field_keys"], testCase.fieldKey)
			})

			created := createSavedViewHTTP(
				t,
				harness.Server.HTTP.URL,
				incidentID,
				adminLogin.Session,
				adminLogin.CSRF,
				map[string]any{
					"view_schema_id": testCase.viewSchemaID,
					"display_name":   testCase.name,
					"query_json":     map[string]any{},
					"layout_json":    legacyLayout,
				},
			)

			createdLayout := created["layout_json"].(map[string]any)
			if order := stringSliceFromAny(createdLayout["column_order"]); !contains(order, testCase.fieldKey) {
				t.Fatalf("normalized column_order must include %q, got %v", testCase.fieldKey, order)
			}
			if hidden := stringSliceFromAny(createdLayout["hidden_field_keys"]); !contains(hidden, testCase.fieldKey) {
				t.Fatalf("normalized hidden_field_keys must include %q, got %v", testCase.fieldKey, hidden)
			}
			requireStoredSavedViewMatchesResource(t, harness.DB, created)
		})
	}
}

func TestSavedViewSystemFixtureRouteUnavailableByDefault_Unit(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	fixtureBody := map[string]any{
		"view_schema_id": timeline.TimelineViewSchemaID,
		"display_name":   "  Harness system view  ",
		"query_json":     map[string]any{},
		"layout_json":    map[string]any{},
	}

	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "savedviews-system-fixture-unregistered", TestRouteMode: appserver.TestRouteModeDisabled})
	unregisteredResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/test/incidents/00000000-0000-0000-0000-000000008901/saved-views/system",
		fixtureBody,
		httptestx.WithHeader(httpapi.TestRouteTokenHeader, httptestx.TestRouteToken),
	)
	httptestx.ReadResponseBody(t, unregisteredResp, http.StatusNotFound)
}

func TestSavedViewSystemFixtureRoute_Unit(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{
		Prefix:           "savedviews-system-fixture",
		AdditionalRoutes: []httpapi.RouteRegistrar{savedviews.RegisterTestRoutes()},
		TestRouteMode:    appserver.TestRouteModeHarnessOwned,
	})
	adminLogin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-savedviews-system-fixture-incident",
		"incident_key":  "IR-U802-SYSTEM",
		"title":         "Workbook query system saved-view fixture",
	})
	incidentID := incident["incident_id"].(string)
	route := harness.Server.HTTP.URL + "/api/v1/test/incidents/" + incidentID + "/saved-views/system"
	fixtureBody := map[string]any{
		"view_schema_id": timeline.TimelineViewSchemaID,
		"display_name":   "  Harness system view  ",
		"query_json":     map[string]any{},
		"layout_json":    map[string]any{},
	}

	missingTokenResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, route, fixtureBody)
	httptestx.RequireErrorEnvelope(t, missingTokenResp, http.StatusForbidden, "test_route_forbidden")

	// The guard still decides first; then a malformed incident identifier
	// receives the enveloped incident_not_found, never a plain-text 404, and
	// creates no row (Core 01 AC-617).
	malformedRoute := harness.Server.HTTP.URL + "/api/v1/test/incidents/not-a-uuid/saved-views/system"
	httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, malformedRoute, fixtureBody), http.StatusForbidden, "test_route_forbidden")
	malformed := httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, malformedRoute, fixtureBody,
		httptestx.WithHeader(httpapi.TestRouteTokenHeader, httptestx.TestRouteToken)), http.StatusNotFound, "incident_not_found")
	if details := malformed["error"].(map[string]any)["details"].(map[string]any); len(details) != 0 {
		t.Fatalf("malformed incident details = %v", details)
	}

	createResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		route,
		fixtureBody,
		httptestx.WithHeader(httpapi.TestRouteTokenHeader, httptestx.TestRouteToken),
	)
	created := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	if created["scope"] != "system" || created["owner_user_id"] != nil || created["display_name"] != "Harness system view" {
		t.Fatalf("unexpected system fixture resource: %#v", created)
	}
	requireEmptyCanonicalQueryJSON(t, created["query_json"].(map[string]any))
	requireDefaultLayoutJSON(t, created["layout_json"].(map[string]any))
	requireStoredSavedViewMatchesResource(t, harness.DB, created)

	visible := visibleSavedViewByName(t, harness.Server.HTTP.URL, incidentID, adminLogin.Session, "Harness system view")
	if visible["saved_view_id"] != created["saved_view_id"] || visible["scope"] != "system" {
		t.Fatalf("system fixture must be visible through ordinary listing: created=%#v visible=%#v", created, visible)
	}
}

func TestSavedViewOpenAPICreateInputIsLenient_Unit(t *testing.T) {
	document := contracttest.OpenAPIDocument(t)
	schemas := objectAt(t, objectAt(t, document, "components"), "schemas")

	createRequest := schemaAt(t, schemas, "SavedViewCreateRequest")
	createProps := objectAt(t, createRequest, "properties")
	queryRef := stringAt(t, objectAt(t, createProps, "query_json"), "$ref")
	if queryRef != "#/components/schemas/SavedViewCreateQueryJSON" {
		t.Fatalf("create query_json must use create-input schema, got %q", queryRef)
	}
	layoutRef := stringAt(t, objectAt(t, createProps, "layout_json"), "$ref")
	if layoutRef != "#/components/schemas/SavedViewCreateLayoutJSON" {
		t.Fatalf("create layout_json must use create-input schema, got %q", layoutRef)
	}

	createQuery := schemaAt(t, schemas, "SavedViewCreateQueryJSON")
	if required, ok := createQuery["required"]; ok {
		t.Fatalf("create query_json must not require sort or filters, got required=%#v", required)
	}
	createQueryProps := objectAt(t, createQuery, "properties")
	if _, ok := createQueryProps["sort"]; !ok {
		t.Fatal("create query_json must still declare optional sort")
	}
	if _, ok := createQueryProps["filters"]; !ok {
		t.Fatal("create query_json must still declare optional filters")
	}
	groupBy := objectAt(t, createQueryProps, "group_by")
	if stringAt(t, groupBy, "type") != "string" {
		t.Fatalf("create group_by must be string-only and non-nullable, got %#v", groupBy)
	}

	resourceQuery := schemaAt(t, schemas, "SavedViewQueryJSON")
	requireStringSet(t, resourceQuery["required"], []string{"sort", "filters"})

	createLayout := schemaAt(t, schemas, "SavedViewCreateLayoutJSON")
	variants, ok := createLayout["oneOf"].([]any)
	if !ok || len(variants) != 2 {
		t.Fatalf("create layout_json must allow empty request object or current layout, got %#v", createLayout)
	}
	emptyVariant, ok := variants[0].(map[string]any)
	if !ok || emptyVariant["maxProperties"] != float64(0) {
		t.Fatalf("create layout_json first variant must be {}, got %#v", variants[0])
	}
	fullVariant, ok := variants[1].(map[string]any)
	if !ok || fullVariant["$ref"] != "#/components/schemas/SavedViewLayoutJSON" {
		t.Fatalf("create layout_json second variant must be canonical layout ref, got %#v", variants[1])
	}

	resourceLayout := schemaAt(t, schemas, "SavedViewLayoutJSON")
	requireStringSet(t, resourceLayout["required"], []string{"layout_schema_id", "column_order", "hidden_field_keys", "column_widths", "frozen_through_field_key"})
}

func TestSavedViewScopeVocabulary_Unit(t *testing.T) {
	for _, value := range []string{"private", "shared", "system"} {
		scope, ok := savedviews.ParseScope(value)
		if !ok || string(scope) != value {
			t.Fatalf("expected scope %q to parse, got %q ok=%v", value, scope, ok)
		}
	}
	for _, value := range []string{"team", "Team", "PRIVATE", "", " private ", "incident"} {
		if scope, ok := savedviews.ParseScope(value); ok {
			t.Fatalf("obsolete or non-canonical scope %q parsed as %q", value, scope)
		}
	}
	for name, body := range map[string]string{
		"null scope":    `{"view_schema_id":"cartulary.view.timeline.v2","display_name":"View","query_json":{},"scope":null}`,
		"obsolete team": `{"view_schema_id":"cartulary.view.timeline.v2","display_name":"View","query_json":{},"scope":"team"}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, apiErr := savedviews.DecodeCreateRequest(strings.NewReader(body))
			if apiErr == nil {
				t.Fatal("expected invalid saved-view create request")
			}
			if apiErr.Code != "invalid_mutation_payload" || apiErr.Details["field"] != "scope" {
				t.Fatalf("unexpected scope validation error: %#v", apiErr)
			}
		})
	}
}

func TestSavedViewPatchContract_Unit(t *testing.T) {
	harness := storetest.StartStore(t, "saved_view_query-savedviews-u-8-04")
	admin := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "saved_view_query-u804-admin@example.test", DisplayName: "SavedViewQuery U804 Admin"})
	incident := storetest.CreateIncidentInStore(
		t, harness.Incidents, admin,
		"txn-saved_view_query-u-8-04-incident", "IR-U804", "Workbook query saved-view patch",
	)

	incidentID := incident.Incident.ID
	owner := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "saved_view_query-u804-owner@example.test", DisplayName: "SavedViewQuery U804 Owner"})
	storesupport.CreateMembershipInStore(
		t, harness.DB, admin, incidentID, owner,
		"txn-saved_view_query-u-8-04-owner-membership", "viewer",
	)

	createRequest, apiErr := savedviews.DecodeCreateRequest(strings.NewReader(`{
		"view_schema_id":"cartulary.view.timeline.v2",
		"display_name":"Analyst triage",
		"query_json":{},
		"layout_json":{}
	}`))
	if apiErr != nil {
		t.Fatalf("decode create request: %#v", apiErr)
	}
	store := savedviews.NewStore(harness.DB)
	createdAt := time.Date(2026, 5, 14, 14, 0, 0, 0, time.UTC)
	created, err := store.Create(context.Background(), owner, incidentID, createRequest, createdAt)
	if err != nil {
		t.Fatalf("create saved view through store: %v", err)
	}

	patchRequest := decodeSavedViewPatchMap(t, created.ViewSchemaID, map[string]any{
		"base_saved_view_version": 1,
		"display_name":            "  Analyst triage shared  ",
		"scope":                   "shared",
		"query_json": map[string]any{
			"filters": []any{map[string]any{"field_key": "timeline.tags", "op": "contains_any", "arg": map[string]any{"values": []any{"beta", "alpha", "alpha"}}}},
			"sort":    []any{},
		},
		"layout_json": savedViewLayoutWith(t, func(layout map[string]any) {
			layout["column_widths"] = []any{map[string]any{"field_key": "timeline.activity_synopsis_text", "width_px": 240}}
		}),
	})
	patchedAt := createdAt.Add(5 * time.Minute)
	patched, err := store.Patch(context.Background(), owner, "viewer", incidentID, created.SavedViewID, patchRequest, patchedAt)
	if err != nil {
		t.Fatalf("patch saved view through store: %v", err)
	}
	if patched.DisplayName != "Analyst triage shared" || patched.Scope != savedviews.ScopeShared {
		t.Fatalf("patch did not normalize mutable fields: %#v", patched)
	}
	if patched.SavedViewVersion != created.SavedViewVersion+1 || !patched.UpdatedAt.Equal(patchedAt) {
		t.Fatalf("material patch must advance version and updated_at once: before=%#v after=%#v", created, patched)
	}
	var patchedQuery map[string]any
	if err := json.Unmarshal(patched.QueryJSON, &patchedQuery); err != nil {
		t.Fatalf("decode patched query: %v", err)
	}
	requireCanonicalQueryJSON(t, patchedQuery, nil)

	noOpRequest := decodeSavedViewPatchMap(t, patched.ViewSchemaID, map[string]any{
		"base_saved_view_version": 2,
		"display_name":            "Analyst triage shared",
		"scope":                   "shared",
		"query_json": map[string]any{
			"sort":    []any{},
			"filters": []any{map[string]any{"field_key": "timeline.tags", "op": "contains_any", "arg": map[string]any{"values": []any{"alpha", "beta"}}}},
		},
		"layout_json": savedViewLayoutWith(t, func(layout map[string]any) {
			layout["column_widths"] = []any{map[string]any{"field_key": "timeline.activity_synopsis_text", "width_px": 240}}
		}),
	})
	noOp, err := store.Patch(context.Background(), owner, "viewer", incidentID, patched.SavedViewID, noOpRequest, patchedAt.Add(time.Hour))
	if err != nil {
		t.Fatalf("no-op patch through store: %v", err)
	}
	if noOp.SavedViewVersion != patched.SavedViewVersion || !noOp.UpdatedAt.Equal(patched.UpdatedAt) {
		t.Fatalf("structural no-op advanced version or timestamp: before=%#v after=%#v", patched, noOp)
	}

	staleRequest := noOpRequest
	staleRequest.BaseSavedViewVersion = 1
	_, err = store.Patch(context.Background(), owner, "viewer", incidentID, patched.SavedViewID, staleRequest, patchedAt.Add(2*time.Hour))
	var conflict *savedviews.SavedViewVersionConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("stale saved-view patch got %v want SavedViewVersionConflictError", err)
	}
	if conflict.BaseSavedViewVersion != 1 || conflict.CurrentSavedViewVersion != 2 {
		t.Fatalf("unexpected saved-view conflict details: %#v", conflict)
	}

	for name, body := range map[string]string{
		"incident id":    `{"base_saved_view_version":2,"incident_id":"` + incidentID.String() + `"}`,
		"saved view id":  `{"base_saved_view_version":2,"saved_view_id":"` + created.SavedViewID.String() + `"}`,
		"view schema id": `{"base_saved_view_version":2,"view_schema_id":"` + timeline.TimelineViewSchemaID + `"}`,
		"owner":          `{"base_saved_view_version":2,"owner_user_id":"` + owner.ID.String() + `"}`,
		"created at":     `{"base_saved_view_version":2,"created_at":"2026-05-14T15:00:00Z"}`,
		"updated at":     `{"base_saved_view_version":2,"updated_at":"2026-05-14T15:00:00Z"}`,
		"version":        `{"base_saved_view_version":2,"saved_view_version":3}`,
		"unknown":        `{"base_saved_view_version":2,"bogus":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, apiErr := savedviews.DecodePatchRequest(strings.NewReader(body), timeline.TimelineViewSchemaID)
			if apiErr == nil || apiErr.Code != "invalid_mutation_payload" {
				t.Fatalf("expected invalid_mutation_payload for %s, got %#v", name, apiErr)
			}
		})
	}
}

func TestSavedViewLifecyclePersistence_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "saved_view_query-savedviews-i-8-01", TestRouteMode: appserver.TestRouteModeDisabled})
	adminLogin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-saved_view_query-i-8-01-incident",
		"incident_key":  "IR-I801",
		"title":         "Workbook query saved-view lifecycle",
	})
	incidentID := incident["incident_id"].(string)
	incidentUUID := storesupport.MustUUID(t, incidentID)
	adminUUID := adminID

	ownerID := flowtest.SeedLocalUserFlags(t, harness.DB, "saved_view_query-i801-owner@example.test", "SavedViewQuery I801 Owner", "SavedViewQueryI801Owner1!", false, false, true)
	peerID := flowtest.SeedLocalUserFlags(t, harness.DB, "saved_view_query-i801-peer@example.test", "SavedViewQuery I801 Peer", "SavedViewQueryI801Peer1!", false, false, true)
	scenariotest.CreateMembership(t, harness.Server, adminLogin, incidentID, map[string]any{"client_txn_id": "txn-saved_view_query-i-8-01-owner-membership", "user_id": ownerID, "role": "viewer"})
	scenariotest.CreateMembership(t, harness.Server, adminLogin, incidentID, map[string]any{"client_txn_id": "txn-saved_view_query-i-8-01-peer-membership", "user_id": peerID, "role": "viewer"})
	ownerLogin := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "saved_view_query-i801-owner@example.test", "SavedViewQueryI801Owner1!", nil)
	peerLogin := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, "saved_view_query-i801-peer@example.test", "SavedViewQueryI801Peer1!", nil)

	timelineOne := timelineroutetest.CreateRow(t, harness.Server, adminLogin, incidentID, map[string]any{"client_txn_id": "txn-saved_view_query-i-8-01-row-one", "timeline.activity_synopsis_text": "Saved-view delete keeps records"})
	timelineTwo := timelineroutetest.CreateRow(t, harness.Server, adminLogin, incidentID, map[string]any{"client_txn_id": "txn-saved_view_query-i-8-01-row-two", "timeline.activity_synopsis_text": "Saved-view delete keeps linked records"})
	recordOneID := storesupport.MustUUID(t, timelineOne["row"].(map[string]any)["record_id"].(string))
	recordTwoID := storesupport.MustUUID(t, timelineTwo["row"].(map[string]any)["record_id"].(string))
	linktest.SeedRecordLink(t, harness.DB, incidentUUID, adminUUID, uuid.MustParse("00000000-0000-0000-0000-000000008151"), recordOneID, recordTwoID, "references_record", "manual", nil)
	linktest.SeedRecordTag(t, harness.DB, incidentUUID, adminUUID, uuid.MustParse("00000000-0000-0000-0000-000000008152"), recordOneID, "saved-view-filter")
	evidenceResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/views/cartulary.view.evidence.v1/rows",
		map[string]any{"client_txn_id": "txn-saved_view_query-i-8-01-evidence", "evidence.title": "Saved-view delete keeps evidence"},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireSuccessEnvelope(t, evidenceResp, http.StatusCreated)

	beforeCounts := savedViewUnderlyingCounts(t, harness.DB, incidentID)
	appserver.SetClockFixed(t, harness.Server, time.Date(2026, 5, 14, 15, 0, 0, 0, time.UTC))
	created := createSavedViewHTTP(t, harness.Server.HTTP.URL, incidentID, ownerLogin.Session, ownerLogin.CSRF, map[string]any{
		"view_schema_id": timeline.TimelineViewSchemaID,
		"display_name":   "  Owner private  ",
		"query_json": map[string]any{
			"filters": []any{map[string]any{"field_key": "timeline.tags", "op": "contains_any", "arg": map[string]any{"values": []any{"Beta", "alpha", "ALPHA"}}}},
		},
		"layout_json": map[string]any{},
	})
	requireCanonicalQueryJSON(t, created["query_json"].(map[string]any), nil)
	requireDefaultLayoutJSON(t, created["layout_json"].(map[string]any))

	appserver.SetClockFixed(t, harness.Server, time.Date(2026, 5, 14, 15, 5, 0, 0, time.UTC))
	patched := patchSavedViewHTTP(t, harness.Server.HTTP.URL, incidentID, created["saved_view_id"].(string), ownerLogin.Session, ownerLogin.CSRF, map[string]any{
		"base_saved_view_version": int64FromResource(t, created, "saved_view_version"),
		"display_name":            " Shared triage ",
		"scope":                   "shared",
		"query_json": map[string]any{
			"sort":    []any{},
			"filters": []any{map[string]any{"field_key": "timeline.tags", "op": "contains_any", "arg": map[string]any{"values": []any{"Beta", "alpha", "ALPHA", "ß\u0301"}}}, map[string]any{"field_key": "timeline.full_text", "op": "full_text", "arg": map[string]any{"query": "İSTANBUL ΐ"}}},
		},
		"layout_json": savedViewLayoutWith(t, func(layout map[string]any) {
			layout["column_widths"] = []any{map[string]any{"field_key": "timeline.activity_synopsis_text", "width_px": 240}}
		}),
	})
	if patched["display_name"] != "Shared triage" || patched["scope"] != "shared" {
		t.Fatalf("patch did not persist normalized public fields: %#v", patched)
	}
	if int64FromResource(t, patched, "saved_view_version") != int64FromResource(t, created, "saved_view_version")+1 {
		t.Fatalf("patch did not advance saved_view_version exactly once: before=%#v after=%#v", created, patched)
	}
	if patched["updated_at"] == created["updated_at"] {
		t.Fatalf("material patch did not refresh updated_at: before=%#v after=%#v", created, patched)
	}
	requireStoredSavedViewMatchesResource(t, harness.DB, patched)

	noOp := patchSavedViewHTTP(t, harness.Server.HTTP.URL, incidentID, created["saved_view_id"].(string), ownerLogin.Session, ownerLogin.CSRF, map[string]any{
		"base_saved_view_version": int64FromResource(t, patched, "saved_view_version"),
		"display_name":            "Shared triage",
		"scope":                   "shared",
		"query_json": map[string]any{
			"filters": []any{map[string]any{"field_key": "timeline.tags", "op": "contains_any", "arg": map[string]any{"values": []any{"alpha", "beta", "ß\u0301"}}}, map[string]any{"field_key": "timeline.full_text", "op": "full_text", "arg": map[string]any{"query": "İSTANBUL ΐ"}}},
			"sort":    []any{},
		},
		"layout_json": patched["layout_json"],
	})
	if int64FromResource(t, noOp, "saved_view_version") != int64FromResource(t, patched, "saved_view_version") || noOp["updated_at"] != patched["updated_at"] {
		t.Fatalf("route no-op advanced saved_view_version or updated_at: before=%#v after=%#v", patched, noOp)
	}

	staleResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPatch,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views/"+created["saved_view_id"].(string),
		map[string]any{"base_saved_view_version": 1, "display_name": "stale overwrite"},
		httptestx.WithCookies(ownerLogin.Session, ownerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, ownerLogin.CSRF.Value),
	)
	staleBody := httptestx.RequireErrorEnvelope(t, staleResp, http.StatusConflict, "saved_view_version_conflict")
	staleDetails := staleBody["error"].(map[string]any)["details"].(map[string]any)
	if staleDetails["base_saved_view_version"] != float64(1) || staleDetails["current_saved_view_version"] != float64(2) {
		t.Fatalf("unexpected stale conflict details: %#v", staleDetails)
	}

	peerPatch := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPatch,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views/"+created["saved_view_id"].(string),
		map[string]any{"base_saved_view_version": int64FromResource(t, patched, "saved_view_version"), "display_name": "peer overwrite"},
		httptestx.WithCookies(peerLogin.Session, peerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, peerLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, peerPatch, http.StatusForbidden, "authorization_denied")

	duplicate := createSavedViewHTTP(t, harness.Server.HTTP.URL, incidentID, peerLogin.Session, peerLogin.CSRF, map[string]any{
		"view_schema_id": patched["view_schema_id"],
		"display_name":   "Peer duplicate from visible shared",
		"scope":          "private",
		"query_json":     patched["query_json"],
		"layout_json":    patched["layout_json"],
	})
	if duplicate["saved_view_id"] == patched["saved_view_id"] || duplicate["owner_user_id"] != peerID {
		t.Fatalf("duplicate must be a new ordinary saved view owned by caller: source=%#v duplicate=%#v", patched, duplicate)
	}
	if !reflect.DeepEqual(duplicate["query_json"], patched["query_json"]) || !reflect.DeepEqual(duplicate["layout_json"], patched["layout_json"]) {
		t.Fatalf("duplicate must persist normalized source query/layout copy:\nsource=%#v\nduplicate=%#v", patched, duplicate)
	}

	systemID := "00000000-0000-0000-0000-000000008153"
	seedSavedView(t, harness.DB, systemID, incidentID, timeline.TimelineViewSchemaID, "system", "System visible source", "", "2026-05-14T15:10:00Z")
	// All three persisted queries, including a peer's duplicate and the
	// system fixture, must already be canonical on reload from jsonb.
	rows, readErr := harness.DB.QueryContext(t.Context(), `SELECT view_schema_id,query_json FROM saved_views WHERE incident_id=$1`, incidentID)
	if readErr != nil {
		t.Fatal(readErr)
	}
	defer rows.Close()
	seen := 0
	for rows.Next() {
		var schema string
		var raw json.RawMessage
		if err := rows.Scan(&schema, &raw); err != nil {
			t.Fatal(err)
		}
		canonical, invalid := viewquery.NormalizePersisted(raw, schema)
		var stored, reloaded any
		if invalid != nil || json.Unmarshal(raw, &stored) != nil || json.Unmarshal(canonical, &reloaded) != nil || !reflect.DeepEqual(stored, reloaded) {
			t.Fatalf("noncanonical saved view %s: %s -> %s (%+v)", schema, raw, canonical, invalid)
		}
		seen++
	}
	if rows.Err() != nil || seen != 3 {
		t.Fatalf("reloaded %d saved views: %v", seen, rows.Err())
	}
	systemPatch := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPatch,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views/"+systemID,
		map[string]any{"base_saved_view_version": 1, "display_name": "system overwrite"},
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, systemPatch, http.StatusForbidden, "authorization_denied")
	systemResource := visibleSavedViewByName(t, harness.Server.HTTP.URL, incidentID, peerLogin.Session, "System visible source")
	systemDuplicate := createSavedViewHTTP(t, harness.Server.HTTP.URL, incidentID, peerLogin.Session, peerLogin.CSRF, map[string]any{
		"view_schema_id": systemResource["view_schema_id"],
		"display_name":   "Peer duplicate from visible system",
		"query_json":     systemResource["query_json"],
		"layout_json":    systemResource["layout_json"],
	})
	if systemDuplicate["scope"] != "private" || systemDuplicate["saved_view_id"] == systemID {
		t.Fatalf("system duplicate must be a new ordinary private saved view: %#v", systemDuplicate)
	}

	peerDelete := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodDelete,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views/"+created["saved_view_id"].(string),
		nil,
		httptestx.WithCookies(peerLogin.Session, peerLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, peerLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, peerDelete, http.StatusForbidden, "authorization_denied")
	systemDelete := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodDelete,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views/"+systemID,
		nil,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	httptestx.RequireErrorEnvelope(t, systemDelete, http.StatusForbidden, "authorization_denied")

	deleteResp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodDelete,
		harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/saved-views/"+created["saved_view_id"].(string),
		nil,
		httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
	)
	deleteData := httptestx.RequireSuccessEnvelope(t, deleteResp, http.StatusOK)["data"].(map[string]any)
	if deleteData["saved_view_id"] != created["saved_view_id"] || deleteData["deleted"] != true {
		t.Fatalf("unexpected delete response: %#v", deleteData)
	}
	if got := dbassert.CountSQL(t, harness.DB, `SELECT COUNT(*) FROM saved_views WHERE saved_view_id::text = $1`, created["saved_view_id"]); got != 0 {
		t.Fatalf("delete must remove only the saved-view configuration row, got %d rows", got)
	}
	requireSavedViewUnderlyingCounts(t, harness.DB, incidentID, beforeCounts)
}

func requireCanonicalQueryJSON(t testing.TB, query map[string]any, groupBy *string) {
	t.Helper()
	if _, ok := query["sort"].([]any); !ok {
		t.Fatalf("query_json.sort must be persisted as an array, got %#v", query)
	}
	filters, ok := query["filters"].([]any)
	if !ok || len(filters) != 1 {
		t.Fatalf("query_json.filters must persist normalized filter array, got %#v", query)
	}
	filter := filters[0].(map[string]any)
	values := filter["arg"].(map[string]any)["values"].([]any)
	if !reflect.DeepEqual(values, []any{"alpha", "beta"}) {
		t.Fatalf("filter values must normalize unique sorted values, got %#v", values)
	}
	if groupBy == nil {
		if _, exists := query["group_by"]; exists {
			t.Fatalf("inactive group_by must be omitted, got %#v", query)
		}
	}
}

func requireEmptyCanonicalQueryJSON(t testing.TB, query map[string]any) {
	t.Helper()
	sortEntries, ok := query["sort"].([]any)
	if !ok || len(sortEntries) != 0 {
		t.Fatalf("query_json.sort must normalize to [], got %#v", query)
	}
	filters, ok := query["filters"].([]any)
	if !ok || len(filters) != 0 {
		t.Fatalf("query_json.filters must normalize to [], got %#v", query)
	}
	if _, exists := query["group_by"]; exists {
		t.Fatalf("inactive group_by must be omitted, got %#v", query)
	}
}

func requireDefaultLayoutJSON(t testing.TB, layout map[string]any) {
	t.Helper()
	if layout["layout_schema_id"] != "cartulary.layout.v2" {
		t.Fatalf("layout must use cartulary.layout.v2, got %#v", layout)
	}
	order := stringSliceFromAny(layout["column_order"])
	if len(order) == 0 || contains(order, "record_id") || contains(order, "row_version") {
		t.Fatalf("layout column_order must contain non-technical fields only, got %#v", order)
	}
	hidden := stringSliceFromAny(layout["hidden_field_keys"])
	if contains(hidden, "record_id") || contains(hidden, "row_version") {
		t.Fatalf("layout hidden fields must exclude technical fields, got %#v", hidden)
	}
	if widths, ok := layout["column_widths"].([]any); !ok || len(widths) != 0 {
		t.Fatalf("default layout widths must be [], got %#v", layout["column_widths"])
	}
}

func requireStoredSavedViewMatchesResource(t testing.TB, db *sql.DB, resource map[string]any) {
	t.Helper()
	var (
		scope        string
		viewSchemaID string
		queryJSON    []byte
		layoutJSON   []byte
	)
	if err := db.QueryRowContext(context.Background(), `
SELECT scope, view_schema_id, query_json, layout_json
  FROM saved_views
 WHERE saved_view_id = $1
`, resource["saved_view_id"]).Scan(&scope, &viewSchemaID, &queryJSON, &layoutJSON); err != nil {
		t.Fatalf("query stored saved view: %v", err)
	}
	if scope != resource["scope"] || viewSchemaID != resource["view_schema_id"] {
		t.Fatalf("stored saved view identity mismatch: scope=%s schema=%s resource=%#v", scope, viewSchemaID, resource)
	}
	if string(layoutJSON) == "{}" {
		t.Fatal("persisted layout_json must not remain {}")
	}
	var storedQuery any
	if err := json.Unmarshal(queryJSON, &storedQuery); err != nil {
		t.Fatalf("decode stored query_json: %v", err)
	}
	if !reflect.DeepEqual(storedQuery, resource["query_json"]) {
		t.Fatalf("stored query_json must match resource:\nstored=%#v\nresource=%#v", storedQuery, resource["query_json"])
	}
	var storedLayout any
	if err := json.Unmarshal(layoutJSON, &storedLayout); err != nil {
		t.Fatalf("decode stored layout_json: %v", err)
	}
	if !reflect.DeepEqual(storedLayout, resource["layout_json"]) {
		t.Fatalf("stored layout_json must match resource:\nstored=%#v\nresource=%#v", storedLayout, resource["layout_json"])
	}
}

func requireScalarViewSchemaIDColumn(t testing.TB, db *sql.DB) {
	t.Helper()
	var dataType string
	if err := db.QueryRowContext(context.Background(), `
SELECT data_type
  FROM information_schema.columns
	 WHERE table_name = 'saved_views'
	   AND column_name = 'view_schema_id'
	`).Scan(&dataType); err != nil {
		t.Fatalf("query saved_views.view_schema_id column: %v", err)
	}
	if dataType != "text" {
		t.Fatalf("view_schema_id must be one scalar text column, got %q", dataType)
	}
}

func seedSavedView(t testing.TB, db *sql.DB, savedViewID string, incidentID string, viewSchemaID string, scope string, name string, ownerUserID string, updatedAt string) {
	t.Helper()
	ownerExpr := any(nil)
	if ownerUserID != "" {
		ownerExpr = ownerUserID
	}
	ts, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		t.Fatalf("parse seed timestamp: %v", err)
	}
	layoutJSON, layoutErr := viewschema.DefaultLayout(viewSchemaID)
	if layoutErr != nil {
		t.Fatalf("build seed saved-view layout: %+v", layoutErr)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO saved_views (
    saved_view_id, incident_id, view_schema_id, scope, display_name, query_json, layout_json,
    owner_user_id, created_at, updated_at, saved_view_version
)
VALUES ($1, $2, $3, $4, $5, '{"sort":[],"filters":[]}'::jsonb, $6::jsonb, $7, $8, $8, 1)
`, savedViewID, incidentID, viewSchemaID, scope, name, layoutJSON, ownerExpr, ts); err != nil {
		t.Fatalf("seed saved view %s: %v", name, err)
	}
}

func countSavedViewsByName(t testing.TB, db *sql.DB, incidentID string, name string) int {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM saved_views WHERE incident_id = $1 AND display_name = $2`, incidentID, name).Scan(&count); err != nil {
		t.Fatalf("count saved views by name: %v", err)
	}
	return count
}

func savedViewNames(items []any) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.(map[string]any)["display_name"].(string))
	}
	return names
}

func stringSliceFromAny(value any) []string {
	items := value.([]any)
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.(string))
	}
	return result
}

func contains(values []string, needle string) bool {
	for _, value := range values {
		if value == needle {
			return true
		}
	}
	return false
}

func decodeSavedViewPatchMap(t testing.TB, viewSchemaID string, body map[string]any) savedviews.PatchRequest {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal saved-view patch body: %v", err)
	}
	request, apiErr := savedviews.DecodePatchRequest(strings.NewReader(string(payload)), viewSchemaID)
	if apiErr != nil {
		t.Fatalf("decode saved-view patch body: %#v", apiErr)
	}
	return request
}

func createSavedViewHTTP(t testing.TB, baseURL string, incidentID string, session *http.Cookie, csrf *http.Cookie, body map[string]any) map[string]any {
	t.Helper()
	resp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPost,
		baseURL+"/api/v1/incidents/"+incidentID+"/saved-views",
		body,
		httptestx.WithCookies(session, csrf),
		httptestx.WithHeader(authn.CSRFHeaderName, csrf.Value),
	)
	return httptestx.RequireSuccessEnvelope(t, resp, http.StatusCreated)["data"].(map[string]any)
}

func patchSavedViewHTTP(t testing.TB, baseURL string, incidentID string, savedViewID string, session *http.Cookie, csrf *http.Cookie, body map[string]any) map[string]any {
	t.Helper()
	resp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodPatch,
		baseURL+"/api/v1/incidents/"+incidentID+"/saved-views/"+savedViewID,
		body,
		httptestx.WithCookies(session, csrf),
		httptestx.WithHeader(authn.CSRFHeaderName, csrf.Value),
	)
	return httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)["data"].(map[string]any)
}

func visibleSavedViewByName(t testing.TB, baseURL string, incidentID string, session *http.Cookie, name string) map[string]any {
	t.Helper()
	resp := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		baseURL+"/api/v1/incidents/"+incidentID+"/saved-views?limit=100",
		nil,
		httptestx.WithCookies(session),
	)
	body := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
	for _, item := range body["data"].(map[string]any)["saved_views"].([]any) {
		resource := item.(map[string]any)
		if resource["display_name"] == name {
			return resource
		}
	}
	t.Fatalf("saved view %q not visible in list %#v", name, body)
	return nil
}

func int64FromResource(t testing.TB, resource map[string]any, key string) int64 {
	t.Helper()
	value, ok := resource[key].(float64)
	if !ok {
		t.Fatalf("resource[%q] is %T, want JSON number", key, resource[key])
	}
	return int64(value)
}

type savedViewUnderlyingRowCounts struct {
	Records                     int
	TimelineProjection          int
	RecordLinks                 int
	RecordTags                  int
	Evidence                    int
	IncidentWorkbookPreferences int
	UserWorkbookPreferences     int
}

func savedViewUnderlyingCounts(t testing.TB, db *sql.DB, incidentID string) savedViewUnderlyingRowCounts {
	t.Helper()
	return savedViewUnderlyingRowCounts{
		Records:                     dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM records WHERE incident_id::text = $1`, incidentID),
		TimelineProjection:          dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM timeline_grid_projection WHERE incident_id::text = $1`, incidentID),
		RecordLinks:                 dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM record_links WHERE incident_id::text = $1`, incidentID),
		RecordTags:                  dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM record_tags WHERE incident_id::text = $1`, incidentID),
		Evidence:                    dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM evidence WHERE incident_id::text = $1`, incidentID),
		IncidentWorkbookPreferences: dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM incident_workbook_preferences WHERE incident_id::text = $1`, incidentID),
		UserWorkbookPreferences:     dbassert.CountSQL(t, db, `SELECT COUNT(*) FROM user_workbook_preferences WHERE incident_id::text = $1`, incidentID),
	}
}

func requireSavedViewUnderlyingCounts(t testing.TB, db *sql.DB, incidentID string, want savedViewUnderlyingRowCounts) {
	t.Helper()
	got := savedViewUnderlyingCounts(t, db, incidentID)
	if got != want {
		t.Fatalf("saved-view delete changed underlying workbook/record/evidence/link/tag data: got %+v want %+v", got, want)
	}
}

func requireSavedViewErrorDetails(t testing.TB, envelope map[string]any, field string, reasonCode string) {
	t.Helper()
	details := envelope["error"].(map[string]any)["details"].(map[string]any)
	if details["field"] != field || details["reason_code"] != reasonCode {
		t.Fatalf("unexpected error details: %#v", details)
	}
}

func savedViewLayoutWith(t testing.TB, mutate func(map[string]any)) map[string]any {
	t.Helper()
	return savedViewLayoutForSchemaWith(t, timeline.TimelineViewSchemaID, mutate)
}

func savedViewLayoutForSchemaWith(t testing.TB, viewSchemaID string, mutate func(map[string]any)) map[string]any {
	t.Helper()
	raw, layoutErr := viewschema.DefaultLayout(viewSchemaID)
	if layoutErr != nil {
		t.Fatalf("build default layout: %+v", layoutErr)
	}
	var layout map[string]any
	if err := json.Unmarshal(raw, &layout); err != nil {
		t.Fatalf("decode default layout: %v", err)
	}
	mutate(layout)
	return layout
}

func removeLayoutField(t testing.TB, value any, remove string) []any {
	t.Helper()
	values := stringSliceFromAny(value)
	result := make([]any, 0, len(values))
	for _, item := range values {
		if item != remove {
			result = append(result, item)
		}
	}
	if len(result) == len(values) {
		t.Fatalf("layout field %q was not present in %v", remove, values)
	}
	return result
}

func schemaAt(t testing.TB, schemas map[string]any, name string) map[string]any {
	t.Helper()
	value, ok := schemas[name]
	if !ok {
		t.Fatalf("OpenAPI schema %q missing", name)
	}
	typed, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("OpenAPI schema %q is %T, want object", name, value)
	}
	return typed
}

func objectAt(t testing.TB, root map[string]any, path ...string) map[string]any {
	t.Helper()
	current := any(root)
	for _, key := range path {
		object, ok := current.(map[string]any)
		if !ok {
			t.Fatalf("path %v: parent for %q is %T, want object", path, key, current)
		}
		value, ok := object[key]
		if !ok {
			t.Fatalf("path %v missing key %q", path, key)
		}
		current = value
	}
	object, ok := current.(map[string]any)
	if !ok {
		t.Fatalf("path %v is %T, want object", path, current)
	}
	return object
}

func stringAt(t testing.TB, root map[string]any, key string) string {
	t.Helper()
	value, ok := root[key].(string)
	if !ok {
		t.Fatalf("key %q is %T, want string", key, root[key])
	}
	return value
}

func requireStringSet(t testing.TB, value any, want []string) {
	t.Helper()
	items, ok := value.([]any)
	if !ok {
		t.Fatalf("required must be array, got %#v", value)
	}
	got := make([]string, 0, len(items))
	for _, item := range items {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("required item is %T, want string", item)
		}
		got = append(got, text)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected required fields: got %v want %v", got, want)
	}
}
