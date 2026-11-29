package entities_test

import (
	"context"
	"net/http"
	"reflect"
	"testing"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	viewtest "github.com/JochiRaider/cartulary/internal/platform/viewschema/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/incidentwstest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/lifecyclecontract"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	workbookscenariotest "github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

// entity-resolution / REQ-01-196..REQ-01-227, REQ-02-039..REQ-02-044 / AC-188..AC-190, AC-221..AC-225.
func TestResolveRoute_Integration(t *testing.T) {
	t.Run("current protected target admission", exerciseMentionTargetAdmission)
	for _, entityType := range []string{"host", "identity"} {
		t.Run("deleted "+entityType+" target is concealed without mutation", func(t *testing.T) {
			harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity-resolve-deleted-" + entityType, TestRouteMode: appserver.TestRouteModeDisabled})
			login, actorID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
			incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
				"client_txn_id": "txn-deleted-target-incident",
				"incident_key":  "IR-DELETED-TARGET",
				"title":         "Deleted mention target admission",
			})
			incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
			timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, actorID, timelinetest.RecordID)
			targetID, mentionID, fieldKey := entitytest.CanonicalHostRecordID, entitytest.HostMentionID, timelinetest.FieldHostRefs
			if entityType == "host" {
				entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, targetID, "Target", "target", "", "")
			} else {
				targetID, mentionID, fieldKey = entitytest.CanonicalIdentityRecordID, entitytest.IdentityMentionID, timelinetest.FieldIdentityRefs
				entitytest.SeedIdentityRecord(t, harness.DB, incidentID, actorID, targetID, "Target", "target@example.test", "target@example.test", "TARGET")
			}
			entitytest.SeedMention(t, harness.DB, actorID, mentionID, timelinetest.RecordID, fieldKey, entityType, "Target", "unresolved", nil, nil)
			envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: targetID, DeletedBy: actorID})
			before := workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String())
			beforeMention := entitytest.LookupMention(t, harness.DB, mentionID)
			request := entitytest.MentionResolveRoutePayload(1, "txn-deleted-target-resolve", "resolve_item", &targetID, nil)
			do := func() *http.Response {
				return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost,
					harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+mentionID.String()+"/resolve", request,
					httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
			}
			httptestx.RequireErrorEnvelope(t, do(), http.StatusNotFound, "resolved_record_not_found")
			if got := workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String()); got != before {
				t.Fatalf("deleted target rejection changed source/history/publication: %+v -> %+v", before, got)
			}
			if got := entitytest.LookupMention(t, harness.DB, mentionID); !reflect.DeepEqual(got, beforeMention) {
				t.Fatalf("deleted target rejection changed mention: %#v -> %#v", beforeMention, got)
			}
			if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM record_links WHERE incident_id = $1`, incidentID); got != 0 {
				t.Fatalf("deleted target rejection left %d links", got)
			}
			if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM route_idempotency WHERE scope_key = $1`, mentionID.String()); got != 0 {
				t.Fatalf("deleted target rejection left %d mention receipts", got)
			}
			// The identical request is valid after restoration; rejection must not
			// consume its transaction identity or fail for an unrelated fixture defect.
			if _, err := harness.DB.ExecContext(context.Background(), `UPDATE records SET deleted_at = NULL, deleted_by_user_id = NULL WHERE record_id = $1`, targetID); err != nil {
				t.Fatal(err)
			}
			httptestx.RequireSuccessData(t, do(), http.StatusOK)
			resolved := entitytest.LookupMention(t, harness.DB, mentionID)
			entitytest.RequireMentionStatus(t, resolved, entitytest.MentionStatusResolved)
			if resolved.ResolvedRecordID == nil || *resolved.ResolvedRecordID != targetID || resolved.RowVersion != 2 {
				t.Fatalf("restored target did not resolve exactly once: %#v", resolved)
			}
		})
	}

	// REQ-01-211, REQ-01-705 / AC-614: a soft-deleted source record is
	// classified after its lock, before the incident lifecycle and the mention
	// version. Committed replay still precedes it (REQ-01-212).
	t.Run("deleted source record must be restored first", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity-resolve-deleted-source", TestRouteMode: appserver.TestRouteModeDisabled})
		login, actorID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
			"client_txn_id": "txn-deleted-source-incident",
			"incident_key":  "IR-DELETED-SOURCE",
			"title":         "Deleted mention source classification",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, actorID, timelinetest.RecordID)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, entitytest.CanonicalHostRecordID, "WS-031", "WS-031", "", "")
		entitytest.SeedMention(t, harness.DB, actorID, entitytest.HostMentionID, timelinetest.RecordID, timelinetest.FieldHostRefs, "host", "WS-031", "unresolved", nil, nil)
		do := func(payload map[string]any) *http.Response {
			return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost,
				harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve", payload,
				httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
		}
		committed := entitytest.MentionResolveRoutePayload(1, "txn-deleted-source-committed", entitytest.MentionActionResolve, &entitytest.CanonicalHostRecordID, nil)
		first := httptestx.RequireSuccessData(t, do(committed), http.StatusOK)
		envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: timelinetest.RecordID, DeletedBy: actorID, AtLastUpdate: true})

		before := workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String())
		beforeMention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		receipts := func() int {
			return storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM route_idempotency WHERE scope_key = $1`, entitytest.HostMentionID.String())
		}
		beforeReceipts := receipts()
		requireUnchanged := func(name string) {
			t.Helper()
			if got := workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String()); got != before {
				t.Fatalf("%s changed source/history/publication: %+v -> %+v", name, before, got)
			}
			if got := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID); !reflect.DeepEqual(got, beforeMention) {
				t.Fatalf("%s changed the mention: %#v -> %#v", name, beforeMention, got)
			}
			if got := receipts(); got != beforeReceipts {
				t.Fatalf("%s consumed a mention receipt: %d -> %d", name, beforeReceipts, got)
			}
		}

		replay := httptestx.RequireSuccessData(t, do(committed), http.StatusOK)
		if replay["change_set_id"] != first["change_set_id"] {
			t.Fatalf("replay after source deletion changed the committed result: %#v -> %#v", first, replay)
		}
		requireUnchanged("replay")

		current := entitytest.MentionResolveRoutePayload(2, "txn-deleted-source-current", "revert_to_unresolved", nil, nil)
		httptestx.RequireErrorEnvelope(t, do(current), http.StatusConflict, "record_deleted_use_restore")
		requireUnchanged("current-version action")

		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE incidents SET status = 'closed', closed_at = now() WHERE id = $1`, incidentID); err != nil {
			t.Fatal(err)
		}
		before = workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String())
		stale := entitytest.MentionResolveRoutePayload(1, "txn-deleted-source-stale-closed", "revert_to_unresolved", nil, nil)
		httptestx.RequireErrorEnvelope(t, do(stale), http.StatusConflict, "record_deleted_use_restore")
		requireUnchanged("stale action in a closed incident")

		// Once restored, the same request reaches the lifecycle step; the
		// rejection consumed no transaction identity.
		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE records SET deleted_at = NULL, deleted_by_user_id = NULL WHERE record_id = $1`, timelinetest.RecordID); err != nil {
			t.Fatal(err)
		}
		httptestx.RequireErrorEnvelope(t, do(stale), http.StatusConflict, "incident_closed")
	})

	t.Run("resolve_item uses authoritative route replay and history conformance", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-01-resolve-conformance", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-01-resolve-conf-incident",
			"incident_key":  "IR-I401-RC",
			"title":         "Record relationships entity-resolution resolve conformance",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		entitytest.SeedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, timelinetest.FieldHostRefs, "host", "WS-023", "unresolved", nil, nil)

		body := entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-resolve-conformance", entitytest.MentionActionResolve, &entitytest.CanonicalHostRecordID, nil)
		url := harness.Server.HTTP.URL + "/api/v1/entity-mentions/" + entitytest.HostMentionID.String() + "/resolve"
		do := func(payload any) *http.Response {
			return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, url, payload, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		}
		first := httptestx.RequireSuccessData(t, do(body), http.StatusOK)
		workbookscenariotest.RequireChangeSetAttribution(t, harness.DB, first["change_set_id"].(string), adminUserID.String(), "entities.entity_mentions.resolve", "txn-entity_linking-i-4-01-resolve-conformance")
		before := workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String())
		replay := httptestx.RequireSuccessData(t, do(body), http.StatusOK)
		if replay["change_set_id"] != first["change_set_id"] || !reflect.DeepEqual(replay["source_record"], first["source_record"]) {
			t.Fatalf("replay changed result: %#v %#v", first, replay)
		}
		httptestx.RequireErrorEnvelope(t, do(entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-resolve-conformance", entitytest.MentionActionDismiss, nil, nil)), http.StatusConflict, "client_txn_conflict")
		if got := workbookscenariotest.SnapshotIncidentMutationEffects(t, harness.DB, incidentID.String()); got != before {
			t.Fatalf("replay/divergence changed history: %+v -> %+v", before, got)
		}

		mention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusResolved)
		if mention.ResolvedRecordID == nil || *mention.ResolvedRecordID != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected route conformance resolve to leave mention resolved to target, got %#v", mention)
		}
	})

	t.Run("resolve_item persists durable state, replays idempotently, and emits websocket invalidation", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-01-resolve", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-01-resolve-incident",
			"incident_key":  "IR-I401-R",
			"title":         "Record relationships entity-resolution resolve route",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		entitytest.SeedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, timelinetest.FieldHostRefs, "host", "WS-023", "unresolved", nil, nil)

		setMentionHistoryCreationFixture(t, harness.DB, entitytest.HostMentionID)

		socket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), viewtest.TimelineViewSchemaID, adminLogin.Session.Value)
		defer socket.Close(1000, "test_complete")

		payload := entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-resolve", entitytest.MentionActionResolve, uuidPointer(entitytest.CanonicalHostRecordID), nil)
		resp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			payload,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		data := httptestx.RequireSuccessData(t, resp, http.StatusOK)
		if data["incident_id"] != incidentID.String() {
			t.Fatalf("unexpected incident_id in mention action payload: %#v", data)
		}
		if got := int64(data["source_record"].(map[string]any)["row_version"].(float64)); got != 2 {
			t.Fatalf("expected source record row_version=2 after resolve_item, got %#v", data)
		}
		revisionsupport.RequireOneRecordChangeIntentPerRevisionSQL(t, harness.DB, data["change_set_id"].(string))
		resolvedAt := mentionHistoryResolutionClock(t, harness.DB, entitytest.HostMentionID)
		requireRetainedMentionPair(t, harness.DB, data["change_set_id"].(string), entitytest.HostMentionID,
			expectedMentionHistory(entitytest.HostMentionID, timelinetest.RecordID, adminUserID, "entities-test-support", "ws-023", "unresolved", 1, nil, nil),
			expectedMentionHistory(entitytest.HostMentionID, timelinetest.RecordID, adminUserID, "entities-test-support", "ws-023", "resolved", 2, &entitytest.CanonicalHostRecordID, &resolvedAt))

		mention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusResolved)
		if mention.ResolvedRecordID == nil || *mention.ResolvedRecordID != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected resolve_item to point mention at the target record, got %#v", mention)
		}
		if mention.ResolutionMethod == nil || *mention.ResolutionMethod != "explicit_resolve_route" {
			t.Fatalf("expected resolve route provenance marker, got %#v", mention)
		}
		link := linktest.LookupActiveLink(t, harness.DB, incidentID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host")
		linktest.RequireActiveLink(t, link, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host", "manual", nil)

		changes := incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{timelinetest.RecordID: 2, entitytest.CanonicalHostRecordID: 1})
		socketPayload := changes[timelinetest.RecordID]
		if socketPayload.ChangeSetID.String() != data["change_set_id"] {
			t.Fatalf("expected websocket to carry the mention action change_set_id, got payload=%#v response=%#v", socketPayload, data)
		}
		hostSocketPayload := changes[entitytest.CanonicalHostRecordID]
		if hostSocketPayload.ChangeSetID.String() != data["change_set_id"] {
			t.Fatalf("expected host websocket invalidation to carry the mention action change_set_id, got payload=%#v response=%#v", hostSocketPayload, data)
		}
		if !stringSliceContains(hostSocketPayload.ChangedFieldKeys, "host.linked_event_count") {
			t.Fatalf("expected host linked-event count invalidation, got %#v", hostSocketPayload)
		}
		hostRow := workbookscenariotest.FindRow(
			t,
			workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.HostsViewSchemaID, adminLogin),
			entitytest.CanonicalHostRecordID.String(),
		)
		hostCells := hostRow["cells"].(map[string]any)
		if got := hostCells["host.linked_event_count"].(map[string]any)["value"]; got != float64(1) {
			t.Fatalf("expected resolved host to expose one linked event, got %#v row=%#v", got, hostRow)
		}
		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE host_grid_projection SET linked_event_count = 0 WHERE record_id = $1`, entitytest.CanonicalHostRecordID); err != nil {
			t.Fatalf("corrupt resolved host linked-event count: %v", err)
		}
		if err := harness.Projections.RebuildIncident(context.Background(), incidentID); err != nil {
			t.Fatalf("rebuild resolved host projection: %v", err)
		}
		rebuiltHostRow := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.HostsViewSchemaID, adminLogin), entitytest.CanonicalHostRecordID.String())
		if got := rebuiltHostRow["cells"].(map[string]any)["host.linked_event_count"].(map[string]any)["value"]; got != float64(1) {
			t.Fatalf("expected rebuild to restore one linked event, got %#v row=%#v", got, rebuiltHostRow)
		}

		replayResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			payload,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		replayData := httptestx.RequireSuccessData(t, replayResp, http.StatusOK)
		if replayData["change_set_id"] != data["change_set_id"] {
			t.Fatalf("expected replay to reuse the original payload, got %#v %#v", data, replayData)
		}
		revisionsupport.RequireOneRecordChangeIntentPerRevisionSQL(t, harness.DB, data["change_set_id"].(string))
		if got := storesupport.QueryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM route_idempotency
 WHERE route_key = $1
   AND actor_user_id::text = $2
   AND scope_key = $3
   AND client_txn_id = $4
