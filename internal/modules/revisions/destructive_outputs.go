package revisions

import "slices"

// A destructive history operation reports two outputs for each record whose
// served row it changes (Core 00 REQ-00-075, Core 04 AC-564). Each is derived
// on its own from the record's served row before and after the change; neither
// is computed from the other:
//
//   - publicCellDeltaKeys names every served cell that changed. It becomes the
//     public record_changed changed_field_keys.
//   - WritableValueFacts records every writable field whose stored conflict
//     value changed. It becomes the Revisions-private conflict facts, exactly as
//     it does for every live source-owner write.
//
// A nil row is a record its view does not serve, such as a merged-away record.
// Delete and restore use neither: their outputs are fixed by contract.

// publicCellDeltaKeys returns, in ascending order, every served cell key whose
// cell differs between the two rows. A cell present on one side only differs.
func publicCellDeltaKeys(before, after map[string]any) []string {
	beforeCells, afterCells := servedCells(before), servedCells(after)
	keys := make([]string, 0)
	for key, cell := range beforeCells {
		if other, present := afterCells[key]; !present || !sameJSON(cell, other) {
			keys = append(keys, key)
		}
	}
	for key := range afterCells {
		if _, present := beforeCells[key]; !present {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}
