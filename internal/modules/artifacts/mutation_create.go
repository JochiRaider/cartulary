package artifacts

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

func (f *MutationFacade) Create(ctx context.Context, command CreateCommand) (MutationResult, error) {
	return f.create(ctx, command, nil)
}

func (f *MutationFacade) create(ctx context.Context, command CreateCommand, linkedNoteSourceRecordID *uuid.UUID) (MutationResult, error) {
	if !command.Admission.valid() {
		return MutationResult{}, &ValidationError{Field: "payload", ReasonCode: mutationreason.InvalidValue}
	}
	request := command.Admission.requestValue()
	requestHash := command.Admission.requestHash()
	sourceRecordID := request.CoordinationSourceRecordID
	if linkedNoteSourceRecordID != nil {
		sourceRecordID = linkedNoteSourceRecordID
	}
	operationID := OperationCreate
	wantKind := StoredMutationCreate
	if linkedNoteSourceRecordID != nil {
		operationID = OperationLinkedNoteCreate
		wantKind = StoredMutationLinkedNote
	}
	scopeKey := command.IncidentID.String() + ":" + request.ViewSchemaID
	if linkedNoteSourceRecordID != nil {
		scopeKey = linkedNoteSourceRecordID.String()
	}
	idempotencyKey := IdempotencyKey{
		OperationID: operationID,
		ActorUserID: command.ActorUserID,
		ScopeKey:    scopeKey,
		ClientTxnID: request.ClientTxnID,
	}
	replayedStored, replayed, err := f.replayStoredMutation(ctx, idempotencyKey, requestHash, "create", storedMutationExpectation{
		kind: wantKind, viewSchemaID: request.ViewSchemaID, sourceRecordID: sourceRecordID,
	})
	if err != nil {
		return MutationResult{}, err
	}
	if replayed {
		result := MutationResult{
			Row: replayedStored.Row, Outcome: MutationOutcomeReplayed, IncidentID: replayedStored.IncidentID,
			RecordID: replayedStored.RecordID, ChangeSetID: cloneUUIDPointer(replayedStored.ChangeSetID),
			ViewSchemaID: request.ViewSchemaID, ClientTxnID: request.ClientTxnID,
			RowVersion: replayedStored.RowVersion,
		}
		result.ContextualLink = cloneContextualLink(replayedStored.ContextualLink)
		return result, nil
	}
	if err := validateCreateParams(createParams{ViewSchemaID: request.ViewSchemaID, Values: request.Values}); err != nil {
		return MutationResult{}, err
	}

	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin artifact create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	mutation, err := f.executeCreateTx(ctx, tx, command, linkedNoteSourceRecordID)
	if err != nil {
		return MutationResult{}, err
	}
	stored := StoredMutationPayload{
		ViewSchemaID: request.ViewSchemaID, IncidentID: mutation.incidentID, RecordID: mutation.recordID,
		RowVersion: 1, ChangeSetID: uuidPointer(mutation.changeSetID), Row: mutation.row,
		ContextualLink: contextualLinkFacts(sourceRecordID),
	}
	var storedResult StoredMutationResult
	if linkedNoteSourceRecordID == nil {
		storedResult = NewStoredCreateResult(stored)
	} else {
		storedResult = NewStoredLinkedNoteResult(stored)
	}
	if err := f.idempotency.PutTx(ctx, tx, idempotencyKey, requestHash, storedResult); err != nil {
		if request.CoordinationSourcePresent && errors.Is(err, ErrClientTxnConflict) {
			_ = tx.Rollback(ctx)
			stored, found, replayErr := f.replayStoredMutation(ctx, idempotencyKey, requestHash, "create", storedMutationExpectation{kind: wantKind, viewSchemaID: request.ViewSchemaID, sourceRecordID: sourceRecordID})
			if replayErr != nil {
				return MutationResult{}, replayErr
			}
			if found {
				return MutationResult{Row: stored.Row, Outcome: MutationOutcomeReplayed, IncidentID: stored.IncidentID, RecordID: stored.RecordID, ChangeSetID: cloneUUIDPointer(stored.ChangeSetID), ViewSchemaID: stored.ViewSchemaID, ClientTxnID: request.ClientTxnID, RowVersion: stored.RowVersion, ContextualLink: cloneContextualLink(stored.ContextualLink)}, nil
			}
		}
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit artifact create transaction: %w", err)
	}
	return MutationResult{
		Row:              mutation.row,
		Outcome:          MutationOutcomeCreated,
		IncidentID:       mutation.incidentID,
		RecordID:         mutation.recordID,
		ChangeSetID:      uuidPointer(mutation.changeSetID),
		ClientTxnID:      request.ClientTxnID,
		RowVersion:       1,
		ViewSchemaID:     request.ViewSchemaID,
		ChangedFieldKeys: changedFieldKeys(nil, mutation.row),
		ContextualLink:   contextualLinkFacts(sourceRecordID),
	}, nil
}

// artifactCreateTxResult is the durable output of the transaction-supplied
// source kernel. Route idempotency and commit remain coordinator concerns.
type artifactCreateTxResult struct {
	row         map[string]any
	incidentID  uuid.UUID
	recordID    uuid.UUID
	changeSetID uuid.UUID
}

