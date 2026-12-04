package workbook_test

// Seeded related creates (Core 01 Table 7.4.1A-V, Units G and H): the field a
// create command seeds accepts the selected record at create, and the record
// the command started from keeps its fields and row version.
import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
)

// TestSeededRelatedCreatesLeaveTheirSourceUnchanged proves the server part of
// AC-636 and the seed part of AC-638. A task created from a Decision stores
// task.decision_record_id; a decision created from a Host, an Identity or a
// Task Request lists that record in decision.affected_record_ids; a task
// created from a Handoff, Status Review, Lesson or Communications Log record
// lists it in task.linked_record_ids; a finding lists its source in
// finding.supporting_refs. Every source keeps its fields and row version.
func TestSeededRelatedCreatesLeaveTheirSourceUnchanged(t *testing.T) {
	const (
		decisionsView = "cartulary.view.decisions.v1"
		findingsView  = "cartulary.view.findings.v1"
	)
	f := newEvidenceAnchorFixture(t, "workbook-seeded-related-creates")
	actor := f.actor.ID.String()
	decisionMinimum := map[string]any{"decision.summary": "Seeded decision", "decision.decision_type": "scope", "decision.rationale": "Seeded from the selected record"}
	taskMinimum := map[string]any{"task.title": "Seeded task", "task.task_kind": "follow_up"}
	with := func(minimum map[string]any, key string, value any) map[string]any {
		values := map[string]any{key: value}
		for k, v := range minimum {
			values[k] = v
		}
		return values
	}
	add := func(id uuid.UUID) map[string]any {
		return map[string]any{"kind": "collection_actions_v1", "actions": []any{
			map[string]any{"op": "add_record_ref", "linked_record_id": id.String()},
		}}
	}

	decision := f.create(t, decisionsView, "source-decision", decisionMinimum)
	sources := map[string]uuid.UUID{
		"host":          f.create(t, anchorHostsViewSchemaID, "source-host", map[string]any{"host.display_name": "Seed host", "host.hostname": "seed-host"}),
		"identity":      f.create(t, anchorIdentitiesViewSchemaID, "source-identity", map[string]any{"identity.display_name": "Seed identity", "identity.upn": "seed@example.test"}),
		"task request":  f.create(t, tasksdecisions.TaskRequestsViewSchemaID, "source-task", taskMinimum),
		"handoff":       f.create(t, "cartulary.view.handoff.v1", "source-handoff", map[string]any{"handoff.incoming_owner_user_id": actor, "handoff.current_state_summary": "State"}),
		"status review": f.create(t, "cartulary.view.status_review.v1", "source-status-review", map[string]any{"status_review.current_state_summary": "State"}),
		"lesson":        f.create(t, "cartulary.view.lesson.v1", "source-lesson", map[string]any{"lesson.summary": "Lesson"}),
		"comm log":      f.create(t, "cartulary.view.comm_log.v1", "source-comm-log", map[string]any{"comm_log.comm_type": "briefing", "comm_log.audience": "Team", "comm_log.channel_or_meeting": "Call", "comm_log.summary": "Summary"}),
		"timeline":      f.create(t, timeline.TimelineViewSchemaID, "source-timeline", map[string]any{"timeline.activity_synopsis_text": "Finding source"}),
		"evidence":      f.create(t, evidence.ViewSchemaID, "source-evidence", map[string]any{"evidence.title": "Finding source"}),
	}

	cases := []seededCase{
		{"task from decision", tasksdecisions.TaskRequestsViewSchemaID, "task.decision_record_id", decision, with(taskMinimum, "task.decision_record_id", decision.String())},
	}
	for _, name := range []string{"host", "identity", "task request"} {
		cases = append(cases, seededCase{"decision from " + name, decisionsView, "decision.affected_record_ids", sources[name], with(decisionMinimum, "decision.affected_record_ids", add(sources[name]))})
	}
	for _, name := range []string{"handoff", "status review", "lesson", "comm log"} {
		cases = append(cases, seededCase{"task from " + name, tasksdecisions.TaskRequestsViewSchemaID, "task.linked_record_ids", sources[name], with(taskMinimum, "task.linked_record_ids", add(sources[name]))})
	}
	for _, name := range []string{"timeline", "evidence"} {
		cases = append(cases, seededCase{"finding from " + name, findingsView, "finding.supporting_refs", sources[name], with(map[string]any{"finding.statement": "Seeded finding"}, "finding.supporting_refs", add(sources[name]))})
	}

	for index, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			before := f.sourceState(t, c.source)
			result := mustCreateRow(t, f.store, f.actor, f.incident, c.view, fmt.Sprintf("seeded-%d", index), c.values, nil, Time(time.Duration(index+1)*time.Minute))
			if c.field == "task.decision_record_id" {
				cells := result.Payload["row"].(map[string]any)["cells"].(map[string]any)
				if got := cells[c.field].(map[string]any)["value"]; got != c.source.String() {
					t.Fatalf("%s = %#v, want %s", c.field, got, c.source)
				}
			}
			if got := f.count(t, `SELECT count(*) FROM record_links WHERE src_record_id = $1 AND dst_record_id = $2 AND field_key = $3 AND deleted_at IS NULL`, result.RecordID, c.source, c.field); got != 1 {
				t.Fatalf("%s holds %d active references to the source, want 1", c.field, got)
			}
			if after := f.sourceState(t, c.source); after != before {
				t.Fatalf("the source changed from %+v to %+v", before, after)
			}
		})
	}
}

// seededCase is one create command: the target view, the field its binding
// seeds, the record it starts from, and the values one submit sends.
type seededCase struct {
	name, view, field string
	source            uuid.UUID
	values            map[string]any
}

type seededSourceState struct {
	RowVersion int64
	UpdatedAt  time.Time
	Revisions  int
	Mutations  int
}

// sourceState is what a create could change on its source: the envelope
// version and time, a revision, or a change-set mutation that targets it.
func (f evidenceAnchorFixture) sourceState(t *testing.T, recordID uuid.UUID) seededSourceState {
	t.Helper()
	var state seededSourceState
	if err := f.harness.DB.QueryRow(context.Background(), `
SELECT r.row_version, r.updated_at,
       (SELECT count(*) FROM record_revisions WHERE record_id = r.record_id),
       (SELECT count(*) FROM change_set_mutations WHERE target_id = r.record_id::text)
  FROM records r WHERE r.record_id = $1
`, recordID).Scan(&state.RowVersion, &state.UpdatedAt, &state.Revisions, &state.Mutations); err != nil {
		t.Fatalf("read source state: %v", err)
	}
	return state
}
