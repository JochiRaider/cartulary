package source

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// lockActiveKeyTuplesTx takes each distinct tuple's transaction advisory lock
// in tuple order with one statement.
func lockActiveKeyTuplesTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, tuples []activeKeyTuple) error {
	tuples = uniqueActiveKeyTuples(tuples)
	if len(tuples) == 0 {
		return nil
	}
	lockIdentities := make([]string, 0, len(tuples))
	for _, tuple := range tuples {
		lockIdentities = append(lockIdentities, incidentID.String()+"\x1f"+tuple.keyKind+"\x1f"+tuple.normalizedValue)
	}
	if _, err := tx.Exec(ctx, `
SELECT pg_advisory_xact_lock(hashtextextended(tuple_lock.lock_identity, 0))
  FROM unnest($1::text[]) WITH ORDINALITY AS tuple_lock(lock_identity, lock_order)
 ORDER BY tuple_lock.lock_order`, lockIdentities); err != nil {
		return fmt.Errorf("lock Party active-key tuple: %w", err)
	}
	return nil
}

func uniqueActiveKeyTuples(tuples []activeKeyTuple) []activeKeyTuple {
	tuples = append([]activeKeyTuple(nil), tuples...)
	slices.SortFunc(tuples, compareActiveKeyTuples)
	return slices.CompactFunc(tuples, func(left, right activeKeyTuple) bool {
		return left.keyKind == right.keyKind && left.normalizedValue == right.normalizedValue
	})
}

func compareActiveKeyTuples(left, right activeKeyTuple) int {
	if compared := strings.Compare(left.keyKind, right.keyKind); compared != 0 {
		return compared
	}
	return strings.Compare(left.normalizedValue, right.normalizedValue)
}

// CompareRecordIDs is the one Party row lock order. Every path that locks
// several Party rows locks them in ascending record ID order, which is also the
// order of their canonical strings: claim release and refresh, and the rollback
// claim restore. Active-key tuples are locked in tuple order
// (compareActiveKeyTuples), but not always on the same side of the record lock.
// A create locks its tuples first and then the record of a Party it reuses,
// because it learns that Party from the claims. A patch, a restore and a
// rollback lock the record and the Party row first, because the tuples come
// from the stored values. A create that reuses a Party can therefore deadlock
// with a patch of that Party. PostgreSQL aborts one of them, and the Workbook
// facade reruns a create or patch it aborts (IsDeadlock).
func CompareRecordIDs(left, right uuid.UUID) int {
	return bytes.Compare(left[:], right[:])
}

func sortedRecordIDs(recordIDs []uuid.UUID) []uuid.UUID {
	result := append([]uuid.UUID(nil), recordIDs...)
	slices.SortFunc(result, CompareRecordIDs)
	return slices.Compact(result)
}
