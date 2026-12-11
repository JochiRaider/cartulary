package revisions

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

func (a rollbackTransactionalApplier) insertRollbackRecordRevisionSnapshotTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, changeSetID uuid.UUID, beforeSnapshot rollbackAffectedRecordSnapshot, rowVersion int64) (RollbackRecordChange, error) {
	conflictFields, err := a.conflictFieldSet(beforeSnapshot.viewSchemaID)
	if err != nil {
		return RollbackRecordChange{}, err
	}
	afterSnapshot, err := a.publication.captureRecordSnapshotTx(ctx, tx, recordID)
	if err != nil {
		return RollbackRecordChange{}, err
	}
	afterServed, err := a.loadServedRowTx(ctx, tx, beforeSnapshot.viewSchemaID, recordID)
	if err != nil {
		return RollbackRecordChange{}, err
	}
	changedFieldKeys := publicCellDeltaKeys(beforeSnapshot.served, afterServed)
	if err := a.publication.appendLiveRevisionTx(ctx, tx, LiveRevisionInput{
		ChangeSetID:    changeSetID,
		RecordID:       recordID,
		RowVersion:     rowVersion,
		BeforeSnapshot: &beforeSnapshot.captured,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  WritableValueFacts(conflictFields, beforeSnapshot.served, afterServed),
	}); err != nil {
		return RollbackRecordChange{}, err
	}
	publication, err := a.publication.recordPublicationEffectTx(ctx, tx, changeSetID, recordID, rowVersion, beforeSnapshot.viewSchemaID, "invalidate", changedFieldKeys)
	if err != nil {
		return RollbackRecordChange{}, err
	}
	if err := a.publication.appendRecordChangedTx(ctx, tx, publication); err != nil {
		return RollbackRecordChange{}, err
	}
	return RollbackRecordChange{
		RecordID:         recordID,
		RowVersion:       rowVersion,
		ChangeSetID:      changeSetID,
		ViewSchemaID:     beforeSnapshot.viewSchemaID,
		ChangedFieldKeys: changedFieldKeys,
	}, nil
}

func (a rollbackTransactionalApplier) insertRollbackMutationTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, sequenceNo *int, target rollbackMutationTarget, beforeValue any, afterValue any) error {
	if err := a.publication.appendNonRowMutationTx(ctx, tx, AppendNonRowMutationParams{
		ChangeSetID:   changeSetID,
		SequenceNo:    *sequenceNo,
		TargetKind:    target.TargetKind,
		TargetID:      target.TargetID,
		OperationKind: "rollback",
		BeforeValue:   beforeValue,
		AfterValue:    afterValue,
	}); err != nil {
		return err
	}
	(*sequenceNo)++
	return nil
}

// rollbackAffectedRecordSnapshot holds an affected record's state before the
// rollback: its retained snapshot and its served row (nil when not served).
type rollbackAffectedRecordSnapshot struct {
	captured     RecordSnapshot
	served       map[string]any
	viewSchemaID string
}

func (a rollbackTransactionalApplier) snapshotRollbackAffectedRecordsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]rollbackAffectedRecordSnapshot, error) {
	snapshots := make(map[uuid.UUID]rollbackAffectedRecordSnapshot, len(recordIDs))
	for _, recordID := range recordIDs {
		record, err := a.repository.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, false)
		if err != nil {
			return nil, err
		}
		provider, ok := a.deleteRestoreSources.Source(record.RecordType)
		if !ok {
			return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		viewSchemaID, err := provider.ViewSchemaID(ctx, tx, recordID)
		if err != nil {
			return nil, err
		}
		captured, err := a.publication.captureRecordSnapshotTx(ctx, tx, recordID)
		if err != nil {
			return nil, err
		}
		served, err := a.loadServedRowTx(ctx, tx, viewSchemaID, recordID)
		if err != nil {
			return nil, err
		}
		snapshots[recordID] = rollbackAffectedRecordSnapshot{
			captured:     captured,
			served:       served,
			viewSchemaID: viewSchemaID,
		}
	}
	return snapshots, nil
}

func (a rollbackTransactionalApplier) advanceRollbackAffectedRecordsTx(ctx context.Context, tx pgx.Tx, actor ActorID, recordIDs []uuid.UUID, now time.Time) (map[uuid.UUID]int64, error) {
	nextVersions := make(map[uuid.UUID]int64, len(recordIDs))
	for _, recordID := range recordIDs {
		nextRowVersion, err := a.envelopes.AdvanceVersionTx(ctx, tx, recordID, actor.UUID(), now)
		if err != nil {
			return nil, adaptEnvelopeError(err)
		}
		nextVersions[recordID] = nextRowVersion
	}
	if err := a.syncRollbackEnvelopeMirrorsTx(ctx, tx, recordIDs); err != nil {
		return nil, err
	}
	return nextVersions, nil
}

func (a rollbackTransactionalApplier) syncRollbackEnvelopeMirrorsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	for _, recordID := range canonicalRecordIDs(recordIDs) {
		record, err := a.repository.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, false)
		if err != nil {
			return err
		}
		source, ok := a.deleteRestoreSources.Source(record.RecordType)
		if !ok {
			continue
		}
		mirror, ok := source.(deleterestorecontract.EnvelopeMirrorSource)
		if !ok {
			continue
		}
		if err := mirror.SyncEnvelopeMirrorTx(ctx, tx, recordID); err != nil {
			return err
		}
	}
	return nil
}
