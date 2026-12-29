package application

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

type dueVerificationAttempt func(
	context.Context,
	recovery.BackupSet,
	uuid.UUID,
) (Result, error, bool)

func executeDueVerificationBatch(
	ctx context.Context,
	due []recovery.BackupSet,
	attemptTimeout time.Duration,
	newAttemptID func() uuid.UUID,
	run dueVerificationAttempt,
) (Result, error) {
	if len(due) == 0 {
		return Result{ArtifactRefs: []ArtifactRef{}, Status: ResultNoOp}, nil
	}
	if attemptTimeout <= 0 || newAttemptID == nil || run == nil {
		return Result{}, NewFailure(FailureVerificationInvariantCheck, errors.New("due verification batch configuration is invalid"))
	}

	outcome := resultForStoredBackupSet(due[0])
	var firstErr error
	for _, backupSet := range due {
		if err := ctx.Err(); err != nil {
			if firstErr != nil {
				return outcome, firstErr
			}
			return outcome, operationFailure(ctx, OperationRestoreVerifyDue, err)
		}
		attemptID := newAttemptID()
		if attemptID == uuid.Nil {
			return outcome, NewFailure(FailureVerificationInvariantCheck, errors.New("due verification attempt ID is empty"))
		}

		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		attemptOutcome, attemptErr, stop := run(attemptCtx, backupSet, attemptID)
		contextErr := attemptCtx.Err()
		cancel()

		outcome.ArtifactRefs = append(outcome.ArtifactRefs, attemptOutcome.ArtifactRefs...)
		// An attempt that returned no failure completed, and its journal record
		// says so. A deadline that passes afterwards is not its failure; the
		// loop sees a cancelled batch before the next attempt.
		if contextErr != nil && (attemptErr != nil || stop) {
			attemptErr = dueAttemptContextFailure(attemptCtx, attemptErr)
			stop = true
		}
		if attemptErr != nil && firstErr == nil {
			firstErr = attemptErr
		}
		if stop {
			if firstErr == nil {
				firstErr = NewFailure(FailureVerificationInvariantCheck, errors.New("due verification stopped without a recorded failure"))
			}
			return outcome, firstErr
		}
	}
	return outcome, firstErr
}

// dueAttemptContextFailure is the failure of an attempt whose context ended:
// the operation rule applied to the attempt context and its deadline.
func dueAttemptContextFailure(ctx context.Context, err error) error {
	if err == nil && ctx != nil {
		err = ctx.Err()
	}
	return operationFailure(ctx, OperationRestoreVerifyDue, err)
}

func dueAttemptMustStop(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	if kind, ok := FailureKindOf(err); ok {
		switch kind {
		case FailureTimeoutElapsed,
			FailureTargetServingTraffic,
			FailureTargetDatabaseNotFresh,
			FailureTargetObjectNamespaceNotFresh,
			FailureTargetMigrationPosition,
			FailureTargetMarkerMissing,
			FailureTargetMarkerInvalid,
			FailureOperationLockUnavailable,
			FailureVerificationJournalWrite:
			return true
		}
	}
	var stageErr *recovery.RestoreStageError
	if errors.As(err, &stageErr) {
		switch stageErr.Stage {
		case recovery.RestoreStepPostgresRestore, recovery.RestoreStepObjectStoreRestore:
			return true
		}
	}
	return false
}
