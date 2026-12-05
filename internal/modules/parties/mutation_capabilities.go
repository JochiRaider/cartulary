package parties

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// ViewSchemaID is the Workbook view schema of the Parties surface.
const ViewSchemaID = "cartulary.view.parties.v1"

var (
	// ErrPartyNotFound reports a target the caller may not learn about: a
	// record that is not a Party, or conflict claims that name another view or
	// a field Workbook cannot write. Callers answer it exactly as they answer a
	// missing record.
	ErrPartyNotFound = errors.New("parties: party not found")
	// ErrClientTxnConflict reports a client transaction ID reused for a
	// different request.
	ErrClientTxnConflict = errors.New("parties: client transaction conflict")
	// ErrInvalidStoredReceipt reports a stored receipt that cannot be replayed:
	// another route kind, a malformed result, an outcome outside the closed
	// set, another incident, or a record that is not a Party.
	ErrInvalidStoredReceipt = errors.New("parties: invalid stored receipt")
)

// IdempotencyKey scopes one stored receipt: the route, the actor, the scope
// (incident and view for a create, the record for a patch or conflict
// resolution) and the client transaction ID.
type IdempotencyKey struct {
	RouteKey    string
	ActorUserID uuid.UUID
	ScopeKey    string
	ClientTxnID string
}

// StoredMutationKind tags a stored receipt with the route that stored it.
type StoredMutationKind string

// The stored receipt kinds. A reuse stores a create receipt.
const (
	StoredMutationCreate StoredMutationKind = "create"
	StoredMutationPatch  StoredMutationKind = "patch"
)

// StoredRowMutationResult is the committed receipt of one create or patch.
// It is the only replay authority (REQ-01-669): the incident comes from the
// immutable Records envelope, and a replay publishes nothing, so it carries
// no changed-field keys.
type StoredRowMutationResult struct {
	Outcome      MutationOutcome
	ViewSchemaID string
	RecordID     uuid.UUID
	ChangeSetID  uuid.UUID
	RowVersion   int64
	Row          map[string]any
}

// StoredMutationResult is a closed operation-tagged union. Application
// adapters can construct only create and patch replay results.
type StoredMutationResult struct {
	kind StoredMutationKind
	row  StoredRowMutationResult
}

// NewStoredCreateResult tags result as a create receipt.
func NewStoredCreateResult(result StoredRowMutationResult) StoredMutationResult {
	return StoredMutationResult{kind: StoredMutationCreate, row: result}
}

// NewStoredPatchResult tags result as a patch receipt.
func NewStoredPatchResult(result StoredRowMutationResult) StoredMutationResult {
	return StoredMutationResult{kind: StoredMutationPatch, row: result}
}

// Kind reports the receipt kind, or the empty kind for the zero value.
func (r StoredMutationResult) Kind() StoredMutationKind { return r.kind }

// RowMutationResult returns the row result, or false for the zero value.
func (r StoredMutationResult) RowMutationResult() (StoredRowMutationResult, bool) {
	if r.kind != StoredMutationCreate && r.kind != StoredMutationPatch {
		return StoredRowMutationResult{}, false
	}
	return r.row, true
}

// IncidentStateCapability admits a mutation only while its incident is open,
// in the caller's transaction.
type IncidentStateCapability interface {
	RequireOpenTx(context.Context, pgx.Tx, uuid.UUID) error
}

// IdempotencyCapability loads and stores receipts. Get reports false when the
// key has no receipt, and fails with ErrClientTxnConflict when the receipt was
// stored for another request hash. PutTx stores a receipt in the mutation's
// transaction.
type IdempotencyCapability interface {
	Get(context.Context, IdempotencyKey, []byte) (StoredMutationResult, bool, error)
	PutTx(context.Context, pgx.Tx, IdempotencyKey, []byte, StoredMutationResult) error
}

