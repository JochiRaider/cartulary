package revisions

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r rollbackQueryRepository) loadHistoryEntryRollbackPlanTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, historyEntryRef string) (rollbackPlan, error) {
	target, err := loadHistoryEntryRollbackTargetTx(ctx, tx, record, historyEntryRef)
	if err != nil {
		return rollbackPlan{}, err
	}
	plans, err := r.historyEntryRollbackPlansTx(ctx, tx, record, newRollbackChangeSetReads(target.ChangeSetID), []rollbackMutationTarget{target})
	if err != nil {
		return rollbackPlan{}, err
	}
	return plans[0].plan, plans[0].err
}

// historyEntryRollbackPlan is one target's single-entry plan, or the
// eligibility failure (a precondition or a missing target) its planning met.
type historyEntryRollbackPlan struct {
	plan rollbackPlan
	err  error
}

// rollbackEligibilityFailure reports whether err is a reason an action is
// unavailable rather than a failure of the read that asked.
func rollbackEligibilityFailure(err error) bool {
	return errors.Is(err, ErrRollbackTargetNotFound) || errors.Is(err, ErrRollbackPreconditionFailed)
}

// historyEntryRollbackPlansTx plans the single-entry rollback of each
// target, all mutations of the change set reads holds, over those shared
// reads: the targets are described with one owner call per target kind, and
// the change set is read once. A target's change-set mutations other than
// itself matter only as companions its owner names and as owner-described
// siblings that may require the whole change set. The error is for a failure
// that is not one target's eligibility.
func (r rollbackQueryRepository) historyEntryRollbackPlansTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, reads *rollbackChangeSetReads, targets []rollbackMutationTarget) ([]historyEntryRollbackPlan, error) {
	mutations, err := r.changeSetMutationsTx(ctx, tx, reads)
	if err != nil {
		return nil, err
	}
	descriptions, err := r.describeRollbackTargetsTx(ctx, tx, record.IncidentID, record.RecordID, mutations, targets)
	if err != nil {
		return nil, err
	}
	plans := make([]historyEntryRollbackPlan, len(targets))
	for index, target := range targets {
		plan, err := r.historyEntryRollbackPlanTx(ctx, tx, record, reads, target, descriptions[index])
		if err != nil && !rollbackEligibilityFailure(err) {
			return nil, err
		}
		plans[index] = historyEntryRollbackPlan{plan: plan, err: err}
	}
	return plans, nil
}

// historyEntryRollbackPlanTx plans the single-entry rollback of target from
// its description against its whole change set.
func (r rollbackQueryRepository) historyEntryRollbackPlanTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, reads *rollbackChangeSetReads, target rollbackMutationTarget, description rollbackDescription) (rollbackPlan, error) {
	descriptor := description.descriptor
	affected, deferredErr, err := rollbackDescriptorAffected(descriptor, description.err, record.RecordID)
	if err != nil {
		return rollbackPlan{}, err
	}
	plan := rollbackPlan{
		Target:      target,
		Affected:    affected,
		Addressed:   record.RecordID,
		RecordType:  record.RecordType,
		DeferredErr: deferredErr,
	}
	companions, err := selectRollbackCompanions(descriptor.SingleEntryCompanions, reads.mutations, target.SequenceNo)
	if err != nil {
		return rollbackPlan{}, err
	}
	if plan.Companion, err = r.withRollbackTargetValuesTx(ctx, tx, companions); err != nil {
		return rollbackPlan{}, err
	}
	requiresChangeSet, err := r.historyEntryRequiresChangeSetTx(ctx, tx, record.IncidentID, reads, target, descriptor)
	if err != nil {
		return rollbackPlan{}, err
	}
	plan.RequiresChangeSet = requiresChangeSet
	return plan, nil
}

// rollbackChangeSet is the change set a whole-change-set rollback reverses:
// its mutations in sequence order, and the records their stored history
// associations name together with the addressed record. A committed change
// set does not change, so these facts are read once, before the record locks.
type rollbackChangeSet struct {
	mutations      []rollbackMutationTarget
	historyRecords []uuid.UUID
}

