package parties

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// Patch applies an admitted patch to a Party. A patch based on an older row
// version applies when no field it changes has changed since, and otherwise
// fails with SameFieldConflictError. A target that is not a Party returns
// ErrPartyNotFound, and a patch with no effective change returns a
// ValidationError.
func (f *MutationFacade) Patch(ctx context.Context, command PatchCommand) (MutationResult, error) {
	request := command.Admission
	if !request.admitted {
		return MutationResult{}, errNotAdmitted
	}
	routeKey := request.operationID
	idempotencyKey := IdempotencyKey{
		RouteKey:    routeKey,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.RecordID.String(),
		ClientTxnID: request.clientTxnID,
	}
	return f.settle(ctx, idempotencyKey, request.requestHash[:], command.RecordID, uuid.Nil, func(ctx context.Context) (MutationResult, error) {
		return f.patchTx(ctx, command, idempotencyKey)
	})
}

// patchTx runs one patch attempt in its own transaction.
func (f *MutationFacade) patchTx(ctx context.Context, command PatchCommand, idempotencyKey IdempotencyKey) (MutationResult, error) {
	request := command.Admission
	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin party patch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Records classifies the target under FOR UPDATE (REQ-01-705: missing,
	// then deleted); type, incident lifecycle and version follow in order.
	meta, err := f.recordStore.ClassifyTargetTx(ctx, tx, command.RecordID, records.TargetLockUpdate)
	if err != nil {
		return MutationResult{}, fmt.Errorf("classify party patch target: %w", err)
	}
	if meta.RecordType != RecordType {
		return MutationResult{}, ErrPartyNotFound
	}
	if err := f.incidentAccess.RequireOpenTx(ctx, tx, meta.IncidentID); err != nil {
		return MutationResult{}, fmt.Errorf("admit party patch incident: %w", err)
	}
	effectiveBeforeVersion := request.baseRowVersion
	if meta.RowVersion != request.baseRowVersion {
		if meta.RowVersion < request.baseRowVersion {
			return MutationResult{}, &RowVersionConflictError{RecordID: command.RecordID, BaseRowVersion: request.baseRowVersion, CurrentRowVersion: meta.RowVersion}
		}
		windowRows, err := f.revisionWindow.LoadRevisionWindowTx(ctx, tx, command.RecordID, request.baseRowVersion, meta.RowVersion)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
		}
		fieldDescriptors, err := f.conflictFields.ResolveViewSchema(ViewSchemaID)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
		}
		window, err := conflicttokens.BuildCanonicalPatchConflictWindow(command.RecordID, request.baseRowVersion, meta.RowVersion, windowRows, fieldDescriptors, f.conflictSnapshots)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
		}
		if change, changed, ok := overlappingPartyPatchChange(request.changes, window.ChangedFields); ok {
			current, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
			if err != nil {
				return MutationResult{}, fmt.Errorf("load party row for conflict: %w", err)
			}
			conflictPayload, err := buildPartySameFieldConflict(partySameFieldConflictParams{
				RouteKey:          workbookConflictResolveOperation,
				RecordID:          command.RecordID,
				ViewSchemaID:      ViewSchemaID,
				BaseRowVersion:    request.baseRowVersion,
				CurrentRowVersion: meta.RowVersion,
				RequestHash:       request.requestHash[:],
				Window:            window,
				Change:            change,
				Changed:           changed,
				CurrentRow:        current,
				Codec:             f.conflictTokens,
			})
			if err != nil {
				return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.baseRowVersion, meta.RowVersion, err)
			}
			return MutationResult{}, &SameFieldConflictError{Conflict: conflictPayload}
		}
		effectiveBeforeVersion = meta.RowVersion
	}
	beforeRow, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, fmt.Errorf("load party row before patch: %w", err)
	}
	beforeSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, fmt.Errorf("capture party snapshot before patch: %w", err)
	}
	changedFields, err := partysource.ApplyPatchTx(
		ctx,
		tx,
		meta.IncidentID,
		command.RecordID,
		sourcePatchChanges(request.changes),
	)
	if err != nil {
		return MutationResult{}, err
	}
	if len(changedFields) == 0 {
		return MutationResult{}, &ValidationError{Field: "changes", ReasonCode: mutationreason.NoEffectiveChange}
	}
	rowVersion, err := f.recordStore.AdvanceVersionTx(ctx, tx, command.RecordID, command.ActorUserID, command.Now.UTC())
	if err != nil {
		return MutationResult{}, fmt.Errorf("advance party row version: %w", err)
	}
	if err := f.projectionRows.RefreshPartyTx(ctx, tx, command.RecordID); err != nil {
		return MutationResult{}, fmt.Errorf("refresh party row after patch: %w", err)
	}
	afterRow, err := f.projectionRows.LoadPartyTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, fmt.Errorf("load party row after patch: %w", err)
	}
	result, err := f.recordWorkbookMutationTx(ctx, tx, workbookRequest{
		key:         idempotencyKey,
		requestHash: request.requestHash[:],
		requestID:   command.RequestID,
	}, partyMutation{
		operation:   partyOperationPatch,
		incidentID:  meta.IncidentID,
		actorUserID: command.ActorUserID,
		clientTxnID: request.clientTxnID,
		recordID:    command.RecordID,
		before: &partyMutationBefore{
			version:  effectiveBeforeVersion,
			snapshot: beforeSnapshot,
			row:      beforeRow,
		},
		changedFields: changedFields,
		afterVersion:  rowVersion,
		afterRow:      afterRow,
		createdAt:     command.Now.UTC(),
	})
	if err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit party patch transaction: %w", err)
	}
	return result, nil
}

func sourcePatchChanges(changes []patchChange) []partysource.PatchChange {
	result := make([]partysource.PatchChange, 0, len(changes))
	for _, change := range changes {
		result = append(result, partysource.PatchChange{FieldKey: change.fieldKey, Value: change.value})
	}
	return result
}

// adaptRevisionWindowError classifies only the typed unavailable-window
// condition, which fails closed as row_version_conflict. Every other failure,
// including a database, field-catalog or conflict-token error, stays
// unclassified and surfaces as internal_error (REQ-01-706).
func adaptRevisionWindowError(recordID uuid.UUID, baseRowVersion int64, currentRowVersion int64, err error) error {
	if err == nil {
		return nil
	}
	var windowErr *conflicttokens.RevisionWindowError
	if errors.As(err, &windowErr) {
		return &RowVersionConflictError{RecordID: windowErr.RecordID, BaseRowVersion: windowErr.BaseRowVersion, CurrentRowVersion: windowErr.CurrentRowVersion}
	}
	return fmt.Errorf("record %s revision window %d..%d: %w", recordID, baseRowVersion, currentRowVersion, err)
}

func overlappingPartyPatchChange(changes []patchChange, changedFields map[string]conflicttokens.PatchChangedField) (patchChange, conflicttokens.PatchChangedField, bool) {
	for _, change := range changes {
		changed, ok := changedFields[change.fieldKey]
		if ok {
			return change, changed, true
		}
	}
	return patchChange{}, conflicttokens.PatchChangedField{}, false
}
