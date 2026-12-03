package workbook_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/workbookassembly"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	platformws "github.com/JochiRaider/cartulary/internal/modules/collaboration/protocol"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	workbookstartup "github.com/JochiRaider/cartulary/internal/modules/workbook/startup"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/incidentwstest"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookroutetest"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

func workbookTestConflictTokens() conflicttokens.ConflictTokenCodec {
	return conflicttest.NewCodec("workbook")
}

func TestCoordinationMinimumDefaultsAndRejection_Unit(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-defaults")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-coordination@example.test", DisplayName: "Collaboration Coordination"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-coordination-incident", "IR-COLLABORATION-COORD", "Workbook inspector collaboration workflow coordination defaults")

	// Literal input reaches production admission without a test-side decoder.
	for _, raw := range []string{`{"client_txn_id":`, `[]`, `null`} {
		before := countDurableState(t, harness, incident.ID)
		outcome, err := workbookroutetest.CreateWorkbookRow(store, ctx, workbook.CreateCommand{
			Actor: actor, IncidentID: incident.ID, ViewSchemaID: artifacts.CommLogViewSchemaID,
			RequestID: "raw-create", Now: Time(0),
		}, strings.NewReader(raw))
		requireMutationValidation(t, outcome, err, "", "request_not_object")
		requireDurableState(t, harness, incident.ID, before, "raw create rejection")
	}

	for _, tc := range []struct {
		name         string
		viewSchemaID string
		values       map[string]any
		wantField    string
	}{
		{
			name:         "comm-log-missing-summary",
			viewSchemaID: artifacts.CommLogViewSchemaID,
			values: map[string]any{"comm_log.comm_type": "briefing",
				"comm_log.audience":           "leadership",
				"comm_log.channel_or_meeting": "Bridge"},
			wantField: "comm_log.summary",
		},
		{
			name:         "handoff-missing-summary",
			viewSchemaID: artifacts.HandoffViewSchemaID,
			values:       map[string]any{"handoff.incoming_owner_user_id": actor.ID},
			wantField:    "handoff.current_state_summary",
		},
		{
			name:         "status-review-missing-summary",
			viewSchemaID: artifacts.StatusReviewViewSchemaID,
			values:       map[string]any{},
			wantField:    "status_review.current_state_summary",
		},
		{
			name:         "lesson-missing-summary",
			viewSchemaID: artifacts.LessonViewSchemaID,
			values:       map[string]any{},
			wantField:    "lesson.summary",
		},
	} {
		before := countDurableState(t, harness, incident.ID)
		createBody1 := map[string]any{"client_txn_id": "txn-workbook_interaction-collaboration-" + tc.name}
		for key, value := range tc.values {
			createBody1[key] = value
		}
		createOutcome1, err := workbookroutetest.CreateWorkbookRow(store, ctx, workbook.CreateCommand{Actor: actor, IncidentID: incident.ID, ViewSchemaID: tc.viewSchemaID, RequestID: "req-workbook_interaction-collaboration-" + tc.name, Now: Time(0)}, httptestx.JSONReader(t, createBody1))
		requireMutationValidation(t, createOutcome1, err, tc.wantField, "missing_required_field")
		requireDurableState(t, harness, incident.ID, before, tc.name)
	}

	expectDecodePatchRejected(t, artifacts.CommLogViewSchemaID, "comm_log.comm_id", "client-supplied")
	expectDecodePatchRejected(t, artifacts.HandoffViewSchemaID, "handoff.handoff_id", "client-supplied")
	expectDecodePatchRejected(t, artifacts.StatusReviewViewSchemaID, "status_review.status_review_id", "client-supplied")
	expectDecodePatchRejected(t, artifacts.LessonViewSchemaID, "lesson.lesson_id", "client-supplied")

	comm := mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-comm-defaults", map[string]any{"comm_log.comm_type": "briefing",
		"comm_log.audience":           "Leadership Team",
		"comm_log.channel_or_meeting": "Bridge",
		"comm_log.summary":            "Daily coordination update"}, nil, Time(0))
	commRow := comm.Payload["row"].(map[string]any)
	requireArtifactType(t, harness, comm.RecordID, "comm_log")
	requireCellNonEmpty(t, commRow, "comm_log.comm_id")
	requireCellNonEmpty(t, commRow, "comm_log.timestamp_utc")
	requireCoordinationCellValue(t, commRow, "comm_log.next_report_at", nil)
	requireCoordinationCellValue(t, commRow, "comm_log.privilege_tag", nil)
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.decision_ids", 0)
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.action_task_ids", 0)
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.audience_party_ids", 0)
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.attendee_party_ids", 0)
	beforeCommVersion := RecordVersion(t, harness.DB, comm.RecordID)
	patchOutcome, err := Patch(t, store, actor, comm.RecordID, artifacts.CommLogViewSchemaID, beforeCommVersion, "txn-workbook_interaction-collaboration-comm-invalid-type",
		ValueChange("comm_log.comm_type", "emergency"))
	requireMutationValidation(t, patchOutcome, err, "comm_log.comm_type", "invalid_value")
	if got := RecordVersion(t, harness.DB, comm.RecordID); got != beforeCommVersion {
		t.Fatalf("invalid comm type changed row version: got %d want %d", got, beforeCommVersion)
	}

	handoff := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-handoff-defaults", map[string]any{"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary": "Night shift owns containment"}, nil, Time(time.Hour))
	handoffRow := handoff.Payload["row"].(map[string]any)
	requireArtifactType(t, harness, handoff.RecordID, "handoff")
	requireCellNonEmpty(t, handoffRow, "handoff.handoff_id")
	requireCellNonEmpty(t, handoffRow, "handoff.timestamp_utc")
	requireCoordinationCellValue(t, handoffRow, "handoff.outgoing_owner_user_id", actor.ID.String())
	requireCoordinationCellValue(t, handoffRow, "handoff.acknowledged_at", nil)
	requireCoordinationCellValue(t, handoffRow, "handoff.ack_state", "pending")
	requireCoordinationCellValue(t, handoffRow, "handoff.next_checks", nil)
	requireCoordinationCollectionItemCount(t, handoffRow, "handoff.open_task_ids", 0)
	requireCoordinationCollectionItemCount(t, handoffRow, "handoff.open_decision_ids", 0)
	requireCoordinationCollectionItemCount(t, handoffRow, "handoff.open_risk_refs", 0)
	acknowledgedAt := Time(2 * time.Hour)
	handoffAck := mustPatch(t, store, actor, handoff.RecordID, artifacts.HandoffViewSchemaID, 1, "txn-workbook_interaction-collaboration-handoff-ack",
		ValueChange("handoff.acknowledged_at", acknowledgedAt))
	requireCoordinationCellValue(t, handoffAck.Payload["row"].(map[string]any), "handoff.ack_state", "acknowledged")
	handoffClear := mustPatch(t, store, actor, handoff.RecordID, artifacts.HandoffViewSchemaID, 2, "txn-workbook_interaction-collaboration-handoff-clear-ack",
		ValueChange("handoff.acknowledged_at", nil))
	requireCoordinationCellValue(t, handoffClear.Payload["row"].(map[string]any), "handoff.ack_state", "pending")

	status := mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-status-defaults", map[string]any{"status_review.current_state_summary": "Containment is stable"}, nil, Time(2*time.Hour))
	statusRow := status.Payload["row"].(map[string]any)
	requireArtifactType(t, harness, status.RecordID, "status_review")
	requireCellNonEmpty(t, statusRow, "status_review.status_review_id")
	requireCellNonEmpty(t, statusRow, "status_review.timestamp_utc")
	requireCoordinationCellValue(t, statusRow, "status_review.review_owner_user_id", actor.ID.String())
	requireCoordinationCellValue(t, statusRow, "status_review.next_report_at", nil)
	requireCoordinationCellValue(t, statusRow, "status_review.active_risks_summary", nil)
	requireCoordinationCollectionItemCount(t, statusRow, "status_review.blocked_task_ids", 0)
	requireCoordinationCollectionItemCount(t, statusRow, "status_review.pending_evidence_ids", 0)
	requireCoordinationCollectionItemCount(t, statusRow, "status_review.open_decision_ids", 0)

	lesson := mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-lesson-defaults", map[string]any{"lesson.summary": "Preserve VPN logs earlier"}, nil, Time(3*time.Hour))
	lessonRow := lesson.Payload["row"].(map[string]any)
	requireArtifactType(t, harness, lesson.RecordID, "lesson")
	requireCellNonEmpty(t, lessonRow, "lesson.lesson_id")
	requireCellNonEmpty(t, lessonRow, "lesson.timestamp_utc")
	requireCoordinationCellValue(t, lessonRow, "lesson.owner_user_id", actor.ID.String())
	requireCoordinationCellValue(t, lessonRow, "lesson.closure_state", "open")
	requireCoordinationCollectionItemCount(t, lessonRow, "lesson.follow_up_task_ids", 0)
	requireCoordinationCollectionItemCount(t, lessonRow, "lesson.evidence_refs", 0)
	beforeLessonVersion := RecordVersion(t, harness.DB, lesson.RecordID)
	patchOutcome, err = Patch(t, store, actor, lesson.RecordID, artifacts.LessonViewSchemaID, beforeLessonVersion, "txn-workbook_interaction-collaboration-lesson-invalid-closure",
		ValueChange("lesson.closure_state", "archived"))
	requireMutationValidation(t, patchOutcome, err, "lesson.closure_state", "invalid_value")
	if got := RecordVersion(t, harness.DB, lesson.RecordID); got != beforeLessonVersion {
		t.Fatalf("invalid lesson closure state changed row version: got %d want %d", got, beforeLessonVersion)
	}
}

