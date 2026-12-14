package evidence

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
)

func TestEvidenceMutationCoordinatorEffectOrderAndFaultBoundary(t *testing.T) {
	expectedFailure := errors.New("injected source-row failure")
	events := make([]string, 0)
	recordID := uuid.MustParse("d8ba17f5-bf78-49c3-b113-5e8e645c3c02")
	changeSetID := uuid.MustParse("14ec06dd-f7ae-4915-b447-38ec75df8fa8")
	rows := &coordinatorSourceRows{events: &events, failInsert: expectedFailure}
	coordinator := evidenceSourceMutationKernel{
		incidents: coordinatorIncidentAdmission{events: &events},
		source: evidenceSourceKernel{
			records:     coordinatorRecords{events: &events, recordID: recordID},
			rows:        rows,
			projections: coordinatorProjectionRows{events: &events, recordID: recordID},
		},
		revisions:      coordinatorRevisions{events: &events, changeSetID: changeSetID},
		collaboration:  coordinatorCollaboration{events: &events},
		conflictFields: conflicttest.NewViewFieldResolver(ViewSchemaID),
	}
	command := coordinatorCreateCommand()

	if _, err := coordinator.createTx(context.Background(), nil, command, createParams{Values: command.Values}); !errors.Is(err, expectedFailure) {
		t.Fatalf("createTx() error = %v, want injected source-row failure", err)
	}
	// The change set precedes the record so an anchored create can attach its
	// anchor in it before the created row is captured.
	if want := []string{"incident", "change-set", "record", "source-row"}; !reflect.DeepEqual(events, want) {
		t.Fatalf("fault events = %#v, want %#v", events, want)
	}

	events = events[:0]
	rows.failInsert = nil
	result, err := coordinator.createTx(context.Background(), nil, command, createParams{Values: command.Values})
	if err != nil {
		t.Fatalf("createTx() success error = %v", err)
	}
	wantEvents := []string{
		"incident",
		"change-set",
		"record",
		"source-row",
		"projection-refresh",
		"projection-load",
		"snapshot-capture",
		"mutation",
		"record-revision",
		"collaboration-intent",
	}
	if !reflect.DeepEqual(events, wantEvents) {
		t.Fatalf("success events = %#v, want %#v", events, wantEvents)
	}
	if result.recordID != recordID || result.changeSetID != changeSetID || result.anchor != nil {
		t.Fatalf("result = %#v, want record %s in change set %s without an anchor", result, recordID, changeSetID)
	}

	// An anchored create attaches the anchor after the record exists and
	// before its row is refreshed, so the row counts the relationship. The
	// attachment continues the change set after the record's own entry and
	// publishes after the record's own record_changed.
	events = events[:0]
	anchorID := uuid.MustParse("5b0f3c2e-8d1a-4c6e-9f2b-7a3d1e4c5b60")
	fieldKey := "timeline.attached_evidence_ids"
	var attached AnchorAttachment
	anchored := coordinatorCreateCommand()
	anchored.Anchor = &createAnchor{RecordID: anchorID, RecordType: "timeline_event", attach: func(_ context.Context, _ pgx.Tx, attachment AnchorAttachment) (AnchorAttachmentResult, error) {
		events = append(events, "anchor")
		attached = attachment
		return AnchorAttachmentResult{FieldKey: &fieldKey, NextSequenceNo: attachment.SequenceNo + 2}, nil
	}}
	result, err = coordinator.createTx(context.Background(), nil, anchored, createParams{Values: anchored.Values})
	if err != nil {
		t.Fatalf("anchored createTx() error = %v", err)
	}
	wantAnchored := append(append(append([]string(nil), wantEvents[:4]...), "anchor"), wantEvents[4:]...)
	if !reflect.DeepEqual(events, wantAnchored) {
		t.Fatalf("anchored events = %#v, want %#v", events, wantAnchored)
	}
	if attached.EvidenceRecordID != recordID || attached.ChangeSetID != changeSetID || attached.AnchorRecordID != anchorID ||
		attached.AnchorRecordType != "timeline_event" || attached.SequenceNo != 2 || attached.MutationOrdinal != 1 {
		t.Fatalf("anchor attachment = %#v", attached)
	}
	if result.anchor == nil || result.anchor.AnchorRecordID != anchorID || result.anchor.FieldKey == nil || *result.anchor.FieldKey != fieldKey {
		t.Fatalf("anchored result receipt = %#v", result.anchor)
	}

	// A refused attachment fails the create before its row is captured.
	events = events[:0]
	refused := errors.New("injected anchor refusal")
	anchored.Anchor.attach = func(context.Context, pgx.Tx, AnchorAttachment) (AnchorAttachmentResult, error) {
		events = append(events, "anchor")
		return AnchorAttachmentResult{}, refused
	}
	if _, err := coordinator.createTx(context.Background(), nil, anchored, createParams{Values: anchored.Values}); !errors.Is(err, refused) {
		t.Fatalf("refused anchor error = %v", err)
	}
	if want := wantAnchored[:5]; !reflect.DeepEqual(events, want) {
		t.Fatalf("refused anchor events = %#v, want %#v", events, want)
	}
}

