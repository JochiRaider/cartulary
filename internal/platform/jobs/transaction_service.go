package jobs

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ProgressIntent is the Jobs-owned producer contract. It contains only the
// public common-job resource needed by Collaboration; worker-private state is
// deliberately absent.
type ProgressIntent struct {
	IntentKey        string
	IncidentID       uuid.UUID
	CanonicalPayload json.RawMessage
	SourceIdentity   string
	CreatedAt        time.Time
}

// ProgressIntentAppender is the narrow consumer-owned port implemented by
// application composition. Jobs never receives Collaboration storage access.
type ProgressIntentAppender interface {
	AppendProgressIntentTx(context.Context, pgx.Tx, ProgressIntent) error
}

// TransactionService binds Jobs' transaction-scoped operations to its
// configured durable intent producer.
type TransactionService struct {
	progressIntents       ProgressIntentAppender
	routeIdempotency      RouteIdempotencyPort
	extensionCancellation ExtensionCancellationPort
	terminalEffects       TerminalEffects
	catalog               *Catalog
	selection             *RuntimeSelection
}

// ReadTerminalResourceTx supplies an immutable terminal observation to the
// finalization owner after a lost commit acknowledgement. It acquires the row
// lock so an in-flight transition cannot be mistaken for a completed outcome.
func (s *TransactionService) ReadTerminalResourceTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) (Resource, error) {
	resource, err := getJobTx(ctx, tx, jobID)
	if err != nil {
		return Resource{}, err
	}
	if resource.Status != StatusSucceeded && resource.Status != StatusFailed && resource.Status != StatusCanceled {
		return Resource{}, ErrInvalidTransition
	}
	return resource, nil
}

type ExtensionFinalizationContext struct {
	Scope                   Scope
	OperatorOperationID     uuid.UUID
	Definition              Definition
	IdempotencyIdentity     json.RawMessage
	IdempotencyRouteKey     string
	IdempotencyScopeKey     string
	NormalizedRequestSHA256 string
	ActorUserID             uuid.UUID
	ClientTxnID             string
}

func NewTransactionService(progressIntents ProgressIntentAppender, ownerPorts OwnerTransactionPorts, catalog *Catalog, selection *RuntimeSelection) (*TransactionService, error) {
	if progressIntents == nil || ownerPorts.RouteIdempotency == nil || ownerPorts.ExtensionCancellation == nil || ownerPorts.TerminalEffects == nil || catalog == nil ||
		selection == nil || selection.catalog != catalog {
		return nil, errors.New("jobs transaction service requires progress, route idempotency, and extension cancellation and terminal-effects ports")
	}
	return &TransactionService{
		progressIntents:       progressIntents,
		routeIdempotency:      ownerPorts.RouteIdempotency,
		extensionCancellation: ownerPorts.ExtensionCancellation,
		terminalEffects:       ownerPorts.TerminalEffects,
		catalog:               catalog,
		selection:             selection,
	}, nil
}

func (s *TransactionService) CreateQueuedTx(ctx context.Context, tx pgx.Tx, params EnqueueParams, now time.Time) (Resource, error) {
	if s == nil || s.progressIntents == nil {
		return Resource{}, ErrNotConfigured
	}
	jobKind := params.JobKind
	if !s.selection.containsJobKind(jobKind) {
		return Resource{}, fmt.Errorf("%w: job kind is not admitted", ErrInvalidJobDefinition)
	}
	definition, present := s.catalog.definition(jobKind)
	if !present {
		return Resource{}, fmt.Errorf("%w: unknown job kind", ErrInvalidJobDefinition)
	}
	resource, err := createDefinedQueuedTx(ctx, tx, params, definition, now)
	if err != nil {
		return Resource{}, err
	}
	if err := s.appendProgressIntentTx(ctx, tx, resource); err != nil {
		return Resource{}, err
	}
	return resource, nil
}

// incidentJobCapacityLockSeed namespaces the advisory locks that serialize
// admissions under a per-incident Job cap.
const incidentJobCapacityLockSeed int64 = 49006007

