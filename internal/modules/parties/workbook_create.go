package parties

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

// Create creates a Party in an open incident, or reuses the active Party its
// claims match.
func (f *MutationFacade) Create(ctx context.Context, command CreateCommand) (MutationResult, error) {
	request := command.Admission
	if !request.admitted {
		return MutationResult{}, errNotAdmitted
	}
	idempotencyKey := IdempotencyKey{
		RouteKey:    workbookCreateOperation,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.IncidentID.String() + ":" + ViewSchemaID,
		ClientTxnID: request.clientTxnID,
	}
	return f.settle(ctx, idempotencyKey, request.requestHash[:], uuid.Nil, command.IncidentID, func(ctx context.Context) (MutationResult, error) {
		return f.createTx(ctx, command, idempotencyKey)
	})
}

// createTx runs one create attempt in its own transaction.
func (f *MutationFacade) createTx(ctx context.Context, command CreateCommand, idempotencyKey IdempotencyKey) (MutationResult, error) {
	request := command.Admission
	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{})
	if err != nil {
		return MutationResult{}, fmt.Errorf("begin party create transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := f.incidentAccess.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return MutationResult{}, fmt.Errorf("admit party create incident: %w", err)
	}
	now := command.Now.UTC()
	created, err := createOrReusePartyTx(
		ctx,
		tx,
		f.recordStore,
		f.projectionRows,
		command.IncidentID,
		command.ActorUserID,
		request.values,
		now,
	)
	if err != nil {
		return MutationResult{}, err
	}
	result, err := f.recordWorkbookMutationTx(ctx, tx, workbookRequest{
		key:         idempotencyKey,
		requestHash: request.requestHash[:],
		requestID:   command.RequestID,
	}, partyMutation{
		operation:    created.operation,
		incidentID:   command.IncidentID,
		actorUserID:  command.ActorUserID,
		clientTxnID:  request.clientTxnID,
		recordID:     created.recordID,
		afterVersion: created.rowVersion,
		afterRow:     created.row,
		createdAt:    now,
	})
	if err != nil {
		return MutationResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MutationResult{}, fmt.Errorf("commit party create transaction: %w", err)
	}
	return result, nil
}