func TestRejectedCoordinationCreateEmitsNoRecordChanged_Unit(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "workbook_interaction-collaboration-rejected-create-ws", TestRouteMode: appserver.TestRouteModeDisabled})
	login, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-workbook_interaction-collaboration-rejected-ws-incident",
		"incident_key":  "IR-COLLABORATION-REJECTED-WS",
		"title":         "Workbook inspector collaboration workflow rejected create websocket",
	})
	incidentID := incident["incident_id"].(string)
	socket := incidentwstest.ConnectAndHello(t, harness.Server.HTTP.URL, incidentID, incidentwstest.ConnectOptions{
		Cookies:          []*http.Cookie{login.Session},
		ClientInstanceID: "workbook_interaction-collaboration-rejected-create-listener",
		Presence: platformws.PresenceInput{
			SheetRef: map[string]string{"kind": "view_schema", "id": artifacts.CommLogViewSchemaID},
			Mode:     "viewing",
		},
	})
	defer socket.Close(websocket.StatusNormalClosure, "test_complete")

	for _, tc := range []struct {
		viewSchemaID string
		artifactType string
		clientTxnID  string
		wantField    string
	}{
		{viewSchemaID: artifacts.CommLogViewSchemaID, artifactType: "comm_log", clientTxnID: "txn-workbook_interaction-collaboration-zero-field-comm", wantField: "comm_log.comm_type"},
		{viewSchemaID: artifacts.HandoffViewSchemaID, artifactType: "handoff", clientTxnID: "txn-workbook_interaction-collaboration-zero-field-handoff", wantField: "handoff.incoming_owner_user_id"},
		{viewSchemaID: artifacts.StatusReviewViewSchemaID, artifactType: "status_review", clientTxnID: "txn-workbook_interaction-collaboration-zero-field-status", wantField: "status_review.current_state_summary"},
		{viewSchemaID: artifacts.LessonViewSchemaID, artifactType: "lesson", clientTxnID: "txn-workbook_interaction-collaboration-zero-field-lesson", wantField: "lesson.summary"},
	} {
		t.Run(tc.viewSchemaID, func(t *testing.T) {
			before := countSQLDurableState(t, harness.DB, incidentID)
			resp := httptestx.DoJSON(t, http.DefaultClient,
				http.MethodPost,
				harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID+"/views/"+tc.viewSchemaID+"/rows",
				map[string]any{"client_txn_id": tc.clientTxnID},
				httptestx.WithCookies(login.Session, login.CSRF),
				httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
			)
			body := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_mutation_payload")
			httptestx.RequireErrorDetail(t, body, "field", tc.wantField)
			requireSQLDurableState(t, harness.DB, incidentID, before, "rejected zero-field create route")
			if got := countSQLProjectionRows(t, harness.DB, incidentID, tc.artifactType); got != 0 {
				t.Fatalf("%s rejected zero-field create left %d projection rows", tc.viewSchemaID, got)
			}
			requireNoRecordChanged(t, socket, 300*time.Millisecond)
		})
	}
}

func TestCoordinationSavedViewsRemainAdditive_Unit(t *testing.T) {
	ctx := context.Background()
	harness := appsupport.StartRuntime(t).StartServer(t, appsupport.ServerOptions{
		Prefix:        "workbook_interaction-collaboration-coordination-saved-views",
		TestRouteMode: appserver.TestRouteModeDisabled,
	})
	login, actorID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentResource := scenariotest.CreateIncident(t, harness.Server, login, map[string]any{
		"client_txn_id": "txn-workbook_interaction-collaboration-saved-views-incident",
		"incident_key":  "IR-COLLABORATION-SAVED-VIEWS",
		"title":         "Workbook inspector collaboration workflow coordination saved views",
	})
	incidentID := uuid.MustParse(incidentResource["incident_id"].(string))
	startupStore, err := workbookassembly.NewStartupStore(
		harness.Pool,
		workbookstartup.NewWorkspaceRegistryFromPublication(nil),
	)
	if err != nil {
		t.Fatalf("construct startup store: %v", err)
	}
	workbookStore := workbooksupport.NewWorkbookCatalog(harness.Pool, workbookTestConflictTokens())

	for _, viewSchemaID := range []string{
		artifacts.CommLogViewSchemaID,
		artifacts.HandoffViewSchemaID,
		artifacts.StatusReviewViewSchemaID,
		artifacts.LessonViewSchemaID,
	} {
		t.Run(viewSchemaID, func(t *testing.T) {
			response := httptestx.DoJSON(t, http.DefaultClient,
				http.MethodPost,
				harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/saved-views",
				map[string]any{
					"view_schema_id": viewSchemaID,
					"display_name":   "Saved " + viewSchemaID,
					"query_json":     map[string]any{},
					"layout_json":    map[string]any{},
				},
				httptestx.WithCookies(login.Session, login.CSRF),
				httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value),
			)
			created := httptestx.RequireSuccessEnvelope(t, response, http.StatusCreated)["data"].(map[string]any)
			if created["view_schema_id"] != viewSchemaID {
				t.Fatalf("saved view stored wrong view_schema_id: got %q want %q", created["view_schema_id"], viewSchemaID)
			}
			savedViewID := created["saved_view_id"].(string)

			startup, err := startupStore.Resolve(ctx, incidentID, actorID, "admin", SheetRefJSON(t, "saved_view", savedViewID), Time(1))
			if err != nil {
				t.Fatalf("resolve startup saved view: %v", err)
			}
			if startup.SelectedViewSchemaID == nil || *startup.SelectedViewSchemaID != viewSchemaID {
				t.Fatalf("startup selected wrong view schema: got %v want %q", startup.SelectedViewSchemaID, viewSchemaID)
			}
			requireSheetRefJSON(t, startup.SelectedSheetRef, "saved_view", savedViewID)
			if startup.SelectedSavedView == nil {
				t.Fatalf("startup selected saved view details must be present")
			}
			if startup.SelectedSavedView.ViewSchemaID != viewSchemaID {
				t.Fatalf("startup selected saved view changed identity: got %q want %q", startup.SelectedSavedView.ViewSchemaID, viewSchemaID)
			}
			queryProvider1, ok := workbookStore.QueryFor(viewSchemaID)
			if !ok {
				t.Fatalf("query provider missing for %s", viewSchemaID)
			}
			if _, err := queryProvider1.QueryRowsPage(ctx, workbook.QueryCommand{IncidentID: incidentID, ViewSchemaID: viewSchemaID, Query: DefaultQueryMeta(t, viewSchemaID), Window: querypage.Window{Limit: 100}}); err != nil {
				t.Fatalf("canonical query changed identity for %s: %v", viewSchemaID, err)
			}
		})
	}
}

func SheetRefJSON(t testing.TB, kind string, id string) []byte {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"kind": kind, "id": id})
	if err != nil {
		t.Fatalf("marshal sheet ref: %v", err)
	}
	return payload
}

func requireSheetRefJSON(t testing.TB, raw []byte, wantKind string, wantID string) {
	t.Helper()
	var ref map[string]string
	if err := json.Unmarshal(raw, &ref); err != nil {
		t.Fatalf("decode selected sheet ref: %v", err)
	}
	if ref["kind"] != wantKind || ref["id"] != wantID {
		t.Fatalf("unexpected sheet ref: got %#v want kind=%q id=%q", ref, wantKind, wantID)
	}
}

func DefaultQueryMeta(t testing.TB, viewSchemaID string) viewschema.QueryMeta {
	t.Helper()
	schema, ok := viewschema.Lookup(viewSchemaID)
	if !ok {
		t.Fatalf("missing view schema %s", viewSchemaID)
	}
	return schema.DefaultQueryMeta()
}

