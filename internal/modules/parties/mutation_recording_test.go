package parties

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// TestPartyMutationRecordingOrder_Unit pins the one recording sequence every
// Party mutation shares: after snapshot, change-set mutation, then for create
// and patch the live revision and record_changed. Version IDs, the mutation
// ordinal and the changed cells derive from the input alone: a create changes
// every cell, and a patch changes the reported fields plus the clock cell when
// the clock moved. The live revision's private facts name only writable cells
// whose stored value changed, so the read-only clock cell and an unchanged
// writable cell carry none.
func TestPartyMutationRecordingOrder_Unit(t *testing.T) {
	t.Parallel()
	conflictFields, err := conflicttokens.NewFieldResolverCatalog([]string{ViewSchemaID}, conflicttokens.FieldResolverContribution{
		ProviderID: "parties.recording-test", SourceOwnerID: "module.parties@1", ViewSchemaID: ViewSchemaID,
		Fields: []conflicttokens.FieldDescriptor{
			{FieldKey: "party.display_name", ValueKind: "text", Writable: true, ConflictResolutionClass: "scalar"},
			{FieldKey: "party.notes", ValueKind: "text", Writable: true, ConflictResolutionClass: "scalar"},
			{FieldKey: partyClockCell, ValueKind: "read_only"},
		},
	})
	if err != nil {
		t.Fatalf("compose Party conflict fields: %v", err)
	}
	recordID := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	changeSetID := uuid.MustParse("44444444-4444-4444-8444-444444444444")
	row := func(displayName, clock string) map[string]any {
		return map[string]any{"cells": map[string]any{
			"party.display_name": map[string]any{"value": displayName},
			"party.notes":        map[string]any{"value": nil},
			partyClockCell:       map[string]any{"value": clock},
		}}
	}
	afterRow := row("Ada L", "2026-12-05T12:00:01Z")
	base := partyMutation{
		incidentID:   uuid.MustParse("11111111-1111-4111-8111-111111111111"),
		actorUserID:  uuid.MustParse("22222222-2222-4222-8222-222222222222"),
		clientTxnID:  "txn-1",
		recordID:     recordID,
		changeSetID:  changeSetID,
		sequenceNo:   1,
		afterVersion: 1,
		afterRow:     afterRow,
		createdAt:    time.Date(2026, time.December, 5, 12, 0, 0, 0, time.UTC),
	}
	versionID := func(version int64) string { return fmt.Sprintf("record:%s:%d", recordID, version) }

	tests := []struct {
		name    string
		mutate  func(*partyMutation)
		changed []string
		calls   []string
	}{
		{
			name:    "create",
			mutate:  func(m *partyMutation) { m.operation = partyOperationCreate },
			changed: []string{"party.display_name", "party.notes", "party.updated_at"},
			calls: []string{
				"capture",
				"mutation seq=1 target=record op=create before=<nil> after=" + versionID(1) + " snapshots=false/true",
				"live version=1 before_snapshot=false facts=party.display_name,party.notes",
				"publish ordinal=0 version=1 client=txn-1 fields=party.display_name,party.notes,party.updated_at",
			},
		},
		{
			name:    "reuse records only the mutation",
			mutate:  func(m *partyMutation) { m.operation, m.afterVersion = partyOperationReuse, 4 },
			changed: []string{},
			calls: []string{
				"capture",
				"mutation seq=1 target=record op=reuse before=<nil> after=" + versionID(4) + " snapshots=false/true",
			},
		},
		{
			name: "patch in a shared change set",
			mutate: func(m *partyMutation) {
				m.operation, m.sequenceNo, m.afterVersion = partyOperationPatch, 3, 6
				m.before = &partyMutationBefore{version: 5, row: row("Ada", "2026-12-05T12:00:00Z")}
				m.changedFields = []string{"party.display_name"}
			},
			changed: []string{"party.display_name", "party.updated_at"},
			calls: []string{
				"capture",
				"mutation seq=3 target=record op=patch before=" + versionID(5) + " after=" + versionID(6) + " snapshots=true/true",
				"live version=6 before_snapshot=true facts=party.display_name",
				"publish ordinal=2 version=6 client=txn-1 fields=party.display_name,party.updated_at",
			},
		},
		{
			name: "patch at an unmoved clock",
			mutate: func(m *partyMutation) {
				m.operation, m.afterVersion = partyOperationPatch, 2
				m.before = &partyMutationBefore{version: 1, row: row("Ada", "2026-12-05T12:00:01Z")}
				m.changedFields = []string{"party.display_name"}
			},
			changed: []string{"party.display_name"},
			calls: []string{
				"capture",
				"mutation seq=1 target=record op=patch before=" + versionID(1) + " after=" + versionID(2) + " snapshots=true/true",
				"live version=2 before_snapshot=true facts=party.display_name",
				"publish ordinal=0 version=2 client=txn-1 fields=party.display_name",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			mutation := base
			test.mutate(&mutation)
			effects := &recordingEffects{}
			changed, err := mutationRecorder{revisions: effects, publications: effects, conflictFields: conflictFields}.recordTx(context.Background(), nil, mutation)
			if err != nil {
				t.Fatalf("record mutation: %v", err)
			}
			if changed == nil || !slices.Equal(changed, test.changed) {
				t.Fatalf("changed cells %#v, want %#v", changed, test.changed)
			}
			if !slices.Equal(effects.calls, test.calls) {
				t.Fatalf("effects:\n got %s\nwant %s", strings.Join(effects.calls, "\n     "), strings.Join(test.calls, "\n     "))
			}
		})
	}

	t.Run("membership is required", func(t *testing.T) {
		t.Parallel()
		for _, mutation := range []partyMutation{
			{operation: partyOperationCreate, recordID: recordID, sequenceNo: 1},
			{operation: partyOperationCreate, recordID: recordID, changeSetID: changeSetID},
		} {
			effects := &recordingEffects{}
			if _, err := (mutationRecorder{revisions: effects, publications: effects, conflictFields: conflictFields}).recordTx(context.Background(), nil, mutation); err == nil || len(effects.calls) != 0 {
				t.Fatalf("mutation without membership recorded %v, err %v", effects.calls, err)
			}
		}
	})

	t.Run("rows without cells are refused", func(t *testing.T) {
		t.Parallel()
		create := base
		create.operation, create.afterRow = partyOperationCreate, map[string]any{"cells": map[string]string{}}
		patch := base
		patch.operation, patch.afterVersion = partyOperationPatch, 2
		patch.before = &partyMutationBefore{version: 1, row: map[string]any{}}
		for _, mutation := range []partyMutation{create, patch} {
			effects := &recordingEffects{}
			if _, err := (mutationRecorder{revisions: effects, publications: effects, conflictFields: conflictFields}).recordTx(context.Background(), nil, mutation); err == nil || len(effects.calls) != 0 {
				t.Fatalf("%s without cells recorded %v, err %v", mutation.operation, effects.calls, err)
			}
		}
	})

	t.Run("outcome follows the operation", func(t *testing.T) {
		t.Parallel()
		for operation, want := range map[partyOperation]MutationOutcome{
			partyOperationCreate: MutationCreated,
			partyOperationReuse:  MutationReused,
			partyOperationPatch:  MutationUpdated,
		} {
			if got := operation.outcome(); got != want {
				t.Errorf("%s outcome %s, want %s", operation, got, want)
			}
		}
	})
}

