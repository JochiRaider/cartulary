package parties

import (
	"time"

	"github.com/google/uuid"
)

// CreateCommand is one admitted Workbook Party create in an incident.
type CreateCommand struct {
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	Admission   CreateAdmission
	RequestID   string
	Now         time.Time
}

// PatchCommand is one admitted Workbook Party patch of a record.
type PatchCommand struct {
	ActorUserID uuid.UUID
	RecordID    uuid.UUID
	Admission   PatchAdmission
	RequestID   string
	Now         time.Time
}

// MutationOutcome says what a mutation did.
type MutationOutcome string

// The mutation outcomes. A replay returns the committed result of an earlier
// request with MutationReplayed.
const (
	MutationCreated   MutationOutcome = "created"
	MutationReused    MutationOutcome = "reused"
	MutationUpdated   MutationOutcome = "updated"
	MutationKeptSaved MutationOutcome = "kept_saved"
	MutationReplayed  MutationOutcome = "replayed"
)

// MutationResult is the state a mutation committed or replayed. ChangeSetID is
// nil for keep_saved. ChangedFieldKeys lists the changed view cells; it is
// empty for a reuse, keep_saved or a replay.
type MutationResult struct {
	Outcome          MutationOutcome
	Row              map[string]any
	IncidentID       uuid.UUID
	RecordID         uuid.UUID
	ChangeSetID      *uuid.UUID
	RowVersion       int64
	ChangedFieldKeys []string
}

// RowVersionConflictError reports a patch whose base row version cannot be
// compared with the current one: a base ahead of the current version, or a
// revision window Revisions cannot supply.
type RowVersionConflictError struct {
	RecordID          uuid.UUID
	BaseRowVersion    int64
	CurrentRowVersion int64
}

// Error returns a fixed message; the fields carry the detail.
func (e *RowVersionConflictError) Error() string {
	return "parties: row version conflict"
}

// SameFieldConflictError reports a stale patch that changes a field changed
// since its base row version.
type SameFieldConflictError struct {
	Conflict SameFieldConflict
}

// Error returns a fixed message; Conflict carries the detail.
func (e *SameFieldConflictError) Error() string {
	return "parties: same field conflict"
}

// OptionalConflictValue is a conflict value that may be absent.
type OptionalConflictValue struct {
	Present bool
	Value   any
}

// SameFieldConflict describes one same-field conflict: the signed token, the
// field and its resolution class, the base and current row versions, the
// client, server and base values, who last saved the field and when, and an
// optional suggested merge.
type SameFieldConflict struct {
	ConflictToken           string
	RecordID                uuid.UUID
	FieldKey                string
	ConflictResolutionClass string
	BaseRowVersion          int64
	CurrentRowVersion       int64
	ClientValue             any
	ServerValue             any
	BaseValue               OptionalConflictValue
	ServerUpdatedBy         uuid.UUID
	ServerUpdatedAt         time.Time
	SuggestedMergedValue    OptionalConflictValue
}