func TestCoordinationProjectionSortFilterGroup_Unit(t *testing.T) {
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-projections")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-projection@example.test", DisplayName: "Collaboration Projection"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-projection-incident", "IR-COLLABORATION-PROJECTION", "Workbook inspector collaboration workflow coordination projections")

	commOneNextReport := time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC)
	commOne := mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-comm-projection-one", map[string]any{"comm_log.timestamp_utc": time.Date(2026, 5, 18, 9, 0, 0, 0, time.UTC),
		"comm_log.comm_type":          "briefing",
		"comm_log.audience":           "Leads",
		"comm_log.channel_or_meeting": "Morning bridge",
		"comm_log.summary":            "Projection briefing",
		"comm_log.next_report_at":     commOneNextReport,
		"comm_log.privilege_tag":      "internal"}, nil, Time(0))
	commTwoNextReport := time.Date(2026, 5, 21, 9, 0, 0, 0, time.UTC)
	commTwo := mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-comm-projection-two", map[string]any{"comm_log.timestamp_utc": time.Date(2026, 5, 19, 9, 0, 0, 0, time.UTC),
		"comm_log.comm_type":          "notification",
		"comm_log.audience":           "Duty managers",
		"comm_log.channel_or_meeting": "Email",
		"comm_log.summary":            "Projection notification",
		"comm_log.next_report_at":     commTwoNextReport}, nil, Time(time.Minute))
	provider, ok := store.QueryFor(artifacts.CommLogViewSchemaID)
	if !ok {
		t.Fatal("missing Comm Log query provider")
	}
	command := workbook.QueryCommand{IncidentID: incident.ID, ViewSchemaID: artifacts.CommLogViewSchemaID,
		Query:  viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}},
		Window: querypage.Window{Limit: 1}}
	first, err := provider.QueryRowsPage(context.Background(), command)
	if err != nil {
		t.Fatalf("query first finite page: %v", err)
	}
	if len(first.Rows) != 1 || !first.HasMore {
		t.Fatalf("first finite page: %#v", first)
	}
	ids := []uuid.UUID{commOne.RecordID, commTwo.RecordID}
	if ids[0].String() > ids[1].String() {
		ids[0], ids[1] = ids[1], ids[0]
	}
	requireRecordOrder(t, first.Rows, ids[:1])
	cursor, err := json.Marshal(ids[0].String())
	if err != nil {
		t.Fatal(err)
	}
	command.Window.Position = map[string]string{"record_id": string(cursor)}
	second, err := provider.QueryRowsPage(context.Background(), command)
	if err != nil {
		t.Fatalf("query continuation: %v", err)
	}
	if second.HasMore {
		t.Fatalf("unexpected third page: %#v", second)
	}
	requireRecordOrder(t, second.Rows, ids[1:])

	requireProjectedRow(t, store, incident.ID, artifacts.CommLogViewSchemaID, viewschema.QueryMeta{
		Filters: []viewschema.Filter{
			{FieldKey: "comm_log.comm_type", Op: "eq", Arg: map[string]any{"value": "notification"}},
			{FieldKey: "comm_log.timestamp_day", Op: "eq", Arg: map[string]any{"value": "2026-05-19"}},
			{FieldKey: "comm_log.next_report_day", Op: "eq", Arg: map[string]any{"value": "2026-05-21"}},
		},
		Sort:    []viewschema.SortEntry{{FieldKey: "comm_log.next_report_day", Direction: "desc"}, {FieldKey: "record_id", Direction: "asc"}},
		GroupBy: StringPtr("comm_log.comm_type"),
	}, commTwo.RecordID, "comm_log.comm_type", "notification")

	handoffPending := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-handoff-projection-pending", map[string]any{"handoff.timestamp_utc": time.Date(2026, 5, 18, 10, 0, 0, 0, time.UTC),
		"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary":  "Pending projection handoff"}, nil, Time(2*time.Minute))
	acknowledgedAt := time.Date(2026, 5, 19, 11, 0, 0, 0, time.UTC)
	handoffAck := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-handoff-projection-ack", map[string]any{"handoff.timestamp_utc": time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC),
		"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary":  "Acknowledged projection handoff",
		"handoff.acknowledged_at":        acknowledgedAt}, nil, Time(3*time.Minute))
	requireProjectedRow(t, store, incident.ID, artifacts.HandoffViewSchemaID, viewschema.QueryMeta{
		Filters: []viewschema.Filter{
			{FieldKey: "handoff.incoming_owner_user_id", Op: "eq", Arg: map[string]any{"value": actor.ID.String()}},
			{FieldKey: "handoff.ack_state", Op: "eq", Arg: map[string]any{"value": "acknowledged"}},
			{FieldKey: "handoff.timestamp_day", Op: "eq", Arg: map[string]any{"value": "2026-05-19"}},
		},
		Sort:    []viewschema.SortEntry{{FieldKey: "handoff.outgoing_owner_user_id", Direction: "asc"}, {FieldKey: "record_id", Direction: "asc"}},
		GroupBy: StringPtr("handoff.ack_state"),
	}, handoffAck.RecordID, "handoff.ack_state", "acknowledged")
	queryProvider2, ok := store.QueryFor(artifacts.HandoffViewSchemaID)
	if !ok {
		t.Fatalf("query provider missing for %s", artifacts.HandoffViewSchemaID)
	}
	ackAscPage, err := queryProvider2.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incident.ID, ViewSchemaID: artifacts.HandoffViewSchemaID, Query: viewschema.QueryMeta{
		Sort: []viewschema.SortEntry{{FieldKey: "handoff.ack_state", Direction: "asc"}, {FieldKey: "record_id", Direction: "asc"}},
	}, Window: querypage.Window{Limit: 100}})
	if ackAscPage.HasMore {
		t.Fatal("fixture exceeds explicit 100-row query window")
	}
	ackAsc := ackAscPage.Rows
	if err != nil {
		t.Fatalf("query handoff ack_state ascending order: %v", err)
	}
	requireRecordOrder(t, ackAsc, []uuid.UUID{handoffPending.RecordID, handoffAck.RecordID})
	queryProvider3, ok := store.QueryFor(artifacts.HandoffViewSchemaID)
	if !ok {
		t.Fatalf("query provider missing for %s", artifacts.HandoffViewSchemaID)
	}
	ackDescPage, err := queryProvider3.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incident.ID, ViewSchemaID: artifacts.HandoffViewSchemaID, Query: viewschema.QueryMeta{
		Sort: []viewschema.SortEntry{{FieldKey: "handoff.ack_state", Direction: "desc"}, {FieldKey: "record_id", Direction: "asc"}},
	}, Window: querypage.Window{Limit: 100}})
	if ackDescPage.HasMore {
		t.Fatal("fixture exceeds explicit 100-row query window")
	}
	ackDesc := ackDescPage.Rows
	if err != nil {
		t.Fatalf("query handoff ack_state descending order: %v", err)
	}
	requireRecordOrder(t, ackDesc, []uuid.UUID{handoffAck.RecordID, handoffPending.RecordID})

	_ = mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-status-projection-one", map[string]any{"status_review.timestamp_utc": time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC),
		"status_review.current_state_summary": "Status review baseline"}, nil, Time(4*time.Minute))
	statusNextReport := time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC)
	status := mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-status-projection-two", map[string]any{"status_review.timestamp_utc": time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC),
		"status_review.review_owner_user_id":  actor.ID,
		"status_review.current_state_summary": "Status review next report",
		"status_review.next_report_at":        statusNextReport}, nil, Time(5*time.Minute))
	requireProjectedRow(t, store, incident.ID, artifacts.StatusReviewViewSchemaID, viewschema.QueryMeta{
		Filters: []viewschema.Filter{
			{FieldKey: "status_review.review_owner_user_id", Op: "eq", Arg: map[string]any{"value": actor.ID.String()}},
			{FieldKey: "status_review.timestamp_day", Op: "eq", Arg: map[string]any{"value": "2026-05-19"}},
			{FieldKey: "status_review.next_report_day", Op: "eq", Arg: map[string]any{"value": "2026-05-22"}},
		},
		Sort:    []viewschema.SortEntry{{FieldKey: "status_review.next_report_day", Direction: "desc"}, {FieldKey: "record_id", Direction: "asc"}},
		GroupBy: StringPtr("status_review.review_owner_user_id"),
	}, status.RecordID, "status_review.review_owner_user_id", actor.ID.String())

	_ = mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-lesson-projection-open", map[string]any{"lesson.timestamp_utc": time.Date(2026, 5, 18, 13, 0, 0, 0, time.UTC),
		"lesson.summary": "Open lesson projection"}, nil, Time(6*time.Minute))
	lesson := mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-lesson-projection-closed", map[string]any{"lesson.timestamp_utc": time.Date(2026, 5, 19, 13, 0, 0, 0, time.UTC),
		"lesson.summary":       "Closed lesson projection",
		"lesson.owner_user_id": actor.ID,
		"lesson.closure_state": "closed"}, nil, Time(7*time.Minute))
	requireProjectedRow(t, store, incident.ID, artifacts.LessonViewSchemaID, viewschema.QueryMeta{
		Filters: []viewschema.Filter{
			{FieldKey: "lesson.closure_state", Op: "eq", Arg: map[string]any{"value": "closed"}},
			{FieldKey: "lesson.owner_user_id", Op: "eq", Arg: map[string]any{"value": actor.ID.String()}},
			{FieldKey: "lesson.timestamp_day", Op: "eq", Arg: map[string]any{"value": "2026-05-19"}},
		},
		Sort:    []viewschema.SortEntry{{FieldKey: "lesson.closure_state", Direction: "asc"}, {FieldKey: "record_id", Direction: "asc"}},
		GroupBy: StringPtr("lesson.closure_state"),
	}, lesson.RecordID, "lesson.closure_state", "closed")
}

func TestCoordinationDeclaredQueryFieldsAreMapped_Unit(t *testing.T) {
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-query-fields")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-query-fields@example.test", DisplayName: "Collaboration Query Fields"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-query-fields-incident", "IR-COLLABORATION-QUERY-FIELDS", "Workbook inspector collaboration workflow declared query fields")

	mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-query-fields-comm", map[string]any{"comm_log.comm_type": "briefing",
		"comm_log.audience":           "Query field audience",
		"comm_log.channel_or_meeting": "Bridge",
		"comm_log.summary":            "Query field comm log",
		"comm_log.privilege_tag":      "internal"}, nil, Time(0))
	mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-query-fields-handoff", map[string]any{"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary": "Query field handoff"}, nil, Time(time.Minute))
	mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-query-fields-status", map[string]any{"status_review.current_state_summary": "Query field status review"}, nil, Time(2*time.Minute))
	mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-query-fields-lesson", map[string]any{"lesson.summary": "Query field lesson"}, nil, Time(3*time.Minute))

	for _, viewSchemaID := range []string{
		artifacts.CommLogViewSchemaID,
		artifacts.HandoffViewSchemaID,
		artifacts.StatusReviewViewSchemaID,
		artifacts.LessonViewSchemaID,
	} {
		t.Run(viewSchemaID, func(t *testing.T) {
			schema, ok := viewschema.Lookup(viewSchemaID)
			if !ok {
				t.Fatalf("missing schema %s", viewSchemaID)
			}
			for _, fieldKey := range schema.SortFields() {
				sort := []viewschema.SortEntry{{FieldKey: fieldKey, Direction: "asc"}, {FieldKey: "record_id", Direction: "asc"}}
				queryProvider4, ok := store.QueryFor(viewSchemaID)
				if !ok {
					t.Fatalf("query provider missing for %s", viewSchemaID)
				}
				if _, err := queryProvider4.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incident.ID, ViewSchemaID: viewSchemaID, Query: viewschema.QueryMeta{Sort: sort}, Window: querypage.Window{Limit: 100}}); err != nil {
					t.Fatalf("%s sort field %s is not queryable: %v", viewSchemaID, fieldKey, err)
				}
			}
			for _, fieldKey := range schema.FilterFields() {
				query := viewschema.QueryMeta{
					Filters: []viewschema.Filter{{FieldKey: fieldKey, Op: "eq", Arg: map[string]any{"value": nil}}},
					Sort:    schema.DefaultSort(),
				}
				queryProvider5, ok := store.QueryFor(viewSchemaID)
				if !ok {
					t.Fatalf("query provider missing for %s", viewSchemaID)
				}
				if _, err := queryProvider5.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incident.ID, ViewSchemaID: viewSchemaID, Query: query, Window: querypage.Window{Limit: 100}}); err != nil {
					t.Fatalf("%s filter field %s is not queryable: %v", viewSchemaID, fieldKey, err)
				}
			}
			for _, fieldKey := range schema.GroupingFields() {
				groupBy := fieldKey
				queryProvider6, ok := store.QueryFor(viewSchemaID)
				if !ok {
					t.Fatalf("query provider missing for %s", viewSchemaID)
				}
				rowsPage, err := queryProvider6.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incident.ID, ViewSchemaID: viewSchemaID, Query: viewschema.QueryMeta{
					Sort:    schema.DefaultSort(),
					GroupBy: &groupBy,
				}, Window: querypage.Window{Limit: 100}})
				if rowsPage.HasMore {
					t.Fatal("fixture exceeds explicit 100-row query window")
				}
				rows := rowsPage.Rows
				if err != nil {
					t.Fatalf("%s grouping field %s is not queryable: %v", viewSchemaID, fieldKey, err)
				}
				if len(rows) == 0 {
					t.Fatalf("%s grouping field %s returned no rows", viewSchemaID, fieldKey)
				}
				if _, exists := rows[0]["group_values"].(map[string]any)[fieldKey]; !exists {
					t.Fatalf("%s grouping field %s missing group value in %#v", viewSchemaID, fieldKey, rows[0])
				}
			}
		})
	}
}

