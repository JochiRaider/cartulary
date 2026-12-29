package revisions

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func (a rollbackTransactionalApplier) applyRowRestorePlanTx(ctx context.Context, tx pgx.Tx, actor ActorID, record rollbackRecordEnvelope, plan rollbackPlan, request RollbackRequest, requestID string, now time.Time) (rollbackApplyResult, error) {
	provider, ok := a.deleteRestoreSources.Source(record.RecordType)
	if !ok {
		return rollbackApplyResult{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	viewSchemaID, err := viewSchemaIDTx(ctx, tx, provider, record.RecordID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	conflictFields, err := a.conflictFieldSet(viewSchemaID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	beforeSnapshot, err := a.publication.captureRecordSnapshotTx(ctx, tx, record.RecordID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	beforeServed, err := a.loadServedRowTx(ctx, tx, viewSchemaID, record.RecordID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	dependents, err := a.captureDependentsTx(ctx, tx, plan.ProjectionRecords, record.RecordID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	nextRowVersion, err := a.advanceRecordVersionTx(ctx, tx, actor, record.RecordID, now)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	targetKind, err := a.targetSemantics.defaultRowTargetKind(record.RecordType)
	if err != nil {
		return rollbackApplyResult{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	if err := a.restoreRollbackSourcesTx(ctx, tx, actor.UUID(), now, []rollbackRestore{{
		targetKind:    targetKind,
		recordType:    record.RecordType,
		recordID:      record.RecordID,
		incidentID:    record.IncidentID,
		changeSetID:   plan.Target.ChangeSetID,
		rowVersion:    nextRowVersion,
		retainedValue: plan.RestoreSnapshot,
	}}); err != nil {
		return rollbackApplyResult{}, err
	}
	if err := a.publication.refreshProjectionsTx(ctx, tx, record.IncidentID, plan.ProjectionRecords); err != nil {
		return rollbackApplyResult{}, err
	}
	afterSnapshot, err := a.publication.captureRecordSnapshotTx(ctx, tx, record.RecordID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	afterServed, err := a.loadServedRowTx(ctx, tx, viewSchemaID, record.RecordID)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	changeSetID, err := a.publication.appendChangeSetTx(ctx, tx, AppendChangeSetParams{
		IncidentID:  record.IncidentID,
		ActorUserID: actor.UUID(),
		Source:      "rollback",
		Reason:      request.Reason,
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &requestID,
		CreatedAt:   now,
	})
	if err != nil {
		return rollbackApplyResult{}, err
	}
	beforeVersionID := fmt.Sprintf("%s:%s:%d", targetKind, record.RecordID, record.RowVersion)
	afterVersionID := fmt.Sprintf("%s:%s:%d", targetKind, record.RecordID, nextRowVersion)
	if err := a.publication.appendRecordMutationTx(ctx, tx, AppendRecordMutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      1,
		TargetKind:      targetKind,
		RecordID:        record.RecordID,
		OperationKind:   operationRowRestore,
		BeforeVersionID: &beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  &beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return rollbackApplyResult{}, err
	}
	changedFieldKeys := publicCellDeltaKeys(beforeServed, afterServed)
	if err := a.publication.appendLiveRevisionTx(ctx, tx, LiveRevisionInput{
		ChangeSetID:    changeSetID,
		RecordID:       record.RecordID,
		RowVersion:     nextRowVersion,
		BeforeSnapshot: &beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  WritableValueFacts(conflictFields, beforeServed, afterServed),
	}); err != nil {
		return rollbackApplyResult{}, err
	}
	publication, err := a.publication.recordPublicationEffectTx(ctx, tx, changeSetID, record.RecordID, nextRowVersion, viewSchemaID, "invalidate", changedFieldKeys)
	if err != nil {
		return rollbackApplyResult{}, err
	}
	if err := a.publication.appendRecordChangedTx(ctx, tx, publication); err != nil {
		return rollbackApplyResult{}, err
	}
	if err := a.publishDependentChangesTx(ctx, tx, changeSetID, dependents); err != nil {
		return rollbackApplyResult{}, err
	}
	change := rollbackRecordChange{
		RecordID:         record.RecordID,
		RowVersion:       nextRowVersion,
		ChangeSetID:      changeSetID,
		ViewSchemaID:     viewSchemaID,
		ChangedFieldKeys: changedFieldKeys,
	}
	return rollbackApplyResult{ChangeSetID: changeSetID, Changes: []rollbackRecordChange{change}}, nil
}

// rollbackRecordState is a record's version and snapshot before its next row
// mutation in a change-set rollback.
type rollbackRecordState struct {
	version  int64
	snapshot RecordSnapshot
}

// applyRowBackedRollbackRoundTx applies one round of row-backed rollback
// steps, which name distinct records, as if one at a time in step order: the
// restores in step order, one after capture and one mutation insert. Each
// record's snapshots read only its own rows, so the restores of the round's
// other records do not change them. Each mutation's before side is its
// record's entry in prior, which the round replaces with the mutation's after
// side.
func (a rollbackTransactionalApplier) applyRowBackedRollbackRoundTx(ctx context.Context, tx pgx.Tx, actor ActorID, targets []rollbackMutationTarget, changeSetID uuid.UUID, sequenceNo *int, now time.Time, prior map[uuid.UUID]rollbackRecordState, nextVersions map[uuid.UUID]int64, envelopes map[uuid.UUID]RecordEnvelope) error {
	restores := make([]rollbackRestore, 0, len(targets))
	recordIDs := make([]uuid.UUID, 0, len(targets))
	for _, target := range targets {
		targetRecordID, err := uuid.Parse(target.TargetID)
		if err != nil {
			return ErrRollbackTargetNotFound
		}
		targetRecord, err := envelopeIn(envelopes, targetRecordID)
		if err != nil {
			return err
		}
		if _, err := a.targetSemantics.rowProvider(target.TargetKind, targetRecord.RecordType); err != nil {
			return err
		}
		if _, ok := a.deleteRestoreSources.Source(targetRecord.RecordType); !ok {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		nextRowVersion, ok := nextVersions[targetRecordID]
		if !ok {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		if _, ok := prior[targetRecordID]; !ok {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		restores = append(restores, rollbackRestore{
			targetKind:    target.TargetKind,
			recordType:    targetRecord.RecordType,
			recordID:      targetRecordID,
			incidentID:    targetRecord.IncidentID,
			changeSetID:   target.ChangeSetID,
			rowVersion:    nextRowVersion,
			retainedValue: target.BeforeValue,
		})
		recordIDs = append(recordIDs, targetRecordID)
	}
	if err := a.restoreRollbackSourcesTx(ctx, tx, actor.UUID(), now, restores); err != nil {
		return err
	}
	afterSnapshots, err := a.publication.captureRecordSnapshotsTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	mutations := make([]AppendRecordMutationParams, len(restores))
	for index, restore := range restores {
		before := prior[restore.recordID]
		beforeSnapshot := before.snapshot
		afterSnapshot := afterSnapshots[restore.recordID]
		beforeVersionID := fmt.Sprintf("%s:%s:%d", restore.targetKind, restore.recordID, before.version)
		afterVersionID := fmt.Sprintf("%s:%s:%d", restore.targetKind, restore.recordID, restore.rowVersion)
		mutations[index] = AppendRecordMutationParams{
			ChangeSetID:     changeSetID,
			SequenceNo:      *sequenceNo + index,
			TargetKind:      restore.targetKind,
			RecordID:        restore.recordID,
			OperationKind:   operationRollback,
			BeforeVersionID: &beforeVersionID,
			AfterVersionID:  &afterVersionID,
			BeforeSnapshot:  &beforeSnapshot,
			AfterSnapshot:   &afterSnapshot,
		}
	}
	if err := a.publication.appendRecordMutationsTx(ctx, tx, mutations); err != nil {
		return err
	}
	*sequenceNo += len(mutations)
	for _, restore := range restores {
		prior[restore.recordID] = rollbackRecordState{version: restore.rowVersion, snapshot: afterSnapshots[restore.recordID]}
	}
	return nil
}

func (a rollbackTransactionalApplier) applyRowBackedRollbackTx(ctx context.Context, tx pgx.Tx, actor ActorID, plan rollbackPlan, changeSetID uuid.UUID, sequenceNo *int, now time.Time) (rollbackRecordChange, error) {
	target := plan.Target
	targetRecordID, err := uuid.Parse(target.TargetID)
	if err != nil {
		return rollbackRecordChange{}, ErrRollbackTargetNotFound
	}
	targetRecord, err := a.repository.loadRollbackRecordEnvelopeTx(ctx, tx, targetRecordID, false)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	if _, err := a.targetSemantics.rowProvider(target.TargetKind, targetRecord.RecordType); err != nil {
		return rollbackRecordChange{}, err
	}
	recordType := targetRecord.RecordType
	provider, ok := a.deleteRestoreSources.Source(recordType)
	if !ok {
		return rollbackRecordChange{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	viewSchemaID, err := viewSchemaIDTx(ctx, tx, provider, targetRecordID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	conflictFields, err := a.conflictFieldSet(viewSchemaID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	beforeSnapshot, err := a.publication.captureRecordSnapshotTx(ctx, tx, targetRecordID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	beforeServed, err := a.loadServedRowTx(ctx, tx, viewSchemaID, targetRecordID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	dependents, err := a.captureDependentsTx(ctx, tx, plan.ProjectionRecords, targetRecordID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	nextRowVersion, err := a.advanceRecordVersionTx(ctx, tx, actor, targetRecordID, now)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	if err := a.restoreRollbackSourcesTx(ctx, tx, actor.UUID(), now, []rollbackRestore{{
		targetKind:    target.TargetKind,
		recordType:    recordType,
		recordID:      targetRecordID,
		incidentID:    targetRecord.IncidentID,
		changeSetID:   target.ChangeSetID,
		rowVersion:    nextRowVersion,
		retainedValue: target.BeforeValue,
	}}); err != nil {
		return rollbackRecordChange{}, err
	}
	if err := a.publication.refreshProjectionsTx(ctx, tx, targetRecord.IncidentID, plan.ProjectionRecords); err != nil {
		return rollbackRecordChange{}, err
	}
	afterSnapshot, err := a.publication.captureRecordSnapshotTx(ctx, tx, targetRecordID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	afterServed, err := a.loadServedRowTx(ctx, tx, viewSchemaID, targetRecordID)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	beforeVersionID := fmt.Sprintf("%s:%s:%d", target.TargetKind, targetRecordID, targetRecord.RowVersion)
	afterVersionID := fmt.Sprintf("%s:%s:%d", target.TargetKind, targetRecordID, nextRowVersion)
	if err := a.publication.appendRecordMutationTx(ctx, tx, AppendRecordMutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      *sequenceNo,
		TargetKind:      target.TargetKind,
		RecordID:        targetRecordID,
		OperationKind:   operationRollback,
		BeforeVersionID: &beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  &beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return rollbackRecordChange{}, err
	}
	(*sequenceNo)++
	changedFieldKeys := publicCellDeltaKeys(beforeServed, afterServed)
	if err := a.publication.appendLiveRevisionTx(ctx, tx, LiveRevisionInput{
		ChangeSetID:    changeSetID,
		RecordID:       targetRecordID,
		RowVersion:     nextRowVersion,
		BeforeSnapshot: &beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  WritableValueFacts(conflictFields, beforeServed, afterServed),
	}); err != nil {
		return rollbackRecordChange{}, err
	}
	publication, err := a.publication.recordPublicationEffectTx(ctx, tx, changeSetID, targetRecordID, nextRowVersion, viewSchemaID, "invalidate", changedFieldKeys)
	if err != nil {
		return rollbackRecordChange{}, err
	}
	if err := a.publication.appendRecordChangedTx(ctx, tx, publication); err != nil {
		return rollbackRecordChange{}, err
	}
	if err := a.publishDependentChangesTx(ctx, tx, changeSetID, dependents); err != nil {
		return rollbackRecordChange{}, err
	}
	return rollbackRecordChange{
		RecordID:         targetRecordID,
		RowVersion:       nextRowVersion,
		ChangeSetID:      changeSetID,
		ViewSchemaID:     viewSchemaID,
		ChangedFieldKeys: changedFieldKeys,
	}, nil
}

// rollbackRestore is one record's row restore: its target kind and record
// type, which choose the provider, the change set whose retained value it
// applies, and its next row version.
type rollbackRestore struct {
	targetKind    string
	recordType    string
	recordID      uuid.UUID
	incidentID    uuid.UUID
	changeSetID   uuid.UUID
	rowVersion    int64
	retainedValue map[string]any
}

// restoreRollbackSourcesTx restores records, which are distinct, in order:
// every value is validated and its imported actors resolved first, then each
// run of consecutive restores with the same provider is one provider call.
func (a rollbackTransactionalApplier) restoreRollbackSourcesTx(ctx context.Context, tx pgx.Tx, actorUserID uuid.UUID, now time.Time, restores []rollbackRestore) error {
	providers := make([]rollbackcontract.RowSourceProvider, len(restores))
	for index, restore := range restores {
		provider, err := a.targetSemantics.rowProvider(restore.targetKind, restore.recordType)
		if err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		if err := provider.ValidateRollbackValue(restore.retainedValue); err != nil {
			return adaptRowRollbackProviderError(err)
		}
		providers[index] = provider
	}
	values, err := a.runtimeRestoreValuesTx(ctx, tx, restores)
	if err != nil {
		return err
	}
	for start := 0; start < len(restores); {
		end := start + 1
		for end < len(restores) && restores[end].targetKind == restores[start].targetKind && restores[end].recordType == restores[start].recordType {
			end++
		}
		requests := make([]rollbackcontract.RestoreRequest, 0, end-start)
		for index := start; index < end; index++ {
			requests = append(requests, rollbackcontract.RestoreRequest{
				RecordID:       restores[index].recordID,
				ActorUserID:    actorUserID,
				Now:            now.UTC(),
				NextRowVersion: restores[index].rowVersion,
				RetainedValue:  values[index],
			})
		}
		if err := providers[start].RestoreRowsTx(ctx, tx, requests); err != nil {
			return adaptRowRollbackProviderError(err)
		}
		start = end
	}
	return nil
}

// runtimeRestoreValuesTx resolves the imported history actors of every
// retained value, once per incident and change set in first-appearance order,
// and returns the values in restore order.
func (a rollbackTransactionalApplier) runtimeRestoreValuesTx(ctx context.Context, tx pgx.Tx, restores []rollbackRestore) ([]map[string]any, error) {
	type historySource struct{ incidentID, changeSetID uuid.UUID }
	var order []historySource
	members := make(map[historySource][]int)
	for index, restore := range restores {
		key := historySource{incidentID: restore.incidentID, changeSetID: restore.changeSetID}
		if _, seen := members[key]; !seen {
			order = append(order, key)
		}
		members[key] = append(members[key], index)
	}
	values := make([]map[string]any, len(restores))
	for _, key := range order {
		indexes := members[key]
		retained := make([]map[string]any, len(indexes))
		for position, index := range indexes {
			retained[position] = restores[index].retainedValue
		}
		resolved, err := a.runtimeHistoryValuesTx(ctx, tx, key.incidentID, key.changeSetID, retained...)
		if err != nil {
			return nil, err
		}
		for position, index := range indexes {
			values[index] = resolved[position]
		}
	}
	return values, nil
}
