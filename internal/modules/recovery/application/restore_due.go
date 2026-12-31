package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

func (service Service) runRestoreVerifyDue(ctx context.Context, parsed operationRequest, progress ProgressSink) (outcome Result, err error) {
	reportProgress(progress, "preflight", 0, nil)
	if parsed.AttemptTimeout <= 0 {
		return Result{}, NewFailure(FailureLocalConfigInvalid, errors.New("restore verification attempt timeout must be positive"))
	}
	live, err := service.openRestoreRuntime(ctx, parsed)
	if err != nil {
		return Result{}, err
	}
	defer live.Close()
	if err := service.validateRecoveryStateCatalog(ctx, live.sourcePool); err != nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, err)
	}
	if err := requireDistinctRestoreTarget(parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target); err != nil {
		return Result{}, err
	}
	basis, err := service.restoreVerificationBasisForConfigs(live.source, live.target)
	if err != nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, err)
	}
	// The listing only chooses what to attempt. Each attempt reads its backup
	// again through its own lock before it acts.
	due, err := recovery.NewBackupCatalog(unlockedStore(live.sourcePool), live.backups, service.ExtensionBackups, service.RecoveryStateCatalog, service.MigrationPosition).
		ListBackupsDueForRestoreVerification(ctx, service.now(), basis)
	if err != nil {
		return Result{}, classifyAdmissionFailure(err)
	}
	if len(due) == 0 {
		outcome = Result{ArtifactRefs: []ArtifactRef{}, Status: ResultNoOp}
		// A run with nothing due takes no operation lock (Core 01 REQ-01-595).
		// Its admission is still one serialized step in the journal.
		journal := unlockedJournal(live.sourcePool)
		if _, err := service.admitOperation(ctx, journal, parsed); err != nil {
			return Result{}, err
		}
		defer func() { service.finishJournalAndAudit(ctx, journal, parsed, &outcome, &err) }()
		reportProgress(progress, "journal_write", 0, nil)
		reportProgress(progress, "finalize", 0, intPtr(0))
		return outcome, nil
	}
	runner := recovery.NewRestoreRunner(service.ExtensionBackups, service.RecoveryStateCatalog)
	runner.ReportPhases(phaseProgress(progress))
	outcome, err = executeDueVerificationBatch(
		ctx,
		due,
		parsed.AttemptTimeout,
		func() uuid.UUID { return uuid.New() },
		func(attemptCtx context.Context, backupSet recovery.BackupSet, attemptID uuid.UUID) (Result, error, bool) {
			return service.runRestoreVerifyDueAttempt(attemptCtx, dueAttempt{
				live: live, runner: runner, request: service.dueAttemptRequest(parsed, backupSet, attemptID),
				backupSet: backupSet, basis: basis, attemptID: attemptID, progress: progress,
			})
		},
	)
	if err == nil {
		reportProgress(progress, "finalize", len(due), intPtr(len(due)))
	}
	return outcome, err
}

// dueAttempt is one backup's verification attempt within a due batch.
type dueAttempt struct {
	live      *restoreRuntime
	runner    *recovery.RestoreRunner
	request   operationRequest
	backupSet recovery.BackupSet
	basis     recovery.RestoreVerificationBasis
	attemptID uuid.UUID
	progress  ProgressSink
}

// dueAttemptEnd is how a due attempt ended before target admission.
type dueAttemptEnd struct {
	err  error
	stop bool
}

// dueAttemptRequest is the batch request narrowed to one attempt, as its
// journal records hold it.
func (service Service) dueAttemptRequest(parsed operationRequest, backupSet recovery.BackupSet, attemptID uuid.UUID) operationRequest {
	attemptIDText := attemptID.String()
	backupSetID := backupSet.BackupSetID
	consistencyPointAt := backupSet.ConsistencyPointAt.UTC()
	request := parsed
	request.AttemptID = &attemptIDText
	request.StartedAt = service.now()
	request.BackupSetID = &backupSetID
	request.ConsistencyPointAt = &consistencyPointAt
	request.ArtifactKinds = []string{"restore_verification"}
	return request
}

