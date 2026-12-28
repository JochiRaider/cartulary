package entities_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"

	"github.com/google/uuid"

	assessmenttest "github.com/JochiRaider/cartulary/internal/modules/assessments/testsupport"
	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/asserttest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	viewtest "github.com/JochiRaider/cartulary/internal/platform/viewschema/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/auditassert"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport/incidentwstest"
	"github.com/JochiRaider/cartulary/internal/testutil/contractassert"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	workbookscenariotest "github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"

	"github.com/JochiRaider/cartulary/internal/testutil/testdeadline"
)

func TestExplicitMergeRoute_Integration(t *testing.T) {
	t.Run("claim preparation drift", exerciseMergeClaimPreparationDrift)
	t.Run("reference dependency protection", exerciseMergeReferenceScope)
	t.Run("soft-deleted counterparts", exerciseMergeDeletedCounterparts)
	t.Run("dependent refresh and publication", exerciseMergeDependentPublication)
	t.Run("entity route failures enforce authentication csrf visibility role and body precedence", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-entity-route-failure-precedence", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := appsupport.CreateIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-route-precedence-incident",
			"incident_key":  "IR-ROUTE-PRECEDENCE",
			"title":         "Entity route failure precedence",
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "Survivor", "SURVIVOR", "", "")
		entitytest.SeedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateHostRecordID, "Loser", "LOSER", "", "")
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, timelinetest.FieldHostRefs, "host", "SURVIVOR", "unresolved", nil, nil)

		type failureCounts struct {
			changeSets      int
			mutations       int
			idempotencyRows int
			hostProjection  int
		}
		counts := func() failureCounts {
			return failureCounts{
				changeSets:      storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM change_sets WHERE incident_id = $1`, incidentID),
				mutations:       storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM change_set_mutations m JOIN change_sets c ON c.change_set_id = m.change_set_id WHERE c.incident_id = $1`, incidentID),
				idempotencyRows: storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM route_idempotency WHERE scope_key IN ($1, $2, $3)`, entitytest.CanonicalHostRecordID.String(), entitytest.DuplicateHostRecordID.String(), entitytest.HostMentionID.String()),
				hostProjection:  storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM host_grid_projection WHERE incident_id = $1`, incidentID),
			}
		}
		before := counts()
		socket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), viewtest.HostsViewSchemaID, adminLogin.Session.Value)
		defer socket.Close(1000, "test_complete")

		mergeMalformedPath := harness.Server.HTTP.URL + "/api/v1/records/not-a-uuid/merge"
		mentionMalformedPath := harness.Server.HTTP.URL + "/api/v1/entity-mentions/not-a-uuid/resolve"
		for _, url := range []string{mergeMalformedPath, mentionMalformedPath} {
			httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, url, "{"), http.StatusUnauthorized, "session_required")
			httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, url, "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF)), http.StatusForbidden, "csrf_verification_failed")
		}
		httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, mergeMalformedPath, "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusNotFound, "incident_not_found")
		httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, mentionMalformedPath, "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusNotFound, "entity_mention_not_found")

		hiddenRecordID := uuid.New()
		hiddenMentionID := uuid.New()
		httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/records/"+hiddenRecordID.String()+"/merge", "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusNotFound, "incident_not_found")
		httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/entity-mentions/"+hiddenMentionID.String()+"/resolve", "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusNotFound, "entity_mention_not_found")

		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE incident_memberships SET role = 'viewer', updated_at = now(), updated_by_user_id = $3 WHERE incident_id = $1 AND user_id = $2`, incidentID, adminUserID, adminUserID); err != nil {
			t.Fatalf("demote entity route actor: %v", err)
		}
		mergeURL := harness.Server.HTTP.URL + "/api/v1/records/" + entitytest.CanonicalHostRecordID.String() + "/merge"
		mentionURL := harness.Server.HTTP.URL + "/api/v1/entity-mentions/" + entitytest.HostMentionID.String() + "/resolve"
		for _, url := range []string{mergeURL, mentionURL} {
			httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, url, "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusForbidden, "authorization_denied")
		}
		if _, err := harness.DB.ExecContext(context.Background(), `UPDATE incident_memberships SET role = 'admin', updated_at = now(), updated_by_user_id = $3 WHERE incident_id = $1 AND user_id = $2`, incidentID, adminUserID, adminUserID); err != nil {
			t.Fatalf("restore entity route actor: %v", err)
		}
		for _, url := range []string{mergeURL, mentionURL} {
			httptestx.RequireErrorEnvelope(t, httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, url, "{", httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusBadRequest, "invalid_mutation_payload")
			for _, body := range []string{
				`null`,
				`{"member":1,"member":2}`,
				`{} {}`,
			} {
				httptestx.RequireErrorEnvelope(
					t,
					httptestx.DoRawJSON(t, http.DefaultClient,
						http.MethodPost,
						url,
						body,
						httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
						httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
					),
					http.StatusBadRequest,
					"invalid_mutation_payload",
				)
			}
		}

		otherActor := authflowtest.SeedActor(t, harness.DB, authflowtest.ActorAttributes{Email: "entity_linking-route-precedence-other@example.test", DisplayName: "EntityLinking Route Other"})
		otherIncident := storesupport.CreateIncidentInStore(t, harness.Pool, otherActor, "txn-entity_linking-route-precedence-hidden-incident", "IR-ROUTE-PRECEDENCE-HIDDEN", "Entity route hidden incident")
		hiddenLoserID := uuid.New()
		entitytest.SeedHostRecord(t, harness.DB, otherIncident.ID, otherActor.ID, hiddenLoserID, "Hidden loser", "HIDDEN-LOSER", "", "")

		for _, loserID := range []string{"not-a-uuid", uuid.New().String(), hiddenLoserID.String()} {
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, mergeURL, map[string]any{
				"loser_record_id":           loserID,
				"survivor_base_row_version": 1,
				"loser_base_row_version":    1,
				"client_txn_id":             "txn-entity_linking-route-precedence-" + loserID,
			}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
			httptestx.RequireErrorEnvelope(t, resp, http.StatusNotFound, "incident_not_found")
		}

		if after := counts(); after != before {
			t.Fatalf("entity route failures mutated durable state: before=%#v after=%#v", before, after)
		}
		incidentwstest.ExpectNoSocketMessage(t, socket)
	})

	t.Run("host merge repoints live fan-out and preserves survivor reuse", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-03", TestRouteMode: appserver.TestRouteModeDisabled})
		appsupport.RequireSchemaTables(t, harness.DB, "entity-resolution", "hosts", "identities", "entity_mentions", "record_tags", "assessments")

		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := createIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-03-incident",
			"incident_key":  "IR-I403",
			"title":         "Entity merge",
		})
		incidentID := mustUUID(t, incident["incident_id"].(string))
		timelineSocket := incidentwstest.ConnectViewSocket(t, harness.Server, incidentID.String(), viewtest.TimelineViewSchemaID, adminLogin.Session.Value)
		defer timelineSocket.Close(1000, "test_complete")

		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateHostRecordID, "WS-023 duplicate", "WS-023-DUP", "ws-023.corp.example.test", "")
		seedEntityAlias(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateHostRecordID, "host", "Workstation 23")
		seedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		seedResolvedMention(t, harness.DB, adminUserID, entitytest.HostMentionID, timelinetest.RecordID, entitytest.DuplicateHostRecordID, timelinetest.FieldHostRefs, "WS-023")
		setMentionHistoryCreationFixture(t, harness.DB, entitytest.HostMentionID)
		resolvedAt := mentionHistoryResolutionClock(t, harness.DB, entitytest.HostMentionID)

		seedRecordLink(t, harness.DB, incidentID, adminUserID, linktest.DuplicateLinkID, timelinetest.RecordID, entitytest.DuplicateHostRecordID, "observed_on_host", "import", nil)
		seedRecordTag(t, harness.DB, incidentID, adminUserID, linktest.TagIDSurvivor, entitytest.CanonicalHostRecordID, "critical-host")
		seedRecordTag(t, harness.DB, incidentID, adminUserID, linktest.TagIDLoser, entitytest.DuplicateHostRecordID, "critical-host")
		seedAssessment(t, harness.DB, incidentID, adminUserID, assessmenttest.HostAssessmentID, entitytest.DuplicateHostRecordID, "host", "confirmed")

		mergeCall := func() *http.Response {
			return httptestx.DoJSON(t, http.DefaultClient,
				http.MethodPost,
				harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge",
				map[string]any{
					"loser_record_id":           entitytest.DuplicateHostRecordID.String(),
					"survivor_base_row_version": 1,
					"loser_base_row_version":    1,
					"client_txn_id":             "txn-entity_linking-i-4-03-merge",
					"reason":                    "  merge duplicate host  ",
				},
				httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
				httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
			)
		}
		// Fail after the old relationship has been tombstoned. The route owns
		// rollback of every source, projection, history and idempotency effect.
		state := func() string {
			t.Helper()
			var value string
			if err := harness.DB.QueryRow(`SELECT jsonb_build_object(
 'records',(SELECT jsonb_agg(to_jsonb(r) ORDER BY record_id) FROM records r WHERE incident_id=$1),
 'links',(SELECT jsonb_agg(to_jsonb(l) ORDER BY record_link_id) FROM record_links l WHERE incident_id=$1),
 'mentions',(SELECT jsonb_agg(to_jsonb(m) ORDER BY entity_mention_id) FROM entity_mentions m JOIN records r ON r.record_id=m.source_record_id WHERE r.incident_id=$1),
 'history',(SELECT count(*) FROM change_sets WHERE incident_id=$1),
 'hosts',(SELECT jsonb_agg(to_jsonb(h) ORDER BY record_id) FROM host_grid_projection h WHERE incident_id=$1),
 'timeline',(SELECT jsonb_agg(to_jsonb(e) ORDER BY record_id) FROM timeline_grid_projection e WHERE incident_id=$1)
)::text`, incidentID).Scan(&value); err != nil {
				t.Fatal(err)
			}
			return value
		}
		beforeFailure := state()
		if _, err := harness.DB.Exec(`CREATE FUNCTION fail_merge_link_recreation() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected merge recreation failure'; END $$;
