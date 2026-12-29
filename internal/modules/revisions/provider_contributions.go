package revisions

import (
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type SourceOwnerModule string

const (
	SourceOwnerArtifacts      SourceOwnerModule = "artifacts"
	SourceOwnerAssessments    SourceOwnerModule = "assessments"
	SourceOwnerEntities       SourceOwnerModule = "entities"
	SourceOwnerEvidence       SourceOwnerModule = "evidence"
	SourceOwnerIndicators     SourceOwnerModule = "indicators"
	SourceOwnerLinks          SourceOwnerModule = "links"
	SourceOwnerParties        SourceOwnerModule = "parties"
	SourceOwnerTasksDecisions SourceOwnerModule = "tasksdecisions"
	SourceOwnerTimeline       SourceOwnerModule = "timeline"
)

var (
	errDuplicateProviderContribution  = errors.New("revisions: duplicate provider contribution")
	ErrMissingProviderContribution    = errors.New("revisions: missing provider contribution")
	errUnexpectedProviderContribution = errors.New("revisions: unexpected provider contribution")
)

type ProviderContribution struct {
	SourceOwnerModule SourceOwnerModule
	Records           []RecordProviderContribution
	NonRowTargets     []NonRowProviderContribution
}

type RecordVariant struct {
	Kind  string
	Value string
}

type RecordViewRouteContribution struct {
	ContributionID string
	Variant        *RecordVariant
	ViewSchemaIDs  []string
}

// WholeRowRestore is a source owner's statement on restoring one retained
// revision of its record type as a whole row, the row_restore rollback target.
type WholeRowRestore uint8

const (
	// WholeRowRestoreLegal admits the restore. It is the zero value.
	WholeRowRestoreLegal WholeRowRestore = iota
	// WholeRowRestoreNotLegal withholds it: history offers neither a revision
	// number nor the row_restore action for the record type, and the route
	// refuses the selector. The owner's row provider still applies inverses in
	// the history_entry and change_set scopes.
	WholeRowRestoreNotLegal
)

type RecordProviderContribution struct {
	SourceOwnerModule      SourceOwnerModule
	RecordType             string
	SnapshotSchemaID       string
	ValidateSnapshotSource SnapshotSourceValidator
	HistoryProjector       historycontract.Projector
	// HistoryTargetKinds are source-owner-declared change-set mutation target
	// kinds that resolve to this record provider. An empty set admits the
	// record type itself. The generic "record" target remains a Revisions
	// envelope target and is not repeated by source owners.
	HistoryTargetKinds  []string
	DeleteRestoreSource deleterestorecontract.DeleteRestoreSource
	RowRollbackProvider rollbackcontract.RowSourceProvider
	WholeRowRestore     WholeRowRestore
	// ChangeSetBoundMembers names the members of the record type's snapshot
	// source whose values change only with the whole change set that changed
	// them. A change set that changed one on any record reverses in no smaller
	// scope, and a whole-row restore reaches no revision that holds another
	// value for one than the record's newest revision. Most record types bind
	// none.
	ChangeSetBoundMembers []string
	RecordViewRoutes      []RecordViewRouteContribution
}

type NonRowProviderContribution struct {
	SourceOwnerModule SourceOwnerModule
	TargetKind        string
	HistoryFacet      HistoryFacet
	HistoryValidator  HistoryValidator
	HistoryReferences HistoryReferenceProjector
	HistoryProjector  historycontract.Projector
	RollbackProvider  rollbackcontract.NonRowTargetProvider
	// ChangeSetBound declares that a change set which holds a mutation of the
	// target kind reverses only as a whole: no entry of it, of this kind or
	// of another, reverses alone (Core 02 REQ-02-265). Most target kinds do
	// not bind their change sets.
	ChangeSetBound bool
}

// HistoryValidator is the pure source-owner admission boundary for retained
// non-row mutation values. Implementations must not query or mutate state.
type HistoryValidator interface {
	ValidateHistoryMutation(StoredMutation) error
}

// HistoryReferenceProjector selects the source owner's complete retained record
// references, independently of public history associations and value admission.
type HistoryReferenceProjector func(StoredMutation, uuid.UUID) ([]HistoryRecordReference, error)

type HistoryRecordReference struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
}

func buildDeleteRestoreSourceCatalog(contributions []ProviderContribution) (*DeleteRestoreSourceCatalog, error) {
	snapshotRequirements, err := currentSnapshotSchemaRequirements()
	if err != nil {
		return nil, err
	}
	targetRequirements, err := currentTargetSemanticsRequirements()
	if err != nil {
		return nil, err
	}
	return buildDeleteRestoreSourceCatalogForRequirements(contributions, snapshotRequirements, targetRequirements)
}