func TestCoordinationSemanticFilters_Unit(t *testing.T) {
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-semantic-filters")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-filters@example.test", DisplayName: "Collaboration Filters"})
	alternate := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-filters-alt@example.test", DisplayName: "Collaboration Filters Alt"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-filters-incident", "IR-COLLABORATION-FILTERS", "Workbook inspector collaboration workflow semantic filters")
	createOutcome2, err := workbookroutetest.CreateWorkbookRow(store, context.Background(), workbook.CreateCommand{Actor: actor, IncidentID: incident.ID, ViewSchemaID: artifacts.HandoffViewSchemaID, RequestID: "req-workbook_interaction-collaboration-filter-nonmember-owner", Now: Time(0)}, httptestx.JSONReader(t, map[string]any{"client_txn_id": "txn-workbook_interaction-collaboration-filter-nonmember-owner",
		"handoff.incoming_owner_user_id": alternate.ID,
		"handoff.current_state_summary":  "Non-member owner must fail"}))
	requireMutationValidation(t, createOutcome2, err, "handoff.incoming_owner_user_id", "invalid_value")
	storesupport.SeedMembership(t, harness.DB, incident.ID, alternate.ID, "editor", actor.ID)

	commPositive := mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-filter-comm-positive", map[string]any{"comm_log.timestamp_utc": time.Date(2026, 5, 19, 9, 0, 0, 0, time.UTC),
		"comm_log.comm_type":          "notification",
		"comm_log.audience":           "Incident Command",
		"comm_log.channel_or_meeting": "Bridge Alpha",
		"comm_log.summary":            "Semantic filter positive comm log",
		"comm_log.next_report_at":     time.Date(2026, 5, 22, 9, 0, 0, 0, time.UTC),
		"comm_log.privilege_tag":      "privileged"}, nil, Time(0))
	mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-filter-comm-negative", map[string]any{"comm_log.timestamp_utc": time.Date(2026, 5, 20, 9, 0, 0, 0, time.UTC),
		"comm_log.comm_type":          "briefing",
		"comm_log.audience":           "Engineering",
		"comm_log.channel_or_meeting": "Email",
		"comm_log.summary":            "Semantic filter negative comm log",
		"comm_log.next_report_at":     time.Date(2026, 5, 23, 9, 0, 0, 0, time.UTC),
		"comm_log.privilege_tag":      "public"}, nil, Time(time.Minute))

	handoffPositive := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-filter-handoff-positive", map[string]any{"handoff.timestamp_utc": time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC),
		"handoff.outgoing_owner_user_id": actor.ID,
		"handoff.incoming_owner_user_id": alternate.ID,
		"handoff.current_state_summary":  "Semantic filter positive handoff",
		"handoff.acknowledged_at":        time.Date(2026, 5, 19, 11, 0, 0, 0, time.UTC)}, nil, Time(2*time.Minute))
	mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-filter-handoff-negative", map[string]any{"handoff.timestamp_utc": time.Date(2026, 5, 20, 10, 0, 0, 0, time.UTC),
		"handoff.outgoing_owner_user_id": alternate.ID,
		"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary":  "Semantic filter negative handoff"}, nil, Time(3*time.Minute))

	statusPositive := mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-filter-status-positive", map[string]any{"status_review.timestamp_utc": time.Date(2026, 5, 19, 12, 0, 0, 0, time.UTC),
		"status_review.review_owner_user_id":  actor.ID,
		"status_review.current_state_summary": "Semantic filter positive status",
		"status_review.next_report_at":        time.Date(2026, 5, 22, 12, 0, 0, 0, time.UTC)}, nil, Time(4*time.Minute))
	mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-filter-status-negative", map[string]any{"status_review.timestamp_utc": time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC),
		"status_review.review_owner_user_id":  alternate.ID,
		"status_review.current_state_summary": "Semantic filter negative status",
		"status_review.next_report_at":        time.Date(2026, 5, 23, 12, 0, 0, 0, time.UTC)}, nil, Time(5*time.Minute))

	lessonPositive := mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-filter-lesson-positive", map[string]any{"lesson.timestamp_utc": time.Date(2026, 5, 19, 13, 0, 0, 0, time.UTC),
		"lesson.summary":       "Semantic filter positive lesson",
		"lesson.owner_user_id": actor.ID,
		"lesson.closure_state": "closed"}, nil, Time(6*time.Minute))
	mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-filter-lesson-negative", map[string]any{"lesson.timestamp_utc": time.Date(2026, 5, 20, 13, 0, 0, 0, time.UTC),
		"lesson.summary":       "Semantic filter negative lesson",
		"lesson.owner_user_id": alternate.ID,
		"lesson.closure_state": "open"}, nil, Time(7*time.Minute))

	for _, tc := range []struct {
		name         string
		viewSchemaID string
		fieldKey     string
		op           string
		value        any
		wantRecordID uuid.UUID
	}{
		{"comm-type-eq", artifacts.CommLogViewSchemaID, "comm_log.comm_type", "eq", "notification", commPositive.RecordID},
		{"comm-type-prefix", artifacts.CommLogViewSchemaID, "comm_log.comm_type", "prefix", "not", commPositive.RecordID},
		{"comm-audience-eq", artifacts.CommLogViewSchemaID, "comm_log.audience", "eq", "incident command", commPositive.RecordID},
		{"comm-audience-prefix", artifacts.CommLogViewSchemaID, "comm_log.audience", "prefix", "incident", commPositive.RecordID},
		{"comm-channel-eq", artifacts.CommLogViewSchemaID, "comm_log.channel_or_meeting", "eq", "bridge alpha", commPositive.RecordID},
		{"comm-channel-prefix", artifacts.CommLogViewSchemaID, "comm_log.channel_or_meeting", "prefix", "bridge", commPositive.RecordID},
		{"comm-privilege-eq", artifacts.CommLogViewSchemaID, "comm_log.privilege_tag", "eq", "privileged", commPositive.RecordID},
		{"comm-privilege-prefix", artifacts.CommLogViewSchemaID, "comm_log.privilege_tag", "prefix", "priv", commPositive.RecordID},
		{"comm-timestamp-day", artifacts.CommLogViewSchemaID, "comm_log.timestamp_day", "eq", "2026-05-19", commPositive.RecordID},
		{"comm-next-report-day", artifacts.CommLogViewSchemaID, "comm_log.next_report_day", "eq", "2026-05-22", commPositive.RecordID},
		{"handoff-outgoing-eq", artifacts.HandoffViewSchemaID, "handoff.outgoing_owner_user_id", "eq", actor.ID.String(), handoffPositive.RecordID},
		{"handoff-outgoing-prefix", artifacts.HandoffViewSchemaID, "handoff.outgoing_owner_user_id", "prefix", actor.ID.String()[:8], handoffPositive.RecordID},
		{"handoff-incoming-eq", artifacts.HandoffViewSchemaID, "handoff.incoming_owner_user_id", "eq", alternate.ID.String(), handoffPositive.RecordID},
		{"handoff-incoming-prefix", artifacts.HandoffViewSchemaID, "handoff.incoming_owner_user_id", "prefix", alternate.ID.String()[:8], handoffPositive.RecordID},
		{"handoff-timestamp-day", artifacts.HandoffViewSchemaID, "handoff.timestamp_day", "eq", "2026-05-19", handoffPositive.RecordID},
		{"handoff-ack-eq", artifacts.HandoffViewSchemaID, "handoff.ack_state", "eq", "acknowledged", handoffPositive.RecordID},
		{"handoff-ack-prefix", artifacts.HandoffViewSchemaID, "handoff.ack_state", "prefix", "ack", handoffPositive.RecordID},
		{"status-owner-eq", artifacts.StatusReviewViewSchemaID, "status_review.review_owner_user_id", "eq", actor.ID.String(), statusPositive.RecordID},
		{"status-owner-prefix", artifacts.StatusReviewViewSchemaID, "status_review.review_owner_user_id", "prefix", actor.ID.String()[:8], statusPositive.RecordID},
		{"status-timestamp-day", artifacts.StatusReviewViewSchemaID, "status_review.timestamp_day", "eq", "2026-05-19", statusPositive.RecordID},
		{"status-next-report-day", artifacts.StatusReviewViewSchemaID, "status_review.next_report_day", "eq", "2026-05-22", statusPositive.RecordID},
		{"lesson-owner-eq", artifacts.LessonViewSchemaID, "lesson.owner_user_id", "eq", actor.ID.String(), lessonPositive.RecordID},
		{"lesson-owner-prefix", artifacts.LessonViewSchemaID, "lesson.owner_user_id", "prefix", actor.ID.String()[:8], lessonPositive.RecordID},
		{"lesson-closure-eq", artifacts.LessonViewSchemaID, "lesson.closure_state", "eq", "closed", lessonPositive.RecordID},
		{"lesson-closure-prefix", artifacts.LessonViewSchemaID, "lesson.closure_state", "prefix", "clo", lessonPositive.RecordID},
		{"lesson-timestamp-day", artifacts.LessonViewSchemaID, "lesson.timestamp_day", "eq", "2026-05-19", lessonPositive.RecordID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requireFilterMatchesOnly(t, store, incident.ID, tc.viewSchemaID, viewschema.Filter{
				FieldKey: tc.fieldKey,
				Op:       tc.op,
				Arg:      map[string]any{"value": tc.value},
			}, tc.wantRecordID)
		})
	}
}

func TestCoordinationCollectionItemShapes_Unit(t *testing.T) {
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-collection-shapes")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-shapes@example.test", DisplayName: "Collaboration Shapes"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-shapes-incident", "IR-COLLABORATION-SHAPES", "Workbook inspector collaboration workflow collection item shapes")

	partyID := mustCreatePartyFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-shapes-party", "Coordination Shape Party")
	attendeePartyID := mustCreatePartyFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-shapes-attendee", "Coordination Shape Attendee")
	decisionID := mustCreateDecision(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-shapes-decision", "approved", "Shape decision")
	taskID := mustCreateTaskFor(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-shapes-task", "Shape task")
	evidenceID := mustCreateEvidenceFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-shapes-evidence", "Shape evidence")

	comm := mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-shapes-comm", MinimumValues(actor.ID, artifacts.CommLogViewSchemaID), map[string]any{"comm_log.decision_ids": Collection(addOptionalSurfaceRecordRef(decisionID)),
		"comm_log.action_task_ids":    Collection(addOptionalSurfaceRecordRef(taskID)),
		"comm_log.audience_party_ids": Collection(map[string]any{"op": "add_party_ref", "party_id": partyID}),
		"comm_log.attendee_party_ids": Collection(map[string]any{"op": "add_party_ref", "party_id": attendeePartyID})}, Time(0))
	commRow := comm.Payload["row"].(map[string]any)
	requireRecordRefItemShape(t, commRow, "comm_log.decision_ids", decisionID)
	requireRecordRefItemShape(t, commRow, "comm_log.action_task_ids", taskID)
	requirePartyRefItemShape(t, commRow, "comm_log.audience_party_ids", partyID)
	requirePartyRefItemShape(t, commRow, "comm_log.attendee_party_ids", attendeePartyID)

	handoff := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-shapes-handoff", MinimumValues(actor.ID, artifacts.HandoffViewSchemaID), map[string]any{"handoff.open_task_ids": Collection(addOptionalSurfaceRecordRef(taskID)),
		"handoff.open_decision_ids": Collection(addOptionalSurfaceRecordRef(decisionID)),
		"handoff.open_risk_refs":    map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_risk_ref", "risk_ref_text": "Escalate outbound access"}}}}, Time(time.Minute))
	handoffRow := handoff.Payload["row"].(map[string]any)
	requireRecordRefItemShape(t, handoffRow, "handoff.open_task_ids", taskID)
	requireRecordRefItemShape(t, handoffRow, "handoff.open_decision_ids", decisionID)
	requireRiskRefItemShape(t, handoffRow, "handoff.open_risk_refs", "Escalate outbound access")

	status := mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-shapes-status", MinimumValues(actor.ID, artifacts.StatusReviewViewSchemaID), map[string]any{"status_review.blocked_task_ids": Collection(addOptionalSurfaceRecordRef(taskID)),
		"status_review.pending_evidence_ids": Collection(addOptionalSurfaceRecordRef(evidenceID)),
		"status_review.open_decision_ids":    Collection(addOptionalSurfaceRecordRef(decisionID))}, Time(2*time.Minute))
	statusRow := status.Payload["row"].(map[string]any)
	requireRecordRefItemShape(t, statusRow, "status_review.blocked_task_ids", taskID)
	requireRecordRefItemShape(t, statusRow, "status_review.pending_evidence_ids", evidenceID)
	requireRecordRefItemShape(t, statusRow, "status_review.open_decision_ids", decisionID)

	lesson := mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-shapes-lesson", MinimumValues(actor.ID, artifacts.LessonViewSchemaID), map[string]any{"lesson.follow_up_task_ids": Collection(addOptionalSurfaceRecordRef(taskID)),
		"lesson.evidence_refs": Collection(addOptionalSurfaceRecordRef(evidenceID))}, Time(3*time.Minute))
	lessonRow := lesson.Payload["row"].(map[string]any)
	requireRecordRefItemShape(t, lessonRow, "lesson.follow_up_task_ids", taskID)
	requireRecordRefItemShape(t, lessonRow, "lesson.evidence_refs", evidenceID)
}

