package revisions

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// newRollbackReceipt reports the addressed record at the version the rollback
// left it, with the affected records in canonical order.
func newRollbackReceipt(record rollbackRecordEnvelope, target RollbackTarget, plan rollbackPlan, applied rollbackApplyResult) RollbackReceipt {
	affected := slices.Clone(plan.Affected)
	if affected == nil {
		affected = []uuid.UUID{}
	}
	slices.SortFunc(affected, func(left, right uuid.UUID) int { return bytes.Compare(left[:], right[:]) })
	return RollbackReceipt{
		AffectedRecordIDs:   affected,
		IncidentID:          record.IncidentID,
		RecordID:            record.RecordID,
		RollbackChangeSetID: applied.ChangeSetID,
		RowVersion:          rollbackReceiptRowVersion(record.RecordID, record.RowVersion, applied.Changes),
		Target:              target,
		TargetChangeSetID:   plan.Target.ChangeSetID,
	}
}

func rollbackReceiptRowVersion(recordID uuid.UUID, fallback int64, changes []rollbackRecordChange) int64 {
	for _, change := range changes {
		if change.RecordID == recordID {
			return change.RowVersion
		}
	}
	return fallback
}

// decodeRollbackValue reads a stored history snapshot. An absent snapshot is
// nil.
func decodeRollbackValue(data []byte) (map[string]any, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var value map[string]any
	if err := decodeSingleJSON(data, &value); err != nil {
		return nil, fmt.Errorf("decode rollback value: %w", err)
	}
	return value, nil
}