func buildDeleteRestoreSourceCatalogForRequirements(
	contributions []ProviderContribution,
	snapshotRequirements []snapshotSchemaRequirement,
	targetRequirements []targetSemanticsRequirement,
) (*DeleteRestoreSourceCatalog, error) {
	requiredRecords := make(map[string]snapshotSchemaRequirement, len(snapshotRequirements))
	requiredNonRows := make(map[string]targetSemanticsRequirement)
	requiredOwners := map[SourceOwnerModule]struct{}{}
	for _, requirement := range snapshotRequirements {
		if requirement.RecordType == "" || requirement.SourceOwner == "" || requirement.SnapshotSchemaID == "" {
			return nil, fmt.Errorf("%w: invalid snapshot requirement", errUnexpectedProviderContribution)
		}
		if _, duplicate := requiredRecords[requirement.RecordType]; duplicate {
			return nil, fmt.Errorf("%w: record type %q", errDuplicateProviderContribution, requirement.RecordType)
		}
		requiredRecords[requirement.RecordType] = requirement
		requiredOwners[requirement.SourceOwner] = struct{}{}
	}
	for _, requirement := range targetRequirements {
		if requirement.DispatchClass != rollbackcontract.DispatchNonRow {
			continue
		}
		owner := SourceOwnerModule(requirement.SourceOwnerID)
		if requirement.TargetKind == "" || owner == "" {
			return nil, fmt.Errorf("%w: invalid non-row target requirement", errUnexpectedProviderContribution)
		}
		if _, duplicate := requiredNonRows[requirement.TargetKind]; duplicate {
			return nil, fmt.Errorf("%w: target kind %q", errDuplicateProviderContribution, requirement.TargetKind)
		}
		requiredNonRows[requirement.TargetKind] = requirement
		requiredOwners[owner] = struct{}{}
	}

	seenOwners := map[SourceOwnerModule]struct{}{}
	seenRecords := map[string]struct{}{}
	seenNonRows := map[string]struct{}{}
	deleteRestore := make([]deleteRestoreSourceRegistration, 0, len(requiredRecords))
	for _, contribution := range contributions {
		owner := contribution.SourceOwnerModule
		if _, required := requiredOwners[owner]; !required || owner == "" {
			return nil, fmt.Errorf("%w: source owner %q", errUnexpectedProviderContribution, owner)
		}
		if _, exists := seenOwners[owner]; exists {
			return nil, fmt.Errorf("%w: source owner %q", errDuplicateProviderContribution, owner)
		}
		seenOwners[owner] = struct{}{}

		for _, record := range contribution.Records {
			if record.SourceOwnerModule != owner {
				return nil, fmt.Errorf("%w: record type %q declares owner %q in module contribution %q", errUnexpectedProviderContribution, record.RecordType, record.SourceOwnerModule, owner)
			}
			requirement, required := requiredRecords[record.RecordType]
			if !required || requirement.SourceOwner != owner || requirement.SnapshotSchemaID != record.SnapshotSchemaID {
				return nil, fmt.Errorf("%w: record type %q owned by %q", errUnexpectedProviderContribution, record.RecordType, owner)
			}
			if _, duplicate := seenRecords[record.RecordType]; duplicate {
				return nil, fmt.Errorf("%w: record type %q", errDuplicateProviderContribution, record.RecordType)
			}
			seenRecords[record.RecordType] = struct{}{}
			seenTargetKinds := map[string]struct{}{}
			for _, targetKind := range record.HistoryTargetKinds {
				if targetKind == "" {
					return nil, fmt.Errorf("%w: record type %q has an empty history target kind", errUnexpectedProviderContribution, record.RecordType)
				}
				if _, duplicate := seenTargetKinds[targetKind]; duplicate {
					return nil, fmt.Errorf("%w: record type %q repeats history target kind %q", errDuplicateProviderContribution, record.RecordType, targetKind)
				}
				seenTargetKinds[targetKind] = struct{}{}
			}
			deleteRestore = append(deleteRestore, deleteRestoreSourceRegistration{RecordType: record.RecordType, Source: record.DeleteRestoreSource})
		}
		for _, target := range contribution.NonRowTargets {
			if target.SourceOwnerModule != owner {
				return nil, fmt.Errorf("%w: target kind %q declares owner %q in module contribution %q", errUnexpectedProviderContribution, target.TargetKind, target.SourceOwnerModule, owner)
			}
			requirement, required := requiredNonRows[target.TargetKind]
			if !required || SourceOwnerModule(requirement.SourceOwnerID) != owner {
				return nil, fmt.Errorf("%w: target kind %q owned by %q", errUnexpectedProviderContribution, target.TargetKind, owner)
			}
			if _, duplicate := seenNonRows[target.TargetKind]; duplicate {
				return nil, fmt.Errorf("%w: target kind %q", errDuplicateProviderContribution, target.TargetKind)
			}
			seenNonRows[target.TargetKind] = struct{}{}
		}
	}

	missing := make([]string, 0)
	for owner := range requiredOwners {
		if _, exists := seenOwners[owner]; !exists {
			missing = append(missing, "source-owner:"+string(owner))
		}
	}
	for recordType := range requiredRecords {
		if _, exists := seenRecords[recordType]; !exists {
			missing = append(missing, "record-type:"+recordType)
		}
	}
	for targetKind := range requiredNonRows {
		if _, exists := seenNonRows[targetKind]; !exists {
			missing = append(missing, "target-kind:"+targetKind)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("%w: %v", ErrMissingProviderContribution, missing)
	}

	recordTypes := make([]string, 0, len(requiredRecords))
	for recordType := range requiredRecords {
		recordTypes = append(recordTypes, recordType)
	}
	sort.Strings(recordTypes)
	deleteRestoreCatalog, err := newDeleteRestoreSourceCatalog(recordTypes, deleteRestore...)
	if err != nil {
		return nil, fmt.Errorf("build delete/restore provider catalog: %w", err)
	}
	return deleteRestoreCatalog, nil
}

// NewDeleteRestoreSourceCatalogFromContributions projects the source-owner
// snapshot adapters needed by delete/restore and live-material reconstruction.
// Rollback dispatch remains exclusively in TargetSemanticsCatalog.
func NewDeleteRestoreSourceCatalogFromContributions(contributions []ProviderContribution) (*DeleteRestoreSourceCatalog, error) {
	return buildDeleteRestoreSourceCatalog(contributions)
}