func TestCoordinationDuplicateCoalescing_Unit(t *testing.T) {
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-duplicate-coalescing")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-duplicates@example.test", DisplayName: "Collaboration Duplicates"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-duplicates-incident", "IR-COLLABORATION-DUPLICATES", "Workbook inspector collaboration workflow duplicate coalescing")

	partyID := mustCreatePartyFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-duplicates-party", "Duplicate Party")
	decisionID := mustCreateDecision(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-duplicates-decision", "approved", "Duplicate decision")
	taskID := mustCreateTaskFor(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-duplicates-task", "Duplicate task")
	evidenceID := mustCreateEvidenceFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-duplicates-evidence", "Duplicate evidence")

	for _, tc := range []struct {
		name         string
		viewSchemaID string
		fieldKey     string
		action       map[string]any
		wantLinkID   uuid.UUID
	}{
		{"comm-decision", artifacts.CommLogViewSchemaID, "comm_log.decision_ids", addOptionalSurfaceRecordRef(decisionID), decisionID},
		{"comm-task", artifacts.CommLogViewSchemaID, "comm_log.action_task_ids", addOptionalSurfaceRecordRef(taskID), taskID},
		{"comm-audience-party", artifacts.CommLogViewSchemaID, "comm_log.audience_party_ids", map[string]any{"op": "add_party_ref", "party_id": partyID}, partyID},
		{"comm-attendee-party", artifacts.CommLogViewSchemaID, "comm_log.attendee_party_ids", map[string]any{"op": "add_party_ref", "party_id": partyID}, partyID},
		{"handoff-task", artifacts.HandoffViewSchemaID, "handoff.open_task_ids", addOptionalSurfaceRecordRef(taskID), taskID},
		{"handoff-decision", artifacts.HandoffViewSchemaID, "handoff.open_decision_ids", addOptionalSurfaceRecordRef(decisionID), decisionID},
		{"status-task", artifacts.StatusReviewViewSchemaID, "status_review.blocked_task_ids", addOptionalSurfaceRecordRef(taskID), taskID},
		{"status-evidence", artifacts.StatusReviewViewSchemaID, "status_review.pending_evidence_ids", addOptionalSurfaceRecordRef(evidenceID), evidenceID},
		{"status-decision", artifacts.StatusReviewViewSchemaID, "status_review.open_decision_ids", addOptionalSurfaceRecordRef(decisionID), decisionID},
		{"lesson-task", artifacts.LessonViewSchemaID, "lesson.follow_up_task_ids", addOptionalSurfaceRecordRef(taskID), taskID},
		{"lesson-evidence", artifacts.LessonViewSchemaID, "lesson.evidence_refs", addOptionalSurfaceRecordRef(evidenceID), evidenceID},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clientTxnID := "txn-workbook_interaction-collaboration-duplicates-" + tc.name
			values := MinimumValues(actor.ID, tc.viewSchemaID)
			collections := map[string]any{tc.fieldKey: Collection(tc.action, tc.action)}
			result := mustCreateRow(t, store, actor, incident.ID, tc.viewSchemaID, clientTxnID, values, collections, Time(0))
			requireCoordinationCollectionItemCount(t, result.Payload["row"].(map[string]any), tc.fieldKey, 1)
			if got := countLinksForField(t, harness, result.RecordID, tc.fieldKey); got != 1 {
				t.Fatalf("%s duplicate create links: got %d want 1", tc.fieldKey, got)
			}
			requireManualReferenceLink(t, harness, result.RecordID, tc.wantLinkID, tc.fieldKey, "references_record")

			replay := mustCreateRow(t, store, actor, incident.ID, tc.viewSchemaID, clientTxnID, values, collections, Time(30*time.Minute))
			if replay.RecordID != result.RecordID {
				t.Fatalf("%s replay record_id: got %s want %s", tc.fieldKey, replay.RecordID, result.RecordID)
			}
			requireCoordinationCollectionItemCount(t, replay.Payload["row"].(map[string]any), tc.fieldKey, 1)
			if got := countLinksForField(t, harness, result.RecordID, tc.fieldKey); got != 1 {
				t.Fatalf("%s duplicate replay links: got %d want 1", tc.fieldKey, got)
			}
		})
	}

	riskClientTxnID := "txn-workbook_interaction-collaboration-duplicates-risk"
	riskValues := MinimumValues(actor.ID, artifacts.HandoffViewSchemaID)
	riskCollections := map[string]any{"handoff.open_risk_refs": map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_risk_ref", "risk_ref_text": " Repeated risk reference "}, map[string]any{"op": "add_risk_ref", "risk_ref_text": "Repeated risk reference"}}}}
	handoff := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, riskClientTxnID, riskValues, riskCollections, Time(time.Minute))
	requireCoordinationCollectionItemCount(t, handoff.Payload["row"].(map[string]any), "handoff.open_risk_refs", 1)
	if got := countActiveRiskRefs(t, harness, handoff.RecordID); got != 1 {
		t.Fatalf("handoff risk duplicate create refs: got %d want 1", got)
	}

	riskReplay := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, riskClientTxnID, riskValues, riskCollections, Time(31*time.Minute))
	if riskReplay.RecordID != handoff.RecordID {
		t.Fatalf("handoff risk replay record_id: got %s want %s", riskReplay.RecordID, handoff.RecordID)
	}
	requireCoordinationCollectionItemCount(t, riskReplay.Payload["row"].(map[string]any), "handoff.open_risk_refs", 1)
	if got := countActiveRiskRefs(t, harness, handoff.RecordID); got != 1 {
		t.Fatalf("handoff risk duplicate replay refs: got %d want 1", got)
	}
}

