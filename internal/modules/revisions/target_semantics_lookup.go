package revisions

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func (catalog *TargetSemanticsCatalog) describeMutation(mutation StoredMutation) (HistoryTargetDescription, error) {
	if catalog == nil {
		return HistoryTargetDescription{}, fmt.Errorf("%w: target kind %q", errMissingTargetSemantics, mutation.TargetKind)
	}
	entry, ok := catalog.byTargetKind[mutation.TargetKind]
	if !ok {
		return HistoryTargetDescription{}, fmt.Errorf("%w: target kind %q", errMissingTargetSemantics, mutation.TargetKind)
	}
	if entry.historyValidator != nil {
		if err := entry.historyValidator.ValidateHistoryMutation(mutation); err != nil {
			return HistoryTargetDescription{}, fmt.Errorf("%w: target kind %q history value", ErrInvalidTargetSemantics, mutation.TargetKind)
		}
	}
	return entry.history.DescribeMutation(mutation)
}

func (catalog *TargetSemanticsCatalog) DescribeValues(targetKind string, targetID string, operationKind string, beforeValue any, afterValue any) (HistoryTargetDescription, error) {
	beforeObject, err := historyMutationObject(beforeValue)
	if err != nil {
		return HistoryTargetDescription{}, err
	}
	afterObject, err := historyMutationObject(afterValue)
	if err != nil {
		return HistoryTargetDescription{}, err
	}
	return catalog.describeMutation(StoredMutation{
		TargetKind:    targetKind,
		TargetID:      targetID,
		OperationKind: operationKind,
		BeforeValue:   beforeObject,
		AfterValue:    afterObject,
	})
}

func historyMutationObject(value any) (map[string]any, error) {
	if value == nil {
		return nil, nil
	}
	if object, ok := value.(map[string]any); ok {
		return object, nil
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("%w: mutation value is not JSON: %v", ErrInvalidTargetSemantics, err)
	}
	var object map[string]any
	if err := json.Unmarshal(encoded, &object); err != nil || object == nil {
		return nil, fmt.Errorf("%w: mutation value is not an object", ErrInvalidTargetSemantics)
	}
	return object, nil
}

func (catalog *TargetSemanticsCatalog) hasTargetKind(targetKind string) bool {
	if catalog == nil {
		return false
	}
	_, ok := catalog.byTargetKind[targetKind]
	return ok
}

// reversibleTargetKinds returns, sorted, the target kinds rollback dispatches
// as rows, whose provider the record type selects, and the non-row kinds that
// have a provider. No other kind can be reversed.
func (catalog *TargetSemanticsCatalog) reversibleTargetKinds() (row []string, nonRow []string) {
	for _, kind := range catalog.targetKinds() {
		switch dispatch, reversible := catalog.reversibleTargetKind(kind); {
		case reversible && dispatch == rollbackcontract.DispatchRow:
			row = append(row, kind)
		case reversible:
			nonRow = append(nonRow, kind)
		}
	}
	return row, nonRow
}

// reversibleTargetKind returns a target kind's dispatch class and whether
// rollback can dispatch it: a row kind, or a non-row kind with a provider.
func (catalog *TargetSemanticsCatalog) reversibleTargetKind(kind string) (rollbackcontract.DispatchClass, bool) {
	dispatch, err := catalog.dispatchClass(kind)
	if err != nil {
		return dispatch, false
	}
	switch dispatch {
	case rollbackcontract.DispatchRow:
		return dispatch, true
	case rollbackcontract.DispatchNonRow:
		_, err := catalog.nonRowProvider(kind)
		return dispatch, err == nil
	}
	return dispatch, false
}

func (catalog *TargetSemanticsCatalog) targetKinds() []string {
	if catalog == nil {
		return nil
	}
	result := make([]string, 0, len(catalog.byTargetKind))
	for targetKind := range catalog.byTargetKind {
		result = append(result, targetKind)
	}
	sort.Strings(result)
	return result
}

// rowTargetKinds resolves all admitted spellings for one physical row family.
func (catalog *TargetSemanticsCatalog) rowTargetKinds(recordType string) []string {
	var result []string
	for _, kind := range catalog.targetKinds() {
		if _, err := catalog.rowProvider(kind, recordType); err == nil {
			result = append(result, kind)
		}
	}
	return result
}

