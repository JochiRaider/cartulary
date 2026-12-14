package revisions

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	errMissingHistoryTargetProvider    = errors.New("revisions: missing history target provider")
	errUnexpectedHistoryTargetProvider = errors.New("revisions: unexpected history target provider")
)

// incidentBundleValidationCatalog reuses the immutable catalogs built for the
// rest of the Revisions runtime. Source semantics stay owner-defined;
// generated projections are never treated as truth.
type incidentBundleValidationCatalog struct {
	envelopes IncidentBundleRecordEnvelopeReader
	snapshots *RecordSnapshotCaptureCatalog
	targets   *TargetSemanticsCatalog
}

type IncidentBundleRecordEnvelopeReader interface {
	// RecordTypesTx returns the record type of each requested record whose
	// envelope belongs to the incident, with one read.
	RecordTypesTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]string, error)
	VisitIncidentRecordIDsTx(context.Context, pgx.Tx, uuid.UUID, func(uuid.UUID) error) error
}

func newIncidentBundleValidationCatalog(
	envelopes IncidentBundleRecordEnvelopeReader,
	snapshots *RecordSnapshotCaptureCatalog,
	targets *TargetSemanticsCatalog,
) (*incidentBundleValidationCatalog, error) {
	if envelopes == nil || snapshots == nil || targets == nil {
		return nil, errMissingHistoryTargetProvider
	}
	return &incidentBundleValidationCatalog{
		envelopes: envelopes,
		snapshots: snapshots,
		targets:   targets,
	}, nil
}

func (c *incidentBundleValidationCatalog) validateContract() error {
	if c == nil || c.envelopes == nil || c.snapshots == nil || c.targets == nil ||
		len(c.snapshots.byRecordType) == 0 || len(c.targets.byTargetKind) == 0 {
		return errMissingHistoryTargetProvider
	}
	return nil
}

func (c *incidentBundleValidationCatalog) resolvesTargetKind(targetKind string) bool {
	if c == nil {
		return false
	}
	return c.targets.hasTargetKind(targetKind)
}

// requiresGenericPortableTargetID reports whether a target kind's portable ID
// must use the generic form, because no owner validator describes it.
func (c *incidentBundleValidationCatalog) requiresGenericPortableTargetID(targetKind string) bool {
	if c == nil {
		return true
	}
	entry, ok := c.targets.targetEntry(targetKind)
	return !ok || entry.historyValidator == nil
}

// historyRecordReferences projects the records a portable mutation's history
// names, through its target kind's owner projector.
func (c *incidentBundleValidationCatalog) historyRecordReferences(mutation portableChangeSetMutation, incidentID uuid.UUID) ([]HistoryRecordReference, error) {
	if c == nil {
		return nil, errMissingTargetSemantics
	}
	entry, ok := c.targets.targetEntry(mutation.TargetKind)
	if !ok {
		return nil, errMissingTargetSemantics
	}
	if entry.historyReferences == nil {
		return nil, errMissingTargetSemantics
	}
	// Non-object sides still fail full history admission. Valid object references
	// must be resolved before lower-priority shape or transition checks.
	before, _ := mutation.BeforeValue.(map[string]any)
	after, _ := mutation.AfterValue.(map[string]any)
	references, err := entry.historyReferences(StoredMutation{
		TargetKind: mutation.TargetKind, TargetID: mutation.TargetID, OperationKind: mutation.OperationKind,
		BeforeValue: before, AfterValue: after,
	}, incidentID)
	if err != nil {
		return nil, ErrInvalidTargetSemantics
	}
	return references, nil
}

func (c *incidentBundleValidationCatalog) validateSnapshot(incidentID, recordID uuid.UUID, recordType string, value any) error {
	if c == nil {
		return errMissingHistoryTargetProvider
	}
	if value == nil {
		return nil
	}
	snapshot, ok := value.(map[string]any)
	if !ok {
		return errInvalidRecordSnapshot
	}
	return c.snapshots.validatePersisted(incidentID, recordID, recordType, snapshot)
}

// currentSourceRowsTx reads the current rows of records of one type with one
// owner read. A record the owner does not hold is absent.
func (c *incidentBundleValidationCatalog) currentSourceRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
	recordType string,
) (map[uuid.UUID]map[string]any, error) {
	capture, ok := c.snapshots.byRecordType[recordType]
	if !ok {
		return nil, fmt.Errorf("%w: current row provider", errUnexpectedHistoryTargetProvider)
	}
	return capture.source.SnapshotsTx(ctx, tx, recordIDs)
}

// canonicalHistoryRowMatchesSnapshot compares a canonical retained history
// envelope with the source owner's canonical current-row snapshot.
func canonicalHistoryRowMatchesSnapshot(
	recordID uuid.UUID,
	historyRow map[string]any,
	current map[string]any,
) bool {
	currentRecord, recordOK := current["record"].(map[string]any)
	currentSource, sourceOK := current["source"].(map[string]any)
	if !recordOK || !sourceOK {
		return false
	}
	nestedRecord, recordPresent := historyRow["record"].(map[string]any)
	nestedSource, sourcePresent := historyRow["source"].(map[string]any)
	return recordPresent && sourcePresent &&
		nestedRecord["record_id"] == recordID.String() &&
		sameJSON(nestedRecord, currentRecord) &&
		sameJSON(nestedSource, currentSource)
}
