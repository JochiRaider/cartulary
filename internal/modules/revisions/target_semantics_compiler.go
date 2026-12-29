package revisions

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type targetAdmission struct {
	sourceOwnerID     string
	dispatchClass     rollbackcontract.DispatchClass
	recordType        string
	history           HistoryFacet
	historyValidator  HistoryValidator
	historyReferences HistoryReferenceProjector
	rowProvider       rollbackcontract.RowSourceProvider
	nonRowProvider    rollbackcontract.NonRowTargetProvider
	historyProjector  historycontract.Projector
	snapshotSchemaID  string
}

func compileTargetSemanticsCatalog(requirements []targetSemanticsRequirement, contributions []ProviderContribution) (*TargetSemanticsCatalog, error) {
	required := make(map[string]targetSemanticsRequirement, len(requirements))
	for _, requirement := range requirements {
		normalized, err := normalizeTargetRequirement(requirement)
		if err != nil {
			return nil, err
		}
		if _, duplicate := required[normalized.TargetKind]; duplicate {
			return nil, fmt.Errorf("%w: target kind %q", errDuplicateTargetSemantics, normalized.TargetKind)
		}
		required[normalized.TargetKind] = normalized
	}

	admissions := make(map[string][]targetAdmission)
	wholeRowRestore := make(map[string]WholeRowRestore)
	changeSetBound := make(map[string][]string)
	var changeSetBoundNonRowKinds []string
	for _, contribution := range contributions {
		for _, record := range contribution.Records {
			if record.WholeRowRestore != WholeRowRestoreLegal && record.WholeRowRestore != WholeRowRestoreNotLegal {
				return nil, fmt.Errorf("%w: record type %q whole-row restore", ErrInvalidTargetSemantics, record.RecordType)
			}
			wholeRowRestore[record.RecordType] = record.WholeRowRestore
			if len(record.ChangeSetBoundMembers) != 0 {
				// Each name is given once and exactly as the snapshot source
				// spells it.
				declared := slices.Sorted(slices.Values(record.ChangeSetBoundMembers))
				if !slices.Equal(declared, sortedUniqueStrings(declared)) {
					return nil, fmt.Errorf("%w: record type %q change-set-bound members", ErrInvalidTargetSemantics, record.RecordType)
				}
				changeSetBound[record.RecordType] = declared
			}
			admissions["record"] = append(admissions["record"], targetAdmission{
				sourceOwnerID:    "record_source_owner",
				dispatchClass:    rollbackcontract.DispatchRow,
				recordType:       record.RecordType,
				historyProjector: record.HistoryProjector,
				snapshotSchemaID: record.SnapshotSchemaID,
				history:          newDirectRecordHistoryFacet(HistorySingleEntry),
				rowProvider:      record.RowRollbackProvider,
			})
			for _, targetKind := range record.HistoryTargetKinds {
				admissions[targetKind] = append(admissions[targetKind], targetAdmission{
					sourceOwnerID:    string(contribution.SourceOwnerModule),
					dispatchClass:    rollbackcontract.DispatchRow,
					recordType:       record.RecordType,
					historyProjector: record.HistoryProjector,
					snapshotSchemaID: record.SnapshotSchemaID,
					history:          newDirectRecordHistoryFacet(HistorySingleEntry),
					rowProvider:      record.RowRollbackProvider,
				})
			}
		}
		for _, target := range contribution.NonRowTargets {
			if target.ChangeSetBound {
				changeSetBoundNonRowKinds = append(changeSetBoundNonRowKinds, target.TargetKind)
			}
			admissions[target.TargetKind] = append(admissions[target.TargetKind], targetAdmission{
				sourceOwnerID:     string(contribution.SourceOwnerModule),
				dispatchClass:     rollbackcontract.DispatchNonRow,
				history:           target.HistoryFacet,
				historyValidator:  target.HistoryValidator,
				historyReferences: target.HistoryReferences,
				historyProjector:  target.HistoryProjector,
				nonRowProvider:    target.RollbackProvider,
			})
		}
	}

	catalog := &TargetSemanticsCatalog{
		byTargetKind:                 make(map[string]compiledTargetSemantics, len(requirements)),
		defaultRowTargetByRecordType: make(map[string]string),
		wholeRowRestoreByRecordType:  wholeRowRestore,
	}
	for targetKind, values := range admissions {
		requirement, expected := required[targetKind]
		if !expected {
			return nil, fmt.Errorf("%w: target kind %q", errUnexpectedTargetSemantics, targetKind)
		}
		compiled, err := compileTargetSemantics(requirement, values)
		if err != nil {
			return nil, err
		}
		catalog.byTargetKind[targetKind] = compiled
	}
	missing := make([]string, 0)
	for targetKind := range required {
		if _, ok := catalog.byTargetKind[targetKind]; !ok {
			missing = append(missing, targetKind)
		}
	}
	if len(missing) != 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("%w: target kinds %v", errMissingTargetSemantics, missing)
	}
	for targetKind, entry := range catalog.byTargetKind {
		if entry.dispatchClass != rollbackcontract.DispatchRow {
			continue
		}
		for _, recordType := range entry.admittedRecordTypes {
			current, exists := catalog.defaultRowTargetByRecordType[recordType]
			if !exists || current == "record" {
				catalog.defaultRowTargetByRecordType[recordType] = targetKind
				continue
			}
			if targetKind != "record" && current != targetKind {
				return nil, fmt.Errorf("%w: record type %q has row targets %q and %q", errDuplicateTargetSemantics, recordType, current, targetKind)
			}
		}
	}
	catalog.changeSetBound = compileChangeSetBound(catalog, changeSetBound, changeSetBoundNonRowKinds)
	return catalog, nil
}