// executeCreateTx performs all authoritative artifact-create effects in the
// supplied transaction. Both ordinary workbook creates and contextual-note
// creates use this sequence; this method never begins or commits a transaction.
func (f *MutationFacade) executeCreateTx(
	ctx context.Context,
	tx pgx.Tx,
	command CreateCommand,
	linkedNoteSourceRecordID *uuid.UUID,
) (artifactCreateTxResult, error) {
	request := command.Admission.requestValue()
	incidentID := command.IncidentID
	var err error
	if linkedNoteSourceRecordID != nil {
		incidentID, err = f.contextIncidentTx(ctx, tx, *linkedNoteSourceRecordID)
		if err != nil {
			return artifactCreateTxResult{}, err
		}
	}
	if err := f.incidentAccess.RequireOpenTx(ctx, tx, incidentID); err != nil {
		return artifactCreateTxResult{}, err
	}
	sourceRecordID := linkedNoteSourceRecordID
	if sourceRecordID == nil && request.CoordinationSourceRecordID != nil {
		sourceRecordID = request.CoordinationSourceRecordID
		if err := f.validateCoordinationSourceTx(ctx, tx, incidentID, *sourceRecordID, request.ViewSchemaID); err != nil {
			return artifactCreateTxResult{}, err
		}
	}
	collections, err := prepareArtifactReferencesTx(
		ctx,
		tx,
		f.memberReferences,
		f.linkStore,
		incidentID,
		request.ViewSchemaID,
		request.Values,
		request.Collections,
	)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	now := command.Now.UTC()
	recordID, err := f.source.createRecordTx(
		ctx,
		tx,
		incidentID,
		command.ActorUserID,
		createParams{ViewSchemaID: request.ViewSchemaID, Values: request.Values},
		now,
	)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	collectionMutations, err := f.applyCollectionsTx(ctx, tx, incidentID, recordID, command.ActorUserID, collections, now)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	var contextLinkMutation *links.Mutation
	if sourceRecordID != nil {
		contextLink, err := f.linkStore.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
			IncidentID:  incidentID,
			SrcRecordID: *sourceRecordID,
			DstRecordID: recordID,
			LinkType:    vocabulary.LinkTypeReferencesArtifact,
			Provenance:  vocabulary.LinkProvenanceManual,
			OwnerUserID: command.ActorUserID,
			Now:         now,
		})
		if err != nil {
			return artifactCreateTxResult{}, err
		}
		if mutation, ok := contextLink.Mutation(); ok {
			contextLinkMutation = &mutation
		}
	}
	row, err := f.source.refreshRowTx(ctx, tx, request.ViewSchemaID, recordID)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	changeSetID, err := f.revisions.AppendChangeSetTx(
		ctx,
		tx,
		revisions.AppendChangeSetParams{
			IncidentID:  incidentID,
			ActorUserID: command.ActorUserID,
			Source:      string(artifactCreateOperation(linkedNoteSourceRecordID)),
			ClientTxnID: &request.ClientTxnID,
			RequestID:   &command.RequestID,
			CreatedAt:   now,
		},
	)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	afterSnapshot, err := f.revisions.CaptureRecordSnapshotTx(ctx, tx, recordID)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	afterVersionID := workbookVersionID(recordID, 1)
	if err := f.revisions.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:    changeSetID,
		SequenceNo:     1,
		TargetKind:     "record",
		RecordID:       recordID,
		OperationKind:  "create",
		AfterVersionID: &afterVersionID,
		AfterSnapshot:  &afterSnapshot,
	}); err != nil {
		return artifactCreateTxResult{}, err
	}
	nextSequence, err := f.appendCollectionMutationsTx(ctx, tx, changeSetID, 2, collectionMutations)
	if err != nil {
		return artifactCreateTxResult{}, err
	}
	if contextLinkMutation != nil {
		if err := f.revisions.AppendNonRowMutationTx(ctx, tx, revisions.AppendNonRowMutationParams{
			ChangeSetID:   changeSetID,
			SequenceNo:    nextSequence,
			TargetKind:    contextLinkMutation.TargetKind(),
			TargetID:      contextLinkMutation.TargetID(),
			OperationKind: contextLinkMutation.OperationKind(),
			BeforeValue:   contextLinkMutation.BeforeValue(),
			AfterValue:    contextLinkMutation.AfterValue(),
		}); err != nil {
			return artifactCreateTxResult{}, err
		}
	}
	changedFields := changedFieldKeys(nil, row)
	fields, err := f.conflictFields.ResolveViewSchema(request.ViewSchemaID)
	if err != nil {
		return artifactCreateTxResult{}, fmt.Errorf("resolve artifact conflict fields: %w", err)
	}
	if err := f.revisions.AppendLiveRevisionTx(
		ctx,
		tx,
		revisions.LiveRevisionInput{
			ChangeSetID:   changeSetID,
			RecordID:      recordID,
			RowVersion:    1,
			AfterSnapshot: &afterSnapshot,
			ConflictFacts: revisions.WritableValueFacts(fields, nil, row),
		},
	); err != nil {
		return artifactCreateTxResult{}, err
	}
	if err := f.appendRecordChangedTx(ctx, tx, incidentID, command.ActorUserID, request.ClientTxnID, changeSetID, recordID, 1, 0, now, request.ViewSchemaID, row, changedFields); err != nil {
		return artifactCreateTxResult{}, err
	}
	return artifactCreateTxResult{
		row:         row,
		incidentID:  incidentID,
		recordID:    recordID,
		changeSetID: changeSetID,
	}, nil
}
