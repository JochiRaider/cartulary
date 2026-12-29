package rollbackcontract

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrTargetNotFound            = errors.New("rollback provider: target not found")
	ErrStaleTarget               = errors.New("rollback provider: stale target")
	ErrTargetNotReversible       = errors.New("rollback provider: target not reversible")
	ErrEntityIdentifierConflict  = errors.New("rollback provider: active entity identifier conflict")
	ErrPartyExactMatchKeyClaimed = errors.New("rollback provider: Party exact-match key claimed")
	ErrDependentLaterChanges     = errors.New("rollback provider: dependent later changes")
)

type TargetReference struct {
	TargetKind string
	TargetID   string
}

type DispatchClass string

const (
	DispatchRow    DispatchClass = "row"
	DispatchNonRow DispatchClass = "non_row"
)

type SiblingTarget struct {
	TargetReference
	SequenceNo    int
	DispatchClass DispatchClass
}

// NonRowTarget is one retained non-row entry that Revisions asks its owner to
// describe or to reverse. Revisions decides first which entries rollback
// reverses at all, and hands an owner none that a rollback request appended:
// no provider reverses an inverse.
type NonRowTarget struct {
	IncidentID    uuid.UUID
	ChangeSetID   uuid.UUID
	SequenceNo    int
	TargetKind    string
	TargetID      string
	OperationKind string
	BeforeValue   map[string]any
	AfterValue    map[string]any
}

// DescribeTargetsRequest asks a non-row owner to describe targets against
// current state without changing it.
type DescribeTargetsRequest struct {
	// AddressedRecordID is the record the rollback route addresses, or
	// uuid.Nil when the description answers a question about the whole
	// change set.
	AddressedRecordID uuid.UUID
	// ChangeSet lists every mutation of the targets' change set, the targets
	// included. A target's siblings are the entries with another SequenceNo.
	ChangeSet []SiblingTarget
	Targets   []NonRowTarget
}

// DescribeResult answers one target of a DescribeTargetsRequest.
type DescribeResult struct {
	// Descriptor is set as far as the owner could describe the target, also
	// when Err is set.
	Descriptor TargetDescriptor
	// Err is the precondition the target meets, if any.
	Err error
}

type TargetDescriptor struct {
	// AffectedRecordIDs names every record whose row state the target's
	// inverse reads or whose history it changes: exactly the records the
	// mutation's history association names. A whole-change-set rollback locks
	// the records of the stored associations before any description, and
	// fails as stale when its descriptions name other records.
	AffectedRecordIDs     []uuid.UUID
	SingleEntryCompanions []TargetReference
	// RequiresWholeChangeSetWith names row mutations of the target's change
	// set that reverse only with the whole change set because of this
	// target. An owner that binds every change set holding its target kind
	// declares that once instead, on its contribution.
	RequiresWholeChangeSetWith []TargetReference
	// LiveReferenceRecordIDs names the records that hold an end of a live
	// reference of the owner's kind once the target's inverse is applied:
	// both endpoints of a link it leaves live, or the record a resolution it
	// restores names. An inverse that leaves nothing live names none. The
	// names come from the retained value the inverse writes, so they do not
	// depend on current state. A rollback is refused when one of these
	// records would admit no live reference once every inverse is applied
	// (ReferenceClosureProvider).
	LiveReferenceRecordIDs []uuid.UUID
}

// ApplyInversesRequest asks a non-row owner to reverse the mutations of
// distinct targets of one kind.
type ApplyInversesRequest struct {
	ActorUserID uuid.UUID
	Now         time.Time
	Targets     []NonRowTarget
}

type ApplyInverseResult struct {
	AffectedRecordIDs []uuid.UUID
	BeforeValue       map[string]any
	AfterValue        map[string]any
}

// NonRowTargetProvider reverses non-row targets. A change-set rollback keeps
// the order of two inverses only when they may interact: same target, a row
// whose record one names, or two kinds of one source owner that name a common
// record; it may apply others in any order. An inverse therefore reads and
// writes only its own kind's state and the rows of the records its descriptor
// names, and an owner relates two of its kinds only through a record both
// name.
type NonRowTargetProvider interface {
	// DescribeTargetsTx returns one result per target, in target order. Its
	// error is for a failure that is not one target's precondition, such as a
	// failed read.
	DescribeTargetsTx(ctx context.Context, tx pgx.Tx, request DescribeTargetsRequest) ([]DescribeResult, error)
	// ApplyInversesTx reverses each target's mutation with the effect of
	// reversing them one at a time in target order, and returns one result
	// per target. It first checks that each target is still current, as
	// DescribeTargetsTx does. When more than one target fails, the error
	// reported is the first failure in target order within the phase (read,
	// check or write) that fails first.
	ApplyInversesTx(ctx context.Context, tx pgx.Tx, request ApplyInversesRequest) ([]ApplyInverseResult, error)
}

