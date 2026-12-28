package parties

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// ViewSchemaID is the Workbook view schema of the Parties surface.
const ViewSchemaID = policy.ViewSchemaID

// RecordType is the Records type of a Party.
const RecordType = policy.RecordType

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
	// a body that does not decode, a status its route cannot store, another
	// record or incident, or a record that is not a Party.
	ErrInvalidStoredReceipt = errors.New("parties: invalid stored receipt")
	// errNotAdmitted reports a command whose admission did not come from its
	// Admit constructor. No route can build one, so it is an internal error.
	errNotAdmitted = errors.New("parties: command carries no admitted request")
)

// IncidentStateCapability admits a mutation only while its incident is open,
// in the caller's transaction.
type IncidentStateCapability interface {
	RequireOpenTx(context.Context, pgx.Tx, uuid.UUID) error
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

// RevisionCapability is the part of Revisions that Party mutations write
// through: the recorder's snapshot, mutation and live-revision appends, and the
// change set each Workbook request opens. *revisions.Appender satisfies it.
type RevisionCapability interface {
	MutationRevisionRecorder
	AppendChangeSetTx(context.Context, pgx.Tx, revisions.AppendChangeSetParams) (uuid.UUID, error)
}

// RevisionWindowCapability loads the revision window a stale patch is checked
// against. conflicts.RevisionWindowReader satisfies it.
type RevisionWindowCapability interface {
	LoadRevisionWindowTx(context.Context, pgx.Tx, uuid.UUID, int64, int64) ([]conflicttokens.RevisionWindowRow, error)
}

// MutationDependencies are the peer capabilities NewMutationContribution
// requires. Every field must be set. Receipts keeps the receipts of creates and
// patches; KeepSavedReceipts is the receipt store a keep_saved resolution
// records and replays through.
type MutationDependencies struct {
	IncidentState     IncidentStateCapability
	Receipts          ReceiptStore
	RecordEnvelopes   RecordEnvelopeCapability
	Projections       partyprojection.Rows
	Revisions         RevisionCapability
	RevisionWindow    RevisionWindowCapability
	ConflictFields    conflicttokens.FieldResolver
	KeepSavedReceipts conflicttokens.IdempotencyPort
	Collaboration     collaboration.RecordChangedAppender
}

func (d MutationDependencies) validate() error {
	return requireDependencies("parties mutation dependencies", []namedDependency{
		{name: "Incident admission", value: d.IncidentState},
		{name: "Mutation receipts", value: d.Receipts},
		{name: "Record envelopes", value: d.RecordEnvelopes},
		{name: "Projections", value: d.Projections},
		{name: "Revisions/history", value: d.Revisions},
		{name: "Revision window", value: d.RevisionWindow},
		{name: "Conflict fields", value: d.ConflictFields},
		{name: "Keep-saved receipts", value: d.KeepSavedReceipts},
		{name: "Collaboration publication", value: d.Collaboration},
	})
}

// namedDependency is one required constructor dependency and the name its
// error reports.
type namedDependency struct {
	name  string
	value any
}

// requireDependencies fails on the first dependency that is nil, including a
// typed nil inside an interface.
func requireDependencies(scope string, required []namedDependency) error {
	for _, dependency := range required {
		if nilDependency(dependency.value) {
			return fmt.Errorf("%s: %s is required", scope, dependency.name)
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
	ReasonCode mutationreason.Reason
}

// Error returns a fixed message; Field and ReasonCode carry the detail.
func (e *ValidationError) Error() string { return "parties: invalid mutation request" }
