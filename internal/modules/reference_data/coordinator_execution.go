package reference_data

import (
	"context"
	"errors"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"time"

	extensiondeadline "github.com/JochiRaider/cartulary/internal/modules/extensions/deadline"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Execute is the only Reference Pack Jobs handler. Jobs owns queueing and the
// execution lease; this coordinator owns frozen inputs, verification, semantic
// publication and the terminal receipt transaction. Application assembly admits
// retained state before starting workers; execution validates only this
// operation's frozen inputs and selected cohort, within its verification budget.
func (c *Coordinator) Execute(ctx context.Context, execution jobs.Execution) (resultErr error) {
	monotonicStart := time.Now()
	start := c.now().UTC()
	executionCtx, executionCancel := context.WithDeadline(ctx, monotonicStart.Add(c.limits.verificationTimeout()))
	defer executionCancel()
	if _, err := c.operations.ObserveExecution(executionCtx, execution); err != nil {
		return err
	}
	var operationID uuid.UUID
	if err := c.pool.QueryRow(executionCtx, `SELECT operation_id FROM reference_pack_operations WHERE job_id=$1`, execution.JobID()).Scan(&operationID); err != nil {
		return err
	}
	a, err := c.beginAttempt(executionCtx, execution, operationID, start)
	if err != nil {
		return err
	}
	semanticOutcome := "failed"
	if a.Frozen.Kind == "reverify" || a.Frozen.Kind == "refresh" {
		var end func(string)
		executionCtx, end = observeReferenceOperation(executionCtx, c.observer, lifecycleOperation(a.Frozen.Kind))
		defer func() {
			if resultErr != nil {
				end(referenceOutcome(resultErr))
			} else {
				end(semanticOutcome)
			}
		}()
	}
	budgetCtx, cancel := context.WithDeadline(executionCtx, monotonicStart.Add(time.Duration(a.Frozen.TimeoutSeconds)*time.Second))
	defer cancel()
	preparationCtx, cancelPreparation := context.WithCancelCause(budgetCtx)
	defer cancelPreparation(nil)
	preparationCtx = c.lifetime.track(preparationCtx)
	observer := c.observeDuringPreparation(preparationCtx, execution, monotonicStart, cancelPreparation)
	return c.lifetime.Run(preparationCtx, func(preparationCtx context.Context) error {
		cancellation, err := c.prepareAttempt(preparationCtx, budgetCtx, execution, a, monotonicStart, observer)
		if errors.Is(err, extensiondeadline.ErrGraceExhausted) {
			return err
		}
		if err == nil {
			// Once the owner finalizer has proved commit, including a lost
			// acknowledgement, a later cancellation or deadline cannot change
			// this outcome.
			var outcome string
			if outcome, err = c.finalizeVerdict(budgetCtx, execution, a); err == nil {
				semanticOutcome = outcome
				return nil
			}
			if errors.Is(err, ErrJobFinalizationIndeterminate) {
				return err
			}
		}
		// A lost execution lease or process shutdown is recovered by Jobs. Leave
		// inputs and unpublished artifacts intact for the next execution attempt.
		if ctx.Err() != nil || errors.Is(err, jobs.ErrExecutionLost) {
			return err
		}
		verdict := classifyAbort(err, monotonicStart, a.Frozen.TimeoutSeconds, cancellation, "execution_failed")
		switch verdict.Outcome {
		case "canceled":
			semanticOutcome = "canceled"
		case "timed_out":
			semanticOutcome = "timeout"
		case "stale_state":
			semanticOutcome = "conflict"
		}
		return c.finalizeAbort(ctx, execution, a, verdict)
	})
}

// prepareAttempt verifies the frozen members of the attempt in order and
// stores a verdict for each. It observes the Job before the first member and
// after every member, within the verification budget. It returns the error
// that stopped preparation, with the cancellation sample if one was observed.
func (c *Coordinator) prepareAttempt(preparationCtx, budgetCtx context.Context, execution jobs.Execution, a executionAttempt, started time.Time, observer *executionObservation) (*int64, error) {
	// Changes to deployment limits between admission and restart cannot change
	// the interpretation of frozen bytes. They require a new explicit operation.
	var configuration string
	err := runVerificationHook(preparationCtx, c.hooks.BeforePreparation)
	if err == nil {
		err = c.pool.QueryRow(preparationCtx, `SELECT configuration_sha256 FROM reference_pack_current_set WHERE singleton`).Scan(&configuration)
	}
	if err == nil && configuration != a.Frozen.ConfigurationSHA256 {
		err = &OperationRejection{Reason: ReasonStaleAdmissionState}
	}
	var cancellation *int64
	observe := func() error {
		job, observeErr := c.operations.ObserveExecution(budgetCtx, execution)
		if observeErr != nil {
			return observeErr
		}
		if job.Status == jobs.StatusCancelRequested {
			sample := time.Since(started).Nanoseconds()
			cancellation = &sample
			return jobs.ErrCancellationRequested
		}
		return budgetCtx.Err()
	}
	if err == nil {
		err = observe()
	}
	for ordinal := int64(1); err == nil && ordinal <= a.Count; ordinal++ {
		var member frozenMember
		member, err = c.frozenMember(preparationCtx, a, ordinal)
		if err == nil {
			err = c.prepareMember(preparationCtx, a, member)
		}
		if err == nil {
			err = observe()
		}
	}
	observedCancellation, observedError := observer.finish()
	if errors.Is(err, extensiondeadline.ErrGraceExhausted) {
		return nil, err
	}
	if observedError != nil {
		return observedCancellation, observedError
	}
	return cancellation, err
}

// finalizeVerdict ends an attempt whose members all have verdicts. With no
// rejected member it publishes the attempt and completes the Job. Otherwise
// it fails the Job with the first rejection; the attempt still publishes,
// because a rejection is a verdict. It returns the outcome that telemetry
// reports once the owner finalizer has proved the commit.
func (c *Coordinator) finalizeVerdict(ctx context.Context, execution jobs.Execution, a executionAttempt) (string, error) {
	var failures int64
	if err := c.pool.QueryRow(ctx, `SELECT count(*) FROM reference_pack_attempt_members WHERE attempt_id=$1 AND verdict='content_rejected'`, a.ID).Scan(&failures); err != nil {
		return "", err
	}
	mutate := func(ctx context.Context, tx pgx.Tx) error { return publishAttemptTx(ctx, tx, a, c.now().UTC()) }
	if failures == 0 {
		code := map[string]string{"import": resultReferencePackImported, "reverify": resultReferencePackReverified, "refresh": resultReferencePacksRefreshed}[a.Frozen.Kind]
		refs, err := c.successfulResourceRefs(ctx, a)
		if err != nil {
			return "", err
		}
		_, err = c.finalizer.FinalizeReferencePackJobSuccess(ctx, JobSuccessFinalization{Execution: execution, FinalCommitID: ProfileID + ":" + a.OperationID.String(), Completion: jobs.SuccessCompletion{Progress: jobs.Progress{Completed: 1, Total: intPtr(1)}, ResultSummary: jobs.ResultSummary{Code: code, Message: code, ResourceRefs: refs}}, Mutate: mutate})
		return "success", err
	}
	var code, check, summaryID string
	var encoded []byte
	if err := c.pool.QueryRow(ctx, `SELECT failure_code,check_id,validation_summary_id,canonical_validation_summary FROM reference_pack_attempt_members WHERE attempt_id=$1 AND verdict='content_rejected' ORDER BY ordinal LIMIT 1`, a.ID).Scan(&code, &check, &summaryID, &encoded); err != nil {
		return "", err
	}
	summary, err := packformat.DecodeValidationSummary(encoded)
	if err != nil {
		return "", err
	}
	_, err = c.finalizer.FinalizeReferencePackJobFailure(ctx, JobFailureFinalization{Execution: execution, Completion: failedCompletion("reference_pack_verification_failed", map[string]any{"reason_code": code, "check_id": check, "failed_count": failures, "primary_issue_id": summary.PrimaryIssueID, "validation_summary_ref": summaryID, "total_issue_count": summary.Total, "retained_issue_count": summary.Retained, "issues_truncated": summary.Truncated}), Mutate: mutate})
	return "rejected", err
}

// abortCompletionTimeout bounds the transaction that records an abort. That
// transaction starts when verification is over, so the verification budget
// does not bound it.
const abortCompletionTimeout = 10 * time.Second

// finalizeAbort ends an attempt that proved no commit. The transaction records
// only the abort and clears an initial staged candidate; it cannot publish
// prepared content. A cause that classifyAbort left without a code is an
// internal error.
func (c *Coordinator) finalizeAbort(ctx context.Context, execution jobs.Execution, a executionAttempt, verdict abortVerdict) error {
	code, details := verdict.Code, verdict.Details
	if code == "" {
		code, details = "internal_error", map[string]any{}
	}
	completionCtx, cancel := context.WithTimeout(ctx, abortCompletionTimeout)
	defer cancel()
	mutate := func(ctx context.Context, tx pgx.Tx) error {
		return abortAttemptTx(ctx, tx, a, c.now().UTC(), verdict.Outcome)
	}
	var err error
	switch verdict.Outcome {
	case "canceled":
		_, err = c.finalizer.FinalizeReferencePackJobCancellation(completionCtx, JobCancellationFinalization{Execution: execution, Completion: jobs.CancellationCompletion{Progress: jobs.Progress{Completed: 0, Total: intPtr(1)}}, Mutate: mutate})
	case "timed_out":
		_, err = c.finalizer.FinalizeReferencePackJobTimeout(completionCtx, JobFailureFinalization{Execution: execution, Completion: failedCompletion(code, details), Mutate: mutate})
	default:
		_, err = c.finalizer.FinalizeReferencePackJobFailure(completionCtx, JobFailureFinalization{Execution: execution, Completion: failedCompletion(code, details), Mutate: mutate})
	}
	return err
}

// The abort classification below serves this coordinator and the portable
// path. It lives here because the module boundary grants the Extensions
// deadline package to this file.

// abortVerdict classifies an attempt whose commit is proven absent.
type abortVerdict struct {
	// Outcome is the attempt outcome.
	Outcome string
	// Code and Details classify the cause for the Job. A cause that has no
	// classification leaves both empty, and the caller applies its own default.
	Code    string
	Details map[string]any
}

// classifyAbort decides how an attempt that proved no commit ends. started is
// the monotonic start of the attempt and budgetSeconds its verification
// budget; zero means that no budget was activated. cancellation is the sample
// of an observed cancellation, if any. unsettled is the outcome of a cause
// that is neither cancellation nor expiry: an execution failure, or the
// content rejection that the portable path must still publish.
//
// Cancellation and expiry take precedence as extensiondeadline.Classify orders
// them. Otherwise an operation rejection names its reason, and a stale
// admission is its own outcome.
func classifyAbort(err error, started time.Time, budgetSeconds int64, cancellation *int64, unsettled string) abortVerdict {
	if errors.Is(err, jobs.ErrCancellationRequested) && cancellation == nil {
		sample := time.Since(started).Nanoseconds()
		cancellation = &sample
	}
	var expiry *int64
	if budgetSeconds != 0 {
		if deadline := extensiondeadline.New(0, budgetSeconds, nil); deadline.Expired(time.Since(started).Nanoseconds()) {
			expiry = &deadline.MonotonicNS
		}
	}
	verdict := abortVerdict{Outcome: unsettled}
	switch extensiondeadline.Classify(extensiondeadline.CommitProvenAbsent, cancellation, expiry) {
	case extensiondeadline.OutcomeCanceled:
		verdict.Outcome = "canceled"
	case extensiondeadline.OutcomeTimedOut:
		verdict = abortVerdict{Outcome: "timed_out", Code: "reference_pack_verification_failed", Details: map[string]any{"reason_code": "verification_timeout"}}
	default:
		var rejected *OperationRejection
		if errors.As(err, &rejected) {
			verdict.Code, verdict.Details = "reference_pack_operation_rejected", map[string]any{"reason_code": rejected.Reason}
			if rejected.Reason == ReasonStaleAdmissionState {
				verdict.Outcome = "stale_state"
			}
		}
	}
	return verdict
}

func (c *Coordinator) successfulResourceRefs(ctx context.Context, a executionAttempt) ([]jobs.ResourceRef, error) {
	rows, err := c.pool.Query(ctx, `SELECT pack_key,pack_version FROM reference_pack_attempt_members WHERE attempt_id=$1 AND verdict='succeeded' ORDER BY ordinal LIMIT 1024`, a.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	refs := []jobs.ResourceRef{}
	for rows.Next() {
		var key, version string
		if err := rows.Scan(&key, &version); err != nil {
			return nil, err
		}
		route := referencePackRoute(key, version)
		refs = append(refs, jobs.ResourceRef{Kind: "reference_pack_version", ID: route, Route: route})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if a.Frozen.Kind != "refresh" && len(refs) != 1 {
		return nil, errors.New("reference pack: successful operation lacks exact resource")
	}
	return refs, nil
}
