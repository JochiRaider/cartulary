package revisions

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrRollbackTargetNotFound     = errors.New("revisions: rollback target not found")
	ErrRollbackPreconditionFailed = errors.New("revisions: rollback precondition failed")
)

type RollbackPreconditionError struct {
	ReasonCode string
}

func (e *RollbackPreconditionError) Error() string {
	return ErrRollbackPreconditionFailed.Error()
}

func (e *RollbackPreconditionError) Unwrap() error {
	return ErrRollbackPreconditionFailed
}

type rollbackRecordChange struct {
	RecordID         uuid.UUID
	RowVersion       int64
	ChangeSetID      uuid.UUID
	ViewSchemaID     string
	ChangedFieldKeys []string
}

type rollbackRecordEnvelope = RecordEnvelope

type rollbackMutationTarget struct {
	ChangeSetID   uuid.UUID
	CreatedAt     time.Time
	Source        string
	SequenceNo    int
	TargetKind    string
	TargetID      string
	OperationKind string
	BeforeValue   map[string]any
	AfterValue    map[string]any
}

type rollbackPlan struct {
	Target  rollbackMutationTarget
	Targets []rollbackMutationTarget
	// TargetAffected lists, for each of Targets in a whole-change-set plan,
	// the records its description names.
	TargetAffected    [][]uuid.UUID
	Companion         []rollbackMutationTarget
	ProjectionRecords []uuid.UUID
	Affected          []uuid.UUID
	Addressed         uuid.UUID
	RecordType        string
	WholeSet          bool
	// BoundEntryRefusal is why a single entry does not reverse alone, where
	// its change set binds it (boundEntryRefusalTx).
	BoundEntryRefusal *RollbackPreconditionError
	RestoreRevisionNo int64
	RestoreSnapshot   map[string]any
	DeferredErr       error
	ExpectedVersions  map[uuid.UUID]int64
	ApplyOrder        []rollbackPlanStep
	// ApplyRounds schedules a whole-change-set plan's ApplyOrder.
	ApplyRounds []rollbackApplyRound
	// LiveReferences names the records the plan's inverses leave live
	// references to once all are applied (finalLiveReferences).
	LiveReferences []uuid.UUID
}

type rollbackPlanStep struct {
	Order          int
	TargetIdentity string
	ProviderID     string
	Target         rollbackMutationTarget
	// Affected is the records the step's description names, in a
	// whole-change-set plan.
	Affected []uuid.UUID
}

type rollbackApplyResult struct {
	ChangeSetID uuid.UUID
	Changes     []rollbackRecordChange
}

type rollbackProtectedSet struct {
	Affected    []uuid.UUID
	DeferredErr error
}