type RestoreRequest struct {
	RecordID       uuid.UUID
	ActorUserID    uuid.UUID
	Now            time.Time
	NextRowVersion int64
	RetainedValue  map[string]any
}

// RowSourceProvider restores the source rows of one record type from retained
// rollback values.
type RowSourceProvider interface {
	ValidateRollbackValue(value map[string]any) error
	// RestoreRowsTx applies the requests, which name distinct records, with
	// the effect of applying them one at a time in the given order. When more
	// than one request fails, the error reported is the first failure in that
	// order within the phase (read, check or write) that fails first.
	RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []RestoreRequest) error
}

// ReferenceClosureRecord is one record that a rollback's inverses leave a live
// reference to.
type ReferenceClosureRecord struct {
	RecordID uuid.UUID
	// RetainedValue is the retained value the same rollback restores the
	// record's row from, or nil when the rollback leaves the row as it is.
	RetainedValue map[string]any
}

// ReferenceClosureProvider is implemented only by row owners whose records
// can be in a state that admits no live reference from another record, as a
// merged Host or Identity is. Each referencing owner names the records its
// inverses leave live references to (TargetDescriptor.LiveReferenceRecordIDs),
// and Revisions refuses a rollback that would leave one of them closed.
type ReferenceClosureProvider interface {
	// ClosedToLiveReferencesTx returns which of the records, all of the
	// provider's record type, admit no live reference: a record with a
	// retained value as the restore of that value leaves it, and any other
	// as it is stored. A record without a source row is not returned.
	ClosedToLiveReferencesTx(ctx context.Context, tx pgx.Tx, records []ReferenceClosureRecord) ([]uuid.UUID, error)
}

// RestoreColumns turns the parameters of one restore statement per record
// into one array per parameter, for a statement that reads them with unnest:
// element i of array k is parameter k of row i. Each element keeps its Go
// value, so it binds exactly as the scalar parameter it replaces. Every row
// must have the same width.
func RestoreColumns(rows [][]any) ([]any, error) {
	if len(rows) == 0 {
		return nil, errors.New("rollback provider: no restore rows")
	}
	width := len(rows[0])
	columns := make([]any, width)
	for column := range width {
		values := make([]any, len(rows))
		for row, params := range rows {
			if len(params) != width {
				return nil, errors.New("rollback provider: restore rows differ in width")
			}
			values[row] = params[column]
		}
		columns[column] = values
	}
	return columns, nil
}

// KeyDisjointRuns splits requests 0 to n-1, in order, into consecutive runs
// [start, end) in which no key appears twice. keys(i) lists the unique-index
// entries request i holds before or after its write. No two writes of a run
// contend for one entry, so writing a run with one statement per operation
// has the effect of writing its requests one at a time in order.
func KeyDisjointRuns(n int, keys func(int) []string) [][2]int {
	var runs [][2]int
	start := 0
	held := map[string]struct{}{}
	for index := range n {
		requestKeys := keys(index)
		for _, key := range requestKeys {
			if _, taken := held[key]; taken {
				runs = append(runs, [2]int{start, index})
				start = index
				clear(held)
				break
			}
		}
		for _, key := range requestKeys {
			held[key] = struct{}{}
		}
	}
	if n > start {
		runs = append(runs, [2]int{start, n})
	}
	return runs
}

type IdentifierClaimRestoreRequest struct {
	IncidentID        uuid.UUID
	AffectedRecordIDs []uuid.UUID
	Records           []IdentifierClaimRestoreRecord
}

type IdentifierClaimRestoreRecord struct {
	RecordID      uuid.UUID
	RetainedValue map[string]any
}

// IdentifierClaimRestoreProvider is implemented only by row owners whose
// rollback changes active exact identifiers. Revisions coordinates these
// derived-claim preparations around the complete rollback effect sequence.
type IdentifierClaimRestoreProvider interface {
	PrepareIdentifierClaimRestoreTx(context.Context, pgx.Tx, IdentifierClaimRestoreRequest) error
	FinalizeIdentifierClaimRestoreTx(context.Context, pgx.Tx, []uuid.UUID) error
}

// IdentifierClaimNonRowProvider is implemented by a non-row owner when an
// inverse can change the active exact-identifier set of one owning record. A
// nil record ID means that the specific inverse has no active-claim effect.
type IdentifierClaimNonRowProvider interface {
	IdentifierClaimRecordTx(context.Context, pgx.Tx, NonRowTarget) (uuid.UUID, error)
}
