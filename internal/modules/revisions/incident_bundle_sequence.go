package revisions

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrImportedRevisionSequenceInvariant reports that the record revision
// sequence cannot be repaired around imported revisions: its next value is
// invalid, or the imported revisions exhaust it. Every other error from the
// sequence calls is an operational failure, returned wrapped.
var ErrImportedRevisionSequenceInvariant = errors.New("revisions: imported revision sequence invariant failed")

// SequenceRepairInvariantID is the Revisions source-family invariant an
// ErrImportedRevisionSequenceInvariant failure breaks. The Incident Bundles
// core reports it as the revisions family's verdict.
const SequenceRepairInvariantID = "revisions.sequence_repair_after_validation"

// sequenceInvariantSQLState is the SQLSTATE the sequence functions raise for
// an invariant failure (numeric_value_out_of_range).
const sequenceInvariantSQLState = "22003"

func BeginIncidentBundleImportedRevisionSequenceTx(
	ctx context.Context,
	tx pgx.Tx,
) (int64, error) {
	var originalNext int64
	if err := tx.QueryRow(ctx, `
SELECT public.revisions_incident_bundle_sequence_begin_v1()
`).Scan(&originalNext); err != nil {
		return 0, sequenceError("begin", err)
	}
	return originalNext, nil
}

func FinishIncidentBundleImportedRevisionSequenceTx(
	ctx context.Context,
	tx pgx.Tx,
	originalNext int64,
) error {
	var repairedNext int64
	if err := tx.QueryRow(ctx, `
SELECT public.revisions_incident_bundle_sequence_finish_v1($1)
`, originalNext).Scan(&repairedNext); err != nil {
		return sequenceError("finish", err)
	}
	return nil
}

func sequenceError(step string, err error) error {
	var database *pgconn.PgError
	if errors.As(err, &database) && database.Code == sequenceInvariantSQLState {
		return fmt.Errorf("%w: %s: %w", ErrImportedRevisionSequenceInvariant, step, err)
	}
	return fmt.Errorf("revisions: imported revision sequence %s: %w", step, err)
}
