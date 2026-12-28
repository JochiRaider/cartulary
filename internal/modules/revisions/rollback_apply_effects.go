package revisions

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

// insertRollbackRecordRevisionsTx records each affected record's revision,
// from its state before the rollback to its current state, and publishes the
// change, in the given order. Each phase reads or writes every record at once.
func (a rollbackTransactionalApplier) insertRollbackRecordRevisionsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, changeSetID uuid.UUID, beforeSnapshots map[uuid.UUID]rollbackAffectedRecordSnapshot, rowVersions map[uuid.UUID]int64) ([]rollbackRecordChange, error) {
	if len(recordIDs) == 0 {
		return []rollbackRecordChange{}, nil
	}
	after, err := a.captureAffectedRecordsAfterTx(ctx, tx, recordIDs, beforeSnapshots)
	if err != nil {
		return nil, err
	}
	return a.appendAffectedRecordRevisionsTx(ctx, tx, recordIDs, changeSetID, beforeSnapshots, rowVersions, after)
}

// affectedRecordsAfter holds the affected records' state once an operation
// has written every source and refreshed every read model.
type affectedRecordsAfter struct {
	conflictFields []conflicts.FieldDescriptorSet
	snapshots      map[uuid.UUID]RecordSnapshot
	served         map[uuid.UUID]map[string]any
}

// captureAffectedRecordsAfterTx reads each affected record's retained
// snapshot and served row after the operation's writes.
func (a rollbackTransactionalApplier) captureAffectedRecordsAfterTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, beforeSnapshots map[uuid.UUID]rollbackAffectedRecordSnapshot) (affectedRecordsAfter, error) {
	after := affectedRecordsAfter{conflictFields: make([]conflicts.FieldDescriptorSet, len(recordIDs))}
	requests := make([]servedRowRequest, len(recordIDs))
	for index, recordID := range recordIDs {
		viewSchemaID := beforeSnapshots[recordID].viewSchemaID
		fields, err := a.conflictFieldSet(viewSchemaID)
		if err != nil {
			return affectedRecordsAfter{}, err
		}
		after.conflictFields[index] = fields
		requests[index] = servedRowRequest{recordID: recordID, viewSchemaID: viewSchemaID}
	}
	var err error
	if after.snapshots, err = a.publication.captureRecordSnapshotsTx(ctx, tx, recordIDs); err != nil {
		return affectedRecordsAfter{}, err
	}
	if after.served, err = a.loadServedRowsByViewTx(ctx, tx, requests); err != nil {
		return affectedRecordsAfter{}, err
	}
	return after, nil
}

// appendAffectedRecordRevisionsTx appends each affected record's revision,
// from its captured state before the operation to its captured state after
// it, and publishes the change. recordIDs is the order after was read in. The
// change set must already hold its mutation entries: a record publishes at
// the ordinal of its first one.
func (a rollbackTransactionalApplier) appendAffectedRecordRevisionsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID, changeSetID uuid.UUID, beforeSnapshots map[uuid.UUID]rollbackAffectedRecordSnapshot, rowVersions map[uuid.UUID]int64, captured affectedRecordsAfter) ([]rollbackRecordChange, error) {
	changes := make([]rollbackRecordChange, 0, len(recordIDs))
	revisions := make([]LiveRevisionInput, 0, len(recordIDs))
	publications := make([]recordPublicationRequest, 0, len(recordIDs))
	for index, recordID := range recordIDs {
		before := beforeSnapshots[recordID]
		after := captured.snapshots[recordID]
		served := captured.served[recordID]
		changedFieldKeys := publicCellDeltaKeys(before.served, served)
		revisions = append(revisions, LiveRevisionInput{
			ChangeSetID:    changeSetID,
			RecordID:       recordID,
			RowVersion:     rowVersions[recordID],
			BeforeSnapshot: &before.captured,
			AfterSnapshot:  &after,
			ConflictFacts:  WritableValueFacts(captured.conflictFields[index], before.served, served),
		})
		publications = append(publications, recordPublicationRequest{
			recordID: recordID, rowVersion: rowVersions[recordID], viewSchemaID: before.viewSchemaID,
			changeKind: "invalidate", publicFieldKeys: changedFieldKeys,
		})
		changes = append(changes, rollbackRecordChange{
			RecordID:         recordID,
			RowVersion:       rowVersions[recordID],
			ChangeSetID:      changeSetID,
			ViewSchemaID:     before.viewSchemaID,
			ChangedFieldKeys: changedFieldKeys,
		})
	}
	if err := a.publication.appendLiveRevisionsTx(ctx, tx, revisions); err != nil {
		return nil, err
	}
	effects, err := a.publication.recordPublicationEffectsTx(ctx, tx, changeSetID, publications)
	if err != nil {
		return nil, err
	}
	if err := a.publication.appendRecordChangesTx(ctx, tx, effects); err != nil {
		return nil, err
	}
	return changes, nil
}

