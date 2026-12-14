package records

import (
	"bytes"
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

var (
	ErrDestructiveOperationRecordLocked = errors.New("records: destructive operation record locked")
)

type DestructiveOperationRecordLockedError struct {
	RecordID uuid.UUID
}

func (e *DestructiveOperationRecordLockedError) Error() string {
	return ErrDestructiveOperationRecordLocked.Error()
}

func (e *DestructiveOperationRecordLockedError) Unwrap() error {
	return ErrDestructiveOperationRecordLocked
}

// LockDestructiveOperationRecordsNowaitTx locks the envelopes of a set of
// records for a destructive operation without waiting. One statement locks
// every available envelope in key order. When some are missing, one probe
// tells locked records from absent ones, and the first missing record in key
// order decides the error, as it would if each record were locked in turn: a
// locked record gives DestructiveOperationRecordLockedError naming it, and an
// absent one gives recordenvelope.ErrEnvelopeNotFound.
func LockDestructiveOperationRecordsNowaitTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	ordered := slices.Clone(recordIDs)
	slices.SortFunc(ordered, func(left, right uuid.UUID) int { return bytes.Compare(left[:], right[:]) })
	ordered = slices.Compact(ordered)
	if len(ordered) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `
SELECT record_id
  FROM records
 WHERE record_id = ANY($1::uuid[])
 ORDER BY record_id
   FOR UPDATE SKIP LOCKED
`, ordered)
	if err != nil {
		return err
	}
	locked, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	if len(locked) == len(ordered) {
		return nil
	}
	held := make(map[uuid.UUID]bool, len(locked))
	for _, recordID := range locked {
		held[recordID] = true
	}
	missing := make([]uuid.UUID, 0, len(ordered)-len(locked))
	for _, recordID := range ordered {
		if !held[recordID] {
			missing = append(missing, recordID)
		}
	}
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM records WHERE record_id = $1)`, missing[0]).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return &DestructiveOperationRecordLockedError{RecordID: missing[0]}
	}
	return recordenvelope.ErrEnvelopeNotFound
}
