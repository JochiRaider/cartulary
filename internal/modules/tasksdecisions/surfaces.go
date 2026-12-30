package tasksdecisions

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/policy"
	tasksource "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/source"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/sourcecatalog"
	taskdecisionprojection "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectionports"
)

// Surface is one of the two views whose rows this module writes, Task Requests
// or Decisions. Its unexported methods close the set. They hold what the two
// views do differently, so a mutation path has no view identifier to look up or
// to switch on.
type Surface interface {
	// ViewSchemaID returns the identifier of the surface's view schema.
	ViewSchemaID() string

	recordType() string
	validateCreate(values map[string]FieldValue) error
	// insertSourceTx writes the source row of a create. It returns the link
	// mutations of a reference that the row mirrors as a record link.
	insertSourceTx(ctx context.Context, tx pgx.Tx, write sourceWrite, values map[string]FieldValue) ([]links.Mutation, error)
	// beginPatchTx checks the persisted state that a patch starts from. The
	// function it returns checks and completes the state that the patch leaves.
	beginPatchTx(ctx context.Context, tx pgx.Tx, linkFacts LinkFactsCapability, recordID uuid.UUID, changes []PatchChange) (finishPatchTx, error)
	applyDirectChangeTx(ctx context.Context, tx pgx.Tx, write sourceWrite, fieldKey string, value FieldValue) (bool, []links.Mutation, error)
	touchSourceTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, now time.Time) error
	refreshRowTx(ctx context.Context, tx pgx.Tx, rows taskdecisionprojection.MutationRows, recordID uuid.UUID) error
	loadRowTx(ctx context.Context, tx pgx.Tx, rows taskdecisionprojection.MutationRows, recordID uuid.UUID) (map[string]any, error)
}

// sourceWrite names the record that a source write concerns, its actor and time,
// and the capabilities that the write uses.
type sourceWrite struct {
	catalog    *sourcecatalog.Catalog
	linkStore  LinkCapability
	incidentID uuid.UUID
	recordID   uuid.UUID
	actorID    uuid.UUID
	now        time.Time
}

// finishPatchTx reports whether completing the patch changed the row again.
type finishPatchTx func(now time.Time) (bool, error)

// TaskRequestsSurface returns the Task Requests surface.
func TaskRequestsSurface() Surface { return taskRequestsSurface{} }

// DecisionsSurface returns the Decisions surface.
func DecisionsSurface() Surface { return decisionsSurface{} }

// surfaceForView resolves the view that a request body or a conflict token
// names. A route's own surface comes from composition.
func surfaceForView(viewSchemaID string) (Surface, bool) {
	for _, surface := range []Surface{TaskRequestsSurface(), DecisionsSurface()} {
		if surface.ViewSchemaID() == viewSchemaID {
			return surface, true
		}
	}
	return nil, false
}

type taskRequestsSurface struct{}

func (taskRequestsSurface) ViewSchemaID() string { return TaskRequestsViewSchemaID }

func (taskRequestsSurface) recordType() string { return "task_request" }

func (taskRequestsSurface) validateCreate(values map[string]FieldValue) error {
	return policy.ValidateTaskCreateParams(policy.TaskCreateParams{Values: values})
}

func (taskRequestsSurface) insertSourceTx(ctx context.Context, tx pgx.Tx, write sourceWrite, values map[string]FieldValue) ([]links.Mutation, error) {
	if err := tasksource.InsertTaskRequestTx(ctx, tx, write.recordID, write.incidentID, write.actorID, policy.TaskCreateParams{Values: values}, write.now); err != nil {
		return nil, err
	}
	decision, ok := values[taskDecisionRecordFieldKey]
	if !ok || decision.UUID == nil {
		return nil, nil
	}
	return syncTaskDecisionReferenceTx(ctx, tx, write.catalog, write.linkStore, write.incidentID, write.recordID, write.actorID, decision.UUID, write.now)
}