// HoldIncidentJobCapacityTx is the admission step under a per-incident Job
// cap. It locks the incident's admissions of jobKind until tx ends, then
// counts the incident's non-terminal Jobs of that kind, at most maximum+1.
// Every admission that takes this step counts after the Jobs queued by the
// admissions before it have committed or rolled back, so a producer that
// queues its Job in tx only when the count is below its cap keeps the cap
// under concurrent requests. Admissions for other incidents or kinds do not
// wait. The count must see the Jobs committed while the step waited, which
// only a read committed transaction does: in repeatable read it would read
// the snapshot of tx's first statement. The step refuses any other level.
func (s *TransactionService) HoldIncidentJobCapacityTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, jobKind string, maximum int64) (int64, error) {
	if err := s.checkIncidentJobCount(tx, incidentID, jobKind, maximum); err != nil {
		return 0, err
	}
	var isolation string
	if err := tx.QueryRow(ctx, `SELECT current_setting('transaction_isolation')`).Scan(&isolation); err != nil {
		return 0, fmt.Errorf("read incident job capacity isolation: %w", err)
	}
	if isolation != "read committed" {
		return 0, fmt.Errorf("jobs: incident job capacity needs a read committed transaction, not %s", isolation)
	}
	if _, err := tx.Exec(ctx, `
SELECT pg_advisory_xact_lock(hashtextextended($1::text, $2))
`, incidentID.String()+"/"+jobKind, incidentJobCapacityLockSeed); err != nil {
		return 0, fmt.Errorf("lock incident job capacity: %w", err)
	}
	return s.CountNonterminalIncidentJobsTx(ctx, tx, incidentID, jobKind, maximum)
}

// CountNonterminalIncidentJobsTx is the bounded admission view exposed to
// incident-scoped job producers. It keeps Jobs lifecycle state behind a narrow
// port while allowing the producer's declaration mutation and quota decision
// to share one transaction. It reads committed Jobs and takes no lock: a cap
// decided on it holds only for a producer that serializes its admissions
// another way, as Network Flow does by locking the incident row first.
// HoldIncidentJobCapacityTx is the step that serializes them itself.
func (s *TransactionService) CountNonterminalIncidentJobsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, jobKind string, maximum int64) (int64, error) {
	if err := s.checkIncidentJobCount(tx, incidentID, jobKind, maximum); err != nil {
		return 0, err
	}
	var count int64
	err := tx.QueryRow(ctx, `
SELECT COUNT(*)
  FROM (
        SELECT 1
          FROM jobs
         WHERE scope_kind = 'incident'
           AND incident_id = $1
           AND job_kind = $2
           AND status IN ('queued', 'running', 'cancel_requested')
         LIMIT $3
       ) bounded_nonterminal_jobs
`, incidentID, jobKind, maximum+1).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count nonterminal incident jobs: %w", err)
	}
	return count, nil
}

func (s *TransactionService) checkIncidentJobCount(tx pgx.Tx, incidentID uuid.UUID, jobKind string, maximum int64) error {
	if s == nil || tx == nil || incidentID == uuid.Nil || jobKind == "" || maximum < 1 {
		return ErrNotConfigured
	}
	if !s.selection.containsJobKind(jobKind) {
		return fmt.Errorf("%w: job kind is not admitted", ErrInvalidJobDefinition)
	}
	return nil
}

func (s *TransactionService) CompleteSucceededTx(ctx context.Context, tx pgx.Tx, execution Execution, completion SuccessCompletion, now time.Time) (Resource, error) {
	if s == nil || s.progressIntents == nil {
		return Resource{}, ErrNotConfigured
	}
	if err := s.validateExecutionTx(ctx, tx, execution, false); err != nil {
		return Resource{}, err
	}
	kind, err := jobKindTx(ctx, tx, execution.jobID)
	if err != nil {
		return Resource{}, err
	}
	definition, present := s.catalog.definition(kind)
	if !present {
		return Resource{}, ErrInvalidJobDefinition
	}
	normalized, _, _, _, err := CanonicalTerminalSuccess(definition, &completion.ResultSummary)
	if err != nil {
		return Resource{}, err
	}
	completion.ResultSummary = *normalized
	summary := completion.ResultSummary
	resource, err := completeSucceededTx(ctx, tx, terminalTransition{
		JobID: execution.jobID, Progress: completion.Progress,
		ResultSummary: &summary, Message: completion.Message,
	}, now)
	if err != nil {
		return Resource{}, err
	}
	if err := s.appendProgressIntentTx(ctx, tx, resource); err != nil {
		return Resource{}, err
	}
	return resource, nil
}