func TestCoordinationCollectionsAndValidation_Unit(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "workbook_interaction-collaboration-coordination-collections")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, workbookTestConflictTokens())
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "collaboration-collections@example.test", DisplayName: "Collaboration Collections"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-collections-incident", "IR-COLLABORATION-COLLECTIONS", "Workbook inspector collaboration workflow coordination collections")

	partyID := mustCreatePartyFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-party", "Coordination Legal")
	otherPartyID := mustCreatePartyFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-party-other", "Coordination Legal Alternate")
	decisionID := mustCreateDecision(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-decision", "approved", "Approve coordination plan")
	taskID := mustCreateTaskFor(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-task", "Coordinate endpoint logs")
	evidenceID := mustCreateEvidenceFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-evidence", "Coordination evidence")

	otherIncident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-collaboration-foreign-incident", "IR-COLLABORATION-COLLECTIONS-FOREIGN", "Workbook inspector collaboration workflow foreign incident")
	foreignEvidenceID := mustCreateEvidenceFor(t, harness.DB, actor, otherIncident.ID, "txn-workbook_interaction-collaboration-foreign-evidence", "Foreign evidence")
	foreignTaskID := mustCreateTaskFor(t, store, actor, otherIncident.ID, "txn-workbook_interaction-collaboration-foreign-task", "Foreign task")
	foreignDecisionID := mustCreateDecision(t, store, actor, otherIncident.ID, "txn-workbook_interaction-collaboration-foreign-decision", "approved", "Foreign decision")
	foreignPartyID := mustCreatePartyFor(t, harness.DB, actor, otherIncident.ID, "txn-workbook_interaction-collaboration-foreign-party", "Foreign party")
	deletedEvidenceID := mustCreateEvidenceFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-deleted-evidence", "Deleted evidence")
	deletedTaskID := mustCreateTaskFor(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-deleted-task", "Deleted task")
	deletedDecisionID := mustCreateDecision(t, store, actor, incident.ID, "txn-workbook_interaction-collaboration-deleted-decision", "approved", "Deleted decision")
	deletedPartyID := mustCreatePartyFor(t, harness.DB, actor, incident.ID, "txn-workbook_interaction-collaboration-deleted-party", "Deleted party")
	for _, recordID := range map[string]uuid.UUID{
		"evidence": deletedEvidenceID,
		"task":     deletedTaskID,
		"decision": deletedDecisionID,
		"party":    deletedPartyID,
	} {
		envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: recordID, DeletedBy: actor.ID, At: Time(time.Hour)})
	}

	invalidTargets := map[string]struct {
		wrongType uuid.UUID
		foreign   uuid.UUID
		deleted   uuid.UUID
	}{
		"decision":     {wrongType: taskID, foreign: foreignDecisionID, deleted: deletedDecisionID},
		"task_request": {wrongType: decisionID, foreign: foreignTaskID, deleted: deletedTaskID},
		"evidence":     {wrongType: taskID, foreign: foreignEvidenceID, deleted: deletedEvidenceID},
	}
	for _, field := range []struct {
		viewSchemaID string
		fieldKey     string
		targetType   string
	}{
		{artifacts.CommLogViewSchemaID, "comm_log.decision_ids", "decision"},
		{artifacts.CommLogViewSchemaID, "comm_log.action_task_ids", "task_request"},
		{artifacts.HandoffViewSchemaID, "handoff.open_task_ids", "task_request"},
		{artifacts.HandoffViewSchemaID, "handoff.open_decision_ids", "decision"},
		{artifacts.StatusReviewViewSchemaID, "status_review.blocked_task_ids", "task_request"},
		{artifacts.StatusReviewViewSchemaID, "status_review.pending_evidence_ids", "evidence"},
		{artifacts.StatusReviewViewSchemaID, "status_review.open_decision_ids", "decision"},
		{artifacts.LessonViewSchemaID, "lesson.follow_up_task_ids", "task_request"},
		{artifacts.LessonViewSchemaID, "lesson.evidence_refs", "evidence"},
	} {
		for _, invalid := range []struct {
			name string
			id   uuid.UUID
		}{
			{name: "wrong-type", id: invalidTargets[field.targetType].wrongType},
			{name: "foreign", id: invalidTargets[field.targetType].foreign},
			{name: "deleted", id: invalidTargets[field.targetType].deleted},
		} {
			before := countDurableState(t, harness, incident.ID)
			clientTxnID := "txn-workbook_interaction-collaboration-invalid-" + strings.ReplaceAll(field.fieldKey, ".", "-") + "-" + invalid.name
			createBody3 := map[string]any{"client_txn_id": clientTxnID,
				field.fieldKey: Collection(addOptionalSurfaceRecordRef(invalid.id))}
			for key, value := range MinimumValues(actor.ID, field.viewSchemaID) {
				createBody3[key] = value
			}
			createOutcome3, err := workbookroutetest.CreateWorkbookRow(store, ctx, workbook.CreateCommand{Actor: actor, IncidentID: incident.ID, ViewSchemaID: field.viewSchemaID, RequestID: "req-" + clientTxnID, Now: Time(2 * time.Hour)}, httptestx.JSONReader(t, createBody3))
			requireMutationValidation(t, createOutcome3, err, field.fieldKey, "invalid_value")
			requireDurableState(t, harness, incident.ID, before, field.fieldKey+" "+invalid.name)
		}
	}

	for _, fieldKey := range []string{"comm_log.audience_party_ids", "comm_log.attendee_party_ids"} {
		for _, invalid := range []struct {
			name string
			id   uuid.UUID
		}{
			{name: "wrong-type", id: taskID},
			{name: "foreign", id: foreignPartyID},
			{name: "deleted", id: deletedPartyID},
		} {
			before := countDurableState(t, harness, incident.ID)
			clientTxnID := "txn-workbook_interaction-collaboration-invalid-" + strings.ReplaceAll(fieldKey, ".", "-") + "-" + invalid.name
			createBody4 := map[string]any{"client_txn_id": clientTxnID,
				fieldKey: Collection(map[string]any{"op": "add_party_ref", "party_id": invalid.id})}
			for key, value := range MinimumValues(actor.ID, artifacts.CommLogViewSchemaID) {
				createBody4[key] = value
			}
			createOutcome4, err := workbookroutetest.CreateWorkbookRow(store, ctx, workbook.CreateCommand{Actor: actor, IncidentID: incident.ID, ViewSchemaID: artifacts.CommLogViewSchemaID, RequestID: "req-" + clientTxnID, Now: Time(3 * time.Hour)}, httptestx.JSONReader(t, createBody4))
			requireMutationValidation(t, createOutcome4, err, fieldKey, "invalid_value")
			requireDurableState(t, harness, incident.ID, before, fieldKey+" "+invalid.name)
		}
	}

	comm := mustCreateRow(t, store, actor, incident.ID, artifacts.CommLogViewSchemaID, "txn-workbook_interaction-collaboration-comm-collections", map[string]any{"comm_log.comm_type": "briefing",
		"comm_log.audience":           "Leadership source text",
		"comm_log.channel_or_meeting": "Bridge",
		"comm_log.summary":            "Collection coordination update"}, map[string]any{"comm_log.decision_ids": Collection(addOptionalSurfaceRecordRef(decisionID), addOptionalSurfaceRecordRef(decisionID)),
		"comm_log.action_task_ids":    Collection(addOptionalSurfaceRecordRef(taskID), addOptionalSurfaceRecordRef(taskID)),
		"comm_log.audience_party_ids": Collection(map[string]any{"op": "add_party_ref", "party_id": partyID}, map[string]any{"op": "add_party_ref", "party_id": partyID})}, Time(4*time.Hour))
	commRow := comm.Payload["row"].(map[string]any)
	requireCoordinationCellValue(t, commRow, "comm_log.audience", "Leadership source text")
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.decision_ids", 1)
	requireCollectionItemKind(t, commRow, "comm_log.decision_ids", "record_ref")
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.action_task_ids", 1)
	requireCoordinationCollectionItemCount(t, commRow, "comm_log.audience_party_ids", 1)
	requireCollectionItemKind(t, commRow, "comm_log.audience_party_ids", "party_ref")
	requireManualReferenceLink(t, harness, comm.RecordID, decisionID, "comm_log.decision_ids", "references_record")
	requireManualReferenceLink(t, harness, comm.RecordID, taskID, "comm_log.action_task_ids", "references_record")
	requireManualReferenceLink(t, harness, comm.RecordID, partyID, "comm_log.audience_party_ids", "references_record")

	commWithAttendee := mustPatch(t, store, actor, comm.RecordID, artifacts.CommLogViewSchemaID, 1, "txn-workbook_interaction-collaboration-comm-add-attendee",
		CollectionChange("comm_log.attendee_party_ids", Collection(map[string]any{"op": "add_party_ref", "party_id": otherPartyID})))
	requireCoordinationCellValue(t, commWithAttendee.Payload["row"].(map[string]any), "comm_log.audience", "Leadership source text")
	commWithoutAttendee := mustPatch(t, store, actor, comm.RecordID, artifacts.CommLogViewSchemaID, 2, "txn-workbook_interaction-collaboration-comm-remove-attendee",
		CollectionChange("comm_log.attendee_party_ids", Collection(map[string]any{"op": "remove_party_ref", "item_ref": "party_ref:" + otherPartyID.String()})))
	requireCoordinationCellValue(t, commWithoutAttendee.Payload["row"].(map[string]any), "comm_log.audience", "Leadership source text")

	handoff := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-handoff-collections", map[string]any{"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary": "Open coordination work"}, map[string]any{"handoff.open_task_ids": Collection(addOptionalSurfaceRecordRef(taskID)),
		"handoff.open_decision_ids": Collection(addOptionalSurfaceRecordRef(decisionID)),
		"handoff.open_risk_refs":    map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_risk_ref", "risk_ref_text": " Pending outbound access review "}, map[string]any{"op": "add_risk_ref", "risk_ref_text": "Pending outbound access review"}}}}, Time(5*time.Hour))
	handoffRow := handoff.Payload["row"].(map[string]any)
	requireCoordinationCollectionItemCount(t, handoffRow, "handoff.open_task_ids", 1)
	requireCoordinationCollectionItemCount(t, handoffRow, "handoff.open_decision_ids", 1)
	requireCoordinationCollectionItemCount(t, handoffRow, "handoff.open_risk_refs", 1)
	requireCollectionItemKind(t, handoffRow, "handoff.open_risk_refs", "risk_ref")
	riskRef := requireSingleItemRef(t, handoffRow, "handoff.open_risk_refs", "risk_ref:")
	if got := countActiveRiskRefs(t, harness, handoff.RecordID); got != 1 {
		t.Fatalf("handoff duplicate risk refs: got %d want 1", got)
	}
	if got := countLinksForField(t, harness, handoff.RecordID, "handoff.open_risk_refs"); got != 0 {
		t.Fatalf("risk refs must not create generic record links, got %d", got)
	}
	secondHandoff := mustCreateRow(t, store, actor, incident.ID, artifacts.HandoffViewSchemaID, "txn-workbook_interaction-collaboration-handoff-risk-scoped", map[string]any{"handoff.incoming_owner_user_id": actor.ID,
		"handoff.current_state_summary": "Separate handoff same risk text"}, map[string]any{"handoff.open_risk_refs": map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_risk_ref", "risk_ref_text": "Pending outbound access review"}}}}, Time(6*time.Hour))
	secondRiskRef := requireSingleItemRef(t, secondHandoff.Payload["row"].(map[string]any), "handoff.open_risk_refs", "risk_ref:")
	if got := countActiveRiskRefs(t, harness, secondHandoff.RecordID); got != 1 {
		t.Fatalf("same risk text must be scoped per handoff: got %d want 1", got)
	}
	removedRisk := mustPatch(t, store, actor, handoff.RecordID, artifacts.HandoffViewSchemaID, 1, "txn-workbook_interaction-collaboration-handoff-remove-risk",
		CollectionChange("handoff.open_risk_refs", map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "remove_risk_ref", "item_ref": riskRef}}}))
	requireCoordinationCollectionItemCount(t, removedRisk.Payload["row"].(map[string]any), "handoff.open_risk_refs", 0)
	if got := countActiveRiskRefs(t, harness, secondHandoff.RecordID); got != 1 {
		t.Fatalf("removing one handoff risk ref affected another handoff: got %d want 1", got)
	}

	status := mustCreateRow(t, store, actor, incident.ID, artifacts.StatusReviewViewSchemaID, "txn-workbook_interaction-collaboration-status-collections", map[string]any{"status_review.current_state_summary": "Status with open coordination work"}, map[string]any{"status_review.blocked_task_ids": Collection(addOptionalSurfaceRecordRef(taskID)),
		"status_review.pending_evidence_ids": Collection(addOptionalSurfaceRecordRef(evidenceID)),
		"status_review.open_decision_ids":    Collection(addOptionalSurfaceRecordRef(decisionID))}, Time(7*time.Hour))
	statusRow := status.Payload["row"].(map[string]any)
	requireCoordinationCollectionItemCount(t, statusRow, "status_review.blocked_task_ids", 1)
	requireCoordinationCollectionItemCount(t, statusRow, "status_review.pending_evidence_ids", 1)
	requireCoordinationCollectionItemCount(t, statusRow, "status_review.open_decision_ids", 1)

	lesson := mustCreateRow(t, store, actor, incident.ID, artifacts.LessonViewSchemaID, "txn-workbook_interaction-collaboration-lesson-collections", map[string]any{"lesson.summary": "Follow up on evidence and work"}, map[string]any{"lesson.follow_up_task_ids": Collection(addOptionalSurfaceRecordRef(taskID)),
		"lesson.evidence_refs": Collection(addOptionalSurfaceRecordRef(evidenceID))}, Time(8*time.Hour))
	lessonRow := lesson.Payload["row"].(map[string]any)
	requireCoordinationCollectionItemCount(t, lessonRow, "lesson.follow_up_task_ids", 1)
	requireCoordinationCollectionItemCount(t, lessonRow, "lesson.evidence_refs", 1)

	for _, field := range []struct {
		viewSchemaID string
		recordID     uuid.UUID
		fieldKey     string
		targetType   string
	}{
		{artifacts.CommLogViewSchemaID, comm.RecordID, "comm_log.decision_ids", "decision"},
		{artifacts.CommLogViewSchemaID, comm.RecordID, "comm_log.action_task_ids", "task_request"},
		{artifacts.HandoffViewSchemaID, handoff.RecordID, "handoff.open_task_ids", "task_request"},
		{artifacts.HandoffViewSchemaID, handoff.RecordID, "handoff.open_decision_ids", "decision"},
		{artifacts.StatusReviewViewSchemaID, status.RecordID, "status_review.blocked_task_ids", "task_request"},
		{artifacts.StatusReviewViewSchemaID, status.RecordID, "status_review.pending_evidence_ids", "evidence"},
		{artifacts.StatusReviewViewSchemaID, status.RecordID, "status_review.open_decision_ids", "decision"},
		{artifacts.LessonViewSchemaID, lesson.RecordID, "lesson.follow_up_task_ids", "task_request"},
		{artifacts.LessonViewSchemaID, lesson.RecordID, "lesson.evidence_refs", "evidence"},
	} {
		for _, invalid := range []struct {
			name    string
			itemRef string
		}{
			{name: "wrong-type", itemRef: "record_ref:" + invalidTargets[field.targetType].wrongType.String()},
			{name: "foreign", itemRef: "record_ref:" + invalidTargets[field.targetType].foreign.String()},
			{name: "deleted", itemRef: "record_ref:" + invalidTargets[field.targetType].deleted.String()},
		} {
			requireInvalidCollectionPatch(t, harness, store, actor, incident.ID, field.recordID, field.viewSchemaID, field.fieldKey, Collection(map[string]any{"op": "remove_record_ref", "item_ref": invalid.itemRef}), field.fieldKey+" remove "+invalid.name)
		}
	}

	for _, field := range []struct {
		recordID uuid.UUID
		fieldKey string
	}{
		{comm.RecordID, "comm_log.audience_party_ids"},
		{comm.RecordID, "comm_log.attendee_party_ids"},
	} {
		for _, invalid := range []struct {
			name    string
			itemRef string
		}{
			{name: "wrong-type", itemRef: "party_ref:" + taskID.String()},
			{name: "foreign", itemRef: "party_ref:" + foreignPartyID.String()},
			{name: "deleted", itemRef: "party_ref:" + deletedPartyID.String()},
		} {
			requireInvalidCollectionPatch(t, harness, store, actor, incident.ID, field.recordID, artifacts.CommLogViewSchemaID, field.fieldKey, Collection(map[string]any{"op": "remove_party_ref", "item_ref": invalid.itemRef}), field.fieldKey+" remove "+invalid.name)
		}
	}

	for _, invalid := range []struct {
		name    string
		itemRef string
	}{
		{name: "foreign-source", itemRef: secondRiskRef},
		{name: "deleted", itemRef: riskRef},
		{name: "invalid", itemRef: "risk_ref:00000000-0000-0000-0000-000000000000"},
	} {
		requireInvalidCollectionPatch(t, harness, store, actor, incident.ID, handoff.RecordID, artifacts.HandoffViewSchemaID, "handoff.open_risk_refs", Collection(map[string]any{"op": "remove_risk_ref", "item_ref": invalid.itemRef}), "handoff.open_risk_refs remove "+invalid.name)
	}
}

