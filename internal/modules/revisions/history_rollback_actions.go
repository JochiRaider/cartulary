package revisions

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type historyRollbackActionEvaluator struct {
	repository rollbackQueryRepository
	planner    rollbackPlanner
}

func newHistoryRollbackActionEvaluator(commands *commandStore) historyRollbackActionEvaluator {
	return historyRollbackActionEvaluator{
		repository: rollbackQueryRepository{store: commands},
		planner:    rollbackPlanner{targetSemantics: commands.targetSemantics},
	}
}

// DecorateTx sets each history item's available rollback actions. Items of
// one change set share one set of reads of it, so a page costs each change
// set's size once rather than once per item.
func (e historyRollbackActionEvaluator) DecorateTx(ctx context.Context, tx pgx.Tx, record RecordHistoryRecord, items []RecordHistoryItem) error {
	rollbackRecord := rollbackRecordEnvelope{
		IncidentID:      record.IncidentID,
		RecordID:        record.RecordID,
		RecordType:      record.RecordType,
		RowVersion:      record.RowVersion,
		DeletedAt:       record.DeletedAt,
		DeletedByUserID: record.DeletedByID,
	}
	if rollbackRecord.DeletedAt != nil {
		for index := range items {
			items[index].AvailableRollbackActions = nil
			items[index].RevisionNo = nil
			items[index].Reversible = false
		}
		return nil
	}
	reads := make(map[uuid.UUID]*rollbackChangeSetReads)
	readsOf := func(changeSetID uuid.UUID) *rollbackChangeSetReads {
		if reads[changeSetID] == nil {
			reads[changeSetID] = newRollbackChangeSetReads(changeSetID)
		}
		return reads[changeSetID]
	}
	entryExecutable, err := e.historyEntriesRollbackExecutableTx(ctx, tx, rollbackRecord, items, readsOf)
	if err != nil {
		return err
	}
	changeSetExecutable := make(map[uuid.UUID]bool)
	changeSetChecked := make(map[uuid.UUID]bool)
	for index := range items {
		items[index].AvailableRollbackActions = nil
		if entryExecutable[index] {
			items[index].AvailableRollbackActions = append(items[index].AvailableRollbackActions, "history_entry")
		}
		if !changeSetChecked[items[index].ChangeSetID] {
			executable, err := e.changeSetRollbackExecutableTx(ctx, tx, rollbackRecord, readsOf(items[index].ChangeSetID))
			if err != nil {
				return err
			}
			changeSetChecked[items[index].ChangeSetID] = true
			changeSetExecutable[items[index].ChangeSetID] = executable
		}
		if changeSetExecutable[items[index].ChangeSetID] {
			items[index].AvailableRollbackActions = append(items[index].AvailableRollbackActions, "change_set")
		}
		if items[index].RevisionNo != nil {
			executable, err := e.rowRestoreExecutableTx(ctx, tx, rollbackRecord, *items[index].RevisionNo)
			if err != nil {
				return err
			}
			if executable {
				items[index].AvailableRollbackActions = append(items[index].AvailableRollbackActions, "row_restore")
			} else {
				items[index].RevisionNo = nil
			}
		}
		items[index].Reversible = len(items[index].AvailableRollbackActions) > 0
	}
	return nil
}

// historyEntriesRollbackExecutableTx reports, for each item, whether its
// history entry offers the history_entry action. The entries' mutations are
// read with one statement, and each change set's entries are planned together
// over that change set's shared reads.
func (e historyRollbackActionEvaluator) historyEntriesRollbackExecutableTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, items []RecordHistoryItem, readsOf func(uuid.UUID) *rollbackChangeSetReads) ([]bool, error) {
	executable := make([]bool, len(items))
	var historyEntryRefs []string
	for _, item := range items {
		if item.HistoryEntryRef != nil {
			historyEntryRefs = append(historyEntryRefs, *item.HistoryEntryRef)
		}
	}
	targets, err := loadHistoryEntryRollbackTargetsTx(ctx, tx, record, historyEntryRefs)
	if err != nil {
		return nil, err
	}
	var changeSetIDs []uuid.UUID
	entries := make(map[uuid.UUID][]int)
	for index, item := range items {
		if item.HistoryEntryRef == nil {
			continue
		}
		target, found := targets[*item.HistoryEntryRef]
		// An entry that cannot be reversed by itself, such as a creation, is
		// refused before its change set is read.
		if !found || e.planner.validateRollbackTarget(target) != nil {
			continue
		}
		if _, seen := entries[target.ChangeSetID]; !seen {
			changeSetIDs = append(changeSetIDs, target.ChangeSetID)
		}
		entries[target.ChangeSetID] = append(entries[target.ChangeSetID], index)
	}
	for _, changeSetID := range changeSetIDs {
		indexes := entries[changeSetID]
		changeSetTargets := make([]rollbackMutationTarget, len(indexes))
		for position, index := range indexes {
			changeSetTargets[position] = targets[*items[index].HistoryEntryRef]
		}
		plans, err := e.repository.historyEntryRollbackPlansTx(ctx, tx, record, readsOf(changeSetID), changeSetTargets)
		if err != nil {
			return nil, err
		}
		for position, index := range indexes {
			if plans[position].err != nil {
				continue
			}
			if executable[index], err = e.rollbackPlanExecutableTx(ctx, tx, plans[position].plan); err != nil {
				return nil, err
			}
		}
	}
	return executable, nil
}

func (e historyRollbackActionEvaluator) rollbackPlanExecutableTx(ctx context.Context, tx pgx.Tx, plan rollbackPlan) (bool, error) {
	// A target that no longer exists is lost eligibility, surfaced as an
	// unavailable action rather than a failed history read (REQ-02-216).
	if err := e.planner.validateRollbackPlan(plan); err != nil {
		if errors.Is(err, ErrRollbackTargetNotFound) || errors.Is(err, ErrRollbackPreconditionFailed) {
			return false, nil
		}
		return false, err
	}
	if err := e.repository.ensurePlanCurrentTx(ctx, tx, plan); err != nil {
		if errors.Is(err, ErrRollbackTargetNotFound) || errors.Is(err, ErrRollbackPreconditionFailed) {
			return false, nil
		}
		return false, err
	}
	// The route's own reference rule, so no entry is offered whose inverse
	// would leave a live reference on a record that admits none.
	if err := e.repository.ensurePlanLiveReferencesOpenTx(ctx, tx, plan); err != nil {
		if rollbackEligibilityFailure(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (e historyRollbackActionEvaluator) rowRestoreExecutableTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, revisionNo int64) (bool, error) {
	_, err := e.repository.loadRowRestorePlanTx(ctx, tx, record, revisionNo)
	if err != nil {
		if errors.Is(err, ErrRollbackTargetNotFound) || errors.Is(err, ErrRollbackPreconditionFailed) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