func (s *TransactionService) CompleteFailedTx(ctx context.Context, tx pgx.Tx, execution Execution, completion FailureCompletion, now time.Time) (Resource, error) {
	summary := completion.ErrorSummary
	return s.completeExecutionTerminalTx(ctx, tx, execution, terminalTransition{
		JobID: execution.jobID, Progress: completion.Progress,
		ErrorSummary: &summary, Message: completion.Message,
	}, now, StatusFailed, false)
}

// CompleteTimedOutTx records a proven-absent publication classified as a
// timeout by the owner's shared deadline policy. Cancellation observed at or
// after expiry cannot reverse it; ordinary failure still rejects cancellation.
func (s *TransactionService) CompleteTimedOutTx(ctx context.Context, tx pgx.Tx, execution Execution, completion FailureCompletion, now time.Time) (Resource, error) {
	summary := completion.ErrorSummary
	return s.completeExecutionTerminalTx(ctx, tx, execution, terminalTransition{JobID: execution.jobID, Progress: completion.Progress, ErrorSummary: &summary, Message: completion.Message}, now, StatusFailed, true)
}

func (s *TransactionService) CompleteCanceledTx(ctx context.Context, tx pgx.Tx, execution Execution, completion CancellationCompletion, now time.Time) (Resource, error) {
	summary := completion.ResultSummary
	if summary.Code == "" && summary.Message == "" {
		summary = ResultSummary{Code: "job_canceled", Message: "Job canceled."}
	}
	return s.completeExecutionTerminalTx(ctx, tx, execution, terminalTransition{
		JobID: execution.jobID, Progress: completion.Progress,
		ResultSummary: &summary, Message: completion.Message,
	}, now, StatusCanceled, true)
}

// ValidateExecutionTx serializes owner work with cancellation and attempt
// replacement. The opaque execution must still own an unexpired lease.
func (s *TransactionService) ValidateExecutionTx(ctx context.Context, tx pgx.Tx, execution Execution) error {
	return s.validateExecutionTx(ctx, tx, execution, false)
}

// ValidateCancellationExecutionTx proves that an execution still owns its
// lease while permitting the cancel-requested state required by a cancellation
// finalizer. It must not be used to authorize owner mutations.
func (s *TransactionService) ValidateCancellationExecutionTx(ctx context.Context, tx pgx.Tx, execution Execution) error {
	return s.validateExecutionTx(ctx, tx, execution, true)
}

func (s *TransactionService) validateExecutionTx(
	ctx context.Context,
	tx pgx.Tx,
	execution Execution,
	allowCancellationRequested bool,
) error {
	if s == nil || tx == nil || !execution.valid() {
		return ErrNotConfigured
	}
	// Owner transactions serialize Job transitions through the transition
	// lock. The row is held only FOR KEY SHARE, which lease renewal's update
	// does not conflict with, so the attempt's own transaction never delays or
	// starves its lease (Core 01 REQ-01-453). Terminal transitions still take
	// the row FOR UPDATE when they change it.
	if err := lockTransitionTx(ctx, tx, execution.jobID); err != nil {
		return err
	}
	var status string
	err := tx.QueryRow(ctx, `
SELECT status
  FROM jobs
 WHERE job_id = $1
   AND handler_attempt_id = $2
   AND handler_lease_expires_at > clock_timestamp()
   AND status IN ('running', 'cancel_requested')
 FOR KEY SHARE
`, execution.jobID, execution.attemptID).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrExecutionLost
	}
	if err != nil {
		return err
	}
	if status == StatusCancelRequested && !allowCancellationRequested {
		return ErrCancellationRequested
	}
	return nil
}

// ExtensionFinalizationContextTx validates and locks a runnable extension job,
// then returns only the definition and replay facts required by its owner
// finalizer. Callers never query Jobs storage directly.
func (s *TransactionService) ExtensionFinalizationContextTx(ctx context.Context, tx pgx.Tx, execution Execution) (ExtensionFinalizationContext, error) {
	return s.extensionFinalizationContextTx(ctx, tx, execution, false)
}