// rollbackAffectedRecordSnapshot holds an affected record's state before the
// rollback: its retained snapshot and its served row (nil when not served).
type rollbackAffectedRecordSnapshot struct {
	captured     RecordSnapshot
	served       map[string]any
	viewSchemaID string
}

func (a rollbackTransactionalApplier) snapshotRollbackAffectedRecordsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]rollbackAffectedRecordSnapshot, error) {
	envelopes, err := a.loadEnvelopeMapTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, err
	}
	records := make([]RecordEnvelope, 0, len(recordIDs))
	for _, recordID := range recordIDs {
		record, err := envelopeIn(envelopes, recordID)
		if err != nil {
			return nil, err
		}
		if _, ok := a.deleteRestoreSources.Source(record.RecordType); !ok {
			return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		records = append(records, record)
	}
	views, err := a.viewSchemaIDsTx(ctx, tx, records)
	if err != nil {
		return nil, err
	}
	requests := make([]servedRowRequest, 0, len(recordIDs))
	for _, recordID := range recordIDs {
		requests = append(requests, servedRowRequest{recordID: recordID, viewSchemaID: views[recordID]})
	}
	captured, err := a.publication.captureRecordSnapshotsTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, err
	}
	served, err := a.loadServedRowsByViewTx(ctx, tx, requests)
	if err != nil {
		return nil, err
	}
	snapshots := make(map[uuid.UUID]rollbackAffectedRecordSnapshot, len(recordIDs))
	for _, request := range requests {
		snapshots[request.recordID] = rollbackAffectedRecordSnapshot{
			captured:     captured[request.recordID],
			served:       served[request.recordID],
			viewSchemaID: request.viewSchemaID,
		}
	}
	return snapshots, nil
}

// advanceRollbackAffectedRecordsTx advances the envelope versions of the
// affected records with one write and brings their source-row mirrors along.
func (a rollbackTransactionalApplier) advanceRollbackAffectedRecordsTx(ctx context.Context, tx pgx.Tx, actor ActorID, recordIDs []uuid.UUID, now time.Time) (map[uuid.UUID]int64, error) {
	nextVersions, err := a.envelopes.AdvanceVersionsTx(ctx, tx, recordIDs, actor.UUID(), now)
	if err != nil {
		return nil, adaptEnvelopeError(err)
	}
	if err := a.syncRollbackEnvelopeMirrorsTx(ctx, tx, recordIDs); err != nil {
		return nil, err
	}
	return nextVersions, nil
}

// advanceRecordVersionTx advances one record's envelope version.
func (a rollbackTransactionalApplier) advanceRecordVersionTx(ctx context.Context, tx pgx.Tx, actor ActorID, recordID uuid.UUID, now time.Time) (int64, error) {
	nextVersions, err := a.envelopes.AdvanceVersionsTx(ctx, tx, []uuid.UUID{recordID}, actor.UUID(), now)
	if err != nil {
		return 0, adaptEnvelopeError(err)
	}
	return nextVersions[recordID], nil
}

func (a rollbackTransactionalApplier) syncRollbackEnvelopeMirrorsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	recordIDs = canonicalRecordIDs(recordIDs)
	envelopes, err := a.loadEnvelopeMapTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	var recordTypes []string
	byType := make(map[string][]uuid.UUID)
	for _, recordID := range recordIDs {
		record, err := envelopeIn(envelopes, recordID)
		if err != nil {
			return err
		}
		if _, seen := byType[record.RecordType]; !seen {
			recordTypes = append(recordTypes, record.RecordType)
		}
		byType[record.RecordType] = append(byType[record.RecordType], recordID)
	}
	for _, recordType := range recordTypes {
		source, ok := a.deleteRestoreSources.Source(recordType)
		if !ok {
			continue
		}
		mirror, ok := source.(deleterestorecontract.EnvelopeMirrorSource)
		if !ok {
			continue
		}
		if err := mirror.SyncEnvelopeMirrorsTx(ctx, tx, byType[recordType]); err != nil {
			return err
		}
	}
	return nil
}