// runRestoreVerifyDueAttempt verifies one due backup under its own operation
// lock. stop reports that the batch must not start another attempt.
func (service Service) runRestoreVerifyDueAttempt(ctx context.Context, attempt dueAttempt) (outcome Result, attemptErr error, stop bool) {
	live, backupSet := attempt.live, attempt.backupSet
	outcome = resultForStoredBackupSet(backupSet)
	if err := service.requireStoppedTarget(ctx, live.targetPool); err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	if err := service.preflightRestoreTarget(ctx, attempt.request.SourceConfigPath, attempt.request.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	lock, err := service.acquireOperationLock(ctx, live.sourcePool)
	if err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	defer lock.release()
	// Each attempt publishes its verification result under its own lock.
	verify := recovery.NewRestoreVerificationService(lock.store(), attempt.runner, live.backups)
	// The backup is read once here, under this attempt's lock and before the
	// target is leased. Admission and the verification restore use that read.
	verified, ended := service.checkDueBackupBeforeAdmission(ctx, lock.journal(), attempt.request, service.lockedCatalog(lock, live.backups), verify, backupSet, attempt.basis, attempt.attemptID)
	if ended != nil {
		return outcome, ended.err, ended.stop
	}
	admitted, err := service.admitTarget(ctx, live, attempt.request, RestoreVerificationTargetPurpose)
	if err != nil {
		return outcome, dueAttemptContextFailure(ctx, err), true
	}
	defer admitted.close()
	return service.verifyDueAttempt(ctx, attempt, lock, admitted, verify, verified)
}

// verifyDueAttempt runs the admitted part of a due attempt: the verification,
// the reset that readies the disposable target for the next attempt, and the
// attempt's terminal record.
func (service Service) verifyDueAttempt(ctx context.Context, attempt dueAttempt, lock *operationLock, admitted *admittedTarget, verify *recovery.RestoreVerificationService, verified *recovery.VerifiedBackup) (Result, error, bool) {
	live, backupSet, request := attempt.live, attempt.backupSet, attempt.request
	generation := verified.GenerationIdentity()
	identity := restoreControlIdentity(request, backupSet, generation, live.target, admitted.generationID, RestoreVerificationTargetPurpose)
	stop := false
	outcome, attemptErr := service.runAdmittedRestore(admitted, attempt.runner, verified, identity, restoreSteps{
		admit: service.operatorJournalAdmission(lock.journal(), request),
		refused: func(err error) error {
			stop = true
			return dueAttemptContextFailure(admitted.admission.Context(), classifyRestoreFailure(err, true))
		},
		run: func(work context.Context, target recovery.RestoreVerificationTarget, fence *recovery.FencedRestore) (Result, error) {
			result, verifyErr := service.verifyAdmitted(work, verify, admitted, target, backupSet, attempt.basis, attempt.attemptID)
			if verifyErr != nil {
				verifyErr = dueAttemptContextFailure(work, verifyErr)
				if dueAttemptMustStop(verifyErr) {
					stop = true
					return result, verifyErr
				}
			}
			if resetErr := service.resetVerificationTarget(admitted, fence, target.RestoreTarget); resetErr != nil {
				stop = true
				return result, resetErr
			}
			return result, verifyErr
		},
		settle: func(outcome *Result, failure *error, _ *recovery.FencedRestore) {
			*outcome = resultForAdmittedRestore(*outcome, identity, backupSet)
			reportProgress(attempt.progress, "journal_write", 0, nil)
			service.finishJournalAndAudit(ctx, lock.journal(), request, outcome, failure)
			if kind, ok := FailureKindOf(*failure); ok && kind == FailureVerificationJournalWrite {
				stop = true
			}
		},
	})
	return outcome, attemptErr, stop
}

// resetVerificationTarget rolls the fenced restore back and returns the
// disposable target to its ready state, so the next attempt can use it.
func (service Service) resetVerificationTarget(admitted *admittedTarget, fence *recovery.FencedRestore, target recovery.RestoreTarget) error {
	ctx := admitted.admission.Context()
	if closeErr := fence.Close(); closeErr != nil {
		return NewFailure(FailureVerificationInvariantCheck, closeErr)
	}
	if resetErr := recovery.ResetRestoreVerificationTarget(ctx, admitted.admission, target, admitted.generationID, admitted.bindings, service.ExtensionBackups, service.RecoveryStateCatalog); resetErr != nil {
		return dueAttemptContextFailure(ctx, NewFailure(FailureVerificationInvariantCheck, fmt.Errorf("reset disposable restore verification target: %w", resetErr)))
	}
	if admissionErr := admitted.admission.AssertHeld(); admissionErr != nil {
		return NewFailure(FailureTargetServingTraffic, admissionErr)
	}
	return nil
}

// checkDueBackupBeforeAdmission runs the checks a due attempt makes after the
// recovery-operation lock and before target admission. It returns the backup's
// generation when the attempt may go on to admission, and otherwise how the
// attempt ended.
//
// A backup that prune disposed of after selection, or one that cannot be read,
// is a determinate failure that touches no target, so the batch continues.
// Each such attempt still receives its journal admission and terminal record,
// as every selected backup does. An unreadable backup is also recorded as a
// failed verification. A disposed backup is not, because that failure is not a
// verification result. A journal failure, a failed lookup, cancellation or
// timeout stops the batch.
func (service Service) checkDueBackupBeforeAdmission(
	ctx context.Context,
	journal journalRoute,
	attemptRequest operationRequest,
	catalog *recovery.BackupCatalog,
	verify *recovery.RestoreVerificationService,
	backupSet recovery.BackupSet,
	basis recovery.RestoreVerificationBasis,
	attemptID uuid.UUID,
) (*recovery.VerifiedBackup, *dueAttemptEnd) {
	if err := service.requireUnusedRestoreOperation(ctx, journal, attemptRequest); err != nil {
		return nil, &dueAttemptEnd{err: journalLookupFailure(ctx, FailureVerificationJournalWrite, err), stop: true}
	}
	if err := requireSelectedBackupRetained(ctx, catalog, backupSet); err != nil {
		if kind, _ := FailureKindOf(err); kind != FailureSelectedBackupNotRetained {
			return nil, &dueAttemptEnd{err: dueAttemptContextFailure(ctx, err), stop: true}
		}
		return nil, service.journalDueAttemptBeforeAdmission(ctx, journal, attemptRequest, backupSet, func() error {
			return err
		})
	}
	// A due backup is readable when one verification pass reads all of it.
	verified, err := catalog.VerifyBackupSet(ctx, backupSet)
	if err != nil {
		if ctx.Err() != nil {
			return nil, &dueAttemptEnd{err: dueAttemptContextFailure(ctx, err), stop: true}
		}
		return nil, service.journalDueAttemptBeforeAdmission(ctx, journal, attemptRequest, backupSet, func() error {
			return classifyAdmissionFailure(verify.RecordUnreadableBackup(ctx, backupSet, basis, attemptID, attemptRequest.StartedAt, err))
		})
	}
	return verified, nil
}

// journalDueAttemptBeforeAdmission writes the journal admission and terminal
// record of a due attempt that failed before target admission. fail runs
// between the two and returns the attempt's failure. Only a journal failure
// stops the batch.
func (service Service) journalDueAttemptBeforeAdmission(
	ctx context.Context,
	journal journalRoute,
	attemptRequest operationRequest,
	backupSet recovery.BackupSet,
	fail func() error,
) *dueAttemptEnd {
	if _, err := service.admitOperation(ctx, journal, attemptRequest); err != nil {
		return &dueAttemptEnd{err: err, stop: true}
	}
	outcome, attemptErr := resultForStoredBackupSet(backupSet), fail()
	service.finishJournalAndAudit(ctx, journal, attemptRequest, &outcome, &attemptErr)
	kind, _ := FailureKindOf(attemptErr)
	return &dueAttemptEnd{err: attemptErr, stop: kind == FailureVerificationJournalWrite}
}

// requireSelectedBackupRetained rechecks, under the attempt's operation lock,
// that a backup a due batch selected before its first attempt is still
// published. Each attempt takes the lock on its own, so a prune between two
// attempts may have disposed of it; the attempt then fails before touching the
// target (Core 01 REQ-01-595). retained_until alone never ends selection.
func requireSelectedBackupRetained(ctx context.Context, catalog *recovery.BackupCatalog, backupSet recovery.BackupSet) error {
	retained, err := catalog.BackupSetRetained(ctx, backupSet.BackupSetID)
	if err != nil {
		return classifyAdmissionFailure(err)
	}
	if !retained {
		return NewFailure(FailureSelectedBackupNotRetained, errors.New("selected backup set was disposed of"))
	}
	return nil
}
