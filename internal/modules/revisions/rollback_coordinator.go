package revisions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type rollbackCoordinator struct {
	store      *commandStore
	repository rollbackQueryRepository
	planner    rollbackPlanner
	locker     rollbackRecordLocker
	applier    rollbackTransactionalApplier
}

func newRollbackCoordinator(store *commandStore) rollbackCoordinator {
	repository := rollbackQueryRepository{store: store}
	publication := rollbackPublicationService{store: store}
	return rollbackCoordinator{
		store:      store,
		repository: repository,
		planner:    rollbackPlanner{targetSemantics: store.targetSemantics},
		locker:     rollbackRecordLocker{envelopes: store.envelopes},
		applier: rollbackTransactionalApplier{
			commandStore: store,
			repository:   repository,
			publication:  publication,
		},
	}
}

func (s *commandStore) RollbackRecord(ctx context.Context, command RollbackCommand) (RollbackReceipt, error) {
	return newRollbackCoordinator(s).execute(ctx, command)
}

func (c rollbackCoordinator) execute(ctx context.Context, command RollbackCommand) (RollbackReceipt, error) {
	recordID := command.RecordID
	request := command.Request
	idempotencyKey := IdempotencyKey{
		RouteKey:    rollbackRouteKey,
		ActorID:     command.Actor,
		ScopeKey:    recordID.String(),
		ClientTxnID: request.ClientTxnID,
	}
	if existing, err := c.store.idempotency.Get(ctx, idempotencyKey); err == nil {
		if !bytes.Equal(existing.RequestHash, command.RequestHash) {
			return RollbackReceipt{}, ErrClientTxnConflict
		}
		return decodeCommandReceipt[RollbackReceipt](existing.ResponseJSON)
	} else if !errors.Is(err, ErrIdempotencyNotFound) {
		return RollbackReceipt{}, fmt.Errorf("query rollback idempotency: %w", err)
	}

	tx, err := BeginTx(ctx, c.store.transactions, pgx.TxOptions{})
	if err != nil {
		return RollbackReceipt{}, fmt.Errorf("begin rollback transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	record, err := c.repository.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, false)
	if err != nil {
		return RollbackReceipt{}, err
	}

	scope, err := c.prepareBeforeLocksTx(ctx, tx, record, request.Target)
	if err != nil {
		return RollbackReceipt{}, err
	}
	protected, claims := scope.protected, scope.claims
	projectionRecords, err := c.store.projectionScopeTx(ctx, tx, record.IncidentID, protected.Affected)
	if err != nil {
		return RollbackReceipt{}, err
	}
	if err := c.locker.lockTx(ctx, tx, projectionRecords); err != nil {
		return RollbackReceipt{}, err
	}
	record, err = c.repository.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, true)
	if err != nil {
		return RollbackReceipt{}, err
	}
	if err := c.store.authorization.AuthorizeCommandTx(ctx, tx, record.IncidentID, command.Actor, CommandRollback); err != nil {
		return RollbackReceipt{}, err
	}
	if record.DeletedAt != nil {
		return RollbackReceipt{}, ErrRecordDeletedUseRestore
	}
	if record.RowVersion != request.BaseRowVersion {
		return RollbackReceipt{}, &RowVersionConflictError{RecordID: recordID, BaseRowVersion: request.BaseRowVersion, CurrentRowVersion: record.RowVersion}
	}
	if protected.DeferredErr != nil {
		return RollbackReceipt{}, protected.DeferredErr
	}
	plan, err := c.planUnderLocksTx(ctx, tx, record, request.Target, scope)
	if err != nil {
		return RollbackReceipt{}, err
	}
	if request.Target.Kind != "row_restore" {
		if err := c.repository.validateCanonicalRowTargetsTx(ctx, tx, plan); err != nil {
			return RollbackReceipt{}, err
		}
	}
	envelopes, err := c.repository.loadRollbackRecordEnvelopesTx(ctx, tx, plan.Affected)
	if err != nil {
		return RollbackReceipt{}, err
	}
	plan, err = c.planner.finalize(plan, envelopes)
	if err != nil {
		return RollbackReceipt{}, err
	}
	if !slices.Equal(canonicalRecordIDs(protected.Affected), canonicalRecordIDs(plan.Affected)) {
		return RollbackReceipt{}, &RollbackPreconditionError{ReasonCode: "stale_target"}
	}
	if request.Target.Kind != "row_restore" {
		if err := c.repository.ensurePlanCurrentTx(ctx, tx, plan); err != nil {
			return RollbackReceipt{}, err
		}
	}
	if err := c.requireLiveReferencesOpenTx(ctx, tx, plan, projectionRecords); err != nil {
		return RollbackReceipt{}, err
	}
	currentProjectionRecords, err := c.store.projectionScopeTx(ctx, tx, record.IncidentID, plan.Affected)
	if err != nil {
		return RollbackReceipt{}, err
	}
	if !slices.Equal(projectionRecords, currentProjectionRecords) {
		return RollbackReceipt{}, &RollbackPreconditionError{ReasonCode: "stale_target"}
	}
	plan.ProjectionRecords = projectionRecords
	if err := c.requirePreparedClaimsTx(ctx, tx, record, plan, claims); err != nil {
		return RollbackReceipt{}, err
	}
	var applied rollbackApplyResult
	if request.Target.Kind == "row_restore" {
		applied, err = c.applier.applyRowRestorePlanTx(ctx, tx, command.Actor, record, plan, request, command.RequestID, command.effectiveAt)
	} else {
		applied, err = c.applier.applyRollbackPlanTx(ctx, tx, command.Actor, record, plan, request, command.RequestID, command.effectiveAt)
	}
	if err != nil {
		return RollbackReceipt{}, err
	}
	if err := finalizeIdentifierClaimRestoresTx(ctx, tx, claims.restores); err != nil {
		return RollbackReceipt{}, err
	}
	receipt := newRollbackReceipt(record, request.Target, plan, applied)
	responseJSON, err := encodeCommandReceipt(receipt)
	if err != nil {
		return RollbackReceipt{}, err
	}
	if err := c.store.idempotency.PutSuccessTx(ctx, tx, idempotencyKey, command.RequestHash, responseJSON); err != nil {
		return RollbackReceipt{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return RollbackReceipt{}, fmt.Errorf("commit rollback transaction: %w", err)
	}
	return receipt, nil
}

// preLockClaims are the identifier-claim restores prepared before the record
// locks, with a rollback precondition that their preparation met.
type preLockClaims struct {
	restores    []identifierClaimRestore
	deferredErr error
}

// rollbackLockScope is what a rollback settles before the destructive-operation
// locks: the records to protect and the identifier-claim restores prepared
// for them, and for a whole change set the change set itself.
type rollbackLockScope struct {
	protected rollbackProtectedSet
	claims    preLockClaims
	changeSet rollbackChangeSet
}

// prepareBeforeLocksTx settles the rollback's lock scope, once, before the
// destructive-operation locks. Writers lock claim tuples before records
// (Entities patch and merge lock them before the envelope), so the
// identifier-claim restores are prepared here: taking them after the record
// locks could deadlock. A missing target or a rollback precondition is
// reported only by the plan made under the locks (REQ-01-104), which must
// protect the same records and require exactly the restores prepared here.
//
// A whole change set's scope comes from its stored facts, with no owner
// description (prepareChangeSetBeforeLocksTx). Any other target's comes from a
// provisional plan; a plan that cannot be made protects the addressed record
// alone and prepares no claim. Every other failure is returned.
func (c rollbackCoordinator) prepareBeforeLocksTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget) (rollbackLockScope, error) {
	if target.Kind == "change_set" {
		return c.prepareChangeSetBeforeLocksTx(ctx, tx, record, target.ChangeSetID)
	}
	plan, err := c.loadPlanTx(ctx, tx, record, target)
	if err != nil {
		if !deferableRollbackProviderError(err) {
			return rollbackLockScope{}, err
		}
		return rollbackLockScope{protected: rollbackProtectedSet{Affected: []uuid.UUID{record.RecordID}, DeferredErr: err}}, nil
	}
	scope := rollbackLockScope{protected: rollbackProtectedSet{Affected: plan.Affected}}
	envelopes, err := c.repository.loadRollbackRecordEnvelopesTx(ctx, tx, plan.Affected)
	if err == nil {
		plan, err = c.planner.finalize(plan, envelopes)
	}
	if err != nil {
		if deferableRollbackProviderError(err) {
			return scope, nil
		}
		return rollbackLockScope{}, err
	}
	if scope.claims, err = c.prepareClaimRestoresTx(ctx, tx, record, planIdentifierClaimSource(plan)); err != nil {
		return rollbackLockScope{}, err
	}
	return scope, nil
}

// prepareChangeSetBeforeLocksTx settles a whole change set's lock scope from
// what the change set stores. Its mutations' history associations name the
// records whose history shows them, which are the records their reversal
// changes, so the scope protects those records and the addressed record, and
// prepares the identifier-claim restores of reversing every mutation. The plan
// made under the locks reverses these same mutations and must affect exactly
// these records. A change set that cannot be read, or that is not reversible
// (Core 02 REQ-02-275), protects the addressed record alone, and its failure
// is reported after the locks. A committed change set does not change, so the
// reversibility rule decides here, before any owner is asked about a mutation
// and whatever else the change set holds.
func (c rollbackCoordinator) prepareChangeSetBeforeLocksTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, changeSetID string) (rollbackLockScope, error) {
	changeSet, err := loadChangeSetRollbackMutationsTx(ctx, tx, record, changeSetID)
	if err == nil && !c.store.targetSemantics.reversesChangeSet(changeSet.mutations) {
		err = &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
	if err != nil {
		if !deferableRollbackProviderError(err) {
			return rollbackLockScope{}, err
		}
		return rollbackLockScope{protected: rollbackProtectedSet{Affected: []uuid.UUID{record.RecordID}, DeferredErr: err}}, nil
	}
	scope := rollbackLockScope{protected: rollbackProtectedSet{Affected: changeSet.historyRecords}, changeSet: changeSet}
	source := identifierClaimSource{steps: wholeSetApplyOrder(changeSet.mutations), affected: changeSet.historyRecords}
	if scope.claims, err = c.prepareClaimRestoresTx(ctx, tx, record, source); err != nil {
		return rollbackLockScope{}, err
	}
	return scope, nil
}

// prepareClaimRestoresTx prepares the identifier-claim restores source
// requires. A rollback precondition met deriving them leaves none prepared;
// one met preparing them is reported after the locks.
func (c rollbackCoordinator) prepareClaimRestoresTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, source identifierClaimSource) (preLockClaims, error) {
	restores, err := c.applier.identifierClaimRestoresTx(ctx, tx, record, source)
	if err != nil {
		if deferableRollbackProviderError(err) {
			return preLockClaims{}, nil
		}
		return preLockClaims{}, err
	}
	if err := prepareIdentifierClaimRestoresTx(ctx, tx, restores); err != nil {
		if !deferableRollbackProviderError(err) {
			return preLockClaims{}, err
		}
		return preLockClaims{restores: restores, deferredErr: err}, nil
	}
	return preLockClaims{restores: restores}, nil
}

