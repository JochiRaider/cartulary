package revisions

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// OperationEffects gives a source owner's own multi-record route the record
// bookkeeping that delete, restore and rollback share, so the route follows
// the same mutation, revision and publication contract without code of its
// own for it. Entities' merge is such a route: beside the two entities it
// commits itself, it rewrites Assessments and changes what other records
// serve (Core 01 REQ-01-191, REQ-01-194, REQ-01-351).
//
// The owner calls, in one transaction: ScopeTx before and after it locks,
// BeginTx under the locks and before its first source write, RefreshTx after
// its last one, and PublishTx once its change set holds every mutation entry.
type OperationEffects struct {
	applier rollbackTransactionalApplier
}

// OperationEffects returns the bookkeeping over the service's own store.
func (s *CommandService) OperationEffects() *OperationEffects {
	return &OperationEffects{applier: newRollbackCoordinator(s.commands).applier}
}

// ScopeTx returns changed with every record whose read model depends on one
// of them directly, in canonical order. Every member belongs to the incident
// and has a source owner. It is the set the operation locks and, read again
// under the locks, the scope BeginTx takes.
func (e *OperationEffects) ScopeTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, changed []uuid.UUID) ([]uuid.UUID, error) {
	return e.applier.projectionScopeTx(ctx, tx, incidentID, changed)
}

// OperationRecords names the records of one operation.
type OperationRecords struct {
	IncidentID uuid.UUID
	// Scope is ScopeTx's result under the operation's locks.
	Scope []uuid.UUID
	// Primary are the records the operation versions, revises and publishes
	// itself.
	Primary []uuid.UUID
	// Affected are the other records whose source the operation writes. Each
	// is committed as rollback commits an affected record: one row version,
	// one revision and one record_changed.
	Affected []uuid.UUID
	Actor    ActorID
	At       time.Time
}

// AffectedRecordChange is one affected record's commit, for the operation's
// mutation entry of that record.
type AffectedRecordChange struct {
	BeforeRowVersion int64
	RowVersion       int64
	BeforeSnapshot   RecordSnapshot
	AfterSnapshot    RecordSnapshot
}

// OperationRun is one operation's use of OperationEffects.
type OperationRun struct {
	applier    rollbackTransactionalApplier
	incidentID uuid.UUID
	scope      []uuid.UUID
	affected   []uuid.UUID
	before     map[uuid.UUID]rollbackAffectedRecordSnapshot
	versions   map[uuid.UUID]int64
	dependents dependentRefresh
	after      *affectedRecordsAfter
}

var errOperationRecords = errors.New("revisions: operation records are not a partition of the scope")

// BeginTx reads what the operation is about to change and advances the row
// version of every affected record. Some served cells are computed live from
// links, so it must run before the operation's first source write.
func (e *OperationEffects) BeginTx(ctx context.Context, tx pgx.Tx, records OperationRecords) (*OperationRun, error) {
	run := &OperationRun{
		applier:    e.applier,
		incidentID: records.IncidentID,
		scope:      canonicalRecordIDs(records.Scope),
		affected:   canonicalRecordIDs(records.Affected),
	}
	primary := canonicalRecordIDs(records.Primary)
	committed := append(slices.Clone(primary), run.affected...)
	if len(run.scope) == 0 || len(canonicalRecordIDs(committed)) != len(committed) {
		return nil, errOperationRecords
	}
	for _, recordID := range committed {
		if !slices.Contains(run.scope, recordID) {
			return nil, errOperationRecords
		}
	}
	var err error
	if len(run.affected) > 0 {
		if run.before, err = e.applier.snapshotRollbackAffectedRecordsTx(ctx, tx, run.affected); err != nil {
			return nil, err
		}
	}
	if run.dependents, err = e.applier.captureDependentsTx(ctx, tx, run.scope, committed...); err != nil {
		return nil, err
	}
	if len(run.affected) > 0 {
		if run.versions, err = e.applier.advanceRollbackAffectedRecordsTx(ctx, tx, records.Actor, run.affected, records.At); err != nil {
			return nil, err
		}
	}
	return run, nil
}

// RefreshTx runs after the operation's last source write. It brings the read
// model of the whole scope in line with the sources and returns each affected
// record's change by record.
func (r *OperationRun) RefreshTx(ctx context.Context, tx pgx.Tx) (map[uuid.UUID]AffectedRecordChange, error) {
	if err := r.applier.refreshProjectionsTx(ctx, tx, r.incidentID, r.scope); err != nil {
		return nil, err
	}
	changes := make(map[uuid.UUID]AffectedRecordChange, len(r.affected))
	if len(r.affected) == 0 {
		return changes, nil
	}
	after, err := r.applier.captureAffectedRecordsAfterTx(ctx, tx, r.affected, r.before)
	if err != nil {
		return nil, err
	}
	r.after = &after
	for _, recordID := range r.affected {
		changes[recordID] = AffectedRecordChange{
			BeforeRowVersion: r.versions[recordID] - 1,
			RowVersion:       r.versions[recordID],
			BeforeSnapshot:   r.before[recordID].captured,
			AfterSnapshot:    after.snapshots[recordID],
		}
	}
	return changes, nil
}

// PublishTx appends each affected record's revision and record_changed, then
// publishes every other scope member whose served fields the operation
// changed, at its unchanged row version. The change set must already hold
// every mutation entry: publication ordinals are read from them.
func (r *OperationRun) PublishTx(ctx context.Context, tx pgx.Tx, changeSetID uuid.UUID) error {
	if len(r.affected) > 0 {
		if r.after == nil {
			return errors.New("revisions: operation published before its refresh")
		}
		if _, err := r.applier.appendAffectedRecordRevisionsTx(ctx, tx, r.affected, changeSetID, r.before, r.versions, *r.after); err != nil {
			return err
		}
	}
	return r.applier.publishDependentChangesTx(ctx, tx, changeSetID, r.dependents)
}