`, "entities.entity_mentions.resolve", adminUserID.String(), entitytest.HostMentionID.String(), "txn-entity_linking-i-4-01-resolve"); got != 1 {
			t.Fatalf("expected one route idempotency row for a replayed mention action, got %d", got)
		}

		divergentResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-resolve", "dismiss_item", nil, nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")
	})

	t.Run("dismiss_item removes active links and fails closed on stale or illegal transitions", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-01-dismiss", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-01-dismiss-incident",
			"incident_key":  "IR-I401-D",
			"title":         "Record relationships entity-resolution dismiss route",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		entitytest.SeedResolvedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, timelinetest.FieldHostRefs, "host", "WS-023")
		linktest.SeedRecordLink(t, harness.DB, incidentID, adminUserID, linktest.ManualLinkID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host", "manual", nil)

		socket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), viewtest.TimelineViewSchemaID, adminLogin.Session.Value)
		defer socket.Close(1000, "test_complete")

		resp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-dismiss", "dismiss_item", nil, nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		data := httptestx.RequireSuccessData(t, resp, http.StatusOK)
		if got := int64(data["entity_mention"].(map[string]any)["row_version"].(float64)); got != 2 {
			t.Fatalf("expected mention row_version=2 after dismiss_item, got %#v", data)
		}

		dismissed := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, dismissed, entitytest.MentionStatusDismissed)
		if got := storesupport.QueryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_links
 WHERE incident_id = $1
   AND src_record_id = $2
   AND dst_record_id = $3
   AND link_type = 'observed_on_host'
   AND deleted_at IS NULL
`, incidentID, timelinetest.RecordID, entitytest.CanonicalHostRecordID); got != 0 {
			t.Fatalf("expected dismiss_item to remove the active link, got %d active rows", got)
		}
		changes := incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{timelinetest.RecordID: 2, entitytest.CanonicalHostRecordID: 1})
		hostChange := changes[entitytest.CanonicalHostRecordID]
		if !stringSliceContains(hostChange.ChangedFieldKeys, "host.linked_event_count") {
			t.Fatalf("expected dismiss to invalidate host linked-event count, got %#v", hostChange)
		}
		hostRow := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.HostsViewSchemaID, adminLogin), entitytest.CanonicalHostRecordID.String())
		if got := hostRow["cells"].(map[string]any)["host.linked_event_count"].(map[string]any)["value"]; got != float64(0) {
			t.Fatalf("expected dismiss to project zero linked events, got %#v row=%#v", got, hostRow)
		}

		staleResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-stale", "revert_to_unresolved", nil, nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		staleBody := httptestx.RequireErrorEnvelope(t, staleResp, http.StatusConflict, "row_version_conflict")
		if staleBody["error"].(map[string]any)["details"].(map[string]any)["current_mention_row_version"] != float64(2) {
			t.Fatalf("expected current_mention_row_version=2 on stale update, got %#v", staleBody)
		}

		illegalResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(2, "txn-entity_linking-i-4-01-illegal", "dismiss_item", nil, nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		illegalBody := httptestx.RequireErrorEnvelope(t, illegalResp, http.StatusConflict, "illegal_transition")
		illegalDetails := illegalBody["error"].(map[string]any)["details"].(map[string]any)
		if guards, ok := illegalDetails["violated_guards"].([]any); illegalDetails["from_status"] != "dismissed" || illegalDetails["to_status"] != "dismissed" ||
			illegalDetails["reason_code"] != "transition_not_allowed" || !ok || len(guards) != 0 {
			t.Fatalf("expected complete matrix-rejection details from dismissed, got %#v", illegalBody)
		}
		// AC-606: the emitted vocabulary is registered for this machine.
		lifecyclecontract.RequireDetails(t, "entity_mention.resolution_status", illegalDetails)
		hostRowAfterFailures := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.HostsViewSchemaID, adminLogin), entitytest.CanonicalHostRecordID.String())
		if got := hostRowAfterFailures["cells"].(map[string]any)["host.linked_event_count"].(map[string]any)["value"]; got != float64(0) {
			t.Fatalf("failed mention actions changed the projected linked-event count: %#v", hostRowAfterFailures)
		}
	})

	t.Run("revert_to_unresolved restores unresolved mention state and emits websocket invalidation", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-01-revert", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-01-revert-incident",
			"incident_key":  "IR-I401-U",
			"title":         "Record relationships entity-resolution revert route",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		entitytest.SeedResolvedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, timelinetest.FieldHostRefs, "host", "WS-023")
		linktest.SeedRecordLink(t, harness.DB, incidentID, adminUserID, linktest.ManualLinkID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host", "manual", nil)

		socket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), viewtest.TimelineViewSchemaID, adminLogin.Session.Value)
		defer socket.Close(1000, "test_complete")

		resp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-revert", "revert_to_unresolved", nil, nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		data := httptestx.RequireSuccessData(t, resp, http.StatusOK)
		if got := int64(data["source_record"].(map[string]any)["row_version"].(float64)); got != 2 {
			t.Fatalf("expected source record row_version=2 after revert_to_unresolved, got %#v", data)
		}

		mention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusUnresolved)
		if mention.RawText != "WS-023" || mention.ResolvedRecordID != nil || mention.ResolutionMethod != nil {
			t.Fatalf("expected revert_to_unresolved to preserve raw_text and clear resolution metadata, got %#v", mention)
		}
		changes := incidentwstest.RequireRecordChangedEvents(t, socket, map[uuid.UUID]int64{timelinetest.RecordID: 2, entitytest.CanonicalHostRecordID: 1})
		hostChange := changes[entitytest.CanonicalHostRecordID]
		if !stringSliceContains(hostChange.ChangedFieldKeys, "host.linked_event_count") {
			t.Fatalf("expected revert to invalidate host linked-event count, got %#v", hostChange)
		}
		hostRow := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.HostsViewSchemaID, adminLogin), entitytest.CanonicalHostRecordID.String())
		if got := hostRow["cells"].(map[string]any)["host.linked_event_count"].(map[string]any)["value"]; got != float64(0) {
			t.Fatalf("expected revert to project zero linked events, got %#v row=%#v", got, hostRow)
		}
	})

	t.Run("authorization and target validation are re-derived from live state", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-01-access", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-01-access-incident",
			"incident_key":  "IR-I401-A",
			"title":         "Record relationships entity-resolution access checks",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		entitytest.SeedIdentityRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalIdentityRecordID, "Alex Analyst", "alex.analyst@example.test", "alex.analyst@example.test", "ALEXA")
		entitytest.SeedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, timelinetest.FieldHostRefs, "host", "WS-023", "unresolved", nil, nil)

		if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE incident_memberships
   SET role = 'viewer',
       updated_at = now(),
       updated_by_user_id = $3
 WHERE incident_id = $1
   AND user_id = $2
