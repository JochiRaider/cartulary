package application

import (
	"bytes"
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// latestRestore is what restore latest and restore-verify latest hold once
// their backup is selected under the operation lock.
type latestRestore struct {
	live       *restoreRuntime
	lock       *operationLock
	request    operationRequest
	purpose    string
	backupSet  recovery.BackupSet
	generation recovery.RecoveryGenerationIdentity
}

func (service Service) runRestoreLatest(ctx context.Context, parsed operationRequest, progress ProgressSink) (Result, error) {
	reportProgress(progress, "preflight", 0, nil)
	live, err := service.openRestoreRuntime(ctx, parsed)
	if err != nil {
		return Result{}, err
	}
	defer live.Close()
	if err := service.validateRecoveryStateCatalog(ctx, live.sourcePool); err != nil {
		return Result{}, NewFailure(FailureRestoreInvariantCheck, err)
	}
	lock, verified, err := service.selectLatestUnderLock(ctx, live)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	backupSet, generation := verified.BackupSet(), verified.GenerationIdentity()
	stored := resultForStoredBackupSet(backupSet)
	if backupSet.BackupSetID != parsed.ConfirmedBackupSet {
		return stored, NewFailure(FailureConfirmationMismatch, errors.New("confirmed backup_set_id does not match latest retained backup"))
	}
	if err := requireDistinctRestoreTarget(parsed.SourceConfigPath, parsed.TargetConfigPath, live.source, live.target); err != nil {
		return stored, err
	}
	run := latestRestore{live: live, lock: lock, request: parsed, purpose: RestoreTargetPurpose, backupSet: backupSet, generation: generation}
	admitted, replay, err := service.admitLatestTarget(ctx, run)
	if err != nil {
		return stored, err
	}
	if replay != nil {
		reportProgress(progress, "journal_write", 0, nil)
		reportProgress(progress, "finalize", 1, intPtr(1))
		return *replay, nil
	}
	defer admitted.close()
	runner := recovery.NewRestoreRunner(service.ExtensionBackups, service.RecoveryStateCatalog)
	runner.ReportPhases(phaseProgress(progress))
	identity := restoreControlIdentity(parsed, backupSet, generation, live.target, admitted.generationID, run.purpose)
	outcome, err := service.runAdmittedRestore(admitted, runner, verified, identity, restoreSteps{
		admit:   service.reservedJournalAdmission(lock, parsed),
		settle:  service.completeTarget(admitted, lock.journal(), parsed, backupSet, identity, generation, progress),
		refused: func(err error) error { return classifyRestoreFailure(err, false) },
		run: func(ctx context.Context, target recovery.RestoreVerificationTarget, _ *recovery.FencedRestore) (Result, error) {
			return service.restoreAdmitted(ctx, run, admitted, runner, target.RestoreTarget)
		},
	})
	if err == nil {
		reportProgress(progress, "finalize", 1, intPtr(1))
	}
	return outcome, err
}

// restoreAdmitted is the payload of restore latest. The terminal record and
// the target completion that admits the target to serving follow its return.
func (service Service) restoreAdmitted(ctx context.Context, run latestRestore, admitted *admittedTarget, runner *recovery.RestoreRunner, target recovery.RestoreTarget) (Result, error) {
	stored := resultForStoredBackupSet(run.backupSet)
	result, err := runner.RestoreBackupSet(ctx, target, run.backupSet)
	if admissionErr := admitted.admission.AssertHeld(); admissionErr != nil {
		return stored, NewFailure(FailureTargetServingTraffic, admissionErr)
	}
	if err != nil {
		return stored, classifyRestoreFailure(err, false)
	}
	outcome := resultForBackupSet(result.BackupSet, "restore_operation", "cartulary.restore_operation.v1")
	bindings := admitted.bindings
	outcome.targetBindings = &bindings
	return outcome, nil
}

func (service Service) runRestoreVerifyLatest(ctx context.Context, parsed operationRequest, progress ProgressSink) (Result, error) {
	reportProgress(progress, "preflight", 0, nil)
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
	lock, verified, err := service.selectLatestUnderLock(ctx, live)
	if err != nil {
		return Result{}, err
	}
	defer lock.release()
	backupSet, generation := verified.BackupSet(), verified.GenerationIdentity()
	stored := resultForStoredBackupSet(backupSet)
	run := latestRestore{live: live, lock: lock, request: parsed, purpose: RestoreVerificationTargetPurpose, backupSet: backupSet, generation: generation}
	admitted, replay, err := service.admitLatestTarget(ctx, run)
	if err != nil {
		return stored, err
	}
	if replay != nil {
		return *replay, nil
	}
	defer admitted.close()
	runner := recovery.NewRestoreRunner(service.ExtensionBackups, service.RecoveryStateCatalog)
	runner.ReportPhases(phaseProgress(progress))
	verify := recovery.NewRestoreVerificationService(lock.store(), runner, live.backups)
	identity := restoreControlIdentity(parsed, backupSet, generation, live.target, admitted.generationID, run.purpose)
	outcome, err := service.runAdmittedRestore(admitted, runner, verified, identity, restoreSteps{
		admit:   service.reservedJournalAdmission(lock, parsed),
		settle:  service.completeTarget(admitted, lock.journal(), parsed, backupSet, identity, generation, progress),
		refused: func(err error) error { return classifyRestoreFailure(err, true) },
		run: func(ctx context.Context, target recovery.RestoreVerificationTarget, _ *recovery.FencedRestore) (Result, error) {
			return service.verifyAdmitted(ctx, verify, admitted, target, backupSet, basis, parsed.OperationID)
		},
	})
	if err == nil {
		reportProgress(progress, "finalize", 1, intPtr(1))
	}
	return outcome, err
}

// verifyAdmitted runs one verification attempt against the fenced target and
// builds its outcome. The artifact ref names a stored artifact of a recorded
// run, never a leftover.
func (service Service) verifyAdmitted(
	ctx context.Context,
	verify *recovery.RestoreVerificationService,
	admitted *admittedTarget,
	target recovery.RestoreVerificationTarget,
	backupSet recovery.BackupSet,
	basis recovery.RestoreVerificationBasis,
	runID uuid.UUID,
) (Result, error) {
	result, verifyErr := verify.VerifyBackupSetAttempt(ctx, target, backupSet, basis, runID)
	outcome := resultForStoredBackupSet(backupSet)
	bindings := admitted.bindings
	outcome.targetBindings = &bindings
	if result.RunID == runID && result.ArtifactProof.Key != "" {
		outcome.ArtifactRefs = append(outcome.ArtifactRefs, artifactRefFor("restore_verification", recovery.RestoreVerificationArtifactSchemaID, "restore_verification:"+runID.String(), outcome.BackupSetID))
	}
	if admissionErr := admitted.admission.AssertHeld(); admissionErr != nil {
		return outcome, NewFailure(FailureTargetServingTraffic, admissionErr)
	}
	if verifyErr != nil {
		return outcome, classifyRestoreFailure(verifyErr, true)
	}
	return outcome, nil
}

// operatorJournalAdmission is the admit step of an operation the source's
// operator journal records.
func (service Service) operatorJournalAdmission(journal journalRoute, request operationRequest) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := service.admitOperation(ctx, journal, request)
		return err
	}
}

