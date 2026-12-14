package deleterestore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

const ActiveIncomingPartyReferenceReason = "active_incoming_party_reference"

// Source implements the Party-owned delete/restore semantics behind the root contribution.
type Source struct{}

var _ deleterestorecontract.DeleteRestoreSource = Source{}

func NewSource() Source {
	return Source{}
}

func (s Source) SnapshotTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
	snapshots, err := s.SnapshotsTx(ctx, tx, []uuid.UUID{recordID})
	return deleterestorecontract.SnapshotOf(snapshots, recordID, err)
}

func (Source) SnapshotsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	return deleterestorecontract.CollectSnapshots(tx.Query(ctx, `
SELECT r.record_id, jsonb_build_object('record', to_jsonb(r), 'source', to_jsonb(p))
  FROM records r
  JOIN parties p
    ON p.record_id = r.record_id
 WHERE r.record_id = ANY($1)
`, recordIDs))
}

func (Source) UpdateSourceDeleteStateTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time, bool) error {
	return nil
}

func (Source) ViewSchemaIDsTx(_ context.Context, _ pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return deleterestorecontract.SameViewSchema(recordIDs, policy.ViewSchemaID), nil
}

func (Source) PrepareStateTransitionTx(ctx context.Context, tx pgx.Tx, request deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	if request.Kind == deleterestorecontract.StateTransitionRestore {
		return preparePartyRestoreClaimsTx(ctx, tx, request)
	}
	return deleterestorecontract.StateTransitionPreparation{}, nil
}

func (Source) ValidateStateTransitionTx(ctx context.Context, tx pgx.Tx, request deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	if request.Kind != deleterestorecontract.StateTransitionDelete {
		return deleterestorecontract.StateTransitionPreparation{}, nil
	}
	var exists bool
	if err := tx.QueryRow(ctx, activeIncomingPartyReferenceSQL,
		request.IncidentID, request.RecordID, collectionPartyReferenceFieldKeys(),
	).Scan(&exists); err != nil {
		return deleterestorecontract.StateTransitionPreparation{}, fmt.Errorf("validate party delete references: %w", err)
	}
	if exists {
		return deleterestorecontract.StateTransitionPreparation{Blocked: &deleterestorecontract.StateTransitionBlock{
			ReasonCode: ActiveIncomingPartyReferenceReason,
		}}, nil
	}
	return deleterestorecontract.StateTransitionPreparation{}, nil
}

func preparePartyRestoreClaimsTx(ctx context.Context, tx pgx.Tx, request deleterestorecontract.StateTransitionRequest) (deleterestorecontract.StateTransitionPreparation, error) {
	incidentID, values, err := partysource.LoadPartyValuesForUpdateTx(ctx, tx, request.RecordID)
	if err != nil {
		return deleterestorecontract.StateTransitionPreparation{}, err
	}
	if incidentID != request.IncidentID {
		return deleterestorecontract.StateTransitionPreparation{}, fmt.Errorf("party restore incident does not match source row")
	}
	err = partysource.ValidateActiveKeyClaimsTx(
		ctx,
		tx,
		request.IncidentID,
		[]map[string]policy.Value{values},
		map[uuid.UUID]struct{}{request.RecordID: {}},
	)
	if err == nil {
		return deleterestorecontract.StateTransitionPreparation{}, nil
	}
	var matchConflict *partysource.MatchConflictError
	if !errors.As(err, &matchConflict) {
		return deleterestorecontract.StateTransitionPreparation{}, err
	}
	return deleterestorecontract.StateTransitionPreparation{
		Blocked: &deleterestorecontract.StateTransitionBlock{
			ReasonCode:           matchConflict.ReasonCode,
			ConflictingFieldKeys: matchConflict.ConflictingFieldKeys,
		},
	}, nil
}
