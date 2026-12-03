package workbook_test

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestRelatedRecordPredicate_Integration checks the Core 01 REQ-01-709
// predicate through the public query route on all seven surfaces that declare
// it: an active typed link matches in either direction, a direct reference
// field matches, an unrelated row does not, and an operand that is absent,
// deleted, merged away, or in another incident returns the same empty page.
func TestRelatedRecordPredicate_Integration(t *testing.T) {
	h, login, _, incident := ConflictFixture(t, "related-record-predicate", "IR-RELATED-RECORD")
	create := func(view string, body map[string]any) string {
		t.Helper()
		return requireWorkbookCreate(t, h, login, incident, view, body)["row"].(map[string]any)["record_id"].(string)
	}
	partyRef := func(id string) map[string]any {
		return collectionActions(map[string]any{"op": "add_party_ref", "party_id": id})
	}
	recordRef := func(id string) map[string]any {
		return collectionActions(map[string]any{"op": "add_record_ref", "linked_record_id": id})
	}

	party := create("cartulary.view.parties.v1", map[string]any{"client_txn_id": "rr-party", "party.display_name": "Related Party", "party.party_kind": "person"})
	otherParty := create("cartulary.view.parties.v1", map[string]any{"client_txn_id": "rr-party-other", "party.display_name": "Unrelated Party", "party.party_kind": "person"})
	host := create("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rr-host", "host.display_name": "Related Host", "host.subject_party_ids": partyRef(party)})
	otherHost := create("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rr-host-other", "host.display_name": "Unrelated Host"})
	identity := create("cartulary.view.identities.v1", map[string]any{"client_txn_id": "rr-identity", "identity.display_name": "Related Identity", "identity.responsible_party_ids": partyRef(party)})
	create("cartulary.view.identities.v1", map[string]any{"client_txn_id": "rr-identity-other", "identity.display_name": "Unrelated Identity"})
	timeline := CreateTimelineRow(t, h, login, incident, "rr-timeline", "Related timeline row")["record_id"].(string)
	CreateTimelineRow(t, h, login, incident, "rr-timeline-other", "Unrelated timeline row")
	evidence := create("cartulary.view.evidence.v1", map[string]any{"client_txn_id": "rr-evidence", "evidence.title": "Related evidence", "evidence.collector_party_text": "Related Party", "evidence.collector_party_id": party})
	create("cartulary.view.evidence.v1", map[string]any{"client_txn_id": "rr-evidence-other", "evidence.title": "Unrelated evidence"})
	// The task links the host and the timeline row, and names the party as requester.
	task := create("cartulary.view.task_requests.v1", map[string]any{
		"client_txn_id": "rr-task", "task.title": "Related task", "task.task_kind": "request",
		"task.requester_party_text": "Related Party", "task.requester_party_id": party,
		"task.linked_record_ids": collectionActions(
			map[string]any{"op": "add_record_ref", "linked_record_id": host},
			map[string]any{"op": "add_record_ref", "linked_record_id": timeline},
		),
	})
	create("cartulary.view.task_requests.v1", map[string]any{"client_txn_id": "rr-task-other", "task.title": "Unrelated task", "task.task_kind": "request"})
	assessment := create("cartulary.view.assessments.v1", map[string]any{
		"client_txn_id": "rr-assessment", "assessment.subject_ref": host, "assessment.subject_type": "host",
		"assessment.assessment_state": "suspected", "assessment.rationale": "Related assessment",
	})
	create("cartulary.view.assessments.v1", map[string]any{
		"client_txn_id": "rr-assessment-other", "assessment.subject_ref": otherHost, "assessment.subject_type": "host",
		"assessment.assessment_state": "unknown", "assessment.rationale": "Unrelated assessment",
	})
	comm := create("cartulary.view.comm_log.v1", map[string]any{
		"client_txn_id": "rr-comm", "comm_log.comm_type": "briefing", "comm_log.audience": "Leads",
		"comm_log.channel_or_meeting": "Bridge", "comm_log.summary": "Related communication",
		"comm_log.audience_party_ids": partyRef(party), "comm_log.action_task_ids": recordRef(task),
	})
	create("cartulary.view.comm_log.v1", map[string]any{
		"client_txn_id": "rr-comm-other", "comm_log.comm_type": "briefing", "comm_log.audience": "Leads",
		"comm_log.channel_or_meeting": "Bridge", "comm_log.summary": "Unrelated communication",
	})

	related := func(view, predicate, operand string) []string {
		t.Helper()
		return relatedRecordIDs(t, h, login, incident, view, predicate, operand)
	}
	for _, tc := range []struct {
		name, view, predicate, operand string
		want                           []string
	}{
		{"party to hosts by assignment link", "cartulary.view.hosts.v1", "host.related_record", party, []string{host}},
		{"party to identities by assignment link", "cartulary.view.identities.v1", "identity.related_record", party, []string{identity}},
		{"party to evidence by direct reference", "cartulary.view.evidence.v1", "evidence.related_record", party, []string{evidence}},
		{"party to task requests by direct reference", "cartulary.view.task_requests.v1", "task.related_record", party, []string{task}},
		{"party to communications by collection link", "cartulary.view.comm_log.v1", "comm_log.related_record", party, []string{comm}},
		{"host to assessments by direct reference", "cartulary.view.assessments.v1", "assessment.related_record", host, []string{assessment}},
		{"host to task requests by link", "cartulary.view.task_requests.v1", "task.related_record", host, []string{task}},
		{"task to hosts against link direction", "cartulary.view.hosts.v1", "host.related_record", task, []string{host}},
		{"task to timeline against link direction", "cartulary.view.timeline.v2", "timeline.related_record", task, []string{timeline}},
		{"task to communications against link direction", "cartulary.view.comm_log.v1", "comm_log.related_record", task, []string{comm}},
		{"unrelated party matches nothing", "cartulary.view.hosts.v1", "host.related_record", otherParty, nil},
		{"a record is not related to itself", "cartulary.view.hosts.v1", "host.related_record", host, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := related(tc.view, tc.predicate, tc.operand)
			want := slices.Clone(tc.want)
			slices.Sort(want)
			if !slices.Equal(got, want) {
				t.Fatalf("%s eq %s on %s: got %v want %v", tc.predicate, tc.operand, tc.view, got, want)
			}
		})
	}

	t.Run("inactive operands are indistinguishable", func(t *testing.T) {
		foreign := appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "rr-foreign", "incident_key": "IR-RELATED-FOREIGN", "title": "Foreign"})
		foreignIncident := storesupport.MustUUID(t, foreign["incident_id"].(string))
		foreignParty := requireWorkbookCreate(t, h, login, foreignIncident, "cartulary.view.parties.v1", map[string]any{"client_txn_id": "rr-foreign-party", "party.display_name": "Foreign", "party.party_kind": "person"})["row"].(map[string]any)["record_id"].(string)

		// A deleted operand: a task that linked the host, deleted after the link
		// was observed. A referenced Party cannot be deleted, so a link owner
		// stands for the deleted case.
		deletedTask := create("cartulary.view.task_requests.v1", map[string]any{
			"client_txn_id": "rr-task-deleted", "task.title": "Task to delete", "task.task_kind": "request",
			"task.linked_record_ids": recordRef(host),
		})
		if got := related("cartulary.view.hosts.v1", "host.related_record", deletedTask); !slices.Equal(got, []string{host}) {
			t.Fatalf("the task must relate to the host before deletion, got %v", got)
		}
		httptestx.RequireSuccessData(t, doWorkbookJSON(t, h, login, http.MethodDelete, uuid.Nil, "", storesupport.MustUUID(t, deletedTask), map[string]any{"client_txn_id": "rr-delete-task", "base_row_version": 1}), http.StatusOK)

		loser := create("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rr-host-loser", "host.display_name": "Merged Host"})
		survivor := create("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rr-host-survivor", "host.display_name": "Surviving Host"})
		create("cartulary.view.assessments.v1", map[string]any{
			"client_txn_id": "rr-assessment-loser", "assessment.subject_ref": loser, "assessment.subject_type": "host",
			"assessment.assessment_state": "suspected", "assessment.rationale": "Assessment of the merged host",
		})
		merge := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, h.Server.HTTP.URL+"/api/v1/records/"+survivor+"/merge",
			map[string]any{"loser_record_id": loser, "survivor_base_row_version": 1, "loser_base_row_version": 1, "client_txn_id": "rr-merge"},
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, merge, http.StatusOK)

		absent := "7b1c2c2e-6f0a-4a57-9f3e-5c0f1d2e3a4b"
		page := func(view, predicate, operand string) map[string]any {
			t.Helper()
			return relatedRecordPage(t, h, login, incident, view, predicate, operand)
		}
		empty := page("cartulary.view.hosts.v1", "host.related_record", absent)
		if rows := empty["rows"].([]any); len(rows) != 0 {
			t.Fatalf("an absent operand must match nothing, got %d rows", len(rows))
		}
		for name, operand := range map[string]string{"deleted": deletedTask, "foreign incident": foreignParty} {
			got := page("cartulary.view.hosts.v1", "host.related_record", operand)
			if !reflect.DeepEqual(got["rows"], empty["rows"]) || !reflect.DeepEqual(got["page"], empty["page"]) {
				t.Fatalf("a %s operand must be indistinguishable from an absent one: %#v", name, got)
			}
		}
		emptyAssessments := page("cartulary.view.assessments.v1", "assessment.related_record", absent)
		merged := page("cartulary.view.assessments.v1", "assessment.related_record", loser)
		if len(merged["rows"].([]any)) != 0 || !reflect.DeepEqual(merged["page"], emptyAssessments["page"]) {
			t.Fatalf("a merged operand must match nothing and must not redirect to its survivor: %#v", merged)
		}
	})
}

func relatedRecordPage(t testing.TB, h *appsupport.ServerHarness, login authcookietest.AuthCookies, incident uuid.UUID, view, predicate, operand string) map[string]any {
	t.Helper()
	url := h.Server.HTTP.URL + "/api/v1/incidents/" + incident.String() + "/views/" + view + "/query"
	body := map[string]any{"filters": []map[string]any{{"field_key": predicate, "op": "eq", "arg": map[string]any{"value": operand}}}}
	return queryWorkbook(t, h, login, url, body)["data"].(map[string]any)
}

func relatedRecordIDs(t testing.TB, h *appsupport.ServerHarness, login authcookietest.AuthCookies, incident uuid.UUID, view, predicate, operand string) []string {
	t.Helper()
	ids := []string{}
	for _, raw := range relatedRecordPage(t, h, login, incident, view, predicate, operand)["rows"].([]any) {
		ids = append(ids, raw.(map[string]any)["record_id"].(string))
	}
	slices.Sort(ids)
	return ids
}