func (catalog *TargetSemanticsCatalog) dispatchClass(targetKind string) (rollbackcontract.DispatchClass, error) {
	entry, ok := catalog.targetEntry(targetKind)
	if !ok {
		return "", fmt.Errorf("%w: target kind %q", errMissingTargetSemantics, targetKind)
	}
	return entry.dispatchClass, nil
}

// sourceOwner returns the source owner that admits targetKind.
func (catalog *TargetSemanticsCatalog) sourceOwner(targetKind string) (string, error) {
	entry, ok := catalog.targetEntry(targetKind)
	if !ok {
		return "", fmt.Errorf("%w: target kind %q", errMissingTargetSemantics, targetKind)
	}
	return entry.sourceOwnerID, nil
}

func (catalog *TargetSemanticsCatalog) rowProvider(targetKind string, recordType string) (rollbackcontract.RowSourceProvider, error) {
	entry, ok := catalog.targetEntry(targetKind)
	if !ok || entry.dispatchClass != rollbackcontract.DispatchRow {
		return nil, fmt.Errorf("%w: row target kind %q", ErrInvalidTargetSemantics, targetKind)
	}
	provider, ok := entry.rowProviders[recordType]
	if !ok || nilDependency(provider) {
		return nil, fmt.Errorf("%w: target kind %q record type %q", ErrInvalidTargetSemantics, targetKind, recordType)
	}
	return provider, nil
}

func (catalog *TargetSemanticsCatalog) nonRowProvider(targetKind string) (rollbackcontract.NonRowTargetProvider, error) {
	entry, ok := catalog.targetEntry(targetKind)
	if !ok || entry.dispatchClass != rollbackcontract.DispatchNonRow || nilDependency(entry.nonRowProvider) {
		return nil, fmt.Errorf("%w: non-row target kind %q", ErrInvalidTargetSemantics, targetKind)
	}
	return entry.nonRowProvider, nil
}

func (catalog *TargetSemanticsCatalog) defaultRowTargetKind(recordType string) (string, error) {
	if catalog == nil {
		return "", fmt.Errorf("%w: record type %q", errMissingTargetSemantics, recordType)
	}
	targetKind, ok := catalog.defaultRowTargetByRecordType[recordType]
	if !ok {
		return "", fmt.Errorf("%w: record type %q", errMissingTargetSemantics, recordType)
	}
	return targetKind, nil
}

// wholeRowRestoreLegal reports whether the owner of recordType admits restoring
// a retained revision as a whole row. A record type no owner contributes has
// no such restore.
func (catalog *TargetSemanticsCatalog) wholeRowRestoreLegal(recordType string) bool {
	if catalog == nil {
		return false
	}
	declared, contributed := catalog.wholeRowRestoreByRecordType[recordType]
	return contributed && declared == WholeRowRestoreLegal
}

// changeSetBoundMembers returns, sorted, the members of recordType's snapshot
// source that its owner binds to whole change sets. Most record types bind
// none.
func (catalog *TargetSemanticsCatalog) changeSetBoundMembers(recordType string) []string {
	if catalog == nil {
		return nil
	}
	return slices.Clone(catalog.changeSetBound.byRecordType[recordType])
}

// changeSetBoundRows returns every bound member as a pair recordTypes[i],
// members[i], and the row target kinds that admit one of those record types.
func (catalog *TargetSemanticsCatalog) changeSetBoundRows() (targetKinds []string, recordTypes []string, members []string) {
	if catalog == nil {
		return nil, nil, nil
	}
	bound := catalog.changeSetBound
	return slices.Clone(bound.targetKinds), slices.Clone(bound.recordTypes), slices.Clone(bound.members)
}

// changeSetBoundNonRowTargetKinds returns, sorted, the non-row target kinds
// whose owner binds every change set that holds a mutation of one. Most
// catalogs hold few.
func (catalog *TargetSemanticsCatalog) changeSetBoundNonRowTargetKinds() []string {
	if catalog == nil {
		return nil
	}
	return slices.Clone(catalog.changeSetBound.nonRowTargetKinds)
}

func (catalog *TargetSemanticsCatalog) targetEntry(targetKind string) (compiledTargetSemantics, bool) {
	if catalog == nil {
		return compiledTargetSemantics{}, false
	}
	entry, ok := catalog.byTargetKind[targetKind]
	return entry, ok
}
