package revisions

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"slices"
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

	tx, err := c.store.transactions.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return RollbackReceipt{}, fmt.Errorf("begin rollback transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	record, err := c.repository.loadRollbackRecordEnvelopeTx(ctx, tx, recordID, false)
	if err != nil {
		return RollbackReceipt{}, err
	}

	protected, err := c.repository.loadRollbackProtectedSetTx(ctx, tx, record, request.Target)
	if err != nil {
		return RollbackReceipt{}, err
	}
	claims, err := c.prepareClaimsBeforeLocksTx(ctx, tx, record, request.Target, protected)
	if err != nil {
		return RollbackReceipt{}, err
	}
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
	plan, err := c.loadPlanTx(ctx, tx, record, request.Target)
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

// prepareClaimsBeforeLocksTx prepares identifier-claim restores before the
// destructive-operation locks. Writers lock claim tuples before records
// (Entities patch and merge lock them before the envelope), so taking them
// after the record locks could deadlock. The plan made here is provisional: a
// missing target or a precondition it meets is reported only by the plan made
// under the locks (REQ-01-104), which must require exactly the restores
// prepared here. Every other failure is returned.
func (c rollbackCoordinator) prepareClaimsBeforeLocksTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget, protected rollbackProtectedSet) (preLockClaims, error) {
	if protected.DeferredErr != nil {
		return preLockClaims{}, nil
	}
	restores, err := c.planClaimRestoresTx(ctx, tx, record, target)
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

func (c rollbackCoordinator) planClaimRestoresTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget) ([]identifierClaimRestore, error) {
	plan, err := c.loadPlanTx(ctx, tx, record, target)
	if err != nil {
		return nil, err
	}
	envelopes, err := c.repository.loadRollbackRecordEnvelopesTx(ctx, tx, plan.Affected)
	if err != nil {
		return nil, err
	}
	plan, err = c.planner.finalize(plan, envelopes)
	if err != nil {
		return nil, err
	}
	return c.applier.identifierClaimRestoresTx(ctx, tx, record, plan)
}

// requirePreparedClaimsTx fails as stale when the locked plan requires other
// identifier-claim restores than those prepared before the locks, then reports
// a precondition that their preparation met.
func (c rollbackCoordinator) requirePreparedClaimsTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, plan rollbackPlan, claims preLockClaims) error {
	required, err := c.applier.identifierClaimRestoresTx(ctx, tx, record, plan)
	if err != nil {
		return err
	}
	if !sameIdentifierClaimRestores(claims.restores, required) {
		return &RollbackPreconditionError{ReasonCode: "stale_target"}
	}
	return claims.deferredErr
}

func (c rollbackCoordinator) loadPlanTx(ctx context.Context, tx pgx.Tx, record rollbackRecordEnvelope, target RollbackTarget) (rollbackPlan, error) {
	switch target.Kind {
	case "history_entry":
		return c.repository.loadHistoryEntryRollbackPlanTx(ctx, tx, record, target.HistoryEntryRef)
	case "change_set":
		return c.repository.loadChangeSetRollbackPlanTx(ctx, tx, record, target.ChangeSetID)
	case "row_restore":
		return c.repository.loadRowRestorePlanTx(ctx, tx, record, target.RestoreToRevisionNo)
	default:
		return rollbackPlan{}, &RollbackPreconditionError{ReasonCode: "target_not_reversible"}
	}
}