// RecordInserter creates the Records envelope for a new Party in the caller's
// transaction. Workbook and Imports share it through the one create body.
type RecordInserter interface {
	InsertTx(context.Context, pgx.Tx, records.InsertParams) (uuid.UUID, error)
}

// RecordEnvelopeCapability is the part of Records that Party mutations use:
// insert an envelope, advance its row version, load it for a replay, and
// classify a target under lock.
type RecordEnvelopeCapability interface {
	RecordInserter
	AdvanceVersionTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) (int64, error)
	LoadEnvelope(context.Context, uuid.UUID) (recordenvelope.Envelope, error)
	ClassifyTargetTx(context.Context, pgx.Tx, uuid.UUID, records.TargetLock) (recordenvelope.Envelope, error)
}

// RevisionCapability is the part of Revisions that Party mutations use:
// snapshots, change sets and their mutations, live revisions, and the revision
// window a stale patch is checked against.
type RevisionCapability interface {
	CaptureRecordSnapshotTx(context.Context, pgx.Tx, uuid.UUID) (revisions.RecordSnapshot, error)
	AppendChangeSetTx(context.Context, pgx.Tx, revisions.AppendChangeSetParams) (uuid.UUID, error)
	AppendRecordMutationTx(context.Context, pgx.Tx, revisions.AppendRecordMutationParams) error
	AppendLiveRevisionTx(context.Context, pgx.Tx, revisions.LiveRevisionInput) error
	LoadRevisionWindowTx(context.Context, pgx.Tx, uuid.UUID, int64, int64) ([]conflicttokens.RevisionWindowRow, error)
}

// KeepSavedResult is the Party outcome of a keep_saved resolution: whether it
// replayed a stored receipt, and the record and its current row. IncidentID
// and RowVersion may be zero; the facade then takes the incident from the
// Records envelope and the row version from Row.
type KeepSavedResult struct {
	Replayed   bool
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	RowVersion int64
	Row        map[string]any
}

// KeepSavedCapability keeps generic Revisions replay mechanics behind an
// application boundary and returns only Party-semantic state.
type KeepSavedCapability interface {
	KeepSaved(
		context.Context,
		conflicttokens.TransactionRunner,
		conflicttokens.Command,
		conflicttokens.TargetLoader,
	) (KeepSavedResult, error)
}

// MutationDependencies are the peer capabilities NewMutationContribution
// requires. Every field must be set.
type MutationDependencies struct {
	IncidentState   IncidentStateCapability
	Idempotency     IdempotencyCapability
	RecordEnvelopes RecordEnvelopeCapability
	Projections     partyprojection.Rows
	Revisions       RevisionCapability
	ConflictFields  conflicttokens.FieldResolver
	KeepSaved       KeepSavedCapability
	Collaboration   collaboration.RecordChangedAppender
}

func (d MutationDependencies) validate() error {
	required := []struct {
		name  string
		value any
	}{
		{name: "Incident admission", value: d.IncidentState},
		{name: "Route idempotency", value: d.Idempotency},
		{name: "Record envelopes", value: d.RecordEnvelopes},
		{name: "Projections", value: d.Projections},
		{name: "Revisions/history", value: d.Revisions},
		{name: "Conflict fields", value: d.ConflictFields},
		{name: "Keep-saved resolution", value: d.KeepSaved},
		{name: "Collaboration publication", value: d.Collaboration},
	}
	for _, dependency := range required {
		if nilDependency(dependency.value) {
			return fmt.Errorf("parties mutation dependencies: %s is required", dependency.name)
		}
	}
	return nil
}

func nilDependency(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}

// ValidationError reports an admitted request the facade rejects, such as a
// patch with no effective change. Field and ReasonCode name the failure, and
// Workbook chooses the public response.
type ValidationError struct {
	Field      string
	ReasonCode string
}

// Error returns a fixed message; Field and ReasonCode carry the detail.
func (e *ValidationError) Error() string { return "parties: invalid mutation request" }