func coordinatorCreateCommand() evidenceCreateTxCommand {
	title := "Disk image"
	return evidenceCreateTxCommand{
		ActorUserID:  uuid.MustParse("8d8a27c9-d070-4bb0-baf8-b7f8f48d47c1"),
		IncidentID:   uuid.MustParse("c3b6b590-bf8f-489e-bfdd-5244074cd45e"),
		ViewSchemaID: ViewSchemaID,
		ClientTxnID:  "txn-evidence-coordinator",
		Values: map[string]FieldValue{
			"evidence.title": {Text: &title},
		},
		RequestID: "request-evidence-coordinator",
		Source:    "workbook.rows.create",
		Now:       time.Date(2026, time.July, 30, 18, 0, 0, 0, time.UTC),
	}
}

type coordinatorIncidentAdmission struct {
	events *[]string
}

func (admission coordinatorIncidentAdmission) RequireOpenTx(context.Context, pgx.Tx, uuid.UUID) error {
	*admission.events = append(*admission.events, "incident")
	return nil
}

type coordinatorRecords struct {
	events   *[]string
	recordID uuid.UUID
}

func (port coordinatorRecords) InsertTx(context.Context, pgx.Tx, records.InsertParams) (uuid.UUID, error) {
	*port.events = append(*port.events, "record")
	return port.recordID, nil
}

func (coordinatorRecords) AdvanceVersionTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) (int64, error) {
	return 0, errors.New("unexpected AdvanceVersionTx")
}

type coordinatorSourceRows struct {
	events     *[]string
	failInsert error
}

func (port *coordinatorSourceRows) insertRowTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, createParams, time.Time) error {
	*port.events = append(*port.events, "source-row")
	return port.failInsert
}

func (*coordinatorSourceRows) validateLifecyclePatchTx(context.Context, pgx.Tx, uuid.UUID, []lifecyclePatchChange) error {
	return errors.New("unexpected validateLifecyclePatchTx")
}

func (*coordinatorSourceRows) applyDirectChangeTx(context.Context, pgx.Tx, uuid.UUID, string, FieldValue, time.Time) (bool, error) {
	return false, errors.New("unexpected applyDirectChangeTx")
}

func (*coordinatorSourceRows) touchRowTx(context.Context, pgx.Tx, uuid.UUID, time.Time) error {
	return errors.New("unexpected touchRowTx")
}

type coordinatorProjectionRows struct {
	events   *[]string
	recordID uuid.UUID
}

func (port coordinatorProjectionRows) RefreshEvidenceTx(context.Context, pgx.Tx, uuid.UUID) error {
	*port.events = append(*port.events, "projection-refresh")
	return nil
}

func (port coordinatorProjectionRows) LoadEvidenceTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error) {
	*port.events = append(*port.events, "projection-load")
	return map[string]any{
		"record_id": port.recordID.String(),
		"cells": map[string]any{
			"evidence.title": map[string]any{"value": "Disk image"},
		},
	}, nil
}

type coordinatorRevisions struct {
	events      *[]string
	changeSetID uuid.UUID
}

func (port coordinatorRevisions) CaptureRecordSnapshotTx(context.Context, pgx.Tx, uuid.UUID) (revisions.RecordSnapshot, error) {
	*port.events = append(*port.events, "snapshot-capture")
	return revisions.RecordSnapshot{}, nil
}

func (port coordinatorRevisions) AppendChangeSetTx(context.Context, pgx.Tx, revisions.AppendChangeSetParams) (uuid.UUID, error) {
	*port.events = append(*port.events, "change-set")
	return port.changeSetID, nil
}

func (port coordinatorRevisions) AppendRecordMutationTx(context.Context, pgx.Tx, revisions.AppendRecordMutationParams) error {
	*port.events = append(*port.events, "mutation")
	return nil
}

func (port coordinatorRevisions) AppendLiveRevisionTx(context.Context, pgx.Tx, revisions.LiveRevisionInput) error {
	*port.events = append(*port.events, "record-revision")
	return nil
}

type coordinatorCollaboration struct {
	events *[]string
}

func (port coordinatorCollaboration) AppendRecordChangedTx(context.Context, pgx.Tx, collaboration.RecordChangeIntentInput) error {
	*port.events = append(*port.events, "collaboration-intent")
	return nil
}

func (port coordinatorCollaboration) AppendRecordChangesTx(_ context.Context, _ pgx.Tx, inputs []collaboration.RecordChangeIntentInput) error {
	for range inputs {
		*port.events = append(*port.events, "collaboration-intent")
	}
	return nil
}
