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
	AppendRecordChangedTx(context.Context, pgx.Tx, RecordPublicationEffect) error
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
	envelope, err := s.envelopes.LoadEnvelopeTx(ctx, tx, recordID, false)
	if err != nil {
		return RecordPublicationEffect{}, fmt.Errorf("load record publication envelope: %w", err)
	}
	var actorUserID uuid.UUID
	var clientTxnID *string
	var createdAt time.Time
	if err := tx.QueryRow(ctx, `
SELECT actor_user_id, client_txn_id, created_at
  FROM change_sets
 WHERE change_set_id = $1
`, changeSetID).Scan(&actorUserID, &clientTxnID, &createdAt); err != nil {
		return RecordPublicationEffect{}, fmt.Errorf("load record publication identity: %w", err)
	}
	var mutationOrdinal int
	if err := tx.QueryRow(ctx, `
SELECT GREATEST(COALESCE(min(sequence_no), 1) - 1, 0)
  FROM change_set_mutations
 WHERE change_set_id = $1
   AND target_id = $2
`, changeSetID, recordID.String()).Scan(&mutationOrdinal); err != nil {
		return RecordPublicationEffect{}, fmt.Errorf("load record publication ordinal: %w", err)
	}
	clientTxn := ""
	if clientTxnID != nil {
		clientTxn = *clientTxnID
	}
	return RecordPublicationEffect{
		IncidentID: envelope.IncidentID, RecordID: recordID, ChangeSetID: changeSetID,
		ActorUserID: actorUserID, RowVersion: rowVersion, ClientTxnID: clientTxn,
		MutationOrdinal: mutationOrdinal, CreatedAt: createdAt.UTC(), PublicFieldKeys: slices.Clone(publicFieldKeys),
		ViewSchemaID: viewSchemaID, ChangeKind: changeKind,
	}, nil
}
