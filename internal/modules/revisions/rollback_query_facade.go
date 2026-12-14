package revisions

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type rollbackQueryRepository struct {
	store *commandStore
}

func (r rollbackQueryRepository) loadRollbackRecordEnvelopesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]rollbackRecordEnvelope, error) {
	recordIDs = canonicalRecordIDs(recordIDs)
	envelopes, err := r.store.loadEnvelopeMapTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, err
	}
	for _, recordID := range recordIDs {
		if _, err := envelopeIn(envelopes, recordID); err != nil {
			return nil, err
		}
	}
	return envelopes, nil
}

func (r rollbackQueryRepository) loadRollbackRecordEnvelopeTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, forUpdate bool) (rollbackRecordEnvelope, error) {
	record, err := r.store.envelopes.LoadEnvelopeTx(ctx, tx, recordID, forUpdate)
	if err != nil {
		return rollbackRecordEnvelope{}, adaptEnvelopeError(err)
	}
	return record, nil
}