// requirePreparedClaimsTx fails as stale when the locked plan requires other
// identifier-claim restores than those prepared before the locks, then reports
// a precondition that their preparation met.
func (c rollbackCoordinator) requirePreparedClaimsTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, plan rollbackPlan, claims preLockClaims) error {
	required, err := c.applier.identifierClaimRestoresTx(ctx, tx, record, planIdentifierClaimSource(plan))
	if err != nil {
		return err
	}
	if !sameIdentifierClaimRestores(claims.restores, required) {
		return &RollbackPreconditionError{ReasonCode: "stale_target"}
	}
	return claims.deferredErr
}

// planUnderLocksTx makes the rollback plan once the locks are held, from
// current state. A whole change set is planned from the mutations its lock
// scope read.
func (c rollbackCoordinator) planUnderLocksTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget, scope rollbackLockScope) (rollbackPlan, error) {
	if target.Kind == "change_set" {
		return c.repository.planChangeSetRollbackTx(ctx, tx, record, scope.changeSet)
	}
	return c.loadPlanTx(ctx, tx, record, target)
}

func (c rollbackCoordinator) loadPlanTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget) (rollbackPlan, error) {
	switch target.Kind {
	case "history_entry":
		return c.repository.loadHistoryEntryRollbackPlanTx(ctx, tx, record, target.HistoryEntryRef)
	case "row_restore":
		return c.repository.loadRowRestorePlanTx(ctx, tx, record, target.RestoreToRevisionNo)
	default:
		return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
}