func compileChangeSetBound(catalog *TargetSemanticsCatalog, byRecordType map[string][]string, nonRowTargetKinds []string) changeSetBoundCatalog {
	bound := changeSetBoundCatalog{byRecordType: byRecordType, nonRowTargetKinds: sortedUniqueStrings(nonRowTargetKinds)}
	recordTypes := make([]string, 0, len(byRecordType))
	for recordType := range byRecordType {
		recordTypes = append(recordTypes, recordType)
	}
	sort.Strings(recordTypes)
	for _, recordType := range recordTypes {
		bound.targetKinds = append(bound.targetKinds, catalog.rowTargetKinds(recordType)...)
		for _, member := range byRecordType[recordType] {
			bound.recordTypes = append(bound.recordTypes, recordType)
			bound.members = append(bound.members, member)
		}
	}
	bound.targetKinds = sortedUniqueStrings(bound.targetKinds)
	return bound
}

func normalizeTargetRequirement(requirement targetSemanticsRequirement) (targetSemanticsRequirement, error) {
	requirement.TargetKind = strings.TrimSpace(requirement.TargetKind)
	requirement.SourceOwnerID = strings.TrimSpace(requirement.SourceOwnerID)
	requirement.AdmittedRecordTypes = sortedUniqueStrings(requirement.AdmittedRecordTypes)
	requirement.HistoryRecordIDFields = sortedUniqueStrings(requirement.HistoryRecordIDFields)
	if requirement.TargetKind == "" || requirement.SourceOwnerID == "" ||
		(requirement.HistoryValidatorRequired && requirement.DispatchClass != rollbackcontract.DispatchNonRow) ||
		(requirement.DispatchClass != rollbackcontract.DispatchRow && requirement.DispatchClass != rollbackcontract.DispatchNonRow) ||
		(requirement.Addressability != HistorySingleEntry && requirement.Addressability != HistoryNotIndividuallyAddressable) {
		return targetSemanticsRequirement{}, fmt.Errorf("%w: incomplete requirement for target %q", ErrInvalidTargetSemantics, requirement.TargetKind)
	}
	return requirement, nil
}