func mustCreateRow(t testing.TB, store *workbook.WorkbookContributionCatalog, actor authn.UserRecord, incidentID uuid.UUID, viewSchemaID string, clientTxnID string, values map[string]any, collections map[string]any, now time.Time) workbook.MutationResult {
	t.Helper()
	createBody5 := map[string]any{"client_txn_id": clientTxnID}
	for key, value := range values {
		createBody5[key] = value
	}
	for key, value := range collections {
		createBody5[key] = value
	}
	createOutcome5, err := workbookroutetest.CreateWorkbookRow(store, context.Background(), workbook.CreateCommand{Actor: actor, IncidentID: incidentID, ViewSchemaID: viewSchemaID, RequestID: "req-" + clientTxnID, Now: now}, httptestx.JSONReader(t, createBody5))
	result := workbookroutetest.RequireMutationResult(t, createOutcome5, err)
	return result
}

func StringPtr(value string) *string {
	return &value
}

func Time(offset time.Duration) time.Time {
	return time.Date(2026, 5, 19, 15, 0, 0, 0, time.UTC).Add(offset)
}

func MinimumValues(actorID uuid.UUID, viewSchemaID string) map[string]any {
	switch viewSchemaID {
	case artifacts.CommLogViewSchemaID:
		return map[string]any{"comm_log.comm_type": "briefing",
			"comm_log.audience":           "Audience text",
			"comm_log.channel_or_meeting": "Bridge",
			"comm_log.summary":            "Coordination update"}
	case artifacts.HandoffViewSchemaID:
		return map[string]any{"handoff.incoming_owner_user_id": actorID,
			"handoff.current_state_summary": "Handoff state"}
	case artifacts.StatusReviewViewSchemaID:
		return map[string]any{"status_review.current_state_summary": "Status review state"}
	case artifacts.LessonViewSchemaID:
		return map[string]any{"lesson.summary": "Lesson summary"}
	default:
		return map[string]any{}
	}
}

type DurableState struct {
	Records     int
	Artifacts   int
	RecordLinks int
	RiskRefs    int
}

func countDurableState(t testing.TB, harness *storesupport.StoreHarness, incidentID uuid.UUID) DurableState {
	t.Helper()
	var state DurableState
	if err := harness.DB.QueryRow(context.Background(), `
SELECT
    (SELECT COUNT(*) FROM records WHERE incident_id = $1),
    (SELECT COUNT(*) FROM artifacts WHERE incident_id = $1),
    (SELECT COUNT(*) FROM record_links WHERE incident_id = $1),
    (SELECT COUNT(*) FROM handoff_risk_refs WHERE incident_id = $1)
`, incidentID).Scan(&state.Records, &state.Artifacts, &state.RecordLinks, &state.RiskRefs); err != nil {
		t.Fatalf("count durable state: %v", err)
	}
	return state
}

func requireDurableState(t testing.TB, harness *storesupport.StoreHarness, incidentID uuid.UUID, want DurableState, context string) {
	t.Helper()
	got := countDurableState(t, harness, incidentID)
	if got != want {
		t.Fatalf("%s changed durable state: got %#v want %#v", context, got, want)
	}
}

func countSQLDurableState(t testing.TB, db *sql.DB, incidentID string) DurableState {
	t.Helper()
	var state DurableState
	if err := db.QueryRowContext(context.Background(), `
SELECT
    (SELECT COUNT(*) FROM records WHERE incident_id = $1),
    (SELECT COUNT(*) FROM artifacts WHERE incident_id = $1),
    (SELECT COUNT(*) FROM record_links WHERE incident_id = $1),
    (SELECT COUNT(*) FROM handoff_risk_refs WHERE incident_id = $1)
`, incidentID).Scan(&state.Records, &state.Artifacts, &state.RecordLinks, &state.RiskRefs); err != nil {
		t.Fatalf("count durable SQL state: %v", err)
	}
	return state
}

func requireSQLDurableState(t testing.TB, db *sql.DB, incidentID string, want DurableState, context string) {
	t.Helper()
	got := countSQLDurableState(t, db, incidentID)
	if got != want {
		t.Fatalf("%s changed durable SQL state: got %#v want %#v", context, got, want)
	}
}

func countSQLProjectionRows(t testing.TB, db *sql.DB, incidentID string, artifactType string) int {
	t.Helper()
	var count int
	if err := db.QueryRowContext(context.Background(), `
SELECT COUNT(*)
  FROM artifact_grid_projection
 WHERE incident_id = $1
   AND artifact_type = $2
`, incidentID, artifactType).Scan(&count); err != nil {
		t.Fatalf("count projection rows for %s: %v", artifactType, err)
	}
	return count
}

func requireArtifactType(t testing.TB, harness *storesupport.StoreHarness, recordID uuid.UUID, artifactType string) {
	t.Helper()
	var recordType, gotArtifactType string
	if err := harness.DB.QueryRow(context.Background(), `
SELECT r.record_type, a.artifact_type
  FROM records r
  JOIN artifacts a ON a.incident_id = r.incident_id AND a.record_id = r.record_id
 WHERE r.record_id = $1
`, recordID).Scan(&recordType, &gotArtifactType); err != nil {
		t.Fatalf("query artifact type: %v", err)
	}
	if recordType != "artifact" || gotArtifactType != artifactType {
		t.Fatalf("unexpected artifact identity: record_type=%q artifact_type=%q want artifact/%s", recordType, gotArtifactType, artifactType)
	}
}

func requireMutationValidation(t testing.TB, outcome workbook.MutationOutcome, err error, field string, reason string) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected operational failure: %v", err)
	}
	if err := outcome.Validate(); err != nil {
		t.Fatalf("invalid mutation outcome: %v", err)
	}
	failure, ok := outcome.Failure()
	if !ok {
		t.Fatal("expected rejected mutation")
	}
	gotField, gotReason, ok := failure.InvalidPayloadDetail()
	if !ok || gotField != field || gotReason != reason {
		t.Fatalf("unexpected validation failure: kind=%q field=%q reason=%q", failure.Kind(), gotField, gotReason)
	}
}

func requireInvalidCollectionPatch(t testing.TB, harness *storesupport.StoreHarness, store *workbook.WorkbookContributionCatalog, actor authn.UserRecord, incidentID uuid.UUID, recordID uuid.UUID, viewSchemaID string, fieldKey string, collection map[string]any, context string) {
	t.Helper()
	before := countDurableState(t, harness, incidentID)
	baseVersion := RecordVersion(t, harness.DB, recordID)
	patchOutcome, err := Patch(t, store, actor, recordID, viewSchemaID, baseVersion, "txn-workbook_interaction-collaboration-invalid-"+strings.ReplaceAll(context, " ", "-"), CollectionChange(fieldKey, collection))
	requireMutationValidation(t, patchOutcome, err, fieldKey, "invalid_value")
	requireDurableState(t, harness, incidentID, before, context)
	if got := RecordVersion(t, harness.DB, recordID); got != baseVersion {
		t.Fatalf("%s changed row version: got %d want %d", context, got, baseVersion)
	}
}

func requireNoRecordChanged(t testing.TB, client *incidentwstest.Client, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return
		}
		message, err := client.AwaitNextMessage(remaining)
		if err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				return
			}
			t.Fatalf("wait for no record_changed: %v", err)
		}
		if message.Type == "record_changed" {
			t.Fatalf("unexpected record_changed after rejected create: %s", string(message.Payload))
		}
	}
}

func expectDecodePatchRejected(t testing.TB, viewSchemaID string, fieldKey string, value any) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"view_schema_id":   viewSchemaID,
		"base_row_version": 1,
		"client_txn_id":    "txn-workbook_interaction-collaboration-decode-reject-" + fieldKey,
		"changes": []map[string]any{
			{
				"field_key": fieldKey,
				"value":     value,
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal patch payload: %v", err)
	}
	if _, admissionErr := artifacts.AdmitPatch(strings.NewReader(string(payload))); admissionErr == nil {
		t.Fatalf("expected patch decode to reject %s", fieldKey)
	}
}

func requireCoordinationCellValue(t testing.TB, row map[string]any, fieldKey string, want any) {
	t.Helper()
	got := row["cells"].(map[string]any)[fieldKey].(map[string]any)["value"]
	if got != want {
		t.Fatalf("unexpected %s value: got %#v want %#v", fieldKey, got, want)
	}
}

func requireCellNonEmpty(t testing.TB, row map[string]any, fieldKey string) {
	t.Helper()
	got := row["cells"].(map[string]any)[fieldKey].(map[string]any)["value"]
	if got == nil || got == "" {
		t.Fatalf("expected non-empty %s value, got %#v", fieldKey, got)
	}
}

func requireCoordinationCollectionItemCount(t testing.TB, row map[string]any, fieldKey string, want int) {
	t.Helper()
	items := CollectionItems(t, row, fieldKey)
	if len(items) != want {
		t.Fatalf("unexpected %s item count: got %d want %d items=%#v", fieldKey, len(items), want, items)
	}
}

