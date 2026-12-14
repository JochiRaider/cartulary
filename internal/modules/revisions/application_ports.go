package revisions

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrClientTxnConflict     = errors.New("revisions: client transaction conflict")
	ErrIdempotencyNotFound   = errors.New("revisions: idempotency result not found")
	ErrCommandIncidentClosed = errors.New("revisions: command incident closed")
	ErrCommandTargetNotFound = errors.New("revisions: command target not found")
	ErrCommandRoleDenied     = errors.New("revisions: command role denied")
	ErrEnvelopeNotFound      = errors.New("revisions: record envelope not found")
	errEnvelopeLockContended = errors.New("revisions: record envelope lock contended")
)

type ActorID uuid.UUID

func NewActorID(value uuid.UUID) ActorID { return ActorID(value) }

func (actor ActorID) UUID() uuid.UUID { return uuid.UUID(actor) }

type TransactionRunner interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type CommandKind string

const (
	CommandSoftDelete CommandKind = "soft_delete"
	CommandRestore    CommandKind = "restore"
	CommandRollback   CommandKind = "rollback"
)

type CommandAuthorizer interface {
	AuthorizeCommandTx(context.Context, pgx.Tx, uuid.UUID, ActorID, CommandKind) error
}

type IdempotencyKey struct {
	RouteKey    string
	ActorID     ActorID
	ScopeKey    string
	ClientTxnID string
}

type IdempotencyRecord struct {
	RequestHash  []byte
	ResponseJSON []byte
}

type IdempotencyPort interface {
	Get(context.Context, IdempotencyKey) (IdempotencyRecord, error)
	PutSuccessTx(ctx context.Context, tx pgx.Tx, key IdempotencyKey, requestHash []byte, responseJSON []byte) error
}

type RecordEnvelope struct {
	RecordID        uuid.UUID
	IncidentID      uuid.UUID
	RecordType      string
	RowVersion      int64
	CreatedByUserID uuid.UUID
	CreatedAt       time.Time
	UpdatedByUserID uuid.UUID
	UpdatedAt       time.Time
	DeletedAt       *time.Time
	DeletedByUserID *uuid.UUID
}

type EnvelopeLockError struct {
	RecordID uuid.UUID
}

func (err *EnvelopeLockError) Error() string { return errEnvelopeLockContended.Error() }

func (err *EnvelopeLockError) Unwrap() error { return errEnvelopeLockContended }

type RecordEnvelopePort interface {
	LoadEnvelope(context.Context, uuid.UUID) (RecordEnvelope, error)
	LoadEnvelopeTx(context.Context, pgx.Tx, uuid.UUID, bool) (RecordEnvelope, error)
	// LoadEnvelopesTx reads the envelopes of the given records with one read,
	// locking them for update in record order when asked. A record without an
	// envelope is absent from the result.
	LoadEnvelopesTx(context.Context, pgx.Tx, []uuid.UUID, bool) (map[uuid.UUID]RecordEnvelope, error)
	// AdvanceVersionsTx advances the envelope versions of the given distinct
	// records with one write and returns each record's new version; a record
	// without an envelope fails the call with ErrEnvelopeNotFound.
	AdvanceVersionsTx(context.Context, pgx.Tx, []uuid.UUID, uuid.UUID, time.Time) (map[uuid.UUID]int64, error)
	SetDeleteStateTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time, bool) (int64, error)
	LockDestructiveRecordsNowaitTx(context.Context, pgx.Tx, []uuid.UUID) error
}

// RecordEnvelopeTxReader is the narrow source-owner capability needed while
// appending Collaboration consequences inside an existing transaction.
type RecordEnvelopeTxReader interface {
	LoadEnvelopesTx(context.Context, pgx.Tx, []uuid.UUID, bool) (map[uuid.UUID]RecordEnvelope, error)
}

type RecordEnvelopeReader interface {
	LoadEnvelope(context.Context, uuid.UUID) (RecordEnvelope, error)
}

type HistoryQuery struct {
	RecordID uuid.UUID
	Limit    int
	After    *HistoryPosition
}

type HistoryResult struct {
	Record RecordHistoryRecord
	Items  []RecordHistoryItem
	Next   *HistoryPosition
}

type DeleteRestoreCommand struct {
	Actor       ActorID
	RecordID    uuid.UUID
	Request     DeleteRestoreRequest
	RequestHash []byte
	RequestID   string
	effectiveAt time.Time
}

type RollbackCommand struct {
	Actor       ActorID
	RecordID    uuid.UUID
	Request     RollbackRequest
	RequestHash []byte
	RequestID   string
	effectiveAt time.Time
}
