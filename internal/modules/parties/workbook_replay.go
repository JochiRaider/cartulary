package parties

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
)

// maxDeadlockAttempts bounds how often settle runs a Workbook mutation that
// PostgreSQL keeps aborting to break a deadlock.
const maxDeadlockAttempts = 3

// settle answers one Workbook request: it replays the request's receipt, or
// runs attempt in a new transaction. It reruns an attempt that PostgreSQL
// aborted as a deadlock victim. A conflict can be the losing side of a race
// with an identical request whose receipt is now stored; exact replay wins
// before concurrency, so settle then replays that receipt instead.
func (f *MutationFacade) settle(
	ctx context.Context,
	key IdempotencyKey,
	requestHash []byte,
	expectedRecordID, expectedIncidentID uuid.UUID,
	attempt func(context.Context) (MutationResult, error),
) (MutationResult, error) {
	for try := 1; ; try++ {
		if replayed, found, err := f.replay(ctx, key, requestHash, expectedRecordID, expectedIncidentID); err != nil || found {
			return replayed, err
		}
		result, err := attempt(ctx)
		if partysource.IsDeadlock(err) && try < maxDeadlockAttempts {
			continue
		}
		if mayHaveLostReceiptRace(err) {
			if replayed, found, replayErr := f.replay(ctx, key, requestHash, expectedRecordID, expectedIncidentID); replayErr != nil || found {
				return replayed, replayErr
			}
		}
		return result, err
	}
}

// mayHaveLostReceiptRace reports a failure that a concurrent request with the
// same idempotency key can cause: its receipt was stored first, or its change
// moved the row past this request's base version.
func mayHaveLostReceiptRace(err error) bool {
	var sameField *SameFieldConflictError
	var rowVersion *RowVersionConflictError
	return errors.Is(err, ErrClientTxnConflict) || errors.As(err, &sameField) || errors.As(err, &rowVersion)
}

// replay returns the committed result of a request that already has a
// receipt, and false when it has none. The receipt's scope bound the record or
// the incident: a patch receipt must name expectedRecordID, and a create
// receipt's Party must belong to expectedIncidentID.
func (f *MutationFacade) replay(ctx context.Context, key IdempotencyKey, requestHash []byte, expectedRecordID, expectedIncidentID uuid.UUID) (MutationResult, bool, error) {
	stored, found, err := f.receipts.Get(ctx, key)
	if err != nil {
		return MutationResult{}, false, fmt.Errorf("query Party receipt: %w", err)
	}
	if !found {
		return MutationResult{}, false, nil
	}
	committed, err := openReceipt(key.RouteKey, requestHash, stored)
	if err != nil {
		return MutationResult{}, false, err
	}
	if expectedRecordID != uuid.Nil && committed.recordID != expectedRecordID {
		return MutationResult{}, false, ErrInvalidStoredReceipt
	}
	incidentID, err := f.replayIncident(ctx, committed.recordID)
	if err != nil {
		return MutationResult{}, false, err
	}
	if expectedIncidentID != uuid.Nil && incidentID != expectedIncidentID {
		return MutationResult{}, false, ErrInvalidStoredReceipt
	}
	return MutationResult{
		Outcome: MutationReplayed, Row: committed.row, IncidentID: incidentID,
		RecordID: committed.recordID, ChangeSetID: uuidPointer(committed.changeSetID),
		RowVersion: committed.rowVersion, ChangedFieldKeys: []string{},
	}, true, nil
}

// replayIncident resolves a replayed Party's incident from the immutable
// Records envelope, which outlives soft deletion. Replay never reads revision
// storage.
func (f *MutationFacade) replayIncident(ctx context.Context, recordID uuid.UUID) (uuid.UUID, error) {
	envelope, err := f.recordStore.LoadEnvelope(ctx, recordID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("parties: load replayed record identity: %w", err)
	}
	if envelope.RecordType != RecordType || envelope.IncidentID == uuid.Nil {
		return uuid.Nil, ErrInvalidStoredReceipt
	}
	return envelope.IncidentID, nil
}
