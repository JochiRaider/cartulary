package revisions

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// WritableValueFacts is the one derivation of Revisions-private conflict facts
// (Core 04 AC-564). Every live source-owner write and every Revisions-owned
// destructive write supplies its facts through it, from the record's served row
// before and after the write and the writable fields of the record's view as
// the startup-built conflicts.FieldResolver resolves them.
//
// It returns, in ascending field order, one fact for each writable field whose
// stored conflict value changed. The stored value is the cell's "value" member
// (Core 01), so a change to a referenced record's label or base surface makes
// no fact, and neither does a read-only cell such as an edit clock. Presence is
// exact: an absent cell differs from a cell whose value is null. A nil before
// row is the creation boundary. The public changed-field keys are derived
// separately and never feed this list.
func WritableValueFacts(fields conflicts.FieldDescriptorSet, before, after map[string]any) []RevisionConflictFact {
	beforeCells, afterCells := servedCells(before), servedCells(after)
	keys := make([]string, 0, len(afterCells))
	for key := range beforeCells {
		keys = append(keys, key)
	}
	for key := range afterCells {
		if _, present := beforeCells[key]; !present {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	facts := make([]RevisionConflictFact, 0)
	for _, key := range keys {
		if !fields.Writable(key) {
			continue
		}
		beforeCell, beforePresent := beforeCells[key]
		afterCell, afterPresent := afterCells[key]
		var beforeValue, afterValue any
		if beforePresent {
			beforeValue = conflictFactCell(beforeCell)
		}
		if afterPresent {
			afterValue = conflictFactCell(afterCell)
		}
		if beforePresent == afterPresent && sameJSON(beforeValue, afterValue) {
			continue
		}
		facts = append(facts, RevisionConflictFact{
			FieldKey:      key,
			BeforePresent: beforePresent, BeforeValue: beforeValue,
			AfterPresent: afterPresent, AfterValue: afterValue,
		})
	}
	return facts
}

func servedCells(row map[string]any) map[string]any {
	cells, _ := row["cells"].(map[string]any)
	return cells
}

func sameJSON(left, right any) bool {
	leftRaw, leftErr := json.Marshal(left)
	rightRaw, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftRaw, rightRaw)
}