`, incidentID, adminUserID, adminUserID); err != nil {
			t.Fatalf("demote incident membership: %v", err)
		}
		deniedResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-denied", "resolve_item", uuidPointer(entitytest.CanonicalHostRecordID), nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, deniedResp, http.StatusForbidden, "authorization_denied")

		if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE incident_memberships
   SET role = 'admin',
       updated_at = now(),
       updated_by_user_id = $3
 WHERE incident_id = $1
   AND user_id = $2
`, incidentID, adminUserID, adminUserID); err != nil {
			t.Fatalf("restore incident membership: %v", err)
		}

		otherActor := authflowtest.SeedActor(t, harness.DB, authflowtest.ActorAttributes{Email: "entity_linking-i401-other@example.test", DisplayName: "EntityLinking I401 Other"})
		otherIncident := storesupport.CreateIncidentInStore(t, harness.Pool, otherActor, "txn-entity_linking-i-4-01-hidden-incident", "IR-I401-H", "Record relationships entity-resolution hidden")
		entitytest.SeedHostRecord(t, harness.DB, otherIncident.ID, otherActor.ID, entitytest.DuplicateHostRecordID, "Hidden WS-023", "HIDDEN-WS-023", "", "")

		hiddenResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-hidden", "resolve_item", uuidPointer(entitytest.DuplicateHostRecordID), nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, hiddenResp, http.StatusNotFound, "resolved_record_not_found")

		otherVisibleIncident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-01-visible-incident",
			"incident_key":  "IR-I401-V",
			"title":         "Record relationships entity-resolution visible other incident",
		})
		otherVisibleIncidentID := storesupport.MustUUID(t, otherVisibleIncident["incident_id"].(string))
		entitytest.SeedHostRecord(t, harness.DB, otherVisibleIncidentID, adminUserID, entitytest.StubHostRecordID, "Visible WS-023", "VISIBLE-WS-023", "", "")

		crossIncidentResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-cross", "resolve_item", uuidPointer(entitytest.StubHostRecordID), nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, crossIncidentResp, http.StatusBadRequest, "invalid_mutation_payload")

		wrongTypeResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+entitytest.HostMentionID.String()+"/resolve",
			entitytest.MentionResolveRoutePayload(1, "txn-entity_linking-i-4-01-wrong-type", "resolve_item", uuidPointer(entitytest.CanonicalIdentityRecordID), nil),
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, wrongTypeResp, http.StatusBadRequest, "invalid_mutation_payload")

		mention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusUnresolved)
		envelopetest.RequireRowVersionStable(t, 1, mention.RowVersion)
		if got := storesupport.QueryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_links
 WHERE incident_id = $1
   AND src_record_id = $2
   AND deleted_at IS NULL
`, incidentID, timelinetest.RecordID); got != 0 {
			t.Fatalf("expected invalid or unauthorized target attempts to leave record links untouched, got %d active rows", got)
		}
	})
}

// entity-resolution / REQ-02-035..REQ-02-036, REQ-02-054..REQ-02-055, REQ-02-059..REQ-02-063 / AC-022, AC-186.
