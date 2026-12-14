package revisions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// RecordPublicationEffect is Revisions' source-owned description of the
// public consequence of a destructive history operation. Application
// composition translates it to Collaboration's independently owned input.
type RecordPublicationEffect struct {
	IncidentID      uuid.UUID
	RecordID        uuid.UUID
	ChangeSetID     uuid.UUID
	ActorUserID     uuid.UUID
	RowVersion      int64
	ClientTxnID     string
	MutationOrdinal int
	CreatedAt       time.Time
	PublicFieldKeys []string
	ViewSchemaID    string
	ChangeKind      string
}

type RecordPublicationPort interface {
	// AppendRecordChangesTx publishes the given consequences with one write.
	AppendRecordChangesTx(context.Context, pgx.Tx, []RecordPublicationEffect) error
}

// recordPublicationRequest names one record's public consequence of a
// destructive history operation.
type recordPublicationRequest struct {
	recordID        uuid.UUID
	rowVersion      int64
	viewSchemaID    string
	changeKind      string
	publicFieldKeys []string
}

func (s *commandStore) recordPublicationEffectTx(
	ctx context.Context,
	tx pgx.Tx,
	changeSetID uuid.UUID,
	recordID uuid.UUID,
	rowVersion int64,
	viewSchemaID string,
	changeKind string,
	publicFieldKeys []string,
) (RecordPublicationEffect, error) {
	effects, err := s.recordPublicationEffectsTx(ctx, tx, changeSetID, []recordPublicationRequest{{
		recordID: recordID, rowVersion: rowVersion, viewSchemaID: viewSchemaID, changeKind: changeKind, publicFieldKeys: publicFieldKeys,
	}})
	if err != nil {
		return RecordPublicationEffect{}, err
	}
	return effects[0], nil
}

// recordPublicationEffectsTx describes the public consequences of one change
// set for the given records, in order, with one envelope read, one change-set
// read and one ordinal read.
func (s *commandStore) recordPublicationEffectsTx(
	ctx context.Context,
	tx pgx.Tx,
	changeSetID uuid.UUID,
	requests []recordPublicationRequest,
) ([]RecordPublicationEffect, error) {
	if len(requests) == 0 {
		return nil, nil
	}
	recordIDs := make([]uuid.UUID, len(requests))
	targetIDs := make([]string, len(requests))
	for index, request := range requests {
		recordIDs[index] = request.recordID
		targetIDs[index] = request.recordID.String()
	}
	envelopes, err := s.envelopes.LoadEnvelopesTx(ctx, tx, recordIDs, false)
	if err != nil {
		return nil, fmt.Errorf("load record publication envelope: %w", err)
	}
	for _, recordID := range recordIDs {
		if _, ok := envelopes[recordID]; !ok {
			return nil, fmt.Errorf("load record publication envelope: %w", ErrEnvelopeNotFound)
		}
	}
	var actorUserID uuid.UUID
	var clientTxnID *string
	var createdAt time.Time
	if err := tx.QueryRow(ctx, `
SELECT actor_user_id, client_txn_id, created_at
  FROM change_sets
 WHERE change_set_id = $1
`, changeSetID).Scan(&actorUserID, &clientTxnID, &createdAt); err != nil {
		return nil, fmt.Errorf("load record publication identity: %w", err)
	}
	ordinals, err := recordPublicationOrdinalsTx(ctx, tx, changeSetID, targetIDs)
	if err != nil {
		return nil, err
	}
	clientTxn := ""
	if clientTxnID != nil {
		clientTxn = *clientTxnID
	}
	effects := make([]RecordPublicationEffect, 0, len(requests))
	for index, request := range requests {
		effects = append(effects, RecordPublicationEffect{
			IncidentID: envelopes[request.recordID].IncidentID, RecordID: request.recordID, ChangeSetID: changeSetID,
			ActorUserID: actorUserID, RowVersion: request.rowVersion, ClientTxnID: clientTxn,
			MutationOrdinal: ordinals[targetIDs[index]], CreatedAt: createdAt.UTC(), PublicFieldKeys: slices.Clone(request.publicFieldKeys),
			ViewSchemaID: request.viewSchemaID, ChangeKind: request.changeKind,
		})
	}
	return effects, nil
}

// recordPublicationOrdinalsTx returns, for each target, the number of change
// set mutations before the target's first one, or 0 when it has none.
func recordPublicationOrdinalsTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID, targetIDs []string) (map[string]int, error) {
	rows, err := tx.Query(ctx, `
SELECT target.target_id, GREATEST(COALESCE(min(mutation.sequence_no), 1) - 1, 0)
  FROM unnest($2::text[]) AS target(target_id)
  LEFT JOIN change_set_mutations mutation
    ON mutation.change_set_id = $1
   AND mutation.target_id = target.target_id
 GROUP BY target.target_id
`, changeSetID, targetIDs)
	if err != nil {
		return nil, fmt.Errorf("load record publication ordinal: %w", err)
	}
	defer rows.Close()
	ordinals := make(map[string]int, len(targetIDs))
	for rows.Next() {
		var targetID string
		var ordinal int
		if err := rows.Scan(&targetID, &ordinal); err != nil {
			return nil, fmt.Errorf("load record publication ordinal: %w", err)
		}
		ordinals[targetID] = ordinal
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("load record publication ordinal: %w", err)
	}
	return ordinals, nil
}
