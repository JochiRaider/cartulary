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
	envelopes := make(map[uuid.UUID]rollbackRecordEnvelope, len(recordIDs))
	for _, recordID := range canonicalRecordIDs(recordIDs) {
		envelope, err := r.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, false)
		if err != nil {
			return nil, err
		}
		envelopes[recordID] = envelope
	}
	return envelopes, nil
}

// loadRollbackProtectedSetTx resolves the records to lock before the target is
// evaluated. A missing target or a rollback precondition is reported only after
// the destructive-operation locks (REQ-01-104), so until then the addressed
// record alone is protected. Every other failure is a server failure.
func (r rollbackQueryRepository) loadRollbackProtectedSetTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget) (rollbackProtectedSet, error) {
	affected, err := r.protectedRecordsTx(ctx, tx, record, target)
	if err == nil {
		return rollbackProtectedSet{Affected: affected}, nil
	}
	if !deferableRollbackProviderError(err) {
		return rollbackProtectedSet{}, err
	}
	return rollbackProtectedSet{Affected: []uuid.UUID{record.RecordID}, DeferredErr: err}, nil
}

func (r rollbackQueryRepository) protectedRecordsTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget) ([]uuid.UUID, error) {
	switch target.Kind {
	case "history_entry":
		mutation, err := loadHistoryEntryRollbackTargetTx(ctx, tx, record, target.HistoryEntryRef)
		if err != nil {
			return nil, err
		}
		return r.affectedRecordsForRollbackTargetTx(ctx, tx, record.IncidentID, mutation, record.RecordID)
	case "change_set":
		plan, err := r.loadChangeSetRollbackPlanTx(ctx, tx, record, target.ChangeSetID)
		if err != nil {
			return nil, err
		}
		return plan.Affected, nil
	case "row_restore":
		return []uuid.UUID{record.RecordID}, nil
	default:
		return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
}

func (r rollbackQueryRepository) loadRollbackRecordEnvelopeTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, forUpdate bool) (rollbackRecordEnvelope, error) {
	record, err := r.store.envelopes.LoadEnvelopeTx(ctx, tx, recordID, forUpdate)
	if err != nil {
		return rollbackRecordEnvelope{}, adaptEnvelopeError(err)
	}
	return record, nil
}