// beginPatchTx reads the lifecycle state for every Task patch, not only for one
// that touches a lifecycle field (REQ-02-109a).
func (taskRequestsSurface) beginPatchTx(ctx context.Context, tx pgx.Tx, _ LinkFactsCapability, recordID uuid.UUID, changes []PatchChange) (finishPatchTx, error) {
	before, err := tasksource.LoadTaskLifecycleStateTx(ctx, tx, recordID)
	if err != nil {
		return nil, err
	}
	return func(now time.Time) (bool, error) {
		if touchesAnyField(changes, "task.status", "task.blocked_reason", "task.completed_at", "task.owner_user_id") {
			return tasksource.NormalizeTaskLifecycleTx(ctx, tx, recordID, before, touchesField(changes, "task.completed_at"), now)
		}
		// A patch outside the lifecycle fields leaves the guards as persisted, so
		// an inconsistent Task stays rejected until a corrective change.
		after, err := tasksource.LoadTaskLifecycleStateTx(ctx, tx, recordID)
		if err != nil {
			return false, err
		}
		return false, policy.TaskResultError(before.Status, len(policy.TaskLifecycleViolations(before)) > 0, after)
	}, nil
}

func (taskRequestsSurface) applyDirectChangeTx(ctx context.Context, tx pgx.Tx, write sourceWrite, fieldKey string, value FieldValue) (bool, []links.Mutation, error) {
	return applyTaskDirectChangeTx(ctx, tx, write.catalog, write.linkStore, write.incidentID, write.recordID, write.actorID, fieldKey, value, write.now)
}

func (taskRequestsSurface) touchSourceTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, now time.Time) error {
	return tasksource.TouchTaskRequestTx(ctx, tx, recordID, now)
}

func (taskRequestsSurface) refreshRowTx(ctx context.Context, tx pgx.Tx, rows taskdecisionprojection.MutationRows, recordID uuid.UUID) error {
	return rows.RefreshTaskRequestTx(ctx, tx, recordID)
}

func (taskRequestsSurface) loadRowTx(ctx context.Context, tx pgx.Tx, rows taskdecisionprojection.MutationRows, recordID uuid.UUID) (map[string]any, error) {
	return rows.LoadTaskRequestTx(ctx, tx, recordID)
}

type decisionsSurface struct{}

func (decisionsSurface) ViewSchemaID() string { return DecisionsViewSchemaID }

func (decisionsSurface) recordType() string { return "decision" }

func (decisionsSurface) validateCreate(values map[string]FieldValue) error {
	return policy.ValidateDecisionCreateParams(policy.DecisionCreateParams{Values: values})
}

func (decisionsSurface) insertSourceTx(ctx context.Context, tx pgx.Tx, write sourceWrite, values map[string]FieldValue) ([]links.Mutation, error) {
	return nil, tasksource.InsertDecisionTx(ctx, tx, write.recordID, write.incidentID, write.actorID, policy.DecisionCreateParams{Values: values}, write.now)
}

func (decisionsSurface) beginPatchTx(ctx context.Context, tx pgx.Tx, linkFacts LinkFactsCapability, recordID uuid.UUID, changes []PatchChange) (finishPatchTx, error) {
	if err := validateDecisionMachineConsistentTx(ctx, tx, linkFacts, recordID, requestedDecisionStatus(changes)); err != nil {
		return nil, err
	}
	if !touchesField(changes, "decision.status") {
		return func(time.Time) (bool, error) { return false, nil }, nil
	}
	before, err := tasksource.LoadDecisionStatusTx(ctx, tx, recordID)
	if err != nil {
		return nil, err
	}
	return func(time.Time) (bool, error) {
		after, err := tasksource.LoadDecisionStatusTx(ctx, tx, recordID)
		if err != nil {
			return false, err
		}
		if err := policy.ValidateDecisionStatusTransition(before, after); err != nil {
			return false, err
		}
		return false, validateDecisionMachineConsistentTx(ctx, tx, linkFacts, recordID, after)
	}, nil
}

func (decisionsSurface) applyDirectChangeTx(ctx context.Context, tx pgx.Tx, write sourceWrite, fieldKey string, value FieldValue) (bool, []links.Mutation, error) {
	changed, err := tasksource.ApplyDecisionDirectChangeTx(ctx, tx, write.catalog, write.recordID, fieldKey, value, write.now)
	return changed, nil, err
}

func (decisionsSurface) touchSourceTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID, now time.Time) error {
	return tasksource.TouchDecisionTx(ctx, tx, recordID, now)
}

func (decisionsSurface) refreshRowTx(ctx context.Context, tx pgx.Tx, rows taskdecisionprojection.MutationRows, recordID uuid.UUID) error {
	return rows.RefreshDecisionTx(ctx, tx, recordID)
}

func (decisionsSurface) loadRowTx(ctx context.Context, tx pgx.Tx, rows taskdecisionprojection.MutationRows, recordID uuid.UUID) (map[string]any, error) {
	return rows.LoadDecisionTx(ctx, tx, recordID)
}
