package evidence

// Evidence patch and idempotent replay orchestration.
import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

func (f *mutationFacade) Patch(ctx context.Context, command PatchCommand) (MutationResult, error) {
	if !command.Admission.valid() || command.ActorUserID == uuid.Nil || command.RecordID == uuid.Nil {
		return MutationResult{}, &ValidationError{Field: "payload", ReasonCode: mutationreason.InvalidValue}
	}
	request := command.Admission.requestValue()
	requestHash := command.Admission.requestHash()
	operation := command.operation
	if operation == "" {
		operation = OperationPatch
	}
	if operation != OperationPatch && operation != OperationConflictResolve {
		return MutationResult{}, &ValidationError{Field: "payload", ReasonCode: mutationreason.InvalidValue}
	}
	idempotencyKey := IdempotencyKey{
		OperationID: operation,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.RecordID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	if stored, found, err := f.replayStoredMutation(ctx, idempotencyKey, requestHash, StoredMutationPatch); err != nil {
		return MutationResult{}, err
	} else if found {
		if stored.RecordID != command.RecordID {
			return MutationResult{}, ErrStoredMutationKindMismatch
		}
		return mutationResultFromStored(stored, request.ClientTxnID), nil
	}

	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin evidence patch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := f.lockPatchReferenceScopeTx(ctx, tx, command.RecordID, request); err != nil {
		return MutationResult{}, err
	}
	meta, err := f.loadEvidenceRecordMetaForUpdateTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	if meta.RecordType != "evidence" {
		return MutationResult{}, pgx.ErrNoRows
	}
	if err := f.incidentAccess.RequireOpenTx(ctx, tx, meta.IncidentID); err != nil {
		return MutationResult{}, err
	}
	effectiveBeforeVersion := request.BaseRowVersion
	if meta.RowVersion != request.BaseRowVersion {
		if meta.RowVersion < request.BaseRowVersion {
			return MutationResult{}, &RowVersionConflictError{RecordID: command.RecordID, BaseRowVersion: request.BaseRowVersion, CurrentRowVersion: meta.RowVersion}
		}
		windowRows, err := f.revisions.LoadRevisionWindowTx(ctx, tx, command.RecordID, request.BaseRowVersion, meta.RowVersion)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, err)
		}
		fieldDescriptors, err := f.conflictFields.ResolveViewSchema(request.ViewSchemaID)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, err)
		}
		window, err := conflicttokens.BuildCanonicalPatchConflictWindow(command.RecordID, request.BaseRowVersion, meta.RowVersion, windowRows, fieldDescriptors, f.conflictSnapshots)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, err)
		}
		if change, changed, ok := overlappingEvidencePatchChange(request.Changes, window.ChangedFields); ok {
			current, err := f.projectionRows.LoadEvidenceTx(ctx, tx, command.RecordID)
			if err != nil {
				return MutationResult{}, err
			}
			conflictPayload, err := buildEvidenceSameFieldConflict(evidenceSameFieldConflictParams{
				RouteKey:          string(OperationConflictResolve),
				RecordID:          command.RecordID,
				ViewSchemaID:      request.ViewSchemaID,
				BaseRowVersion:    request.BaseRowVersion,
				CurrentRowVersion: meta.RowVersion,
				RequestHash:       requestHash,
				Window:            window,
				Change:            change,
				Changed:           changed,
				CurrentRow:        current,
				FieldDescriptors:  fieldDescriptors,
				Codec:             f.conflictTokens,
			})
			if err != nil {
				return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, err)
			}
			return MutationResult{}, &SameFieldConflictError{Conflict: conflictPayload}
		}
		effectiveBeforeVersion = meta.RowVersion
	}
	beforeRow, err := f.projectionRows.LoadEvidenceTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	beforeSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	if err := validateEvidencePatchReferencesTx(ctx, tx, meta.IncidentID, request); err != nil {
		return MutationResult{}, err
	}
	if err := f.validateLifecyclePatchTx(ctx, tx, command.RecordID, request); err != nil {
		return MutationResult{}, err
	}
	changed, err := f.applyPatchTx(ctx, tx, command.RecordID, request, command.Now.UTC())
	if err != nil {
		return MutationResult{}, err
	}
	if !changed {
		return MutationResult{}, &ValidationError{Field: "changes", ReasonCode: mutationreason.NoEffectiveChange}
	}
	rowVersion, err := f.recordEnvelopes.AdvanceVersionTx(ctx, tx, command.RecordID, command.ActorUserID, command.Now.UTC())
	if err != nil {
		return MutationResult{}, err
	}
	if err := f.sourceMutations.touchRowTx(ctx, tx, command.RecordID, command.Now.UTC()); err != nil {
		return MutationResult{}, err
	}
	if err := f.projectionRows.RefreshEvidenceTx(ctx, tx, command.RecordID); err != nil {
		return MutationResult{}, err
	}
	afterRow, err := f.projectionRows.LoadEvidenceTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	afterSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	changeSetID, err := f.revisions.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID:  meta.IncidentID,
		ActorUserID: command.ActorUserID,
		Source:      string(operation),
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &command.RequestID,
		CreatedAt:   command.Now.UTC(),
	})
	if err != nil {
		return MutationResult{}, err
	}
	beforeVersionID := workbookVersionID(command.RecordID, request.BaseRowVersion)
	if effectiveBeforeVersion != request.BaseRowVersion {
		beforeVersionID = workbookVersionID(command.RecordID, effectiveBeforeVersion)
	}
	afterVersionID := workbookVersionID(command.RecordID, rowVersion)
	if err := f.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:     changeSetID,
		SequenceNo:      1,
		TargetKind:      "record",
		RecordID:        command.RecordID,
		OperationKind:   "patch",
		BeforeVersionID: &beforeVersionID,
		AfterVersionID:  &afterVersionID,
		BeforeSnapshot:  &beforeSnapshot,
		AfterSnapshot:   &afterSnapshot,
	}); err != nil {
		return MutationResult{}, err
	}
	patchChangedFieldKeys := changedFieldKeys(beforeRow, afterRow)
	fields, err := f.conflictFields.ResolveViewSchema(ViewSchemaID)
	if err != nil {
		return MutationResult{}, fmt.Errorf("resolve evidence conflict fields: %w", err)
	}
	if err := f.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:    changeSetID,
		RecordID:       command.RecordID,
		RowVersion:     rowVersion,
		BeforeSnapshot: &beforeSnapshot,
		AfterSnapshot:  &afterSnapshot,
		ConflictFacts:  revisions.WritableValueFacts(fields, beforeRow, afterRow),
	}); err != nil {
		return MutationResult{}, err
	}
	var affectedChanges []attachRecordChange
	switch {
	case slices.Contains(patchChangedFieldKeys, "evidence.lifecycle_state"):
		affectedChanges, err = refreshEvidenceSupportProjectionsTx(ctx, tx, f.supportEffects, meta.IncidentID, command.RecordID)
	case slices.Contains(patchChangedFieldKeys, "evidence.title"):
		// REQ-01-333a: Timeline stores attached Evidence labels, so its rows
		// refresh; Host and Identity projections store no Evidence label.
		affectedChanges, err = refreshEvidenceSupportProjectionsTx(ctx, tx, f.supportEffects, meta.IncidentID, command.RecordID, "timeline_event")
	}
	if err != nil {
		return MutationResult{}, err
	}
	if err := appendEvidenceRecordChangeIntentsTx(
		ctx,
		tx,
		f.collaboration,
		meta.IncidentID,
		command.ActorUserID,
		request.ClientTxnID,
		changeSetID,
		attachRecordChange{
			RecordID:         command.RecordID,
			RowVersion:       rowVersion,
			ViewSchemaID:     request.ViewSchemaID,
			ChangedFieldKeys: patchChangedFieldKeys,
		},
		afterRow,
		affectedChanges,
		command.Now.UTC(),
	); err != nil {
		return MutationResult{}, err
	}
	stored := NewStoredPatchResult(StoredMutationPayload{
		ViewSchemaID: request.ViewSchemaID, IncidentID: meta.IncidentID,
		RecordID: command.RecordID, RowVersion: rowVersion, ChangeSetID: uuidPointer(changeSetID), Row: afterRow,
	})
	if err := f.idempotency.PutTx(ctx, tx, idempotencyKey, requestHash, stored); err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit evidence patch transaction: %w", err)
	}
	return MutationResult{
		Row:              cloneStringAnyMap(afterRow),
		Outcome:          MutationOutcomeUpdated,
		IncidentID:       meta.IncidentID,
		RecordID:         command.RecordID,
		ChangeSetID:      uuidPointer(changeSetID),
		ClientTxnID:      request.ClientTxnID,
		RowVersion:       rowVersion,
		ViewSchemaID:     request.ViewSchemaID,
		ChangedFieldKeys: patchChangedFieldKeys,
	}, nil
}