func (s *TransactionService) ExtensionCancellationContextTx(ctx context.Context, tx pgx.Tx, execution Execution) (ExtensionFinalizationContext, error) {
	return s.extensionFinalizationContextTx(ctx, tx, execution, true)
}

func (s *TransactionService) extensionFinalizationContextTx(ctx context.Context, tx pgx.Tx, execution Execution, allowCancellation bool) (ExtensionFinalizationContext, error) {
	if s == nil || s.catalog == nil || tx == nil || !execution.valid() {
		return ExtensionFinalizationContext{}, ErrNotConfigured
	}
	if err := s.validateExecutionTx(ctx, tx, execution, allowCancellation); err != nil {
		return ExtensionFinalizationContext{}, err
	}
	var metadata ExtensionFinalizationContext
	var ownerProfileID string
	var jobKind string
	var workerKind string
	var submitter, operatorOperation *uuid.UUID
	var scope Scope
	var authPolicy string
	var cancelable bool
	err := tx.QueryRow(ctx, `
SELECT extension_owner_profile_id, job_kind, handler_name,
       extension_idempotency_identity, COALESCE(extension_idempotency_route_key,''),
       COALESCE(extension_idempotency_scope_key,''), extension_normalized_request_sha256,
       submitted_by_user_id, scope_kind, incident_id, auth_policy, submitting_operator_operation_id, cancelable
  FROM jobs
 WHERE job_id = $1
	AND handler_attempt_id = $2
	AND handler_lease_expires_at > now()
	AND (status = 'running' OR ($3 AND status = 'cancel_requested'))
 FOR KEY SHARE
`, execution.jobID, execution.attemptID, allowCancellation).Scan(
		&ownerProfileID,
		&jobKind,
		&workerKind,
		&metadata.IdempotencyIdentity,
		&metadata.IdempotencyRouteKey,
		&metadata.IdempotencyScopeKey,
		&metadata.NormalizedRequestSHA256,
		&submitter, &scope.Kind, &scope.IncidentID, &authPolicy, &operatorOperation, &cancelable,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return ExtensionFinalizationContext{}, ErrInvalidTransition
	}
	if err != nil {
		return ExtensionFinalizationContext{}, err
	}
	definition, present := s.catalog.definition(jobKind)
	if !present || definition.Extension == nil ||
		definition.Extension.OwnerProfileID != ownerProfileID || definition.HandlerName != workerKind {
		return ExtensionFinalizationContext{}, ErrInvalidJobDefinition
	}
	if submitter != nil {
		metadata.ActorUserID = *submitter
	}
	if operatorOperation != nil {
		metadata.OperatorOperationID = *operatorOperation
	}
	if err := validateExtensionAdmission(EnqueueParams{
		Scope: scope, AuthPolicy: authPolicy, SubmittedByUserID: metadata.ActorUserID, OperatorOperationID: metadata.OperatorOperationID, Cancelable: cancelable,
		Extension: &ExtensionJobAdmission{OwnerProfileID: ownerProfileID, IdempotencyIdentity: metadata.IdempotencyIdentity,
			IdempotencyRouteKey: metadata.IdempotencyRouteKey, IdempotencyScopeKey: metadata.IdempotencyScopeKey, NormalizedRequestSHA256: metadata.NormalizedRequestSHA256},
	}, definition); err != nil {
		return ExtensionFinalizationContext{}, err
	}
	metadata.Scope = scope
	metadata.Definition = definition
	if definition.Extension.IdempotencyPolicy == "required" {
		identity, err := decodeRouteIdentity(metadata.IdempotencyIdentity, definition.Extension.IdentitySchemaID)
		if err != nil {
			return ExtensionFinalizationContext{}, err
		}
		metadata.ClientTxnID = identity.ClientTxnID
	}
	return metadata, nil
}

// ValidateInactiveJobTx acquires Jobs' transition lock and proves that the
// reconciliation candidate is still the same mutable, extension-owned job
// observed by the Extensions owner. The lock remains held by the caller's
// transaction while owner evidence is classified and the terminal state is
// committed.
type InactiveJobGrant struct {
	jobID             uuid.UUID
	ownerProfileID    string
	storedSubmittedAt time.Time
}

