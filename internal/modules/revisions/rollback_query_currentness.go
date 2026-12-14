package revisions

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func (r rollbackQueryRepository) validateCanonicalRowTargetsTx(ctx context.Context, tx pgx.Tx, plan rollbackPlan) error {
	targets := []rollbackMutationTarget{plan.Target}
	if plan.WholeSet {
		targets = plan.Targets
	}
	envelopes, err := r.store.loadEnvelopeMapTx(ctx, tx, rowTargetRecordIDs(r.store.targetSemantics, targets))
	if err != nil {
		return err
	}
	for _, target := range targets {
		dispatch, err := r.store.targetSemantics.dispatchClass(target.TargetKind)
		if err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		if dispatch == rollbackcontract.DispatchNonRow {
			continue
		}
		if dispatch != rollbackcontract.DispatchRow {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		recordID, err := uuid.Parse(target.TargetID)
		if err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		envelope, err := envelopeIn(envelopes, recordID)
		if err != nil {
			return err
		}
		if _, err := r.store.targetSemantics.rowProvider(target.TargetKind, envelope.RecordType); err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		if err := r.store.appender.snapshotCaptures.validatePersisted(envelope.IncidentID, recordID, envelope.RecordType, target.BeforeValue); err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
		if err := r.store.appender.snapshotCaptures.validatePersisted(envelope.IncidentID, recordID, envelope.RecordType, target.AfterValue); err != nil {
			return &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
		}
	}
	return nil
}

func (r rollbackQueryRepository) ensurePlanCurrentTx(ctx context.Context, tx pgx.Tx, plan rollbackPlan) error {
	if plan.WholeSet {
		return r.ensureTargetsCurrentTx(ctx, tx, plan.Targets, true)
	}
	return r.ensureTargetsCurrentTx(ctx, tx, append([]rollbackMutationTarget{plan.Target}, plan.Companion...), false)
}

// ensureTargetsCurrentTx fails when history orders a mutation of a target
// after the target's own: as stale_target when the latest such mutation
// belongs to a rollback, and as dependent_later_changes otherwise. A row
// target is mutated under every row target kind of its record type, a non-row
// target under its own kind. Targets are judged in order and the first that
// fails decides, whether it is stale or cannot be judged. ignoreSameChangeSet
// leaves out the targets' own change set, which a whole-set rollback reverses
// as one. Currentness reads committed history before this transaction appends
// its own change set; a missing history order fails closed.
func (r rollbackQueryRepository) ensureTargetsCurrentTx(ctx context.Context, tx pgx.Tx, targets []rollbackMutationTarget, ignoreSameChangeSet bool) error {
	semantics := r.store.targetSemantics
	envelopes, err := r.store.loadEnvelopeMapTx(ctx, tx, rowTargetRecordIDs(semantics, targets))
	if err != nil {
		return err
	}
	var probes currentnessProbes
	var unjudged error
	for index, target := range targets {
		kinds, err := currentnessKinds(semantics, target, envelopes)
		if err != nil {
			unjudged = err
			break
		}
		probes.add(index, kinds, target)
	}
	if err := probes.ensureNoLaterMutationTx(ctx, tx, ignoreSameChangeSet); err != nil {
		return err
	}
	return unjudged
}

// currentnessKinds returns the target kinds under which target is mutated.
func currentnessKinds(semantics *TargetSemanticsCatalog, target rollbackMutationTarget, envelopes map[uuid.UUID]RecordEnvelope) ([]string, error) {
	dispatch, err := semantics.dispatchClass(target.TargetKind)
	if err != nil {
		return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	if dispatch != rollbackcontract.DispatchRow {
		return []string{target.TargetKind}, nil
	}
	recordID, err := uuid.Parse(target.TargetID)
	if err != nil {
		return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	envelope, err := envelopeIn(envelopes, recordID)
	if err != nil {
		return nil, err
	}
	if _, err := semantics.rowProvider(target.TargetKind, envelope.RecordType); err != nil {
		return nil, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	return semantics.rowTargetKinds(envelope.RecordType), nil
}

// currentnessProbes are the (kind, target) spellings to look up, each with
// its target's position, change set and sequence number.
type currentnessProbes struct {
	ordinals     []int
	targetKinds  []string
	targetIDs    []string
	changeSetIDs []uuid.UUID
	sequenceNos  []int
}

func (p *currentnessProbes) add(ordinal int, kinds []string, target rollbackMutationTarget) {
	for _, kind := range kinds {
		p.ordinals = append(p.ordinals, ordinal)
		p.targetKinds = append(p.targetKinds, kind)
		p.targetIDs = append(p.targetIDs, target.TargetID)
		p.changeSetIDs = append(p.changeSetIDs, target.ChangeSetID)
		p.sequenceNos = append(p.sequenceNos, target.SequenceNo)
	}
}

// ensureNoLaterMutationTx looks up every probe with one statement and reports
// the latest later mutation of the first target that has one.
func (p currentnessProbes) ensureNoLaterMutationTx(ctx context.Context, tx pgx.Tx, ignoreSameChangeSet bool) error {
	if len(p.ordinals) == 0 {
		return nil
	}
	var source string
	var unordered bool
	err := tx.QueryRow(ctx, `
SELECT cs.source, cs.history_order IS NULL OR selected.history_order IS NULL AS unordered
  FROM unnest($1::int[], $2::text[], $3::text[], $4::uuid[], $5::int[])
       AS probe(ordinal, target_kind, target_id, change_set_id, sequence_no)
  JOIN change_set_mutations csm
    ON csm.target_kind = probe.target_kind
   AND csm.target_id = probe.target_id
  JOIN change_sets cs
    ON cs.change_set_id = csm.change_set_id
  JOIN change_sets selected
    ON selected.change_set_id = probe.change_set_id
   AND selected.incident_id = cs.incident_id
 WHERE (
       cs.history_order IS NULL
       OR selected.history_order IS NULL
       OR cs.history_order > selected.history_order
       OR (cs.history_order = selected.history_order AND csm.change_set_id = probe.change_set_id AND csm.sequence_no > probe.sequence_no)
   )
   AND ($6::boolean = false OR csm.change_set_id <> probe.change_set_id)
 ORDER BY probe.ordinal ASC, unordered DESC, cs.history_order DESC, csm.sequence_no DESC
 LIMIT 1
`, p.ordinals, p.targetKinds, p.targetIDs, p.changeSetIDs, p.sequenceNos, ignoreSameChangeSet).Scan(&source, &unordered)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil
	case err != nil:
		return err
	case unordered:
		return errHistoryOrderMissing
	case source == "rollback":
		return &RollbackPreconditionError{ReasonCode: "stale_target"}
	default:
		return &RollbackPreconditionError{ReasonCode: "dependent_later_changes"}
	}
}
