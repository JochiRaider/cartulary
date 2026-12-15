package incidentbundles

import (
	"context"
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// The common finalizer has either not begun or proved rollback before this is
// called. Keep abort publication outside the expired verification context.
func (w *incidentBundleWorker) finishImportFailure(ctx context.Context, scope *reference_data.IncidentReferenceExecution, execution jobs.Execution, cause error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// Ordinary cancellation permits bounded abort publication, but its local
	// timeout must retain the enclosing execution's tracker and fatal selection.
	return scope.CompleteFinalization(func(completion context.Context) error {
		return w.finalizeImportFailure(completion, scope, execution, cause)
	})
}

func (w *incidentBundleWorker) finalizeImportFailure(ctx context.Context, scope *reference_data.IncidentReferenceExecution, execution jobs.Execution, cause error) error {
	finish, cancel := context.WithTimeout(ctx, w.operationTimeout)
	defer cancel()
	// One rejected publication may reveal cancellation or a changed frozen
	// dependency. Reclassify proven absence once, without re-verifying/rebasing.
	for pass := 0; pass < 2; pass++ {
		outcome, code, details, classificationErr := scope.ClassifyAbsent(finish, cause)
		if classificationErr != nil || outcome == "recoverable" {
			return classificationErr
		}
		// Reference Data's own verdict, when it reached one, is the outcome;
		// otherwise the module classifies the cause.
		failure := jobFailure{completion: failedCompletion(code, details)}
		if code == "" {
			failure = classifyFailure(importJob, execution.JobID(), cause, w.transactions)
		}
		mutate := scope.AbortTx
		publication, stop := scope.FinalizationContext(finish)
		var err error
		switch {
		case outcome == "canceled":
			_, err = w.jobFinalizer.FinalizeIncidentBundleJobCancellation(publication, JobCancellationFinalization{Execution: execution, Completion: jobs.CancellationCompletion{Progress: jobs.Progress{Completed: 0, Total: intPtr(1)}}, Mutate: mutate})
		case outcome == "timed_out" || failure.timedOut:
			_, err = w.jobFinalizer.FinalizeIncidentBundleJobTimeout(publication, JobFailureFinalization{Execution: execution, Completion: failure.completion, Mutate: mutate})
		default:
			_, err = w.jobFinalizer.FinalizeIncidentBundleJobFailure(publication, JobFailureFinalization{Execution: execution, Completion: failure.completion, Mutate: mutate})
		}
		stop()
		if err == nil || errors.Is(err, ErrJobFinalizationIndeterminate) {
			return err
		}
		if !errors.Is(err, jobs.ErrCancellationRequested) && !errors.Is(err, context.DeadlineExceeded) && !reference_data.IsStaleAdmissionState(err) {
			return err
		}
		cause = err
	}
	return cause
}

func fatalImportFailure(err error) bool {
	var fatal interface{ FatalReasonCode() string }
	return errors.As(err, &fatal) && fatal.FatalReasonCode() != ""
}

func importCleanupError(primary, cleanup error) error {
	if fatalImportFailure(primary) {
		return primary
	}
	if cleanup != nil {
		return cleanup
	}
	return primary
}
