package revisions

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func (a *Appender) AppendNonRowMutationTx(ctx context.Context, tx pgx.Tx, params AppendNonRowMutationParams) error {
	return a.appendNonRowMutationsTx(ctx, tx, []AppendNonRowMutationParams{params})
}

// appendNonRowMutationsTx appends one non-row mutation per entry with one
// statement. Every entry is checked before anything is written.
func (a *Appender) appendNonRowMutationsTx(ctx context.Context, tx pgx.Tx, mutations []AppendNonRowMutationParams) error {
	for _, params := range mutations {
		dispatch, err := a.targetSemantics.dispatchClass(params.TargetKind)
		if err != nil {
			return err
		}
		if dispatch != rollbackcontract.DispatchNonRow {
			return fmt.Errorf("%w: non-row append target kind %q", ErrInvalidTargetSemantics, params.TargetKind)
		}
	}
	return a.appendMutationRowsTx(ctx, tx, mutations)
}

func (a *Appender) AppendRecordMutationTx(ctx context.Context, tx pgx.Tx, params AppendRecordMutationParams) error {
	return a.AppendRecordMutationsTx(ctx, tx, []AppendRecordMutationParams{params})
}

// AppendRecordMutationsTx appends one row mutation per entry with one
// statement. Every entry is checked before anything is written.
func (a *Appender) AppendRecordMutationsTx(ctx context.Context, tx pgx.Tx, mutations []AppendRecordMutationParams) error {
	rows := make([]AppendNonRowMutationParams, 0, len(mutations))
	for _, params := range mutations {
		beforeValue, afterValue, err := recordSnapshotPair(params.RecordID, params.BeforeSnapshot, params.AfterSnapshot)
		if err != nil {
			return err
		}
		if _, err := a.targetSemantics.dispatchClass(params.TargetKind); err != nil {
			return err
		}
		if _, err := a.targetSemantics.rowProvider(params.TargetKind, params.AfterSnapshot.recordType); err != nil {
			return err
		}
		rows = append(rows, AppendNonRowMutationParams{
			ChangeSetID:     params.ChangeSetID,
			SequenceNo:      params.SequenceNo,
			TargetKind:      params.TargetKind,
			TargetID:        params.RecordID.String(),
			OperationKind:   params.OperationKind,
			BeforeVersionID: params.BeforeVersionID,
			AfterVersionID:  params.AfterVersionID,
			BeforeValue:     beforeValue,
			AfterValue:      afterValue,
		})
	}
	return a.appendMutationRowsTx(ctx, tx, rows)
}

// appendMutationRowsTx writes change-set mutations with one statement, each
// with its described history record sets. A row's history sets travel as
// uuid[] text, since unnest cannot carry one array per row; an absent set
// stays NULL.
func (a *Appender) appendMutationRowsTx(ctx context.Context, tx pgx.Tx, rows []AppendNonRowMutationParams) error {
	changeSetTx, err := changeSetTransaction(tx)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	counts := make([]*changeSetCount, len(rows))
	descriptions := make([][]uuid.UUID, len(rows))
	changeSetIDs := make([]uuid.UUID, len(rows))
	sequenceNos := make([]int, len(rows))
	targetKinds := make([]string, len(rows))
	targetIDs := make([]string, len(rows))
	operationKinds := make([]string, len(rows))
	beforeVersionIDs := make([]*string, len(rows))
	afterVersionIDs := make([]*string, len(rows))
	beforeValues := make([]any, len(rows))
	afterValues := make([]any, len(rows))
	historyRecordIDs := make([]*string, len(rows))
	historyEntryRecordIDs := make([]*string, len(rows))
	for index, params := range rows {
		description, err := a.targetSemantics.DescribeValues(params.TargetKind, params.TargetID, params.OperationKind, params.BeforeValue, params.AfterValue)
		if err != nil {
			return fmt.Errorf("describe change-set mutation history: %w", err)
		}
		if counts[index], err = changeSetTx.changeSet(params.ChangeSetID); err != nil {
			return err
		}
		descriptions[index] = description.HistoryRecordIDs
		changeSetIDs[index] = params.ChangeSetID
		sequenceNos[index] = params.SequenceNo
		targetKinds[index] = params.TargetKind
		targetIDs[index] = params.TargetID
		operationKinds[index] = params.OperationKind
		beforeVersionIDs[index] = params.BeforeVersionID
		afterVersionIDs[index] = params.AfterVersionID
		beforeValues[index] = jsonOrNil(params.BeforeValue)
		afterValues[index] = jsonOrNil(params.AfterValue)
		historyRecordIDs[index] = uuidArrayText(description.HistoryRecordIDs)
		historyEntryRecordIDs[index] = uuidArrayText(description.HistoryEntryRecordIDs)
	}
	if _, err := tx.Exec(ctx, `
INSERT INTO change_set_mutations (
    change_set_id,
    sequence_no,
    target_kind,
    target_id,
    operation_kind,
    before_version_id,
    after_version_id,
    before_value,
    after_value,
    history_record_ids,
    history_entry_record_ids
)
SELECT mutation.change_set_id, mutation.sequence_no, mutation.target_kind, mutation.target_id, mutation.operation_kind,
       mutation.before_version_id, mutation.after_version_id, mutation.before_value, mutation.after_value,
       mutation.history_record_ids::uuid[], mutation.history_entry_record_ids::uuid[]
  FROM unnest($1::uuid[], $2::integer[], $3::text[], $4::text[], $5::text[], $6::text[], $7::text[], $8::jsonb[], $9::jsonb[], $10::text[], $11::text[])
       WITH ORDINALITY AS mutation(change_set_id, sequence_no, target_kind, target_id, operation_kind, before_version_id, after_version_id,
                                   before_value, after_value, history_record_ids, history_entry_record_ids, ordinal)
 ORDER BY mutation.ordinal
`, changeSetIDs, sequenceNos, targetKinds, targetIDs, operationKinds, beforeVersionIDs, afterVersionIDs, beforeValues, afterValues, historyRecordIDs, historyEntryRecordIDs); err != nil {
		return fmt.Errorf("append change-set mutation: %w", err)
	}
	for index, params := range rows {
		reversed := a.targetSemantics.reversesMutation(params.TargetKind, params.OperationKind, storedJSONAbsent(beforeValues[index]))
		counts[index].countMutation(reversed, descriptions[index])
	}
	return nil
}

// uuidArrayText is the uuid[] input text of a record set, or nil for an
// absent set.
func uuidArrayText(recordIDs []uuid.UUID) *string {
	if recordIDs == nil {
		return nil
	}
	parts := make([]string, len(recordIDs))
	for index, recordID := range recordIDs {
		parts[index] = recordID.String()
	}
	text := "{" + strings.Join(parts, ",") + "}"
	return &text
}
