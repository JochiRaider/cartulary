package parties

import (
	"crypto/sha256"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

const (
	maxPatchChanges                  = 32
	workbookCreateOperation          = "workbook.rows.create"
	workbookPatchOperation           = "workbook.records.patch"
	workbookConflictResolveOperation = "workbook.records.conflicts.resolve"
)

// ConflictClaims are the verified claims of a conflict token: the record, the
// view and field in conflict, and the row version the conflict was raised at.
type ConflictClaims struct {
	RecordID          uuid.UUID
	ViewSchemaID      string
	FieldKey          string
	CurrentRowVersion int64
}

// AdmissionError is Party's transport-neutral closed validation failure.
// Workbook alone selects the public status, code, message, and detail shape.
type AdmissionError struct {
	Field          string
	ReasonCode     mutationreason.Reason
	requestedCount int
	maxCount       int
	hasLimit       bool
}

// Error returns a fixed message; Field and ReasonCode carry the detail.
func (e *AdmissionError) Error() string { return "parties: invalid mutation admission" }

// Limit returns the requested and maximum counts of a failure over a size
// limit, or false for any other failure.
func (e *AdmissionError) Limit() (requestedCount int, maxCount int, ok bool) {
	if e == nil || !e.hasLimit {
		return 0, 0, false
	}
	return e.requestedCount, e.maxCount, true
}

// CreateAdmission is an immutable admitted Party create request. Its field
// values and owner-derived request hash are intentionally inaccessible to
// callers outside Parties.
type CreateAdmission struct {
	admitted    bool
	clientTxnID string
	values      map[string]policy.Value
	requestHash [sha256.Size]byte
}

// ClientTransactionID returns the admitted client transaction ID.
func (a CreateAdmission) ClientTransactionID() string { return a.clientTxnID }

// PatchAdmission is an immutable field-key-sorted Party patch request.
type PatchAdmission struct {
	admitted       bool
	operationID    string
	baseRowVersion int64
	clientTxnID    string
	changes        []patchChange
	requestHash    [sha256.Size]byte
}

// ClientTransactionID returns the admitted client transaction ID.
func (a PatchAdmission) ClientTransactionID() string { return a.clientTxnID }

type patchChange struct {
	fieldKey string
	value    policy.Value
}

// ConflictResolveAdmission is an immutable admitted Party resolution request.
type ConflictResolveAdmission struct {
	admitted       bool
	conflictToken  string
	resolutionKind string
	clientTxnID    string
	claims         ConflictClaims
	patch          *PatchAdmission
	resolvedValue  any
	requestHash    [sha256.Size]byte
}

// ClientTransactionID returns the admitted client transaction ID.
func (a ConflictResolveAdmission) ClientTransactionID() string { return a.clientTxnID }

func invalidMutationPayload(field string, reasonCode mutationreason.Reason) *AdmissionError {
	return &AdmissionError{Field: field, ReasonCode: reasonCode}
}

func invalidMutationLimit(field string, reasonCode mutationreason.Reason, requestedCount int, maxCount int) *AdmissionError {
	return &AdmissionError{
		Field: field, ReasonCode: reasonCode,
		requestedCount: requestedCount, maxCount: maxCount, hasLimit: true,
	}
}
