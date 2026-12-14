package runtime

import (
	"bytes"
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// refreshRowsTx brings the rows of a set of records in line with their source.
// One set read returns the live records, one statement writes their rows and
// one statement removes the rows of the rest, so the cost does not grow with
// the number of records.
func refreshRowsTx[Input any](
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	load func(context.Context, pgx.Tx, []uuid.UUID) ([]Input, error),
	recordID func(Input) uuid.UUID,
	upsert func(context.Context, pgx.Tx, []Input) error,
	remove func(context.Context, pgx.Tx, []uuid.UUID) error,
) error {
	requested := distinctRecordIDs(recordIDs)
	if len(requested) == 0 {
		return nil
	}
	inputs, err := load(ctx, tx, requested)
	if err != nil {
		return err
	}
	live := make(map[uuid.UUID]bool, len(inputs))
	for _, input := range inputs {
		id := recordID(input)
		if _, found := slices.BinarySearchFunc(requested, id, compareRecordIDs); !found {
			return fmt.Errorf("projection source returned record %s, which was not requested", id)
		}
		if live[id] {
			return fmt.Errorf("projection source returned record %s twice", id)
		}
		live[id] = true
	}
	gone := make([]uuid.UUID, 0, len(requested)-len(live))
	for _, id := range requested {
		if !live[id] {
			gone = append(gone, id)
		}
	}
	if err := remove(ctx, tx, gone); err != nil {
		return err
	}
	return upsert(ctx, tx, inputs)
}

// distinctRecordIDs returns the identifiers once each, in PostgreSQL uuid
// order, so rows are written and locked in one order.
func distinctRecordIDs(recordIDs []uuid.UUID) []uuid.UUID {
	ordered := slices.Clone(recordIDs)
	slices.SortFunc(ordered, compareRecordIDs)
	return slices.Compact(ordered)
}

func compareRecordIDs(left, right uuid.UUID) int {
	return bytes.Compare(left[:], right[:])
}
