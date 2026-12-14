package revisions

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// loadEnvelopeMapTx reads the envelopes of recordIDs with one statement and no
// lock. A record that does not exist is absent from the map, so a caller that
// walks its records in order reports the first missing one where a read per
// record would have.
func (s *commandStore) loadEnvelopeMapTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]RecordEnvelope, error) {
	envelopes, err := s.envelopes.LoadEnvelopesTx(ctx, tx, canonicalRecordIDs(recordIDs), false)
	if err != nil {
		return nil, adaptEnvelopeError(err)
	}
	return envelopes, nil
}

// envelopeIn returns the envelope of recordID read by loadEnvelopeMapTx, or
// ErrRecordNotFound when the record does not exist.
func envelopeIn(envelopes map[uuid.UUID]RecordEnvelope, recordID uuid.UUID) (RecordEnvelope, error) {
	envelope, ok := envelopes[recordID]
	if !ok {
		return RecordEnvelope{}, ErrRecordNotFound
	}
	return envelope, nil
}

// rowTargetRecordIDs returns the records that targets name as row targets,
// for one envelope read before a walk that checks each target in order. A
// target whose kind or identity is invalid is left to that walk to report.
func rowTargetRecordIDs(semantics *TargetSemanticsCatalog, targets []rollbackMutationTarget) []uuid.UUID {
	recordIDs := make([]uuid.UUID, 0, len(targets))
	for _, target := range targets {
		dispatch, err := semantics.dispatchClass(target.TargetKind)
		if err != nil || dispatch != rollbackcontract.DispatchRow {
			continue
		}
		if recordID, err := uuid.Parse(target.TargetID); err == nil {
			recordIDs = append(recordIDs, recordID)
		}
	}
	return recordIDs
}

// stepTargets returns the targets of steps in apply order.
func stepTargets(steps []rollbackPlanStep) []rollbackMutationTarget {
	targets := make([]rollbackMutationTarget, len(steps))
	for index, step := range steps {
		targets[index] = step.Target
	}
	return targets
}
