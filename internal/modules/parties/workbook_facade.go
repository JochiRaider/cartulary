package parties

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// MutationFacade runs Workbook Party mutations. Each call writes and records
// one mutation in its own transaction, or replays the committed receipt of a
// repeated client transaction.
type MutationFacade struct {
	pool              dbport.DB
	receipts          ReceiptStore
	incidentAccess    IncidentStateCapability
	recordStore       RecordEnvelopeCapability
	projectionRows    partyprojection.Rows
	revisions         RevisionCapability
	revisionWindow    RevisionWindowCapability
	conflictTokens    conflicttokens.ConflictTokenCodec
	conflictFields    conflicttokens.FieldResolver
	conflictSnapshots conflicttokens.RevisionSnapshotProjector
	keepSavedReceipts conflicttokens.IdempotencyPort
	recorder          mutationRecorder
}

// NewMutationContribution builds the facade. It fails when pool or any
// dependency is missing.
func NewMutationContribution(
	pool dbport.DB,
	conflictTokens conflicttokens.ConflictTokenCodec,
	dependencies MutationDependencies,
) (*MutationFacade, error) {
	if nilDependency(pool) {
		return nil, fmt.Errorf("parties mutation composition: Postgres is required")
	}
	if err := dependencies.validate(); err != nil {
		return nil, err
	}
	if err := checkConflictClasses(viewConflictClass); err != nil {
		return nil, fmt.Errorf("parties mutation composition: %w", err)
	}
	conflictSnapshots, err := newPartyConflictSnapshotProjector()
	if err != nil {
		return nil, fmt.Errorf("parties mutation composition: construct conflict snapshot projector: %w", err)
	}
	return &MutationFacade{
		pool:              pool,
		receipts:          dependencies.Receipts,
		incidentAccess:    dependencies.IncidentState,
		recordStore:       dependencies.RecordEnvelopes,
		projectionRows:    dependencies.Projections,
		revisions:         dependencies.Revisions,
		revisionWindow:    dependencies.RevisionWindow,
		conflictTokens:    conflictTokens,
		conflictFields:    dependencies.ConflictFields,
		conflictSnapshots: conflictSnapshots,
		keepSavedReceipts: dependencies.KeepSavedReceipts,
		recorder:          mutationRecorder{revisions: dependencies.Revisions, publications: dependencies.Collaboration, conflictFields: dependencies.ConflictFields},
	}, nil
}

// workbookRequest identifies the Workbook request a mutation answers. The
// route key in key is also the change-set source.
type workbookRequest struct {
	key         IdempotencyKey
	requestHash []byte
	requestID   string
}

// recordWorkbookMutationTx records one Workbook mutation. It opens the
// request's change set, whose only member is the mutation, records the
// mutation through the shared recorder, and stores the request's receipt.
func (f *MutationFacade) recordWorkbookMutationTx(ctx context.Context, tx pgx.Tx, request workbookRequest, mutation partyMutation) (MutationResult, error) {
	changeSetID, err := f.revisions.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID:  mutation.incidentID,
		ActorUserID: mutation.actorUserID,
		Source:      request.key.RouteKey,
		ClientTxnID: &mutation.clientTxnID,
		RequestID:   &request.requestID,
		CreatedAt:   mutation.createdAt,
	})
	if err != nil {
		return MutationResult{}, fmt.Errorf("open party change set: %w", err)
	}
	mutation.changeSetID = changeSetID
	mutation.sequenceNo = 1
	changedFields, err := f.recorder.recordTx(ctx, tx, mutation)
	if err != nil {
		return MutationResult{}, err
	}
	outcome := mutation.operation.outcome()
	stored, err := encodeReceipt(request.key.RouteKey, request.requestHash, outcome, changeSetID, mutation.afterRow)
	if err != nil {
		return MutationResult{}, err
	}
	if err := f.receipts.PutTx(ctx, tx, request.key, stored); err != nil {
		return MutationResult{}, fmt.Errorf("store party receipt: %w", err)
	}
	return MutationResult{
		Outcome:          outcome,
		Row:              mutation.afterRow,
		IncidentID:       mutation.incidentID,
		RecordID:         mutation.recordID,
		ChangeSetID:      uuidPointer(changeSetID),
		RowVersion:       mutation.afterVersion,
		ChangedFieldKeys: changedFields,
	}, nil
}

func uuidPointer(value uuid.UUID) *uuid.UUID { return &value }
