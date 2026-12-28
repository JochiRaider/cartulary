package evidence

// Evidence create orchestration.
import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

func (f *mutationFacade) Create(ctx context.Context, command CreateCommand) (MutationResult, error) {
	if !command.Admission.valid() || command.ActorUserID == uuid.Nil || command.IncidentID == uuid.Nil {
		return MutationResult{}, &ValidationError{Field: "payload", ReasonCode: mutationreason.InvalidValue}
	}
	request := command.Admission.requestValue()
	requestHash := command.Admission.requestHash()
	idempotencyKey := IdempotencyKey{
		OperationID: OperationCreate,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.IncidentID.String() + ":" + request.ViewSchemaID,
		ClientTxnID: request.ClientTxnID,
	}
	if stored, found, err := f.replayStoredMutation(ctx, idempotencyKey, requestHash, StoredMutationCreate); err != nil {
		return MutationResult{}, err
	} else if found {
		return mutationResultFromStored(stored, request.ClientTxnID), nil
	}
	createParams := createParams{
		Values:                 request.Values,
		InitialBlobWasSupplied: request.InitialObjectBlobID != nil,
	}
	if err := validateCreateParams(createParams); err != nil {
		return MutationResult{}, err
	}

	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin evidence create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := f.incidentAccess.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return MutationResult{}, err
	}
	// The anchor is validated before any write, so a rejected anchor leaves
	// no Evidence, relationship, custody event or blob association.
	var anchor *createAnchor
	if request.AnchorRecordID != nil {
		recordType, err := f.validateAnchorTx(ctx, tx, command.IncidentID, *request.AnchorRecordID)
		if err != nil {
			return MutationResult{}, err
		}
		anchor = &createAnchor{RecordID: *request.AnchorRecordID, RecordType: recordType, attach: f.attachAnchorTx}
	}
	if request.InitialObjectBlobID != nil {
		initialBlob, commitRejection, finalizeErr := f.finalizeInitialBlobTx(
			ctx,
			tx,
			command.IncidentID,
			*request.InitialObjectBlobID,
			command.Now.UTC(),
		)
		if finalizeErr != nil {
			if commitRejection {
				if err := tx.Commit(ctx); err != nil {
					return MutationResult{}, fmt.Errorf("commit rejected evidence blob finalization: %w", err)
				}
			}
			if !commitRejection {
				// A concurrent exact create may have committed while this request
				// waited for the blob lock. Release our transaction before reading
				// its receipt through the existing idempotency capability.
				if err := tx.Rollback(ctx); err != nil {
					return MutationResult{}, fmt.Errorf("rollback rejected evidence create: %w", err)
				}
				return f.reconcileInitialBlobCreate(ctx, idempotencyKey, requestHash, finalizeErr)
			}
			return MutationResult{}, finalizeErr
		}
		createParams.InitialBlob = initialBlob
		createParams.InitialBlobFinalized = true
	}
	if err := validateCreateParams(createParams); err != nil {
		return MutationResult{}, err
	}
	result, err := f.mutations.createTx(ctx, tx, evidenceCreateTxCommand{
		IncidentID:    command.IncidentID,
		ActorUserID:   command.ActorUserID,
		ViewSchemaID:  request.ViewSchemaID,
		ClientTxnID:   request.ClientTxnID,
		RequestID:     command.RequestID,
		Source:        string(OperationCreate),
		MutationOrder: 1,
		Values:        request.Values,
		Now:           command.Now,
		Anchor:        anchor,
	}, createParams)
	if err != nil {
		if request.InitialObjectBlobID != nil && isEvidenceBlobUniqueViolation(err) {
			return MutationResult{}, AttachRejectedError{ReasonCode: AttachReasonBlobNotVisible, Cause: errBlobNotAttachable}
		}
		return MutationResult{}, err
	}
	stored := NewStoredCreateResult(StoredMutationPayload{
		ViewSchemaID: request.ViewSchemaID, IncidentID: command.IncidentID,
		RecordID: result.recordID, RowVersion: 1, ChangeSetID: uuidPointer(result.changeSetID), Row: result.row,
		Anchor: result.anchor,
	})
	if err := f.idempotency.PutTx(ctx, tx, idempotencyKey, requestHash, stored); err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit evidence create transaction: %w", err)
	}
	return MutationResult{
		Row:              cloneStringAnyMap(result.row),
		Outcome:          MutationOutcomeCreated,
		IncidentID:       command.IncidentID,
		RecordID:         result.recordID,
		ChangeSetID:      uuidPointer(result.changeSetID),
		ClientTxnID:      request.ClientTxnID,
		RowVersion:       1,
		ViewSchemaID:     request.ViewSchemaID,
		ChangedFieldKeys: result.changedFieldKeys,
		Anchor:           cloneAnchorReceipt(result.anchor),
	}, nil
}

// Reconcile only association rejection: an identical create may already own
// this blob. Other current eligibility denials must not become cached success.
func (f *mutationFacade) reconcileInitialBlobCreate(
	ctx context.Context,
	key IdempotencyKey,
	requestHash []byte,
	rejection error,
) (MutationResult, error) {
	var rejected AttachRejectedError
	if errors.As(rejection, &rejected) && rejected.ReasonCode == AttachReasonBlobNotVisible {
		if stored, found, err := f.replayStoredMutation(ctx, key, requestHash, StoredMutationCreate); err != nil {
			return MutationResult{}, err
		} else if found {
			return mutationResultFromStored(stored, key.ClientTxnID), nil
		}
	}
	return MutationResult{}, rejection
}

func mutationResultFromStored(stored StoredMutationPayload, clientTxnID string) MutationResult {
	return MutationResult{
		Row: cloneStringAnyMap(stored.Row), Outcome: MutationOutcomeReplayed,
		IncidentID: stored.IncidentID, RecordID: stored.RecordID, ChangeSetID: cloneUUIDPointer(stored.ChangeSetID),
		ClientTxnID: clientTxnID, RowVersion: stored.RowVersion, ViewSchemaID: stored.ViewSchemaID,
		Anchor: cloneAnchorReceipt(stored.Anchor),
	}
}

func uuidPointer(value uuid.UUID) *uuid.UUID {
	result := value
	return &result
}

func cloneUUIDPointer(value *uuid.UUID) *uuid.UUID {
	if value == nil {
		return nil
	}
	return uuidPointer(*value)
}
