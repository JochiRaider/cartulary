package rollback

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/linkfacts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/providers/deleterestore"
)

const retainedIncidentID, retainedOwnerID = "00000000-0000-4000-8000-0000000000a1", "00000000-0000-4000-8000-0000000000a2"

// sourceRowCase is what the Task and Decision providers differ in: the
// complete source of each, the members of it that may be null, and the
// members whose restored columns follow the record, in statement order.
type sourceRowCase struct {
	name     string
	provider func(rollbackcontract.SnapshotAdmission) rollbackcontract.RowSourceProvider
	admit    rollbackcontract.SnapshotAdmission
	source   map[string]any
	nullable []string
	restored []string
}

func sourceRowCases() []sourceRowCase {
	return []sourceRowCase{
		{
			name: "task_request", admit: deleterestore.ValidateTaskRequestSnapshotSource,
			provider: func(admit rollbackcontract.SnapshotAdmission) rollbackcontract.RowSourceProvider {
				return NewTaskRequestProvider(admit, noFieldReferences{}, nil)
			},
			source: map[string]any{
				"title": "Collect logs", "status": "open", "priority": "normal", "task_kind": "question", "workstream": "Forensics",
				"requester_party_text": "Requester", "blocked_reason": nil, "external_ticket_ref": "TICKET-1", "closure_summary": "Summary",
				"owner_user_id": retainedOwnerID, "requester_party_id": nil, "decision_record_id": nil,
				"due_at": "2026-11-12T12:00:00Z", "completed_at": nil, "created_at": "2026-11-11T12:00:00Z", "updated_at": "2026-11-11T12:05:00Z",
			},
			nullable: []string{"workstream", "requester_party_text", "external_ticket_ref", "closure_summary", "due_at"},
			restored: []string{"title", "status", "owner_user_id", "priority", "task_kind", "workstream", "due_at", "requester_party_text", "requester_party_id", "blocked_reason", "completed_at", "external_ticket_ref", "closure_summary", "decision_record_id"},
		},
		{
			name: "decision", admit: deleterestore.ValidateDecisionSnapshotSource,
			provider: func(admit rollbackcontract.SnapshotAdmission) rollbackcontract.RowSourceProvider {
				return NewDecisionProvider(admit, noLinkFacts{})
			},
			source: map[string]any{
				"summary": "Contain", "status": "approved", "owner_user_id": retainedOwnerID, "decision_type": "containment",
				"decided_at": "2026-11-11T12:00:00Z", "rationale": "Rationale", "created_at": "2026-11-11T12:00:00Z", "updated_at": "2026-11-11T12:05:00Z",
			},
			restored: []string{"summary", "status", "owner_user_id", "decision_type", "decided_at", "rationale"},
		},
	}
}

// retained returns a retained value of the record, after edit has changed its
// source.
func (c sourceRowCase) retained(recordID uuid.UUID, edit func(source map[string]any)) map[string]any {
	source := map[string]any{"record_id": recordID.String(), "incident_id": retainedIncidentID}
	for member, value := range c.source {
		source[member] = value
	}
	if edit != nil {
		edit(source)
	}
	return map[string]any{"record": map[string]any{"record_id": recordID.String(), "incident_id": retainedIncidentID}, "source": source}
}

func requireNotReversible(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Errorf("%s: error=%v, want not reversible", what, err)
	}
}

// TestRollbackSourceIsRestoredWhole holds both providers to the contract of a
// retained row: they restore the complete source that admission accepts,
// null members included, and refuse every other value before they write.
func TestRollbackSourceIsRestoredWhole(t *testing.T) {
	t.Parallel()
	for _, c := range sourceRowCases() {
		t.Run(c.name, func(t *testing.T) {
			recordID, other := uuid.New(), uuid.New()
			provider := c.provider(c.admit)
			complete := c.retained(recordID, nil)
			if err := provider.ValidateRollbackValue(complete); err != nil {
				t.Fatalf("a complete source is refused: %v", err)
			}
			cleared := c.retained(other, func(source map[string]any) {
				for _, member := range c.nullable {
					source[member] = nil
				}
			})
			if err := provider.ValidateRollbackValue(cleared); err != nil {
				t.Fatalf("a complete source with every nullable member null is refused: %v", err)
			}
			for member := range complete["source"].(map[string]any) {
				requireNotReversible(t, "a source without "+member, provider.ValidateRollbackValue(c.retained(recordID, func(source map[string]any) { delete(source, member) })))
				requireNotReversible(t, "a source with another type of "+member, provider.ValidateRollbackValue(c.retained(recordID, func(source map[string]any) { source[member] = []any{} })))
			}
			requireNotReversible(t, "a member the row does not have", provider.ValidateRollbackValue(c.retained(recordID, func(source map[string]any) { source["linked_record_ids"] = []any{} })))
			requireNotReversible(t, "a value without a record", provider.ValidateRollbackValue(map[string]any{"source": complete["source"]}))
			requireNotReversible(t, "a row outside a retained value", provider.ValidateRollbackValue(complete["source"].(map[string]any)))
			requireNotReversible(t, "a value that admission refuses", c.provider(func(_, _ map[string]any) error { return errors.New("admission refused") }).ValidateRollbackValue(complete))
			requireNotReversible(t, "a provider without admission", c.provider(nil).ValidateRollbackValue(complete))

			now := time.Date(2026, 11, 13, 9, 0, 0, 0, time.UTC)
			restore := func(requests ...rollbackcontract.RestoreRequest) (*sourceRowTx, error) {
				tx := &sourceRowTx{}
				return tx, provider.RestoreRowsTx(context.Background(), tx, requests)
			}
			tx, err := restore(rollbackcontract.RestoreRequest{RecordID: recordID, Now: now, RetainedValue: complete}, rollbackcontract.RestoreRequest{RecordID: other, Now: now, RetainedValue: cleared})
			if err != nil {
				t.Fatalf("restore: %v", err)
			}
			// One parameter per column: the record, each restored member, and
			// the update time. Nothing says which members to keep, because
			// none is kept.
			if len(tx.writes) != 1 || len(tx.writes[0]) != len(c.restored)+2 {
				t.Fatalf("restore bound %#v, want one write of %d parameters", tx.writes, len(c.restored)+2)
			}
			for index, member := range append([]string{"record_id"}, c.restored...) {
				for row, value := range []map[string]any{complete, cleared} {
					got := tx.writes[0][index].([]any)[row]
					if want := value["source"].(map[string]any)[member]; storedForm(got) != want {
						t.Errorf("row %d restores %s as %#v, want %#v", row, member, storedForm(got), want)
					}
				}
			}
			for what, refused := range map[string]map[string]any{
				"a source without a member":    c.retained(other, func(source map[string]any) { delete(source, c.restored[0]) }),
				"the source of another record": c.retained(uuid.New(), nil),
			} {
				tx, err := restore(rollbackcontract.RestoreRequest{RecordID: recordID, Now: now, RetainedValue: complete}, rollbackcontract.RestoreRequest{RecordID: other, Now: now, RetainedValue: refused})
				requireNotReversible(t, what, err)
				if tx.reads != 0 || len(tx.writes) != 0 {
					t.Fatalf("%s: the call made %d reads and %d writes", what, tx.reads, len(tx.writes))
				}
			}
		})
	}
}