type recordingEffects struct {
	calls []string
}

func (e *recordingEffects) CaptureRecordSnapshotTx(context.Context, pgx.Tx, uuid.UUID) (revisions.RecordSnapshot, error) {
	e.calls = append(e.calls, "capture")
	return revisions.RecordSnapshot{}, nil
}

func (e *recordingEffects) AppendRecordMutationTx(_ context.Context, _ pgx.Tx, params revisions.AppendRecordMutationParams) error {
	before := "<nil>"
	if params.BeforeVersionID != nil {
		before = *params.BeforeVersionID
	}
	e.calls = append(e.calls, fmt.Sprintf("mutation seq=%d target=%s op=%s before=%s after=%s snapshots=%t/%t",
		params.SequenceNo, params.TargetKind, params.OperationKind, before, *params.AfterVersionID,
		params.BeforeSnapshot != nil, params.AfterSnapshot != nil))
	return nil
}

func (e *recordingEffects) AppendLiveRevisionTx(_ context.Context, _ pgx.Tx, input revisions.LiveRevisionInput) error {
	keys := make([]string, 0, len(input.ConflictFacts))
	for _, fact := range input.ConflictFacts {
		keys = append(keys, fact.FieldKey)
	}
	e.calls = append(e.calls, fmt.Sprintf("live version=%d before_snapshot=%t facts=%s",
		input.RowVersion, input.BeforeSnapshot != nil, strings.Join(keys, ",")))
	return nil
}

func (e *recordingEffects) AppendRecordChangedTx(_ context.Context, _ pgx.Tx, input collaboration.RecordChangeIntentInput) error {
	e.calls = append(e.calls, fmt.Sprintf("publish ordinal=%d version=%d client=%s fields=%s",
		input.MutationOrdinal, input.RowVersion, input.ClientTxnID, strings.Join(input.PublicFieldKeys, ",")))
	return nil
}

func (e *recordingEffects) AppendRecordChangesTx(ctx context.Context, tx pgx.Tx, inputs []collaboration.RecordChangeIntentInput) error {
	for _, input := range inputs {
		if err := e.AppendRecordChangedTx(ctx, tx, input); err != nil {
			return err
		}
	}
	return nil
}