CREATE TRIGGER fail_merge_link_recreation BEFORE INSERT ON record_links FOR EACH ROW EXECUTE FUNCTION fail_merge_link_recreation()`); err != nil {
			t.Fatal(err)
		}
		failure := mergeCall()
		if failure.StatusCode != http.StatusInternalServerError {
			t.Fatalf("merge failure status=%d", failure.StatusCode)
		}
		_ = failure.Body.Close()
		if after := state(); after != beforeFailure {
			t.Fatal("failed merge left partial source, projection, version or history state")
		}
		if _, err := harness.DB.Exec(`DROP TRIGGER fail_merge_link_recreation ON record_links; DROP FUNCTION fail_merge_link_recreation()`); err != nil {
			t.Fatal(err)
		}
		mergeResp := mergeCall()
		if mergeResp.StatusCode != http.StatusOK {
			t.Fatalf("unexpected status: got %d want %d body=%#v", mergeResp.StatusCode, http.StatusOK, httptestx.ReadJSONBody(t, mergeResp))
		}
		mergeData := httptestx.RequireSuccessEnvelope(t, mergeResp, http.StatusOK)["data"].(map[string]any)
		requireRetainedMentionPair(t, harness.DB, mergeData["change_set_id"].(string), entitytest.HostMentionID,
			expectedMentionHistory(entitytest.HostMentionID, timelinetest.RecordID, adminUserID, "merge-test", "WS-023", "resolved", 1, &entitytest.DuplicateHostRecordID, &resolvedAt),
			expectedMentionHistory(entitytest.HostMentionID, timelinetest.RecordID, adminUserID, "merge-test", "WS-023", "resolved", 2, &entitytest.CanonicalHostRecordID, &resolvedAt))

		if mergeData["incident_id"] != incidentID.String() {
			t.Fatalf("unexpected merge incident: %#v", mergeData)
		}
		if mergeData["survivor_record_id"] != entitytest.CanonicalHostRecordID.String() {
			t.Fatalf("unexpected survivor_record_id: %#v", mergeData)
		}
		if mergeData["loser_record_id"] != entitytest.DuplicateHostRecordID.String() {
			t.Fatalf("unexpected loser_record_id: %#v", mergeData)
		}
		if mergeData["record_type"] != "host" {
			t.Fatalf("unexpected canonical record_type: %#v", mergeData)
		}
		if got := int64(mergeData["survivor_row_version"].(float64)); got != 2 {
			t.Fatalf("expected survivor_row_version=2, got %d", got)
		}
		if got := int64(mergeData["loser_row_version"].(float64)); got != 2 {
			t.Fatalf("expected loser_row_version=2, got %d", got)
		}
		if mergeData["merged_into_record_id"] != entitytest.CanonicalHostRecordID.String() {
			t.Fatalf("expected merged_into_record_id to echo survivor, got %#v", mergeData)
		}

		// Counts follow the fixture: one mention/link/assessment, one duplicate
		// tag and one distinct suggestion alias. The loser FQDN fills an empty
		// canonical field; its distinct hostname remains an active secondary.
		requireMergeSummary(t, mergeData["merge_summary"].(map[string]any), "host", map[string]int{
			"repointed_mention_resolution_count":    1,
			"repointed_link_count":                  1,
			"deduped_link_count":                    0,
			"repointed_tag_count":                   0,
			"deduped_tag_count":                     1,
			"repointed_assessment_count":            1,
			"suggestion_aliases_copied_count":       1,
			"suggestion_alias_duplicate_noop_count": 0,
			"provenance_only_retained_count":        0,
		}, []mergeClassExpectation{{"aad_device_id", 0, 0}, {"fqdn", 1, 0}, {"hostname", 0, 1}})

		survivorState, survivorMergedInto, survivorRowVersion, survivorFQDN := lookupHostState(t, harness.DB, entitytest.CanonicalHostRecordID)
		if survivorState != "canonical" || survivorMergedInto != nil || survivorRowVersion != 2 || survivorFQDN != "ws-023.corp.example.test" {
			t.Fatalf("unexpected survivor host state after merge: state=%s merged_into=%v row_version=%d fqdn=%q", survivorState, survivorMergedInto, survivorRowVersion, survivorFQDN)
		}
		loserState, loserMergedInto, loserRowVersion, _ := lookupHostState(t, harness.DB, entitytest.DuplicateHostRecordID)
		if loserState != "merged" || loserMergedInto == nil || *loserMergedInto != entitytest.CanonicalHostRecordID || loserRowVersion != 2 {
			t.Fatalf("unexpected loser host state after merge: state=%s merged_into=%v row_version=%d", loserState, loserMergedInto, loserRowVersion)
		}

		mention := lookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusResolved)
		if mention.ResolvedRecordID == nil || *mention.ResolvedRecordID != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected merge to repoint mention to survivor, got %#v", mention)
		}
		if mention.RowVersion != 2 {
			t.Fatalf("expected merge to increment mention row_version, got %#v", mention)
		}

		link := lookupActiveLink(t, harness.DB, incidentID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host")
		linktest.RequireActiveLink(t, link, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host", "import", nil)
		if got := queryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_links
 WHERE record_link_id = $1
   AND deleted_at IS NULL
`, linktest.DuplicateLinkID); got != 0 {
			t.Fatalf("expected loser-targeted active link to disappear, got %d active rows", got)
		}

		if got := queryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_tags
 WHERE incident_id = $1
   AND record_id = $2
   AND normalized_tag_name = 'critical-host'
   AND deleted_at IS NULL
