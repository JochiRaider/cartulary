package tasksdecisions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/sourcecatalog"
)

func (f *MutationFacade) Patch(ctx context.Context, command PatchCommand) (MutationResult, error) {
	request, surface := command.Request, command.Request.Surface
	viewSchemaID := surface.ViewSchemaID()
	idempotencyKey := IdempotencyKey{
		RouteKey:    command.RouteKey,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.RecordID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	if existing, err := f.idempotency.Get(ctx, idempotencyKey, command.RequestHash); err == nil {
		if !bytes.Equal(existing.RequestHash, command.RequestHash) {
			return MutationResult{}, ErrClientTxnConflict
		}
		if existing.Result.Kind() != StoredMutationPatch {
			return MutationResult{}, ErrStoredMutationKindMismatch
		}
		stored, ok := existing.Result.RowMutationResult()
		if !ok || stored.ViewSchemaID != viewSchemaID || stored.RecordID != command.RecordID {
			return MutationResult{}, ErrStoredMutationKindMismatch
		}
		return MutationResult{Row: stored.Row, Replayed: true, RecordID: command.RecordID, ChangeSetID: stored.ChangeSetID, ViewSchemaID: viewSchemaID, ClientTxnID: request.ClientTxnID}, nil
	} else if !errors.Is(err, ErrIdempotencyNotFound) {
		return MutationResult{}, fmt.Errorf("query task/decision patch idempotency: %w", err)
	}

	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin task/decision patch transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	meta, err := loadSupersedeRecordMetaForUpdateTx(ctx, tx, f.recordStore, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	if meta.RecordType != surface.recordType() {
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
		fieldDescriptors, err := f.conflictFields.ResolveViewSchema(viewSchemaID)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, err)
		}
		projector, ok := taskDecisionConflictSnapshotProjector(f.catalog, viewSchemaID)
		if !ok {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, conflicttokens.ErrInvalidSnapshotProjector)
		}
		window, err := conflicttokens.BuildCanonicalPatchConflictWindow(command.RecordID, request.BaseRowVersion, meta.RowVersion, windowRows, fieldDescriptors, projector)
		if err != nil {
			return MutationResult{}, adaptRevisionWindowError(command.RecordID, request.BaseRowVersion, meta.RowVersion, err)
		}
		if change, changed, ok := overlappingPatchChange(request.Changes, window.ChangedFields); ok {
			current, err := surface.loadRowTx(ctx, tx, f.projectionRows, command.RecordID)
			if err != nil {
				return MutationResult{}, err
			}
			conflictPayload, err := buildSameFieldConflict(sameFieldConflictParams{
				RouteKey:          command.ConflictRouteKey,
				RecordID:          command.RecordID,
				ViewSchemaID:      viewSchemaID,
				BaseRowVersion:    request.BaseRowVersion,
				CurrentRowVersion: meta.RowVersion,
				RequestHash:       command.RequestHash,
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
			if err := labelConflictTx(ctx, tx, f.projectionRows, meta.IncidentID, &conflictPayload); err != nil {
				return MutationResult{}, err
			}
			return MutationResult{}, &SameFieldConflictError{Conflict: conflictPayload}
		}
		effectiveBeforeVersion = meta.RowVersion
	}
	beforeRow, err := surface.loadRowTx(ctx, tx, f.projectionRows, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	beforeSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, command.RecordID)
	if err != nil {
		return MutationResult{}, err
	}
	collections, err := preparePatchReferencesTx(ctx, tx, f.referenceTargets, f.catalog, f.linkStore, meta.IncidentID, command.RecordID, request)
	if err != nil {
		return MutationResult{}, err
	}
	changed, collectionMutations, err := f.applyPatchTx(ctx, tx, meta.IncidentID, command.RecordID, command.ActorUserID, request, collections, command.Now.UTC())
	if err != nil {
		return MutationResult{}, err
	}
	if !changed {
		return MutationResult{}, &ValidationError{Field: "changes", ReasonCode: mutationreason.NoEffectiveChange}
	}
	rowVersion, err := f.recordStore.AdvanceVersionTx(ctx, tx, command.RecordID, command.ActorUserID, command.Now.UTC())
	if err != nil {
		return MutationResult{}, err
	}
	if err := surface.touchSourceTx(ctx, tx, command.RecordID, command.Now.UTC()); err != nil {
		return MutationResult{}, err
	}
	if err := surface.refreshRowTx(ctx, tx, f.projectionRows, command.RecordID); err != nil {
		return MutationResult{}, err
	}
	afterRow, err := surface.loadRowTx(ctx, tx, f.projectionRows, command.RecordID)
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
		Source:      command.RouteKey,
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &command.RequestID,
		CreatedAt:   command.Now.UTC(),
	})
	if err != nil {
		return MutationResult{}, err
	}
	beforeVersionID := supersedeVersionID(command.RecordID, request.BaseRowVersion)
	if effectiveBeforeVersion != request.BaseRowVersion {
		beforeVersionID = supersedeVersionID(command.RecordID, effectiveBeforeVersion)
	}
	afterVersionID := supersedeVersionID(command.RecordID, rowVersion)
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
	if err := f.appendRecordLinkMutationsTx(ctx, tx, changeSetID, 2, collectionMutations); err != nil {
		return MutationResult{}, err
	}
	changedFields := changedFieldKeys(beforeRow, afterRow)
	fields, err := f.conflictFields.ResolveViewSchema(viewSchemaID)
	if err != nil {
		return MutationResult{}, fmt.Errorf("resolve task/decision conflict fields: %w", err)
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
	if err := f.appendTaskDecisionRecordChangedTx(ctx, tx, meta.IncidentID, command.ActorUserID, request.ClientTxnID, changeSetID, command.RecordID, rowVersion, 0, command.Now, viewSchemaID, afterRow, changedFields); err != nil {
		return MutationResult{}, err
	}
	storedResult := NewStoredPatchResult(StoredRowMutationResult{
		ViewSchemaID: viewSchemaID,
		RecordID:     command.RecordID,
		ChangeSetID:  changeSetID,
		Row:          afterRow,
	})
	if err := f.idempotency.PutTx(ctx, tx, idempotencyKey, command.RequestHash, storedResult); err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit task/decision patch transaction: %w", err)
	}
	return MutationResult{
		Row:              afterRow,
		IncidentID:       meta.IncidentID,
		RecordID:         command.RecordID,
		ChangeSetID:      changeSetID,
		ClientTxnID:      request.ClientTxnID,
		RowVersion:       rowVersion,
		ViewSchemaID:     viewSchemaID,
		ChangedFieldKeys: changedFields,
	}, nil
}

