package application

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// Every restore operation ends the same way: it takes the target's serving
// lease, admits the restore on the target together with its journal admission,
// runs its payload against the fenced target, and settles the attempt with a
// terminal record. The stages below are that sequence. The operations differ
// only in what they pass to it: the journal that records the attempt, the
// payload, and whether settling completes the target or resets it.
//
// Progress follows the work. The runner reports each payload phase as it
// starts, settling reports journal_write before it writes the terminal
// record, and finalize is reported only after settling succeeded.

// admittedTarget is a restore target under its serving lease: the lease, the
// target generation its marker names, and the target's open handles.
type admittedTarget struct {
	admission     TargetServingAdmission
	generationID  uuid.UUID
	bindings      recovery.TargetBindingDigests
	target        recovery.RestoreVerificationTarget
	opened        bool
	lossDetection time.Duration
	observer      Observer
}

// close releases the target's handles and then its serving lease. The caller
// releases the operation lock afterwards, so an operation that takes the lock
// next never meets a lease this one still holds.
func (admitted *admittedTarget) close() {
	if admitted.opened {
		_ = admitted.target.ProofScratch.Close()
		admitted.target.ExportOutputs.Close()
		admitted.target.ReferencePacks.Close()
		admitted.opened = false
	}
	releaseTargetAdmission(admitted.admission, admitted.lossDetection, admitted.observer)
	admitted.admission = nil
}

// admitTarget takes the target's serving lease and publishes or renews its
// marker, checks the target again under the lease, and opens the target's
// handles. A failure releases whatever was taken.
func (service Service) admitTarget(ctx context.Context, live *restoreRuntime, request operationRequest, purpose string) (_ *admittedTarget, err error) {
	admission, err := service.acquireTargetAdmission(ctx, live.target, live.targetPool, purpose, live.targetObjects)
	if err != nil {
		return nil, err
	}
	admitted := &admittedTarget{admission: admission, bindings: live.target.targetBindings(), lossDetection: live.target.ServingLeaseLossDetection, observer: service.Observer}
	defer func() {
		if err != nil {
			admitted.close()
		}
	}()
	if err := service.preflightRestoreTarget(admission.Context(), request.SourceConfigPath, request.TargetConfigPath, live.source, live.target, live.targetPool, live.targetObjects); err != nil {
		return nil, err
	}
	generationID, ok := admittedTargetGenerationID(admission)
	if !ok {
		return nil, NewFailure(FailureTargetMarkerInvalid, errors.New("restore target generation was not retained after admission"))
	}
	target, err := service.restoreVerificationTarget(live.target, admission.TargetDatabase(), live.targetObjects, request.OperationID, generationID)
	if err != nil {
		kind := FailureRestoreProjectionRebuild
		if purpose == RestoreVerificationTargetPurpose {
			kind = FailureVerificationProjectionRebuild
		}
		return nil, NewFailure(kind, err)
	}
	admitted.generationID, admitted.target, admitted.opened = generationID, target, true
	return admitted, nil
}

// restoreSteps are the parts of an admitted restore that differ between the
// restore operations.
type restoreSteps struct {
	// admit appends the attempt's journal admission. It runs inside the step
	// that publishes the target's restoring state, so the two are decided
	// together (Core 01 REQ-01-648).
	admit func(context.Context) error
	// run is the payload. It gets the fenced target and returns the
	// attempt's outcome.
	run func(context.Context, recovery.RestoreVerificationTarget, *recovery.FencedRestore) (Result, error)
	// settle writes the terminal record for the outcome and failure it is
	// given, and completes or resets the target. It runs once, after run and
	// only for an attempt whose admission was journaled. It may replace both.
	settle func(outcome *Result, failure *error, fence *recovery.FencedRestore)
	// refused classifies a restore admission that failed.
	refused func(error) error
}

// runAdmittedRestore admits the restore on the target, runs the payload and
// settles the attempt. The fence closes after settling, whatever the outcome.
func (service Service) runAdmittedRestore(
	admitted *admittedTarget,
	runner *recovery.RestoreRunner,
	verified *recovery.VerifiedBackup,
	identity recovery.RestoreTargetIdentity,
	steps restoreSteps,
) (outcome Result, err error) {
	var fence *recovery.FencedRestore
	started := false
	defer func() {
		if fence != nil {
			_ = fence.Close()
		}
	}()
	defer func() {
		if started {
			steps.settle(&outcome, &err, fence)
		}
	}()
	ctx := admitted.admission.Context()
	fence, err = runner.AdmitRestore(ctx, admitted.admission, admitted.target.RestoreTarget, verified, identity, func(work context.Context) error {
		admitErr := steps.admit(work)
		started = admitErr == nil
		return admitErr
	})
	if err != nil {
		return resultForStoredBackupSet(verified.BackupSet()), steps.refused(err)
	}
	admitted.target.RestoreTarget = fence.Target()
	return steps.run(ctx, admitted.target, fence)
}

// completeTarget is the settle step of a restore that leaves its target ready
// to serve: the terminal record, then the target's completion under the proof
// that record gives.
func (service Service) completeTarget(admitted *admittedTarget, journal journalRoute, request operationRequest, backupSet recovery.BackupSet, identity recovery.RestoreTargetIdentity, generation recovery.RecoveryGenerationIdentity, progress ProgressSink) func(*Result, *error, *recovery.FencedRestore) {
	return func(outcome *Result, failure *error, fence *recovery.FencedRestore) {
		*outcome = resultForAdmittedRestore(*outcome, identity, backupSet)
		reportProgress(progress, "journal_write", 0, nil)
		service.finishAdmittedRestore(admitted.admission.Context(), journal, request, *outcome, failure, fence, identity, generation)
	}
}