// reservedJournalAdmission is the admit step of a restore that reserved its
// operation ID (admitLatestTarget). Once the admission has been decided, the
// journal's own record answers every other writer, and the reservation ends.
func (service Service) reservedJournalAdmission(lock *operationLock, request operationRequest) func(context.Context) error {
	return func(ctx context.Context) error {
		_, err := service.admitOperation(ctx, lock.journal(), request)
		lock.releaseIdentity(request.OperationID)
		return err
	}
}

// admitLatestTarget answers an exact retry from its terminal record, or admits
// the target for a new attempt. It returns the replayed result or the admitted
// target, never both.
func (service Service) admitLatestTarget(ctx context.Context, run latestRestore) (*admittedTarget, *Result, error) {
	live, request := run.live, run.request
	journalKind := journalFailureKind(request.Operation)
	if err := service.requireStoppedTarget(ctx, live.targetPool); err != nil {
		return nil, nil, err
	}
	// The operation ID is reserved from its first journal read until its
	// admission record commits, so no other operation takes it in between.
	if err := run.lock.reserveIdentity(ctx, request.OperationID); err != nil {
		return nil, nil, journalLookupFailure(ctx, journalKind, err)
	}
	replay, found, err := service.replaySuccessfulRestore(ctx, run)
	if err != nil {
		return nil, nil, journalLookupFailure(ctx, journalKind, err)
	}
	if found {
		return nil, &replay, nil
	}
	if err := service.preflightRestoreTarget(ctx, request.SourceConfigPath, request.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return nil, nil, err
	}
	if err := service.requireUnusedRestoreOperation(ctx, run.lock.journal(), request); err != nil {
		return nil, nil, journalLookupFailure(ctx, journalKind, err)
	}
	admitted, err := service.admitTarget(ctx, live, request, run.purpose)
	return admitted, nil, err
}

