package tasksdecisions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/sourcecatalog"
)

func (f *MutationFacade) Create(ctx context.Context, command CreateCommand) (MutationResult, error) {
	request, surface := command.Request, command.Request.Surface
	viewSchemaID := surface.ViewSchemaID()
	idempotencyKey := IdempotencyKey{
		RouteKey:    command.RouteKey,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.IncidentID.String() + ":" + viewSchemaID,
		ClientTxnID: request.ClientTxnID,
	}
	if existing, err := f.idempotency.Get(ctx, idempotencyKey, command.RequestHash); err == nil {
		if !bytes.Equal(existing.RequestHash, command.RequestHash) {
			return MutationResult{}, ErrClientTxnConflict
		}
		if existing.Result.Kind() != StoredMutationCreate {
			return MutationResult{}, ErrStoredMutationKindMismatch
		}
		stored, ok := existing.Result.RowMutationResult()
		if !ok || stored.ViewSchemaID != viewSchemaID {
			return MutationResult{}, ErrStoredMutationKindMismatch
		}
		return MutationResult{Row: stored.Row, Replayed: true, IncidentID: command.IncidentID, RecordID: stored.RecordID, ChangeSetID: stored.ChangeSetID, ViewSchemaID: viewSchemaID, ClientTxnID: request.ClientTxnID}, nil
	} else if !errors.Is(err, ErrIdempotencyNotFound) {
		return MutationResult{}, fmt.Errorf("query task/decision create idempotency: %w", err)
	}
	if err := surface.validateCreate(request.Values); err != nil {
		return MutationResult{}, err
	}

	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin task/decision create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := f.incidentAccess.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return MutationResult{}, err
	}
	collections, err := prepareCreateReferencesTx(ctx, tx, f.referenceTargets, f.catalog, f.linkStore, command.IncidentID, request)
	if err != nil {
		return MutationResult{}, err
	}
	now := command.Now.UTC()
	recordID, err := f.recordStore.InsertTx(ctx, tx, records.InsertParams{
		IncidentID:      command.IncidentID,
		RecordType:      surface.recordType(),
		CreatedByUserID: command.ActorUserID,
		CreatedAt:       now,
		UpdatedByUserID: command.ActorUserID,
		UpdatedAt:       now,
		RowVersion:      1,
	})
	if err != nil {
		return MutationResult{}, err
	}
	directLinkMutations, err := surface.insertSourceTx(ctx, tx, sourceWrite{
		catalog: f.catalog, linkStore: f.linkStore,
		incidentID: command.IncidentID, recordID: recordID, actorID: command.ActorUserID, now: now,
	}, request.Values)
	if err != nil {
		return MutationResult{}, err
	}
	collectionMutations, err := applyPreparedCollectionsTx(ctx, collections, recordID, command.ActorUserID, now)
	if err != nil {
		return MutationResult{}, err
	}
	collectionMutations = append(directLinkMutations, collectionMutations...)
	afterSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, recordID)
	if err != nil {
		return MutationResult{}, err
	}
	if err := surface.refreshRowTx(ctx, tx, f.projectionRows, recordID); err != nil {
		return MutationResult{}, err
	}
	row, err := surface.loadRowTx(ctx, tx, f.projectionRows, recordID)
	if err != nil {
		return MutationResult{}, err
	}
	changeSetID, err := f.revisions.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID:  command.IncidentID,
		ActorUserID: command.ActorUserID,
		Source:      command.RouteKey,
		ClientTxnID: &request.ClientTxnID,
		RequestID:   &command.RequestID,
		CreatedAt:   now,
	})
	if err != nil {
		return MutationResult{}, err
	}
	afterVersionID := supersedeVersionID(recordID, 1)
	if err := f.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:    changeSetID,
		SequenceNo:     1,
		TargetKind:     "record",
		RecordID:       recordID,
		OperationKind:  "create",
		AfterVersionID: &afterVersionID,
		AfterSnapshot:  &afterSnapshot,
	}); err != nil {
		return MutationResult{}, err
	}
	if err := f.appendRecordLinkMutationsTx(ctx, tx, changeSetID, 2, collectionMutations); err != nil {
		return MutationResult{}, err
	}
	changedFields := changedFieldKeys(nil, row)
	fields, err := f.conflictFields.ResolveViewSchema(viewSchemaID)
	if err != nil {
		return MutationResult{}, fmt.Errorf("resolve task/decision conflict fields: %w", err)
	}
	if err := f.revisions.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:   changeSetID,
		RecordID:      recordID,
		RowVersion:    1,
		AfterSnapshot: &afterSnapshot,
		ConflictFacts: revisions.WritableValueFacts(fields, nil, row),
	}); err != nil {
		return MutationResult{}, err
	}
	if err := f.appendTaskDecisionRecordChangedTx(ctx, tx, command.IncidentID, command.ActorUserID, request.ClientTxnID, changeSetID, recordID, 1, 0, command.Now, viewSchemaID, row, changedFields); err != nil {
		return MutationResult{}, err
	}
	storedResult := NewStoredCreateResult(StoredRowMutationResult{
		ViewSchemaID: viewSchemaID,
		RecordID:     recordID,
		ChangeSetID:  changeSetID,
		Row:          row,
	})
	if err := f.idempotency.PutTx(ctx, tx, idempotencyKey, command.RequestHash, storedResult); err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit task/decision create transaction: %w", err)
	}
	return MutationResult{
		Row:              row,
		Created:          true,
		IncidentID:       command.IncidentID,
		RecordID:         recordID,
		ChangeSetID:      changeSetID,
		ClientTxnID:      request.ClientTxnID,
		RowVersion:       1,
		ViewSchemaID:     viewSchemaID,
		ChangedFieldKeys: changedFields,
	}, nil
}

// prepareCreateReferencesTx checks a create's member and direct references and
// prepares its collections, one field at a time in field-key order, as a
// patch does. The collections name no source, because the record does not
// exist yet.
func prepareCreateReferencesTx(
	ctx context.Context,
	tx pgx.Tx,
	targets ReferenceTargetCapability,
	catalog *sourcecatalog.Catalog,
	linkStore LinkCapability,
	incidentID uuid.UUID,
	request CreateRequest,
) (map[string]*links.PreparedReferenceCollection, error) {
	fieldKeys := make([]string, 0, len(request.Values)+len(request.Collections))
	for fieldKey := range request.Values {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	for fieldKey := range request.Collections {
		fieldKeys = append(fieldKeys, fieldKey)
	}
	slices.Sort(fieldKeys)
	prepared := make(map[string]*links.PreparedReferenceCollection, len(request.Collections))
	for _, fieldKey := range slices.Compact(fieldKeys) {
		if value, ok := request.Values[fieldKey]; ok && value.UUID != nil {
			if isMemberUserReferenceField(catalog, fieldKey) {
				if err := validateIncidentMemberUserTx(ctx, tx, incidentID, *value.UUID, fieldKey); err != nil {
					return nil, err
				}
			}
			if err := validateDirectReferenceTx(ctx, tx, targets, catalog, incidentID, fieldKey, *value.UUID); err != nil {
				return nil, err
			}
		}
		if payload, ok := request.Collections[fieldKey]; ok {
			collection, err := prepareCollectionTx(ctx, tx, linkStore, request.Surface.ViewSchemaID(), incidentID, uuid.Nil, fieldKey, payload)
			if err != nil {
				return nil, err
			}
			prepared[fieldKey] = collection
		}
	}
	return prepared, nil
}