func requireCollectionItemKind(t testing.TB, row map[string]any, fieldKey string, itemKind string) {
	t.Helper()
	for _, item := range CollectionItems(t, row, fieldKey) {
		if item["item_kind"] != itemKind {
			t.Fatalf("unexpected %s item kind: got %#v want %s", fieldKey, item["item_kind"], itemKind)
		}
	}
}

func requireSingleItemRef(t testing.TB, row map[string]any, fieldKey string, prefix string) string {
	t.Helper()
	items := CollectionItems(t, row, fieldKey)
	if len(items) != 1 {
		t.Fatalf("expected one %s item, got %#v", fieldKey, items)
	}
	itemRef, ok := items[0]["item_ref"].(string)
	if !ok || !strings.HasPrefix(itemRef, prefix) {
		t.Fatalf("unexpected %s item_ref: %#v", fieldKey, items[0]["item_ref"])
	}
	return itemRef
}

func CollectionItems(t testing.TB, row map[string]any, fieldKey string) []map[string]any {
	t.Helper()
	value := CollectionValue(t, row, fieldKey)
	switch items := value["items"].(type) {
	case []map[string]any:
		return items
	case []any:
		result := make([]map[string]any, 0, len(items))
		for _, item := range items {
			itemMap, ok := item.(map[string]any)
			if !ok {
				t.Fatalf("unexpected %s item shape: %#v", fieldKey, item)
			}
			result = append(result, itemMap)
		}
		return result
	default:
		t.Fatalf("unexpected %s items shape: %#v", fieldKey, value["items"])
		return nil
	}
}

func CollectionValue(t testing.TB, row map[string]any, fieldKey string) map[string]any {
	t.Helper()
	value := row["cells"].(map[string]any)[fieldKey].(map[string]any)["value"].(map[string]any)
	if value["kind"] != "collection_value_v1" {
		t.Fatalf("expected %s to be collection_value_v1, got %#v", fieldKey, value)
	}
	return value
}

func requireCollectionUnordered(t testing.TB, row map[string]any, fieldKey string) {
	t.Helper()
	value := CollectionValue(t, row, fieldKey)
	if value["ordered"] != false {
		t.Fatalf("%s ordered: got %#v want false", fieldKey, value["ordered"])
	}
}

func requireRecordRefItemShape(t testing.TB, row map[string]any, fieldKey string, targetID uuid.UUID) {
	t.Helper()
	requireCollectionUnordered(t, row, fieldKey)
	items := CollectionItems(t, row, fieldKey)
	if len(items) != 1 {
		t.Fatalf("expected one %s item, got %#v", fieldKey, items)
	}
	item := items[0]
	requireExactItemKeys(t, item, "display_text", "item_kind", "item_ref", "linked_record_id", "view_schema_id")
	if surface, ok := item["view_schema_id"].(string); !ok || !strings.HasPrefix(surface, "cartulary.view.") {
		t.Fatalf("%s item must name its base surface, got %#v", fieldKey, item["view_schema_id"])
	}
	target := targetID.String()
	requireItemString(t, item, "item_kind", "record_ref")
	requireItemString(t, item, "item_ref", "record_ref:"+target)
	requireItemString(t, item, "linked_record_id", target)
	if displayText, ok := item["display_text"].(string); !ok || displayText == "" {
		t.Fatalf("%s display_text must be non-empty string, got %#v", fieldKey, item["display_text"])
	}
}

func requirePartyRefItemShape(t testing.TB, row map[string]any, fieldKey string, partyID uuid.UUID) {
	t.Helper()
	requireCollectionUnordered(t, row, fieldKey)
	items := CollectionItems(t, row, fieldKey)
	if len(items) != 1 {
		t.Fatalf("expected one %s item, got %#v", fieldKey, items)
	}
	item := items[0]
	requireExactItemKeys(t, item, "display_text", "item_kind", "item_ref", "party_id", "view_schema_id")
	requireItemString(t, item, "view_schema_id", "cartulary.view.parties.v1")
	target := partyID.String()
	requireItemString(t, item, "item_kind", "party_ref")
	requireItemString(t, item, "item_ref", "party_ref:"+target)
	requireItemString(t, item, "party_id", target)
	if displayText, ok := item["display_text"].(string); !ok || displayText == "" {
		t.Fatalf("%s display_text must be non-empty string, got %#v", fieldKey, item["display_text"])
	}
}

func requireRiskRefItemShape(t testing.TB, row map[string]any, fieldKey string, riskText string) {
	t.Helper()
	requireCollectionUnordered(t, row, fieldKey)
	items := CollectionItems(t, row, fieldKey)
	if len(items) != 1 {
		t.Fatalf("expected one %s item, got %#v", fieldKey, items)
	}
	item := items[0]
	requireExactItemKeys(t, item, "display_text", "item_kind", "item_ref", "risk_ref_id", "risk_ref_text")
	requireItemString(t, item, "item_kind", "risk_ref")
	requireItemString(t, item, "display_text", riskText)
	requireItemString(t, item, "risk_ref_text", riskText)
	riskRefID, ok := item["risk_ref_id"].(string)
	if !ok || riskRefID == "" {
		t.Fatalf("%s risk_ref_id must be non-empty string, got %#v", fieldKey, item["risk_ref_id"])
	}
	requireItemString(t, item, "item_ref", "risk_ref:"+riskRefID)
}

func requireExactItemKeys(t testing.TB, item map[string]any, keys ...string) {
	t.Helper()
	if len(item) != len(keys) {
		t.Fatalf("unexpected item keys: got %#v want %v", item, keys)
	}
	for _, key := range keys {
		if _, ok := item[key]; !ok {
			t.Fatalf("missing item key %s in %#v", key, item)
		}
	}
}

func requireItemString(t testing.TB, item map[string]any, key string, want string) {
	t.Helper()
	if got, ok := item[key].(string); !ok || got != want {
		t.Fatalf("unexpected %s: got %#v want %q in %#v", key, item[key], want, item)
	}
}

func requireFilterMatchesOnly(t testing.TB, store *workbook.WorkbookContributionCatalog, incidentID uuid.UUID, viewSchemaID string, filter viewschema.Filter, wantRecordID uuid.UUID) {
	t.Helper()
	queryProvider7, ok := store.QueryFor(viewSchemaID)
	if !ok {
		t.Fatalf("query provider missing for %s", viewSchemaID)
	}
	rowsPage, err := queryProvider7.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incidentID, ViewSchemaID: viewSchemaID, Query: viewschema.QueryMeta{
		Filters: []viewschema.Filter{filter},
		Sort:    []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}},
	}, Window: querypage.Window{Limit: 100}})
	if rowsPage.HasMore {
		t.Fatal("fixture exceeds explicit 100-row query window")
	}
	rows := rowsPage.Rows
	if err != nil {
		t.Fatalf("query %s filter %#v: %v", viewSchemaID, filter, err)
	}
	if len(rows) != 1 || rows[0]["record_id"] != wantRecordID.String() {
		t.Fatalf("query %s filter %#v returned rows %#v, want only %s", viewSchemaID, filter, rows, wantRecordID)
	}
}

func requireProjectedRow(t testing.TB, store *workbook.WorkbookContributionCatalog, incidentID uuid.UUID, viewSchemaID string, query viewschema.QueryMeta, recordID uuid.UUID, groupField string, groupValue any) {
	t.Helper()
	queryProvider8, ok := store.QueryFor(viewSchemaID)
	if !ok {
		t.Fatalf("query provider missing for %s", viewSchemaID)
	}
	rowsPage, err := queryProvider8.QueryRowsPage(context.Background(), workbook.QueryCommand{IncidentID: incidentID, ViewSchemaID: viewSchemaID, Query: query, Window: querypage.Window{Limit: 100}})
	if rowsPage.HasMore {
		t.Fatal("fixture exceeds explicit 100-row query window")
	}
	rows := rowsPage.Rows
	if err != nil {
		t.Fatalf("query %s projections: %v", viewSchemaID, err)
	}
	if len(rows) != 1 || rows[0]["record_id"] != recordID.String() {
		t.Fatalf("query %s returned rows %#v, want only %s", viewSchemaID, rows, recordID)
	}
	groupValues := rows[0]["group_values"].(map[string]any)
	if groupValues[groupField] != groupValue {
		t.Fatalf("unexpected group value for %s: got %#v want %#v", groupField, groupValues[groupField], groupValue)
	}
}

func requireRecordOrder(t testing.TB, rows []map[string]any, want []uuid.UUID) {
	t.Helper()
	if len(rows) != len(want) {
		t.Fatalf("unexpected row count: got %d want %d rows=%#v", len(rows), len(want), rows)
	}
	for index, id := range want {
		if rows[index]["record_id"] != id.String() {
			t.Fatalf("unexpected row order at %d: got %v want %s rows=%#v", index, rows[index]["record_id"], id, rows)
		}
	}
}

func requireManualReferenceLink(t testing.TB, harness *storesupport.StoreHarness, sourceID uuid.UUID, targetID uuid.UUID, fieldKey string, linkType string) {
	t.Helper()
	var provenance string
	var confidence sql.NullInt64
	if err := harness.DB.QueryRow(context.Background(), `
SELECT provenance, confidence
  FROM record_links
 WHERE src_record_id = $1
   AND dst_record_id = $2
   AND field_key = $3
   AND link_type = $4
   AND deleted_at IS NULL
`, sourceID, targetID, fieldKey, linkType).Scan(&provenance, &confidence); err != nil {
		t.Fatalf("query manual reference link %s %s -> %s: %v", fieldKey, sourceID, targetID, err)
	}
	if provenance != "manual" || confidence.Valid {
		t.Fatalf("manual link %s must preserve provenance=manual confidence=NULL, got provenance=%q confidence=%#v", fieldKey, provenance, confidence)
	}
}

func countActiveRiskRefs(t testing.TB, harness *storesupport.StoreHarness, handoffID uuid.UUID) int {
	t.Helper()
	var count int
	if err := harness.DB.QueryRow(context.Background(), `
SELECT COUNT(*)
  FROM handoff_risk_refs
 WHERE handoff_record_id = $1
   AND deleted_at IS NULL
`, handoffID).Scan(&count); err != nil {
		t.Fatalf("count risk refs: %v", err)
	}
	return count
}

func countLinksForField(t testing.TB, harness *storesupport.StoreHarness, sourceID uuid.UUID, fieldKey string) int {
	t.Helper()
	var count int
	if err := harness.DB.QueryRow(context.Background(), `
SELECT COUNT(*)
  FROM record_links
 WHERE src_record_id = $1
   AND field_key = $2
   AND deleted_at IS NULL
`, sourceID, fieldKey).Scan(&count); err != nil {
		t.Fatalf("count links for %s: %v", fieldKey, err)
	}
	return count
}
