package revisions_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/tasksdecisionassembly"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// exerciseCompleteRowSnapshots shows that a Party, a Task, a Decision and an
// Artifact are restored from the complete source row that a revision retains,
// null members included, and from nothing less (Core 02 REQ-02-265). A
// retained source that lacks a member, holds one the row does not have, or
// holds a value its owner does not store answers target_not_reversible for
// every rollback target kind and changes nothing.
func exerciseCompleteRowSnapshots(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies) {
	type change = map[string]any
	providers := composedRowRollbackProviders(t)
	for _, tc := range []struct {
		name, view, recordType string
		created                map[string]any
		changes                []change
		// source is the retained member that holds the row, as a JSON path;
		// table is where the row is stored.
		source, table string
		// The changes set every nullable member that a patch can set alone, so
		// a restore has each of them to clear. cleared is one of them; text is
		// a member that holds text in both revisions.
		cleared, text string
	}{
		{
			name: "a Party", view: "cartulary.view.parties.v1", recordType: "party", source: "source", table: "parties",
			created: map[string]any{"party.party_kind": "person", "party.display_name": "Complete Snapshot Party"},
			changes: []change{
				{"field_key": "party.display_name", "value": "Complete Snapshot Party Renamed"},
				{"field_key": "party.organization_name", "value": "Snapshot Works"}, {"field_key": "party.role_title", "value": "Lead"},
				{"field_key": "party.primary_email", "value": "complete.snapshot@example.test"}, {"field_key": "party.timezone_name", "value": "Europe/Berlin"},
				{"field_key": "party.external_ref", "value": "EXT-1"}, {"field_key": "party.notes", "value": "Notes"},
			},
			cleared: "role_title", text: "display_name",
		},
		{
			name: "a Task", view: "cartulary.view.task_requests.v1", recordType: "task_request", source: "source", table: "task_requests",
			created: map[string]any{"task.task_kind": "question", "task.title": "Complete snapshot task"},
			changes: []change{
				{"field_key": "task.title", "value": "Complete snapshot task renamed"}, {"field_key": "task.workstream", "value": "Forensics"},
				{"field_key": "task.requester_party_text", "value": "Snapshot Requester"}, {"field_key": "task.external_ticket_ref", "value": "TICKET-1"},
				{"field_key": "task.due_at", "value": "2026-03-04T05:06:07Z"},
			},
			cleared: "workstream", text: "title",
		},
		{
			// No Decision member is nullable, so its cleared member is one
			// that the patch only changes.
			name: "a Decision", view: "cartulary.view.decisions.v1", recordType: "decision", source: "source", table: "decisions",
			created: map[string]any{"decision.decision_type": "scope", "decision.rationale": "First rationale", "decision.summary": "Complete snapshot decision"},
			changes: []change{{"field_key": "decision.summary", "value": "Complete snapshot decision renamed"}, {"field_key": "decision.rationale", "value": "Second rationale"}},
			cleared: "rationale", text: "summary",
		},
		{
			name: "a Note", view: "cartulary.view.notes.v1", recordType: "artifact", source: "source", table: "artifacts",
			created: map[string]any{"note.title": "Complete snapshot note"},
			changes: []change{{"field_key": "note.title", "value": "Complete snapshot note renamed"}, {"field_key": "note.body", "value": "Body"}},
			cleared: "body", text: "title",
		},
		{
			name: "a Finding", view: "cartulary.view.findings.v1", recordType: "artifact", source: "source,finding", table: "artifact_findings",
			created: map[string]any{"finding.statement": "Complete snapshot finding"},
			changes: []change{{"field_key": "finding.statement", "value": "Complete snapshot finding renamed"}, {"field_key": "finding.confidence_score", "value": 40}},
			cleared: "confidence_score", text: "statement",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMergedReferenceFixture(t, harness, login, "complete-"+strings.ReplaceAll(tc.name, " ", "-"))
			record := f.create(tc.view, tc.created)
			patch := func() string {
				t.Helper()
				WorkbookPatch(t, harness, login, record, map[string]any{
					"view_schema_id": tc.view, "base_row_version": f.version(record), "client_txn_id": f.nextTxn("patch"), "changes": tc.changes,
				})
				return f.latestChangeSet("record")
			}
			row := func() string {
				t.Helper()
				return stringScalar(t, harness.DB, `SELECT (to_jsonb(r) - 'updated_at')::text FROM `+tc.table+` r WHERE r.record_id = $1`, record)
			}
			first := row()
			patched := patch()
			if row() == first {
				t.Fatal("fixture: the patch left the row as it was")
			}
			targets := func(changeSetID string) map[string]map[string]any {
				t.Helper()
				return map[string]map[string]any{
					"history_entry": {"kind": "history_entry", "history_entry_ref": f.entryRef(record, changeSetID, "field")},
					"change_set":    {"kind": "change_set", "change_set_id": changeSetID},
					"row_restore":   {"kind": "row_restore", "restore_to_revision_no": 1},
				}
			}

			// Each edit makes the first revision's retained source a value
			// that no capture writes, wherever that source is retained.
			path := func(member string) string { return "{" + tc.source + "," + member + "}" }
			for name, edited := range map[string]func(column string) string{
				"without a member":            func(column string) string { return column + ` #- '` + path(tc.cleared) + `'` },
				"with a member the row lacks": func(column string) string { return `jsonb_set(` + column + `, '` + path("not_a_member") + `', '"x"')` },
				"with text its owner does not store": func(column string) string {
					return `jsonb_set(` + column + `, '` + path(tc.text) + `', '"  padded  "')`
				},
			} {
				t.Run("a source "+name, func(t *testing.T) {
					requests := targets(patched)
					f.t = t
					type retained struct{ before, revisionBefore, revisionAfter string }
					var kept retained
					if err := harness.DB.QueryRow(`
SELECT (SELECT before_value::text FROM change_set_mutations WHERE change_set_id = $2 AND target_id = $1::text),
       (SELECT before_json::text FROM record_revisions WHERE change_set_id = $2 AND record_id = $1::uuid),
       (SELECT after_json::text FROM record_revisions WHERE record_id = $1::uuid AND row_version = 1)`, record, patched).
						Scan(&kept.before, &kept.revisionBefore, &kept.revisionAfter); err != nil {
						t.Fatal(err)
					}
					mustExec(t, harness.DB, `UPDATE change_set_mutations SET before_value = `+edited("before_value")+` WHERE change_set_id = $2 AND target_id = $1::text`, record, patched)
					mustExec(t, harness.DB, `UPDATE record_revisions SET before_json = `+edited("before_json")+` WHERE change_set_id = $2 AND record_id = $1::uuid`, record, patched)
					mustExec(t, harness.DB, `UPDATE record_revisions SET after_json = `+edited("after_json")+` WHERE record_id = $1 AND row_version = 1`, record)
					defer func() {
						mustExec(t, harness.DB, `UPDATE change_set_mutations SET before_value = $3::jsonb WHERE change_set_id = $2 AND target_id = $1::text`, record, patched, kept.before)
						mustExec(t, harness.DB, `UPDATE record_revisions SET before_json = $3::jsonb WHERE change_set_id = $2 AND record_id = $1::uuid`, record, patched, kept.revisionBefore)
						mustExec(t, harness.DB, `UPDATE record_revisions SET after_json = $2::jsonb WHERE record_id = $1 AND row_version = 1`, record, kept.revisionAfter)
					}()
					if stringScalar(t, harness.DB, `SELECT before_value::text FROM change_set_mutations WHERE change_set_id = $2 AND target_id = $1::text`, record, patched) == kept.before {
						t.Fatal("fixture: the edit left the retained source as it was")
					}
					stored, held := row(), f.stored()
					for kind, target := range requests {
						requireRollbackReasonCode(t, f.rollback(record, target), "target_not_reversible")
						if row() != stored || f.stored() != held {
							t.Fatalf("a refused %s rollback changed state", kind)
						}
					}
				})
				f.t = t
			}

			// The composed provider holds the same line by itself: it accepts
			// the retained value as captured and refuses it without any one
			// of its members.
			provider := providers[tc.recordType]
			decode := func() (map[string]any, map[string]any) {
				t.Helper()
				decoder := json.NewDecoder(strings.NewReader(stringScalar(t, harness.DB, `SELECT before_value::text FROM change_set_mutations WHERE change_set_id = $2 AND target_id = $1::text`, record, patched)))
				decoder.UseNumber()
				var value map[string]any
				if err := decoder.Decode(&value); err != nil {
					t.Fatal(err)
				}
				source := value
				for _, member := range strings.Split(tc.source, ",") {
					source = source[member].(map[string]any)
				}
				return value, source
			}
			value, source := decode()
			if err := provider.ValidateRollbackValue(value); err != nil {
				t.Fatalf("the composed provider refuses the captured value: %v", err)
			}
			for member := range source {
				incomplete, row := decode()
				delete(row, member)
				if err := provider.ValidateRollbackValue(incomplete); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
					t.Errorf("the composed provider accepts a source without %s: %v", member, err)
				}
			}

			// Each target kind restores the whole first row, and what was
			// null is null again.
			for _, kind := range []string{"history_entry", "change_set", "row_restore"} {
				httptestx.RequireSuccessEnvelope(t, f.rollback(record, targets(patched)[kind]), http.StatusOK)
				if got := row(); got != first {
					t.Fatalf("a %s rollback restored\n%s\nwant the first row\n%s", kind, got, first)
				}
				patched = patch()
			}
		})
	}
}

// composedRowRollbackProviders returns each owner's row provider as the
// server composes it.
func composedRowRollbackProviders(t *testing.T) map[string]rollbackcontract.RowSourceProvider {
	t.Helper()
	artifact, err := artifacts.NewRevisionContribution()
	if err != nil {
		t.Fatal(err)
	}
	tasks, err := tasksdecisions.NewRevisionContribution(tasksdecisionassembly.NewLinkFactsCapability(), tasksdecisionassembly.NewFieldReferenceReader(), tasksdecisionassembly.NewSupersessionReader(), tasksdecisionassembly.NewReferenceTargetCapability())
	if err != nil {
		t.Fatal(err)
	}
	providers := map[string]rollbackcontract.RowSourceProvider{}
	for _, contribution := range []revisions.ProviderContribution{parties.NewRevisionContribution(), artifact, tasks} {
		for _, record := range contribution.Records {
			providers[record.RecordType] = record.RowRollbackProvider
		}
	}
	return providers
}