type InactiveTerminalOutcome struct {
	status  string
	result  *ResultSummary
	failure *ErrorSummary
}

func NewInactiveSuccessOutcome(summary ResultSummary) InactiveTerminalOutcome {
	return InactiveTerminalOutcome{status: StatusSucceeded, result: &summary}
}

func NewInactiveFailureOutcome(summary ErrorSummary) InactiveTerminalOutcome {
	return InactiveTerminalOutcome{status: StatusFailed, failure: &summary}
}

func NewInactiveCancellationOutcome() InactiveTerminalOutcome {
	summary := ResultSummary{Code: "job_canceled", Message: "Job canceled."}
	return InactiveTerminalOutcome{status: StatusCanceled, result: &summary}
}

func (s *TransactionService) ValidateInactiveJobTx(
	ctx context.Context,
	tx pgx.Tx,
	jobID uuid.UUID,
	ownerProfileID string,
	submittedAt time.Time,
) (InactiveJobGrant, error) {
	if s == nil || s.catalog == nil || tx == nil || jobID == uuid.Nil || ownerProfileID == "" || submittedAt.IsZero() {
		return InactiveJobGrant{}, ErrNotConfigured
	}
	if err := lockTransitionTx(ctx, tx, jobID); err != nil {
		return InactiveJobGrant{}, err
	}
	var storedOwnerProfileID string
	var jobKind string
	var storedSubmittedAt time.Time
	err := tx.QueryRow(ctx, `
SELECT extension_owner_profile_id, job_kind, submitted_at
  FROM jobs
 WHERE job_id = $1
   AND status IN ('queued', 'running', 'cancel_requested')
`, jobID).Scan(&storedOwnerProfileID, &jobKind, &storedSubmittedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return InactiveJobGrant{}, ErrInvalidTransition
	}
	if err != nil {
		return InactiveJobGrant{}, err
	}
	definition, present := s.catalog.definition(jobKind)
	if !present || definition.Extension == nil || definition.Extension.OwnerProfileID != ownerProfileID ||
		storedOwnerProfileID != ownerProfileID || !storedSubmittedAt.Equal(submittedAt) {
		return InactiveJobGrant{}, ErrInvalidJobDefinition
	}
	return InactiveJobGrant{jobID: jobID, ownerProfileID: ownerProfileID, storedSubmittedAt: storedSubmittedAt}, nil
}

// CompleteInactiveJobTx is the narrow reconciliation operation used after an
// extension profile becomes inactive. ValidateInactiveJobTx must already have
// locked and validated the candidate in this transaction. This operation
// preserves the public state sequence and publishes every state change inside
// the caller transaction.
func (s *TransactionService) CompleteInactiveJobTx(ctx context.Context, tx pgx.Tx, grant InactiveJobGrant, outcome InactiveTerminalOutcome, now time.Time) error {
	if s == nil || s.catalog == nil || s.progressIntents == nil || tx == nil || grant.jobID == uuid.Nil ||
		grant.ownerProfileID == "" || grant.storedSubmittedAt.IsZero() || now.IsZero() {
		return ErrNotConfigured
	}
	if outcome.status == StatusSucceeded {
		kind, err := jobKindTx(ctx, tx, grant.jobID)
		if err != nil {
			return err
		}
		definition, present := s.catalog.definition(kind)
		if !present || definition.Extension == nil || definition.Extension.OwnerProfileID != grant.ownerProfileID {
			return ErrInvalidJobDefinition
		}
		normalized, _, _, _, err := CanonicalTerminalSuccess(definition, outcome.result)
		if err != nil {
			return err
		}
		outcome.result = normalized
	}
	current, err := getJobTx(ctx, tx, grant.jobID)
	if err != nil {
		return err
	}
	if current.Status == StatusQueued {
		var mutation transitionMutation
		if outcome.status == StatusCanceled {
			// ValidateInactiveJobTx acquired the transition lock before loading
			// the durable job representation for this grant.
			mutation, _, err = transitionCancellationLockedTx(ctx, tx, grant.jobID, now)
		} else {
			mutation, err = transitionRunningTx(ctx, tx, grant.jobID, current.Progress, current.Message, now)
		}
		if err != nil {
			return err
		}
		if mutation.changed {
			if err := s.appendProgressIntentTx(ctx, tx, mutation.resource); err != nil {
				return err
			}
		}
		current = mutation.resource
	}
	params := terminalTransition{JobID: grant.jobID, Progress: current.Progress}
	switch outcome.status {
	case StatusSucceeded, StatusCanceled:
		if outcome.result == nil || outcome.failure != nil {
			return ErrInvalidJobDefinition
		}
		params.ResultSummary = outcome.result
	case StatusFailed:
		if outcome.failure == nil || outcome.result != nil {
			return ErrInvalidJobDefinition
		}
		params.ErrorSummary = outcome.failure
	default:
		return ErrInvalidTransition
	}
	mutation, err := transitionTerminalTx(ctx, tx, params, now, outcome.status)
	if err != nil {
		return err
	}
	return s.appendProgressIntentTx(ctx, tx, mutation.resource)
}

