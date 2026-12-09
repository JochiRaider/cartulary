package imports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

func (s *service) registerJobHandlers() error {
	if s == nil || s.jobRunner == nil {
		return fmt.Errorf("imports worker registration unavailable")
	}
	if err := s.jobRunner.RegisterHandler(importDiscoveryJobHandlerName, s.executeDiscoveryJob); err != nil {
		return err
	}
	if err := s.jobRunner.RegisterHandler(importApplyJobHandlerName, s.executeApplyJob); err != nil {
		return err
	}
	return nil
}

func (s *service) executeDiscoveryJob(ctx context.Context, execution jobs.Execution) error {
	var payload discoveryJobHandlerPayload
	if err := s.decodeJobPayload(ctx, execution, &payload); err != nil {
		return err
	}
	sessionID, err := uuid.Parse(payload.ImportSessionID)
	if err != nil {
		return err
	}
	return s.completeDiscoveryJob(ctx, execution, sessionID)
}

func (s *service) completeDiscoveryJob(ctx context.Context, execution jobs.Execution, importSessionID uuid.UUID) error {
	jobID := execution.JobID()
	total := 1
	if !s.prepareClaimedJob(ctx, execution, total) {
		job, err := s.jobManager.ObserveExecution(ctx, execution)
		if err == nil && job.Status == jobs.StatusCanceled {
			return s.store.cancelDiscovery(ctx, importSessionID, s.now())
		}
		return nil
	}
	_, err := s.jobSuccessFinalizer.FinalizeImportJobSuccess(ctx, JobSuccessFinalization{
		FinalCommitID: "import.discovery:" + jobID.String(),
		Execution:     execution,
		Completion: jobs.SuccessCompletion{
			Progress: jobs.Progress{Completed: 1, Total: &total},
			ResultSummary: jobs.ResultSummary{
				Code:    "import_session_discovered",
				Message: "Import session discovered.",
				ResourceRefs: []jobs.ResourceRef{{
					Kind:  "import_session",
					ID:    importSessionID.String(),
					Route: "/api/v1/import-sessions/" + importSessionID.String(),
				}},
			},
		},
		Mutate: func(ctx context.Context, tx pgx.Tx) error {
			return s.discoverSessionUnitsTx(ctx, tx, importSessionID)
		},
	})
	var rejected *discoveryRejection
	if errors.As(err, &rejected) {
		return s.failDiscoveryJob(ctx, execution, importSessionID, rejected.apiErr)
	}
	return err
}

// discoverSessionUnitsTx writes each unit as discovery decodes it, inside the
// transaction that completes the job, so a rejected source leaves no units.
func (s *service) discoverSessionUnitsTx(ctx context.Context, tx pgx.Tx, importSessionID uuid.UUID) error {
	now := s.now()
	kind, source, err := s.store.lockDiscoverySourceTx(ctx, tx, importSessionID)
	var changed *applyBlockedError
	if errors.As(err, &changed) {
		// The stored source no longer matches its digest, and every attempt
		// would read the same bytes.
		return &discoveryRejection{apiErr: &httpapi.APIError{Status: http.StatusConflict, Code: "import_apply_blocked", Details: map[string]any{"reason_code": changed.ReasonCode}}}
	}
	if err != nil {
		return err
	}
	sequence := 0
	if err := s.discoverImportUnits(ctx, kind, source, func(unit discoveredUnit) error {
		sequence++
		return s.store.insertDiscoveredUnitTx(ctx, tx, importSessionID, unit, sequence, now)
	}); err != nil {
		return err
	}
	return s.store.markDiscoveredTx(ctx, tx, importSessionID, now)
}

// failDiscoveryJob ends the job with the source error and records it as the
// session's blocking diagnostic. A source that discovery rejects, or a stored
// source that fails its digest check, stays so, and the failure is not
// retryable.
func (s *service) failDiscoveryJob(ctx context.Context, execution jobs.Execution, importSessionID uuid.UUID, apiErr *httpapi.APIError) error {
	total := 1
	reasonCode, _ := apiErr.Details["reason_code"].(string)
	message := "The source exceeds the permitted import or archive limits."
	switch apiErr.Code {
	case "import_source_unsupported":
		message = "The source cannot be imported."
	case "import_apply_blocked":
		message = "The stored source no longer matches its digest."
	}
	diagnostic := map[string]any{"code": apiErr.Code, "reason_code": reasonCode, "message": message}
	_, err := s.jobSuccessFinalizer.FinalizeImportJobFailure(ctx, JobFailureFinalization{
		Execution: execution,
		Completion: jobs.FailureCompletion{
			Progress: jobs.Progress{Completed: 0, Total: &total},
			ErrorSummary: jobs.ErrorSummary{
				Code:      apiErr.Code,
				Message:   "Import discovery failed.",
				Retryable: false,
				Details:   cloneStringAnyMap(apiErr.Details),
			},
		},
		Mutate: func(ctx context.Context, tx pgx.Tx) error {
			return s.store.failDiscoveryTx(ctx, tx, importSessionID, diagnostic, s.now())
		},
	})
	return err
}

func (s *service) decodeJobPayload(ctx context.Context, execution jobs.Execution, target any) error {
	payload, err := s.jobManager.HandlerPayload(ctx, execution)
	if err != nil {
		return err
	}
	if len(payload) == 0 {
		return fmt.Errorf("missing import job payload")
	}
	return json.Unmarshal(payload, target)
}

func (s *service) prepareClaimedJob(ctx context.Context, execution jobs.Execution, total int) bool {
	if total <= 0 {
		total = 1
	}
	if _, err := s.jobManager.UpdateProgress(ctx, execution, jobs.Progress{Completed: 0, Total: &total}, nil); err == nil {
		return true
	}
	job, err := s.jobManager.ObserveExecution(ctx, execution)
	if err != nil {
		return false
	}
	switch job.Status {
	case jobs.StatusCancelRequested:
		_, _ = s.jobManager.CompleteCanceled(ctx, execution, jobs.CancellationCompletion{
			Progress: jobs.Progress{Completed: 0, Total: &total},
		})
		return false
	default:
		return false
	}
}
