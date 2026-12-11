package evidence

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

type evidenceCreateTxResult struct {
	row              map[string]any
	recordID         uuid.UUID
	changeSetID      uuid.UUID
	changedFieldKeys []string
	anchor           *AnchorReceipt
}

type evidenceCreateTxCommand struct {
	IncidentID    uuid.UUID
	ActorUserID   uuid.UUID
	ViewSchemaID  string
	ClientTxnID   string
	RequestID     string
	Source        string
	ChangeSetID   *uuid.UUID
	MutationOrder int
	Values        map[string]FieldValue
	Now           time.Time
	// Anchor, when set, attaches the created record to its validated anchor
	// before the record's row, history and publication are captured.
	Anchor *createAnchor
}

// createAnchor is the validated anchor of an anchored create and the write
// that attaches the created Evidence to it (Core 01 REQ-01-713).
type createAnchor struct {
	RecordID   uuid.UUID
	RecordType string
	attach     func(context.Context, pgx.Tx, AnchorAttachment) (AnchorAttachmentResult, error)
}

// evidenceSourceMutationKernel orders owner and cross-owner durable effects in
// a supplied transaction. Transaction begin, idempotency replay, commit, and
// HTTP response handling remain application/route concerns.
type evidenceSourceMutationKernel struct {
	incidents      evidenceIncidentAdmissionPort
	source         evidenceSourceKernel
	revisions      revisionAppendPort
	collaboration  collaboration.RecordChangedAppender
	conflictFields conflicttokens.FieldResolver
}

func (coordinator evidenceSourceMutationKernel) createTx(
	ctx context.Context,
	tx pgx.Tx,
	command evidenceCreateTxCommand,
	createParams createParams,
) (evidenceCreateTxResult, error) {
	if err := coordinator.incidents.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return evidenceCreateTxResult{}, err
	}
	if err := validateEvidenceReferencesTx(ctx, tx, command.IncidentID, command.Values); err != nil {
		return evidenceCreateTxResult{}, err
	}
	now := command.Now.UTC()
	var changeSetID uuid.UUID
	if command.ChangeSetID != nil {
		changeSetID = *command.ChangeSetID
	} else {
		requestID := command.RequestID
		var err error
		changeSetID, err = coordinator.revisions.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
			IncidentID:  command.IncidentID,
			ActorUserID: command.ActorUserID,
			Source:      command.Source,
			ClientTxnID: &command.ClientTxnID,
			RequestID:   &requestID,
			CreatedAt:   now,
		})
		if err != nil {
			return evidenceCreateTxResult{}, err
		}
	}
	mutationOrder := command.MutationOrder
	if mutationOrder <= 0 {
		mutationOrder = 1
	}
	recordID, err := coordinator.source.createRecordTx(
		ctx,
		tx,
		command.IncidentID,
		command.ActorUserID,
		createParams,
		now,
	)
	if err != nil {
		return evidenceCreateTxResult{}, err
	}
	if createParams.InitialBlob != nil {
		if err := insertEvidenceCustodyEventTx(ctx, tx, evidenceCustodyEventParams{
			IncidentID:       command.IncidentID,
			EvidenceRecordID: recordID,
			CustodyEventType: "made_available",
			ActorUserID:      &command.ActorUserID,
			OccurredAt:       now,
			Metadata: map[string]any{
				"object_blob_id": createParams.InitialBlob.ObjectBlobID.String(),
			},
		}); err != nil {
			return evidenceCreateTxResult{}, err
		}
	}
	var anchor *AnchorReceipt
	if command.Anchor != nil {
		attached, err := command.Anchor.attach(ctx, tx, AnchorAttachment{
			IncidentID:       command.IncidentID,
			AnchorRecordID:   command.Anchor.RecordID,
			AnchorRecordType: command.Anchor.RecordType,
			EvidenceRecordID: recordID,
			ActorUserID:      command.ActorUserID,
			ChangeSetID:      changeSetID,
			ClientTxnID:      command.ClientTxnID,
			SequenceNo:       mutationOrder + 1,
			MutationOrdinal:  1,
			Now:              now,
		})
		if err != nil {
			return evidenceCreateTxResult{}, err
		}
		anchor = &AnchorReceipt{AnchorRecordID: command.Anchor.RecordID, FieldKey: attached.FieldKey}
	}
	row, err := coordinator.source.refreshRowTx(ctx, tx, recordID)
	if err != nil {
		return evidenceCreateTxResult{}, err
	}
	afterSnapshot, err := coordinator.revisions.CaptureRecordSnapshotTx(ctx, tx, recordID)
	if err != nil {
		return evidenceCreateTxResult{}, err
	}
	afterVersionID := workbookVersionID(recordID, 1)
	if err := coordinator.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:    changeSetID,
		SequenceNo:     mutationOrder,
		TargetKind:     "record",
		RecordID:       recordID,
		OperationKind:  "create",
		AfterVersionID: &afterVersionID,
		AfterSnapshot:  &afterSnapshot,
	}); err != nil {
		return evidenceCreateTxResult{}, err
	}
	changedFieldKeys := changedFieldKeys(nil, row)
	fields, err := coordinator.conflictFields.ResolveViewSchema(ViewSchemaID)
	if err != nil {
		return evidenceCreateTxResult{}, fmt.Errorf("resolve evidence conflict fields: %w", err)
	}
	if err := coordinator.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:   changeSetID,
		RecordID:      recordID,
		RowVersion:    1,
		AfterSnapshot: &afterSnapshot,
		ConflictFacts: revisions.WritableValueFacts(fields, nil, row),
	}); err != nil {
		return evidenceCreateTxResult{}, err
	}
	if err := appendEvidenceRecordChangeIntentsTx(
		ctx,
		tx,
		coordinator.collaboration,
		command.IncidentID,
		command.ActorUserID,
		command.ClientTxnID,
		changeSetID,
		attachRecordChange{
			RecordID:         recordID,
			RowVersion:       1,
			ViewSchemaID:     command.ViewSchemaID,
			ChangedFieldKeys: changedFieldKeys,
		},
		row,
		nil,
		now,
	); err != nil {
		return evidenceCreateTxResult{}, err
	}
	return evidenceCreateTxResult{
		row:              row,
		recordID:         recordID,
		changeSetID:      changeSetID,
		changedFieldKeys: changedFieldKeys,
		anchor:           anchor,
	}, nil
}