func (s *TransactionService) completeExecutionTerminalTx(
	ctx context.Context,
	tx pgx.Tx,
	execution Execution,
	params terminalTransition,
	now time.Time,
	status string,
	allowCancellationRequested bool,
) (Resource, error) {
	if s == nil || s.progressIntents == nil {
		return Resource{}, ErrNotConfigured
	}
	if err := s.validateExecutionTx(ctx, tx, execution, allowCancellationRequested); err != nil {
		return Resource{}, err
	}
	resource, err := completeTerminalTx(ctx, tx, params, now, status)
	if err != nil {
		return Resource{}, err
	}
	if err := s.appendProgressIntentTx(ctx, tx, resource); err != nil {
		return Resource{}, err
	}
	return resource, nil
}

func (s *TransactionService) appendProgressIntentTx(ctx context.Context, tx pgx.Tx, resource Resource) error {
	if s == nil || s.progressIntents == nil || s.terminalEffects == nil {
		return ErrNotConfigured
	}
	if resource.Status == StatusSucceeded || resource.Status == StatusFailed || resource.Status == StatusCanceled {
		jobID, err := uuid.Parse(resource.JobID)
		if err != nil || resource.FinishedAt == nil || resource.FinishedAt.IsZero() {
			return ErrInvalidTransition
		}
		if err := s.terminalEffects.ApplyJobTerminalEffectsTx(ctx, tx, TerminalDisposition{JobID: jobID, Status: resource.Status, FinishedAt: resource.FinishedAt.UTC()}); err != nil {
			return err
		}
	}
	if resource.Scope.Kind != ScopeKindIncident || resource.Scope.IncidentID == nil {
		return nil
	}
	payload := map[string]any{
		"job_id": resource.JobID,
		"scope": map[string]any{
			"kind":        ScopeKindIncident,
			"incident_id": resource.Scope.IncidentID.String(),
		},
		"status": resource.Status,
		"progress": map[string]any{
			"completed": resource.Progress.Completed,
			"total":     resource.Progress.Total,
		},
		"updated_at": resource.UpdatedAt.UTC().Format(time.RFC3339Nano),
		"cancelable": resource.Cancelable,
	}
	if resource.Message != nil {
		payload["message"] = *resource.Message
	}
	if resource.ResultSummary != nil {
		payload["result_summary"] = resource.ResultSummary
	}
	if resource.ErrorSummary != nil {
		payload["error_summary"] = resource.ErrorSummary
	}
	if resource.RetainedUntil != nil {
		payload["retained_until"] = resource.RetainedUntil.UTC().Format(time.RFC3339Nano)
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal job progress intent: %w", err)
	}
	digest := sha256.Sum256(encoded)
	return s.progressIntents.AppendProgressIntentTx(ctx, tx, ProgressIntent{
		IntentKey:        fmt.Sprintf("job_progress:v2:%s:%x", resource.JobID, digest[:]),
		IncidentID:       *resource.Scope.IncidentID,
		CanonicalPayload: encoded,
		SourceIdentity:   "job:" + resource.JobID,
		CreatedAt:        resource.UpdatedAt.UTC(),
	})
}
