package workbook_test

import (
	"maps"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// A record patch that changes nothing is refused for every record type that
// accepts one, whichever field it names and also as a conflict resolution, and
// it leaves no version, history, receipt, projection or publication behind.
func TestWorkbookPatchWithoutEffect_Integration(t *testing.T) {
	h, login, actorID, incidentID := ConflictFixture(t, "workbook-patch-no-effect", "IR-WORKBOOK-PATCH-NO-EFFECT")

	type patchCase struct {
		create map[string]any
		// conflict is the field that two writers edit: saved wins, local is
		// refused, and the resolution then repeats saved.
		conflict, saved, local string
	}
	cases := map[string]patchCase{
		timeline.TimelineViewSchemaID: {
			create:   map[string]any{"timeline.activity_synopsis_text": "Observed event"},
			conflict: "timeline.activity_synopsis_text", saved: "Saved event", local: "Local event",
		},
		entitycontract.HostsViewSchemaID: {
			create:   map[string]any{"host.hostname": "no-effect.example.test", "host.display_name": "No effect host"},
			conflict: "host.location", saved: "Saved site", local: "Local site",
		},
		entitycontract.IdentitiesViewSchemaID: {
			create:   map[string]any{"identity.email": "no-effect@example.test", "identity.display_name": "No effect identity"},
			conflict: "identity.mfa_state", saved: "enforced", local: "disabled",
		},
		parties.ViewSchemaID: {
			create:   map[string]any{"party.party_kind": "person", "party.display_name": "No effect party"},
			conflict: "party.notes", saved: "Saved notes", local: "Local notes",
		},
		evidence.ViewSchemaID: {
			create:   map[string]any{"evidence.title": "No effect evidence"},
			conflict: "evidence.title", saved: "Saved title", local: "Local title",
		},
		tasksdecisions.TaskRequestsViewSchemaID: {
			create:   map[string]any{"task.task_kind": "question", "task.title": "No effect task"},
			conflict: "task.status", saved: "in_progress", local: "canceled",
		},
		tasksdecisions.DecisionsViewSchemaID: {
			create:   map[string]any{"decision.decision_type": "scope", "decision.rationale": "Rationale", "decision.summary": "No effect decision"},
			conflict: "decision.status", saved: "approved", local: "rejected",
		},
		artifacts.NotesViewSchemaID: {
			create:   map[string]any{"note.title": "No effect note", "note.body": "Body"},
			conflict: "note.body", saved: "Saved body", local: "Local body",
		},
		artifacts.CommLogViewSchemaID: {
			create: map[string]any{
				"comm_log.comm_type": "briefing", "comm_log.audience": "Operations",
				"comm_log.channel_or_meeting": "Bridge", "comm_log.summary": "No effect communication",
			},
			conflict: "comm_log.summary", saved: "Saved summary", local: "Local summary",
		},
		artifacts.HandoffViewSchemaID: {
			create:   map[string]any{"handoff.incoming_owner_user_id": actorID.String(), "handoff.current_state_summary": "No effect handoff"},
			conflict: "handoff.next_checks", saved: "Saved checks", local: "Local checks",
		},
		artifacts.StatusReviewViewSchemaID: {
			create:   map[string]any{"status_review.current_state_summary": "No effect review"},
			conflict: "status_review.active_risks_summary", saved: "Saved risks", local: "Local risks",
		},
		artifacts.LessonViewSchemaID: {
			create:   map[string]any{"lesson.summary": "No effect lesson"},
			conflict: "lesson.closure_state", saved: "closed", local: "open",
		},
		artifacts.FindingsViewSchemaID: {
			create:   map[string]any{"finding.statement": "No effect finding"},
			conflict: "finding.statement", saved: "Saved statement", local: "Local statement",
		},
		artifacts.ForensicKeywordsViewSchemaID: {
			create:   map[string]any{"forensic_keyword.pattern": "no-effect", "forensic_keyword.reason": "No effect keyword"},
			conflict: "forensic_keyword.reason", saved: "Saved reason", local: "Local reason",
		},
		artifacts.InvestigativeQueriesViewSchemaID: {
			create: map[string]any{
				"investigative_query.platform": "SQL", "investigative_query.query_text": "select value", "investigative_query.purpose": "No effect query",
			},
			conflict: "investigative_query.purpose", saved: "Saved purpose", local: "Local purpose",
		},
	}
	// The record types of these views accept no record patch.
	readOnly := map[string]bool{assessments.AssessmentsViewSchemaID: true, indicators.ViewSchemaID: true}

	for _, resource := range viewschema.ListPublicResources() {
		view := resource.ViewSchemaID
		tc, listed := cases[view]
		if listed == readOnly[view] {
			t.Fatalf("view %s must be either a case or read-only here", view)
		}
		if !listed {
			continue
		}
		delete(cases, view)
		t.Run(view, func(t *testing.T) {
			create := maps.Clone(tc.create)
			create["client_txn_id"] = "create-" + view
			row := requireWorkbookCreate(t, h, login, incidentID, view, create)["row"].(map[string]any)
			recordID := storesupport.MustUUID(t, row["record_id"].(string))

			send := func(label string, version int, changes ...map[string]any) *http.Response {
				return doWorkbookJSON(t, h, login, http.MethodPatch, uuid.Nil, "", recordID, map[string]any{
					"view_schema_id": view, "base_row_version": version,
					"client_txn_id": label + "-" + view, "changes": changes,
				})
			}

			// Every stored value written back, alone and then together.
			schema, _ := viewschema.Lookup(view)
			var stored []map[string]any
			for _, field := range resource.Fields {
				if !schema.Fields()[field.FieldKey].Writable || field.WriteKind != "direct_value" {
					continue
				}
				cell, ok := row["cells"].(map[string]any)[field.FieldKey].(map[string]any)
				if !ok {
					t.Fatalf("the created row has no cell %s", field.FieldKey)
				}
				value := cell["value"]
				if value == nil && !field.Clearable {
					continue
				}
				stored = append(stored, map[string]any{"field_key": field.FieldKey, "value": value})
			}
			if len(stored) == 0 {
				t.Fatal("the created record has no stored value to write back")
			}
			before := snapshotWorkbookState(t, h, login, incidentID, view)
			for _, change := range stored {
				requireInvalidMutationPayload(t, send("same-"+change["field_key"].(string), 1, change), "changes", "no_effective_change")
			}
			requireInvalidMutationPayload(t, send("same-all", 1, stored...), "changes", "no_effective_change")
			requireWorkbookStateUnchanged(t, before, snapshotWorkbookState(t, h, login, incidentID, view))

			// A resolution that repeats the saved value.
			saved := send("saved", 1, map[string]any{"field_key": tc.conflict, "value": tc.saved})
			httptestx.RequireSuccessEnvelope(t, saved, http.StatusOK)
			local := send("local", 1, map[string]any{"field_key": tc.conflict, "value": tc.local})
			conflict := httptestx.RequireErrorEnvelope(t, local, http.StatusConflict, "same_field_conflict")["error"].(map[string]any)["conflict"].(map[string]any)
			token := conflict["conflict_token"].(string)
			before = snapshotWorkbookState(t, h, login, incidentID, view)
			resolution := ResolveConflictRaw(t, h, login, recordID, token, map[string]any{
				"conflict_token": token, "resolution_kind": "merged_value",
				"client_txn_id": "resolve-" + view, "resolved_value": tc.saved,
			})
			requireInvalidMutationPayload(t, resolution, "changes", "no_effective_change")
			requireWorkbookStateUnchanged(t, before, snapshotWorkbookState(t, h, login, incidentID, view))
		})
	}
	if len(cases) != 0 {
		t.Fatalf("cases name views that are not registered: %v", cases)
	}
}