`, incidentID, entitytest.CanonicalHostRecordID); got != 1 {
			t.Fatalf("expected one active survivor tag after dedupe, got %d", got)
		}
		if got := queryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_tags
 WHERE record_id = $1
   AND deleted_at IS NULL
`, entitytest.DuplicateHostRecordID); got != 0 {
			t.Fatalf("expected loser active tags to be cleared, got %d", got)
		}
		if got := lookupAssessmentSubject(t, harness.DB, assessmenttest.HostAssessmentID); got != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected loser assessment to repoint to survivor, got %s", got)
		}
		revisionsupport.RequireOneRecordChangeIntentPerRevisionSQL(t, harness.DB, mergeData["change_set_id"].(string))

		// The merge revises the survivor, the loser and the assessment it
		// repoints; the Timeline event is a dependent at its own row version.
		changes := incidentwstest.RequireRecordChangedEvents(t, timelineSocket, map[uuid.UUID]int64{
			timelinetest.RecordID: 1, entitytest.CanonicalHostRecordID: 2, entitytest.DuplicateHostRecordID: 2, assessmenttest.HostAssessmentID: 2,
		})
		if assessmentChange := changes[assessmenttest.HostAssessmentID]; assessmentChange.ChangeSetID.String() != mergeData["change_set_id"] ||
			len(assessmentChange.AffectedViews) != 1 || assessmentChange.AffectedViews[0].ChangeKind != "invalidate" {
			t.Fatalf("expected the repointed assessment to invalidate for the merge, got %#v", assessmentChange)
		}
		timelineChange := changes[timelinetest.RecordID]
		if timelineChange.ChangeSetID.String() != mergeData["change_set_id"] {
			t.Fatalf("expected websocket invalidation to carry the merge change_set_id, got timeline=%#v merge=%#v", timelineChange, mergeData)
		}
		survivorChange := changes[entitytest.CanonicalHostRecordID]
		if len(survivorChange.AffectedViews) != 1 || survivorChange.AffectedViews[0].ChangeKind != "invalidate" {
			t.Fatalf("expected survivor invalidation, got %#v", survivorChange)
		}
		loserChange := changes[entitytest.DuplicateHostRecordID]
		if len(loserChange.AffectedViews) != 1 || loserChange.AffectedViews[0].ChangeKind != "remove" {
			t.Fatalf("expected explicit loser removal, got %#v", loserChange)
		}
		viewLogin := adminLogin
		hostRows := workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.HostsViewSchemaID, viewLogin)
		if len(hostRows) != 1 || hostRows[0]["record_id"] != entitytest.CanonicalHostRecordID.String() {
			t.Fatalf("public Hosts query must contain exactly the survivor and no merged loser: %#v", hostRows)
		}
		survivorRow := workbookscenariotest.FindRow(t, hostRows, entitytest.CanonicalHostRecordID.String())
		if got := survivorRow["cells"].(map[string]any)["host.linked_event_count"].(map[string]any)["value"]; got != float64(1) {
			t.Fatalf("expected merge to project the repointed linked event on the survivor, got %#v row=%#v", got, survivorRow)
		}

		timelineRow := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.TimelineViewSchemaID, viewLogin), timelinetest.RecordID.String())
		hostItem := workbookscenariotest.RequireSingleCollectionItem(t, timelineRow, timelinetest.FieldHostRefs)
		if hostItem["item_kind"] != "resolved_ref" || hostItem["raw_text"] != "WS-023" || hostItem["resolved_record_id"] != entitytest.CanonicalHostRecordID.String() {
			t.Fatalf("public Timeline Host reference must preserve raw text and resolve to the survivor: %#v", hostItem)
		}

		replayResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge",
			map[string]any{
				"loser_record_id":           entitytest.DuplicateHostRecordID.String(),
				"survivor_base_row_version": 1,
				"loser_base_row_version":    1,
				"client_txn_id":             "txn-entity_linking-i-4-03-merge",
				"reason":                    "  merge duplicate host  ",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		replayData := httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"].(map[string]any)
		if replayData["change_set_id"] != mergeData["change_set_id"] {
			t.Fatalf("expected replayed merge to return the stored payload, got %#v %#v", mergeData, replayData)
		}
		revisionsupport.RequireOneRecordChangeIntentPerRevisionSQL(t, harness.DB, mergeData["change_set_id"].(string))

		divergentResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge",
			map[string]any{
				"loser_record_id":           entitytest.DuplicateHostRecordID.String(),
				"survivor_base_row_version": 1,
				"loser_base_row_version":    1,
				"client_txn_id":             "txn-entity_linking-i-4-03-merge",
				"reason":                    "different replay payload",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, divergentResp, http.StatusConflict, "client_txn_conflict")

		createResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/"+viewtest.HostsViewSchemaID+"/rows",
			map[string]any{
				"client_txn_id": "txn-entity_linking-i-4-03-create-after-merge",
				"host.fqdn":     "ws-023.corp.example.test",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusOK)["data"].(map[string]any)
		row := createData["row"].(map[string]any)
		if row["record_id"] != entitytest.CanonicalHostRecordID.String() {
			t.Fatalf("expected carried-forward exact match to reuse survivor, got %#v", createData)
		}
		_ = link
	})

	t.Run("merge conflict exposes both supplied and current versions", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-03-version-conflict", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := createIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-03-version-conflict-incident",
			"incident_key":  "IR-I403-V",
			"title":         "Entity merge version conflict",
		})
		incidentID := mustUUID(t, incident["incident_id"].(string))
		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "Survivor Host", "SURVIVOR", "", "")
		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateHostRecordID, "Loser Host", "LOSER", "", "")
		if _, err := harness.DB.ExecContext(context.Background(), `
WITH updated_records AS (
    UPDATE records
       SET row_version = CASE record_id WHEN $1 THEN 2 ELSE 3 END
     WHERE record_id IN ($1, $2)
 RETURNING record_id, row_version
)
UPDATE hosts h
   SET row_version = u.row_version
  FROM updated_records u
 WHERE h.record_id = u.record_id
`, entitytest.CanonicalHostRecordID, entitytest.DuplicateHostRecordID); err != nil {
			t.Fatalf("advance merge fixture versions: %v", err)
		}

		response := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge",
			map[string]any{
				"loser_record_id":           entitytest.DuplicateHostRecordID.String(),
				"survivor_base_row_version": 1,
				"loser_base_row_version":    2,
				"client_txn_id":             "txn-entity_linking-i-4-03-version-conflict",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		body := httptestx.RequireErrorEnvelope(t, response, http.StatusConflict, "row_version_conflict")
		details := body["error"].(map[string]any)["details"].(map[string]any)
		expected := map[string]any{
			"survivor_record_id":           entitytest.CanonicalHostRecordID.String(),
			"loser_record_id":              entitytest.DuplicateHostRecordID.String(),
			"survivor_base_row_version":    float64(1),
			"loser_base_row_version":       float64(2),
			"survivor_current_row_version": float64(2),
			"loser_current_row_version":    float64(3),
		}
		if !reflect.DeepEqual(details, expected) {
			t.Fatalf("unexpected complete merge conflict details: got=%#v want=%#v", details, expected)
		}
	})

	t.Run("host merge collision uses owner precondition detail shape", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-03-collision-detail", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := createIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-03-collision-detail-incident",
			"incident_key":  "IR-I403-COLLISION",
			"title":         "Entity merge collision",
		})
		incidentID := mustUUID(t, incident["incident_id"].(string))
		blockingRecordID := uuid.New()

		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "Survivor Host", "SURVIVOR-HOST", "survivor-host.corp.example.test", "")
		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateHostRecordID, "Loser Host", "LOSER-HOST", "blocked-host.corp.example.test", "")
		seedHostRecord(t, harness.DB, incidentID, adminUserID, blockingRecordID, "Blocking Host", "BLOCKING-HOST", "blocking-host.corp.example.test", "")
		if _, err := harness.DB.Exec(`
DELETE FROM entity_active_identifier_claims
 WHERE incident_id = $1
   AND entity_type = 'host'
   AND identifier_type = 'fqdn'
	   AND normalized_value = 'blocked-host.corp.example.test'
`, incidentID); err != nil {
			t.Fatalf("release loser claim for collision fixture: %v", err)
		}
		if _, err := harness.DB.Exec(`
INSERT INTO entity_active_identifier_claims (
    incident_id, entity_type, identifier_type, normalized_value, record_id
)
VALUES ($1, 'host', 'fqdn', 'blocked-host.corp.example.test', $2)
`, incidentID, blockingRecordID); err != nil {
			t.Fatalf("seed authoritative-claim collision: %v", err)
		}

		unchanged := func(t testing.TB) map[string]string {
			t.Helper()
			state := map[string]string{}
			for _, table := range []string{"records", "hosts", "entity_mentions", "entity_aliases", "entity_active_identifier_claims", "entity_preserved_identifiers", "host_grid_projection", "change_sets", "change_set_mutations", "record_revisions", "route_idempotency"} {
				var value string
				if err := harness.DB.QueryRow("SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text), '[]'::jsonb)::text FROM " + table + " t").Scan(&value); err != nil {
					t.Fatal(err)
				}
				state[table] = value
			}
			count := collaborationsupport.CountIntents(t, harness.DB, collaborationsupport.IntentSelector{IncidentID: incidentID.String()})
			state["intents"] = fmt.Sprint(count)
			return state
		}
		before := unchanged(t)
		gateClient := *http.DefaultClient
		gateClient.Timeout = 5 * time.Second
		gateSend := func(t *testing.T, survivorBase, loserBase int64) *http.Response {
			return httptestx.DoJSON(t, &gateClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge", map[string]any{
				"loser_record_id": entitytest.DuplicateHostRecordID.String(), "survivor_base_row_version": survivorBase, "loser_base_row_version": loserBase, "client_txn_id": "merge-collision-gates",
			}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		}
		for _, lockedID := range []uuid.UUID{entitytest.CanonicalHostRecordID, entitytest.DuplicateHostRecordID} {
			t.Run("held envelope "+lockedID.String(), func(t *testing.T) {
				ctx, cancel := testdeadline.Context(t)
				defer cancel()
				holder, err := harness.Pool.Begin(ctx)
				if err != nil {
					t.Fatal(err)
				}
				defer holder.Rollback(context.Background())
				if _, err := holder.Exec(ctx, `SELECT record_id FROM records WHERE record_id=$1 FOR UPDATE`, lockedID); err != nil {
					t.Fatal(err)
				}
				for attempt := 0; attempt < 2; attempt++ {
					// The holder remains active until the response arrives. Versions also
					// conflict: destructive lock admission must precede both defects.
					result := httptestx.RequireErrorEnvelope(t, gateSend(t, 2, 2), http.StatusConflict, "record_locked")["error"].(map[string]any)
					if result["retryable"] != true || !reflect.DeepEqual(result["details"], map[string]any{"record_id": lockedID.String()}) {
						t.Fatalf("unsafe lock response: %#v", result)
					}
					if after := unchanged(t); !reflect.DeepEqual(before, after) {
						t.Fatal("held-envelope rejection changed durable state")
					}
				}
			})
		}
		for _, base := range [][2]int64{{2, 1}, {1, 2}} {
			t.Run(fmt.Sprintf("stale versions %d %d", base[0], base[1]), func(t *testing.T) {
				for attempt := 0; attempt < 2; attempt++ {
					result := httptestx.RequireErrorEnvelope(t, gateSend(t, base[0], base[1]), http.StatusConflict, "row_version_conflict")["error"].(map[string]any)
					want := map[string]any{"survivor_record_id": entitytest.CanonicalHostRecordID.String(), "loser_record_id": entitytest.DuplicateHostRecordID.String(), "survivor_base_row_version": float64(base[0]), "loser_base_row_version": float64(base[1]), "survivor_current_row_version": float64(1), "loser_current_row_version": float64(1)}
					if !reflect.DeepEqual(result["details"], want) {
						t.Fatalf("version admission details=%#v want=%#v", result["details"], want)
					}
					if after := unchanged(t); !reflect.DeepEqual(before, after) {
						t.Fatal("stale-version rejection changed durable state")
					}
				}
			})
		}
		mergeResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge",
			map[string]any{
				"loser_record_id":           entitytest.DuplicateHostRecordID.String(),
				"survivor_base_row_version": 1,
				"loser_base_row_version":    1,
				"client_txn_id":             "txn-entity_linking-i-4-03-collision-detail-merge",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		errBody := httptestx.RequireErrorEnvelope(t, mergeResp, http.StatusConflict, "merge_precondition_failed")
		details := errBody["error"].(map[string]any)["details"].(map[string]any)
		if details["reason_code"] != "carry_forward_identifier_collision" {
			t.Fatalf("unexpected merge collision reason_code: %#v", details)
		}
		if details["identifier_class"] != "fqdn" || details["normalized_value"] != "blocked-host.corp.example.test" {
			t.Fatalf("unexpected merge collision identifier details: %#v", details)
		}
		if details["blocking_record_id"] != blockingRecordID.String() {
			t.Fatalf("expected blocking_record_id=%s, got %#v", blockingRecordID, details)
		}
		if _, exists := details["conflicting_record_id"]; exists {
			t.Fatalf("merge collision details must not expose non-owner conflicting_record_id: %#v", details)
		}
		if after := unchanged(t); !reflect.DeepEqual(before, after) {
			t.Fatalf("rejected merge changed durable state: before=%v after=%v", before, after)
		}
	})

	t.Run("merge authorization re-derives current incident role", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-03-authz", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := createIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-03-authz-incident",
			"incident_key":  "IR-I403-A",
			"title":         "Entity merge authz",
		})
		incidentID := mustUUID(t, incident["incident_id"].(string))
		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		seedHostRecord(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateHostRecordID, "WS-023 duplicate", "WS-023-DUP", "", "")

		if _, err := harness.DB.ExecContext(context.Background(), `
UPDATE incident_memberships
   SET role = 'viewer',
       updated_at = now(),
       updated_by_user_id = $3
 WHERE incident_id = $1
   AND user_id = $2
`, incidentID, adminUserID, adminUserID); err != nil {
			t.Fatalf("demote merge actor membership: %v", err)
		}

		resp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalHostRecordID.String()+"/merge",
			map[string]any{
				"loser_record_id":           entitytest.DuplicateHostRecordID.String(),
				"survivor_base_row_version": 1,
				"loser_base_row_version":    1,
				"client_txn_id":             "txn-entity_linking-i-4-03-authz-merge",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		httptestx.RequireErrorEnvelope(t, resp, http.StatusForbidden, "authorization_denied")
	})

	t.Run("identity merge preserves loser lineage, raw mention text, and current-state readback", func(t *testing.T) {
		harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity_linking-i-4-03-identity", TestRouteMode: appserver.TestRouteModeDisabled})
		adminLogin, adminUserID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
		incident := createIncident(t, harness.Server, adminLogin, map[string]any{
			"client_txn_id": "txn-entity_linking-i-4-03-identity-incident",
			"incident_key":  "IR-I403-I",
			"title":         "Entity identity merge",
		})
		incidentID := mustUUID(t, incident["incident_id"].(string))
		viewLogin := adminLogin

		entitytest.SeedIdentityRecord(t, harness.DB, incidentID, adminUserID, entitytest.CanonicalIdentityRecordID, "Alex Analyst", "alex.survivor@example.test", "alex.survivor@example.test", "ALEXSURV")
		entitytest.SeedIdentityRecord(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateIdentityRecordID, "Alex Duplicate", "alex.analyst@example.test", "alex.analyst@example.test", "ALEXA")
		entitytest.SeedEntityAlias(t, harness.DB, incidentID, adminUserID, entitytest.DuplicateIdentityRecordID, "identity", "Case Owner")
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, adminUserID, timelinetest.RecordID)
		entitytest.SeedResolvedMention(t, harness.DB, adminUserID, entitytest.IdentityMentionID, timelinetest.RecordID, entitytest.DuplicateIdentityRecordID, timelinetest.FieldIdentityRefs, "identity", "Case Owner")
		linktest.SeedRecordLink(t, harness.DB, incidentID, adminUserID, linktest.DuplicateLinkID, timelinetest.RecordID, entitytest.DuplicateIdentityRecordID, "observed_as_identity", "manual", nil)
		assessmenttest.SeedAssessment(t, harness.DB, incidentID, adminUserID, assessmenttest.IdentityAssessmentID, entitytest.DuplicateIdentityRecordID, "identity", "confirmed")
		beforeMention := lookupMention(t, harness.DB, entitytest.IdentityMentionID)

		mergeResp := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/records/"+entitytest.CanonicalIdentityRecordID.String()+"/merge",
			map[string]any{
				"loser_record_id":           entitytest.DuplicateIdentityRecordID.String(),
				"survivor_base_row_version": 1,
				"loser_base_row_version":    1,
				"client_txn_id":             "txn-entity_linking-i-4-03-identity-merge",
				"reason":                    "merge duplicate identity",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		mergeData := httptestx.RequireSuccessEnvelope(t, mergeResp, http.StatusOK)["data"].(map[string]any)
		if mergeData["survivor_record_id"] != entitytest.CanonicalIdentityRecordID.String() || mergeData["loser_record_id"] != entitytest.DuplicateIdentityRecordID.String() {
			t.Fatalf("unexpected identity merge payload: %#v", mergeData)
		}
		if mergeData["incident_id"] != incidentID.String() || mergeData["record_type"] != "identity" || mergeData["merged_into_record_id"] != entitytest.CanonicalIdentityRecordID.String() || mergeData["survivor_row_version"] != float64(2) || mergeData["loser_row_version"] != float64(2) {
			t.Fatalf("unexpected identity merge response identity or versions: %#v", mergeData)
		}
		// Both records have distinct UPN/email/SAM values, so all three loser
		// values are carried. No tags, duplicate links or provenance-only values
		// were seeded; the one mention/link/assessment and alias are transferred.
		requireMergeSummary(t, mergeData["merge_summary"].(map[string]any), "identity", map[string]int{
			"repointed_mention_resolution_count":    1,
			"repointed_link_count":                  1,
			"deduped_link_count":                    0,
			"repointed_tag_count":                   0,
			"deduped_tag_count":                     0,
			"repointed_assessment_count":            1,
			"suggestion_aliases_copied_count":       1,
			"suggestion_alias_duplicate_noop_count": 0,
			"provenance_only_retained_count":        0,
		}, []mergeClassExpectation{{"aad_object_id", 0, 0}, {"sid", 0, 0}, {"upn", 0, 1}, {"email", 0, 1}, {"sam_account_name", 0, 1}})

		changeSet := asserttest.LookupChangeSet(t, asserttest.SQLDatabase(harness.DB), mergeData["change_set_id"].(string))
		auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
			ActorUserID: changeSet.ActorUserID,
			Source:      changeSet.Source,
			ClientTxnID: changeSet.ClientTxnID,
			RequestID:   changeSet.RequestID,
			CreatedAt:   changeSet.CreatedAt,
		}, adminUserID.String(), "entities.records.merge", "txn-entity_linking-i-4-03-identity-merge")
		if got := asserttest.CountChangeSetMutations(t, asserttest.SQLDatabase(harness.DB), mergeData["change_set_id"].(string)); got < 2 {
			t.Fatalf("expected identity merge to emit at least two mutation rows, got %d", got)
		}

		survivorState, survivorMergedInto, survivorRowVersion, survivorEmail := lookupIdentityState(t, harness.DB, entitytest.CanonicalIdentityRecordID)
		if survivorState != "canonical" || survivorMergedInto != nil || survivorRowVersion != 2 || survivorEmail != "alex.survivor@example.test" {
			t.Fatalf("unexpected survivor identity state: state=%s merged_into=%v row_version=%d email=%q", survivorState, survivorMergedInto, survivorRowVersion, survivorEmail)
		}
		loserState, loserMergedInto, loserRowVersion, _ := lookupIdentityState(t, harness.DB, entitytest.DuplicateIdentityRecordID)
		if loserState != "merged" || loserMergedInto == nil || *loserMergedInto != entitytest.CanonicalIdentityRecordID || loserRowVersion != 2 {
			t.Fatalf("unexpected loser identity state: state=%s merged_into=%v row_version=%d", loserState, loserMergedInto, loserRowVersion)
		}

		afterMention := lookupMention(t, harness.DB, entitytest.IdentityMentionID)
		entitytest.RequireMentionStatus(t, afterMention, entitytest.MentionStatusResolved)
		if afterMention.ResolvedRecordID == nil || *afterMention.ResolvedRecordID != entitytest.CanonicalIdentityRecordID {
			t.Fatalf("expected identity merge to repoint mention resolution to survivor, got %#v", afterMention)
		}
		entitytest.RequireRawTextPreserved(t, beforeMention.RawText, afterMention.RawText)

		link := linktest.LookupActiveLink(t, harness.DB, incidentID, timelinetest.RecordID, entitytest.CanonicalIdentityRecordID, "observed_as_identity")
		linktest.RequireActiveLink(t, link, timelinetest.RecordID, entitytest.CanonicalIdentityRecordID, "observed_as_identity", "manual", nil)
		if got := assessmenttest.LookupAssessmentSubject(t, harness.DB, assessmenttest.IdentityAssessmentID); got != entitytest.CanonicalIdentityRecordID {
			t.Fatalf("expected identity assessment to repoint to survivor, got %s", got)
		}

		identityEnvelope := workbookscenariotest.QueryViewEnvelope(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.IdentitiesViewSchemaID, viewLogin)
		contractassert.RequireDefaultQueryMeta(t, identityEnvelope, viewtest.IdentitiesViewSchemaID)
		identityRows := workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.IdentitiesViewSchemaID, viewLogin)
		if len(identityRows) != 1 {
			t.Fatalf("public Identities query must contain exactly the survivor: %#v", identityRows)
		}
		identitySurvivorRow := workbookscenariotest.FindRow(t, identityRows, entitytest.CanonicalIdentityRecordID.String())
		if got := identitySurvivorRow["cells"].(map[string]any)["identity.linked_event_count"].(map[string]any)["value"]; got != float64(1) {
			t.Fatalf("expected identity merge to project the repointed linked event on the survivor, got %#v row=%#v", got, identitySurvivorRow)
		}
		for _, row := range identityRows {
			if row["record_id"] == entitytest.DuplicateIdentityRecordID.String() {
				t.Fatalf("expected merged loser to disappear from current-state identity rows, got %#v", identityRows)
			}
		}

		timelineRow := workbookscenariotest.FindRow(t, workbookscenariotest.QueryViewRows(t, harness.Server.HTTP.URL, incidentID.String(), viewtest.TimelineViewSchemaID, viewLogin), timelinetest.RecordID.String())
		identityItem := workbookscenariotest.RequireSingleCollectionItem(t, timelineRow, timelinetest.FieldIdentityRefs)
		if identityItem["item_kind"] != "resolved_ref" || identityItem["raw_text"] != "Case Owner" || identityItem["resolved_record_id"] != entitytest.CanonicalIdentityRecordID.String() {
			t.Fatalf("public Timeline Identity reference must preserve raw text and resolve to the survivor: %#v", identityItem)
		}

		createAfterMerge := httptestx.DoJSON(t, http.DefaultClient,
			http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/views/"+viewtest.IdentitiesViewSchemaID+"/rows",
			map[string]any{
				"client_txn_id":         "txn-entity_linking-i-4-03-identity-after-merge",
				"identity.email":        "alex.analyst@example.test",
				"identity.display_name": "Alex After Merge",
			},
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF),
			httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		)
		createAfterMergeData := httptestx.RequireSuccessData(t, createAfterMerge, http.StatusOK)
		if createAfterMergeData["row"].(map[string]any)["record_id"] != entitytest.CanonicalIdentityRecordID.String() {
			t.Fatalf("expected carried-forward identity exact match to reuse survivor, got %#v", createAfterMergeData)
		}
	})
}