func TestProvidersRejectInvalidOwnerValues(t *testing.T) {
	t.Parallel()
	if policy.DefaultTaskStatus != "open" || policy.DefaultTaskPriority != "normal" || policy.DefaultDecisionStatus != "proposed" {
		t.Fatal("shared source defaults changed")
	}
	for index, statuses := range [][]string{
		{"open", "in_progress", "blocked", "done", "canceled"},
		{"proposed", "approved", "rejected", "superseded", "executed"},
	} {
		c := sourceRowCases()[index]
		provider, recordID := c.provider(c.admit), uuid.New()
		with := func(member string, value any) error {
			return provider.ValidateRollbackValue(c.retained(recordID, func(source map[string]any) { source[member] = value }))
		}
		for _, status := range statuses {
			if err := with("status", status); err != nil {
				t.Fatalf("rollback rejected the %s status %q: %v", c.name, status, err)
			}
		}
		requireNotReversible(t, c.name+" status", with("status", "invalid"))
		requireNotReversible(t, c.name+" owner", with("owner_user_id", "not-a-uuid"))
		requireNotReversible(t, c.name+" text", with(c.restored[0], "  padded  "))
	}
	c := sourceRowCases()[1]
	requireNotReversible(t, "decision type", c.provider(c.admit).ValidateRollbackValue(c.retained(uuid.New(), func(source map[string]any) { source["decision_type"] = "invalid" })))
}

// storedForm is a bound parameter in the form that a retained source holds.
func storedForm(value any) any {
	switch typed := value.(type) {
	case *string:
		if typed != nil {
			return *typed
		}
	case *uuid.UUID:
		if typed != nil {
			return typed.String()
		}
	case *time.Time:
		if typed != nil {
			return typed.Format(time.RFC3339Nano)
		}
	case uuid.UUID:
		return typed.String()
	default:
		return fmt.Sprintf("unexpected %s", reflect.TypeOf(value))
	}
	return nil
}

type noFieldReferences struct{}

func (noFieldReferences) LoadFieldReferencesTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, string) ([]linkfacts.FieldReferenceFact, error) {
	return nil, nil
}

type noLinkFacts struct{}

func (noLinkFacts) LoadRecordLinkFactsTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) ([]linkfacts.Fact, error) {
	return nil, nil
}

// sourceRowTx answers the read of the stored rows with one row for each
// requested record, and keeps the parameters of every write. Every other
// pgx.Tx method is left nil, so a restore that issues anything else panics.
type sourceRowTx struct {
	pgx.Tx
	reads  int
	writes [][]any
}

func (tx *sourceRowTx) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	tx.reads++
	return &sourceRows{recordIDs: args[0].([]uuid.UUID), withClock: strings.Contains(sql, "created_at")}, nil
}

func (tx *sourceRowTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	tx.writes = append(tx.writes, args)
	return pgconn.NewCommandTag(fmt.Sprintf("UPDATE %d", len(args[0].([]any)))), nil
}

type sourceRows struct {
	pgx.Rows
	recordIDs []uuid.UUID
	next      int
	withClock bool
}

func (rows *sourceRows) Next() bool { rows.next++; return rows.next <= len(rows.recordIDs) }

func (rows *sourceRows) Scan(dest ...any) error {
	*dest[0].(*uuid.UUID), *dest[1].(*uuid.UUID) = rows.recordIDs[rows.next-1], uuid.MustParse(retainedIncidentID)
	if rows.withClock {
		*dest[2].(*time.Time) = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)
	}
	return nil
}

func (rows *sourceRows) Close()     {}
func (rows *sourceRows) Err() error { return nil }