// preparePatchReferencesTx checks a patch's member and direct references and
// prepares its collections for the record, in the field-key order that
// admission gives the changes.
func preparePatchReferencesTx(
	ctx context.Context,
	tx pgx.Tx,
	targets ReferenceTargetCapability,
	catalog *sourcecatalog.Catalog,
	linkStore LinkCapability,
	incidentID uuid.UUID,
	recordID uuid.UUID,
	request PatchRequest,
) (map[string]*links.PreparedReferenceCollection, error) {
	prepared := make(map[string]*links.PreparedReferenceCollection)
	for _, change := range request.Changes {
		if change.Value != nil && change.Value.UUID != nil && isMemberUserReferenceField(catalog, change.FieldKey) {
			if err := validateIncidentMemberUserTx(ctx, tx, incidentID, *change.Value.UUID, change.FieldKey); err != nil {
				return nil, err
			}
		}
		if change.Value != nil && change.Value.UUID != nil {
			if err := validateDirectReferenceTx(ctx, tx, targets, catalog, incidentID, change.FieldKey, *change.Value.UUID); err != nil {
				return nil, err
			}
		}
		if change.Collection != nil {
			collection, err := prepareCollectionTx(ctx, tx, linkStore, request.Surface.ViewSchemaID(), incidentID, recordID, change.FieldKey, *change.Collection)
			if err != nil {
				return nil, err
			}
			prepared[change.FieldKey] = collection
		}
	}
	return prepared, nil
}

func (f *MutationFacade) applyPatchTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, request PatchRequest, collections map[string]*links.PreparedReferenceCollection, now time.Time) (bool, []links.Mutation, error) {
	changed := false
	collectionMutations := make([]links.Mutation, 0)
	surface := request.Surface
	finish, err := surface.beginPatchTx(ctx, tx, f.linkFacts, recordID, request.Changes)
	if err != nil {
		return false, nil, err
	}
	write := sourceWrite{
		catalog: f.catalog, linkStore: f.linkStore,
		incidentID: incidentID, recordID: recordID, actorID: actorID, now: now,
	}
	for _, change := range request.Changes {
		if change.Value != nil {
			if err := validateDirectPatchChange(f.catalog, surface.ViewSchemaID(), change.FieldKey, *change.Value); err != nil {
				return false, nil, err
			}
			applied, mutations, err := surface.applyDirectChangeTx(ctx, tx, write, change.FieldKey, *change.Value)
			if err != nil {
				return false, nil, err
			}
			changed = changed || applied
			collectionMutations = append(collectionMutations, mutations...)
			continue
		}
		if change.Collection != nil {
			applied, mutations, err := applyPreparedCollectionTx(ctx, collections[change.FieldKey], recordID, actorID, now)
			if err != nil {
				return false, nil, err
			}
			changed = changed || applied
			collectionMutations = append(collectionMutations, mutations...)
		}
	}
	completed, err := finish(now)
	if err != nil {
		return false, nil, err
	}
	return changed || completed, collectionMutations, nil
}

func validateDirectPatchChange(catalog *sourcecatalog.Catalog, viewSchemaID string, fieldKey string, value FieldValue) error {
	field, ok := catalog.Field(fieldKey)
	if !ok || field.ViewSchemaID != viewSchemaID || field.Kind != sourcecatalog.FieldKindDirect {
		return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.UnsupportedFieldKey}
	}
	if field.View.ReadKind == "enum" && value.Text != nil && !slices.Contains(field.View.EnumValues, *value.Text) {
		return &ValidationError{Field: fieldKey, ReasonCode: mutationreason.InvalidValue}
	}
	return nil
}