// replaySuccessfulRestore answers an exact retry of a restore or a
// verification from its succeeded terminal record and reconciles the target's
// completion. It reads the journal through the caller's operation lock and
// writes nothing to the source.
func (service Service) replaySuccessfulRestore(ctx context.Context, run latestRestore) (Result, bool, error) {
	repository, err := service.evidenceRepository(run.lock)
	if err != nil {
		return Result{}, false, err
	}
	request := run.request
	prior, err := repository.FindEvidence(ctx, request.OperationID, request.Operation, request.AttemptID)
	record := prior.Completion
	if err != nil || record == nil {
		return Result{}, false, err
	}
	identity, err := service.completedRestoreIdentity(ctx, run, *record)
	if err != nil {
		return Result{}, false, err
	}
	if err := service.reconcileReplayedCompletion(ctx, repository, run, *record, identity); err != nil {
		return Result{}, false, err
	}
	result := resultForBackupSet(run.backupSet, "restore_operation", "cartulary.restore_operation.v1")
	if request.Operation == OperationRestoreVerifyLatest {
		result = resultForStoredBackupSet(run.backupSet)
		result.ArtifactRefs = append(result.ArtifactRefs, artifactRefFor("restore_verification", recovery.RestoreVerificationArtifactSchemaID, "restore_verification:"+request.OperationID.String(), result.BackupSetID))
	}
	bindings := identity.BindingDigests
	result.Recorded = record.times()
	result.restoreGeneration = record.RestoreGeneration
	result.targetBindings = &bindings
	return result, true, nil
}

// completedRestoreIdentity checks a succeeded terminal record against the
// selected backup and the target's completed marker, and returns the control
// identity the record was completed under.
func (service Service) completedRestoreIdentity(ctx context.Context, run latestRestore, record RecoveryCompletionRecord) (recovery.RestoreTargetIdentity, error) {
	backupSet, target := run.backupSet, run.live.target
	if record.Result != ResultSucceeded || record.BackupSetID == nil || *record.BackupSetID != backupSet.BackupSetID {
		return recovery.RestoreTargetIdentity{}, recovery.ErrTargetIncomplete
	}
	bindings := target.targetBindings()
	marker, err := recovery.ReadTargetMarker(ctx, run.live.targetPool)
	if err != nil {
		return recovery.RestoreTargetIdentity{}, err
	}
	targetGenerationID, err := admitCompletedTargetMarker(marker, run.purpose, bindings, record.StartedAt, record.CompletedAt)
	if err != nil {
		return recovery.RestoreTargetIdentity{}, err
	}
	completion := record.RestoreGeneration
	if completion == nil || record.TargetBindings == nil || *record.TargetBindings != bindings || completion.TargetGenerationID != targetGenerationID ||
		record.ConsistencyPointAt == nil || !record.ConsistencyPointAt.Equal(backupSet.ConsistencyPointAt) || !run.generation.AdmitsRestoreGeneration(*completion) {
		return recovery.RestoreTargetIdentity{}, recovery.ErrTargetIncomplete
	}
	return restoreControlIdentity(run.request, backupSet, run.generation, target, targetGenerationID, run.purpose), nil
}

// reconcileReplayedCompletion takes the target's serving lease, confirms the
// terminal record is unchanged under it, and brings the target's state to
// complete under that record's proof.
func (service Service) reconcileReplayedCompletion(ctx context.Context, repository RecoveryEvidenceRepository, run latestRestore, record RecoveryCompletionRecord, identity recovery.RestoreTargetIdentity) error {
	target, request := run.live.target, run.request
	if service.NewTargetAdmission == nil {
		return ErrTargetServingLeaseLost
	}
	admission, err := service.NewTargetAdmission(ctx, run.live.targetPool, minPositiveDuration(target.ServingLeaseAcquireTimeout, restoreTargetServingLeaseAcquireMax), target.ServingLeaseLossDetection)
	if err != nil {
		return err
	}
	defer releaseTargetAdmission(admission, target.ServingLeaseLossDetection, service.Observer)
	reread, err := repository.FindEvidence(admission.Context(), request.OperationID, request.Operation, request.AttemptID)
	confirmed := reread.Completion
	if err != nil || confirmed == nil {
		if err == nil {
			err = recovery.ErrTargetIncomplete
		}
		return err
	}
	original, err := EncodeRecoveryCompletion(record)
	if err != nil {
		return err
	}
	current, err := EncodeRecoveryCompletion(*confirmed)
	if err != nil || !bytes.Equal(original, current) {
		return recovery.ErrTargetIncomplete
	}
	proof, err := targetCompletionProof(*confirmed, identity, run.generation)
	if err == nil {
		err = recovery.ReconcileTargetCompletion(admission.Context(), admission, proof)
	}
	return err
}