func compileTargetSemantics(requirement targetSemanticsRequirement, values []targetAdmission) (compiledTargetSemantics, error) {
	if len(values) == 0 {
		return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q", errMissingTargetSemantics, requirement.TargetKind)
	}
	compiled := compiledTargetSemantics{
		sourceOwnerID: requirement.SourceOwnerID,
		dispatchClass: requirement.DispatchClass,
		rowProviders:  map[string]rollbackcontract.RowSourceProvider{},
		rowHistory:    map[string]rowHistoryProjection{},
	}
	if requirement.DispatchClass == rollbackcontract.DispatchNonRow && len(values) > 1 {
		return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q", errDuplicateTargetSemantics, requirement.TargetKind)
	}
	for _, admission := range values {
		if admission.historyProjector == nil {
			return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q history projector", ErrMissingProviderContribution, requirement.TargetKind)
		}
		if admission.sourceOwnerID != requirement.SourceOwnerID || admission.dispatchClass != requirement.DispatchClass || admission.history.isZero() {
			return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q contribution", ErrInvalidTargetSemantics, requirement.TargetKind)
		}
		contract := admission.history.historyContract()
		if contract.addressability != requirement.Addressability ||
			!reflect.DeepEqual(sortedUniqueStrings(contract.recordIDFields), requirement.HistoryRecordIDFields) ||
			(contract.directTargetID != (requirement.DispatchClass == rollbackcontract.DispatchRow)) {
			return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q history contract", ErrInvalidTargetSemantics, requirement.TargetKind)
		}
		if compiled.history.isZero() {
			compiled.history = admission.history
		}
		switch requirement.DispatchClass {
		case rollbackcontract.DispatchRow:
			if admission.recordType == "" || nilDependency(admission.rowProvider) {
				return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q row provider", ErrInvalidTargetSemantics, requirement.TargetKind)
			}
			if _, duplicate := compiled.rowProviders[admission.recordType]; duplicate {
				return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q record type %q", errDuplicateTargetSemantics, requirement.TargetKind, admission.recordType)
			}
			compiled.rowProviders[admission.recordType] = admission.rowProvider
			if admission.snapshotSchemaID == "" {
				return compiledTargetSemantics{}, errInvalidRecordSnapshot
			}
			compiled.rowHistory[admission.recordType] = rowHistoryProjection{schemaID: admission.snapshotSchemaID, project: admission.historyProjector}
		case rollbackcontract.DispatchNonRow:
			if admission.historyReferences == nil {
				return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q history references", ErrInvalidTargetSemantics, requirement.TargetKind)
			}
			if nilDependency(admission.nonRowProvider) {
				return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q non-row provider", ErrInvalidTargetSemantics, requirement.TargetKind)
			}
			if (requirement.HistoryValidatorRequired || admission.historyValidator != nil) && nilDependency(admission.historyValidator) {
				return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q history validator", ErrInvalidTargetSemantics, requirement.TargetKind)
			}
			compiled.historyValidator = admission.historyValidator
			compiled.historyReferences = admission.historyReferences
			compiled.nonRowProvider = admission.nonRowProvider
			compiled.historyProjector = admission.historyProjector
		}
	}
	admitted := make([]string, 0, len(compiled.rowProviders))
	for recordType := range compiled.rowProviders {
		admitted = append(admitted, recordType)
	}
	sort.Strings(admitted)
	if !reflect.DeepEqual(admitted, requirement.AdmittedRecordTypes) {
		return compiledTargetSemantics{}, fmt.Errorf("%w: target kind %q admits %v, want %v", ErrInvalidTargetSemantics, requirement.TargetKind, admitted, requirement.AdmittedRecordTypes)
	}
	compiled.admittedRecordTypes = admitted
	return compiled, nil
}

func sortedUniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, duplicate := seen[value]; duplicate {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