// loadChangeSetRollbackMutationsTx reads, with one statement, the mutations
// of the change set raw names, provided one of them is in the addressed
// record's history.
func loadChangeSetRollbackMutationsTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, raw string) (rollbackChangeSet, error) {
	changeSetID, err := uuid.Parse(raw)
	if err != nil {
		return rollbackChangeSet{}, ErrRollbackTargetNotFound
	}
	rows, err := tx.Query(ctx, `
SELECT csm.change_set_id,
       cs.created_at,
       cs.source,
       csm.sequence_no,
       csm.target_kind,
       csm.target_id,
       csm.operation_kind,
       csm.before_value,
       csm.after_value,
       csm.history_record_ids
  FROM change_sets cs
  JOIN change_set_mutations csm
    ON csm.change_set_id = cs.change_set_id
 WHERE cs.change_set_id = $1
   AND cs.incident_id = $2
   AND EXISTS (
       SELECT 1
         FROM change_set_mutations visible
        WHERE visible.change_set_id = cs.change_set_id
          AND $3::uuid = ANY(visible.history_record_ids)
   )
 ORDER BY csm.sequence_no ASC
`, changeSetID, record.IncidentID, record.RecordID)
	if err != nil {
		return rollbackChangeSet{}, err
	}
	defer rows.Close()
	changeSet := rollbackChangeSet{historyRecords: []uuid.UUID{record.RecordID}}
	for rows.Next() {
		var (
			target         rollbackMutationTarget
			beforeRaw      []byte
			afterRaw       []byte
			historyRecords []uuid.UUID
		)
		if err := rows.Scan(&target.ChangeSetID, &target.CreatedAt, &target.Source, &target.SequenceNo, &target.TargetKind, &target.TargetID, &target.OperationKind, &beforeRaw, &afterRaw, &historyRecords); err != nil {
			return rollbackChangeSet{}, err
		}
		before, err := decodeRollbackValue(beforeRaw)
		if err != nil {
			return rollbackChangeSet{}, err
		}
		after, err := decodeRollbackValue(afterRaw)
		if err != nil {
			return rollbackChangeSet{}, err
		}
		target.BeforeValue = before
		target.AfterValue = after
		changeSet.mutations = append(changeSet.mutations, target)
		changeSet.historyRecords = append(changeSet.historyRecords, historyRecords...)
	}
	if err := rows.Err(); err != nil {
		return rollbackChangeSet{}, err
	}
	if len(changeSet.mutations) == 0 {
		return rollbackChangeSet{}, ErrRollbackTargetNotFound
	}
	changeSet.historyRecords = canonicalRecordIDs(changeSet.historyRecords)
	return changeSet, nil
}

// planChangeSetRollbackTx plans the rollback of a whole change set from its
// mutations, describing each once against current state.
func (r rollbackQueryRepository) planChangeSetRollbackTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, changeSet rollbackChangeSet) (rollbackPlan, error) {
	targets := changeSet.mutations
	plan := rollbackPlan{
		Target:     targets[0],
		Targets:    targets,
		Addressed:  record.RecordID,
		RecordType: record.RecordType,
		WholeSet:   true,
	}
	// Each mutation is described once. The first precondition met, in sequence
	// order, is the plan's; a mutation that meets one affects the records its
	// descriptor names, or the addressed record.
	descriptions, err := r.describeRollbackTargetsTx(ctx, tx, record.IncidentID, record.RecordID, targets, targets)
	if err != nil {
		return rollbackPlan{}, err
	}
	affected := []uuid.UUID{record.RecordID}
	plan.TargetAffected = make([][]uuid.UUID, len(targets))
	for index, description := range descriptions {
		targetAffected, deferredErr, err := rollbackDescriptorAffected(description.descriptor, description.err, record.RecordID)
		if err != nil {
			return rollbackPlan{}, err
		}
		plan.TargetAffected[index] = targetAffected
		affected = append(affected, targetAffected...)
		if plan.DeferredErr == nil {
			plan.DeferredErr = deferredErr
		}
	}
	plan.Affected = canonicalRecordIDs(affected)
	return plan, nil
}

func loadHistoryEntryRollbackTargetTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, historyEntryRef string) (rollbackMutationTarget, error) {
	targets, err := loadHistoryEntryRollbackTargetsTx(ctx, tx, record, []string{historyEntryRef})
	if err != nil {
		return rollbackMutationTarget{}, err
	}
	target, found := targets[historyEntryRef]
	if !found {
		return rollbackMutationTarget{}, ErrRollbackTargetNotFound
	}
	return target, nil
}

// loadHistoryEntryRollbackTargetsTx reads, with one statement, the mutation
// behind each of the record's history entry references; a reference with no
// such mutation is absent from the result.
func loadHistoryEntryRollbackTargetsTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, historyEntryRefs []string) (map[string]rollbackMutationTarget, error) {
	targets := make(map[string]rollbackMutationTarget, len(historyEntryRefs))
	if len(historyEntryRefs) == 0 {
		return targets, nil
	}
	rows, err := tx.Query(ctx, `
SELECT href.history_entry_ref,
       csm.change_set_id,
       cs.created_at,
       cs.source,
       csm.sequence_no,
       csm.target_kind,
       csm.target_id,
       csm.operation_kind,
       csm.before_value,
       csm.after_value
  FROM record_history_entry_refs href
  JOIN change_sets cs
    ON cs.change_set_id = href.change_set_id
  JOIN change_set_mutations csm
    ON csm.change_set_id = href.change_set_id
   AND csm.sequence_no = href.mutation_sequence_no
 WHERE href.record_id = $1
   AND href.history_entry_ref = ANY($2::text[])
   AND cs.incident_id = $3
`, record.RecordID, historyEntryRefs, record.IncidentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			historyEntryRef string
			target          rollbackMutationTarget
			beforeRaw       []byte
			afterRaw        []byte
		)
		if err := rows.Scan(&historyEntryRef, &target.ChangeSetID, &target.CreatedAt, &target.Source, &target.SequenceNo, &target.TargetKind, &target.TargetID, &target.OperationKind, &beforeRaw, &afterRaw); err != nil {
			return nil, err
		}
		if target.BeforeValue, err = decodeRollbackValue(beforeRaw); err != nil {
			return nil, err
		}
		if target.AfterValue, err = decodeRollbackValue(afterRaw); err != nil {
			return nil, err
		}
		targets[historyEntryRef] = target
	}
	return targets, rows.Err()
}

func (r rollbackQueryRepository) loadRowRestorePlanTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, revisionNo int64) (rollbackPlan, error) {
	row := tx.QueryRow(ctx, `
SELECT change_set_id, after_json
  FROM record_revisions
 WHERE record_id = $1
   AND row_version = $2
`, record.RecordID, revisionNo)
	var (
		changeSetID uuid.UUID
		afterRaw    []byte
	)
	if err := row.Scan(&changeSetID, &afterRaw); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return rollbackPlan{}, ErrRollbackTargetNotFound
		}
		return rollbackPlan{}, err
	}
	// The revision exists, so the selector resolves. Whether its record type
	// has a whole-row restore at all is the source owner's declaration; history
	// reads the same answer here and offers neither the action nor the number.
	if !r.store.targetSemantics.wholeRowRestoreLegal(record.RecordType) {
		return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	snapshot, err := decodeRollbackValue(afterRaw)
	if err != nil {
		return rollbackPlan{}, err
	}
	if err := r.store.appender.snapshotCaptures.validatePersisted(record.IncidentID, record.RecordID, record.RecordType, snapshot); err != nil {
		return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	targetKind, err := r.store.targetSemantics.defaultRowTargetKind(record.RecordType)
	if err != nil {
		return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	provider, err := r.store.targetSemantics.rowProvider(targetKind, record.RecordType)
	if err != nil {
		return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	if err := provider.ValidateRollbackValue(snapshot); err != nil {
		return rollbackPlan{}, adaptRowRollbackProviderError(err)
	}
	return rollbackPlan{
		Target: rollbackMutationTarget{
			ChangeSetID: changeSetID,
			TargetKind:  targetKind,
			TargetID:    record.RecordID.String(),
			AfterValue:  snapshot,
		},
		Affected:          []uuid.UUID{record.RecordID},
		Addressed:         record.RecordID,
		RecordType:        record.RecordType,
		RestoreRevisionNo: revisionNo,
		RestoreSnapshot:   snapshot,
	}, nil
}