// Keep fixture expectations independent of the merge implementation and response.
// Additional public fields need not break these semantic observations.
type mergeClassExpectation struct {
	identifierClass string
	promoted        int
	carried         int
}

func requireMergeSummary(t testing.TB, summary map[string]any, recordType string, counts map[string]int, classes []mergeClassExpectation) {
	t.Helper()
	if summary["record_type"] != recordType {
		t.Fatalf("unexpected merge summary type: %#v", summary)
	}
	for field, want := range counts {
		if got := summary[field]; got != float64(want) {
			t.Fatalf("%s merge summary %s: got %#v want %d", recordType, field, got, want)
		}
	}
	gotClasses := summary["exact_match_classes"].([]any)
	if len(gotClasses) != len(classes) {
		t.Fatalf("%s merge class count: got %#v want %d", recordType, gotClasses, len(classes))
	}
	for index, want := range classes {
		got := gotClasses[index].(map[string]any)
		if got["identifier_class"] != want.identifierClass {
			t.Fatalf("unexpected merge class order at %d: %#v", index, gotClasses)
		}
		for field, count := range map[string]int{
			"promoted_count":         want.promoted,
			"carried_count":          want.carried,
			"duplicate_noop_count":   0,
			"blocked_conflict_count": 0,
			"provenance_only_count":  0,
			"suggestion_only_count":  0,
		} {
			if got[field] != float64(count) {
				t.Fatalf("%s class %s %s: got %#v want %d", recordType, want.identifierClass, field, got[field], count)
			}
		}
	}
}
