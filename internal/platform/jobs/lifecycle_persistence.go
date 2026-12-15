package jobs

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/jobs/jobcontract"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func createDefinedQueuedTx(ctx context.Context, tx pgx.Tx, params EnqueueParams, definition Definition, now time.Time) (Resource, error) {
	if err := validateScope(params.Scope); err != nil {
		return Resource{}, err
	}
	if err := validateInitialProgress(params.Progress); err != nil {
		return Resource{}, err
	}
	authPolicy, err := normalizeAuthPolicy(params.Scope, params.AuthPolicy)
	if err != nil {
		return Resource{}, err
	}
	if (params.SubmittedByUserID == uuid.Nil) == (params.OperatorOperationID == uuid.Nil) {
		return Resource{}, fmt.Errorf("%w: exactly one submitting actor is required", ErrInvalidJobDefinition)
	}
	if err := validateExtensionAdmission(params, definition); err != nil {
		return Resource{}, err
	}
	if params.JobKind != definition.JobKind || !validProgressUnitID(definition.ProgressUnitID) {
		return Resource{}, fmt.Errorf("%w: unknown job kind", ErrInvalidJobDefinition)
	}
	var handlerPayload []byte
	if len(params.HandlerPayload) > 0 {
		if !json.Valid(params.HandlerPayload) {
			return Resource{}, fmt.Errorf("%w: invalid handler payload json", ErrInvalidJobDefinition)
		}
		handlerPayload = append([]byte(nil), params.HandlerPayload...)
	}
	record, err := scanJob(tx.QueryRow(ctx, `
INSERT INTO jobs (
    scope_kind, incident_id, status, cancelable, auth_policy, submitted_by_user_id,
    submitted_at, updated_at, progress_completed, progress_total, message,
    handler_name, handler_payload_json, extension_owner_profile_id,
    job_kind, progress_unit_id, extension_idempotency_identity,
    extension_idempotency_route_key, extension_idempotency_scope_key,
    extension_normalized_request_sha256, submitting_operator_operation_id
)
VALUES ($1, $2, 'queued', $3, $4, $5, $6, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
RETURNING job_id, scope_kind, incident_id, status, cancelable, submitted_by_user_id,
          auth_policy,
          submitted_at, updated_at, progress_completed, progress_total, started_at,
          finished_at, retained_until, result_summary_json, error_summary_json, message
`, params.Scope.Kind, params.Scope.IncidentID, params.Cancelable, authPolicy, nullableJobSubmitter(params.SubmittedByUserID), now, params.Progress.Completed, params.Progress.Total, params.Message, definition.HandlerName, handlerPayload,
		extensionOwner(params.Extension), definition.JobKind, definition.ProgressUnitID, extensionIdempotencyIdentity(params.Extension),
		extensionIdempotencyRouteKey(params.Extension), extensionIdempotencyScopeKey(params.Extension), extensionRequestDigest(params.Extension), nullableJobSubmitter(params.OperatorOperationID)))
	if err != nil {
		return Resource{}, err
	}
	return record, nil
}

func validateExtensionAdmission(params EnqueueParams, definition Definition) error {
	if definition.Extension == nil {
		if params.Extension != nil || params.OperatorOperationID != uuid.Nil {
			return fmt.Errorf("%w: unexpected extension job admission", ErrInvalidJobDefinition)
		}
		return nil
	}
	if params.Extension == nil {
		return fmt.Errorf("%w: missing extension job admission", ErrInvalidJobDefinition)
	}
	admission := params.Extension
	policy := definition.Extension
	if !validIdentityPolicy(*policy) || !validCancellationPolicy(policy.CancellationPolicy) ||
		(policy.CancellationPolicy == "not_cancelable" && params.Cancelable) ||
		admission.OwnerProfileID == "" || admission.OwnerProfileID != policy.OwnerProfileID || !lowerHexSHA256(admission.NormalizedRequestSHA256) {
		return fmt.Errorf("%w: invalid extension job policy or admission", ErrInvalidJobDefinition)
	}
	if policy.IdempotencyPolicy == "none" {
		value, err := canonicaljson.DecodeStrict(admission.IdempotencyIdentity)
		// With no replay identity, attribution still comes from the common Job.
		if err != nil || value != nil || admission.IdempotencyRouteKey != "" || admission.IdempotencyScopeKey != "" {
			return fmt.Errorf("%w: invalid non-idempotent job admission", ErrInvalidJobDefinition)
		}
		if params.OperatorOperationID != uuid.Nil && (params.SubmittedByUserID != uuid.Nil || params.Scope.Kind != ScopeKindDeployment || params.AuthPolicy != AuthPolicyDeploymentAdmin) {
			return fmt.Errorf("%w: invalid local job attribution", ErrInvalidJobDefinition)
		}
		return nil
	}
	if admission.IdempotencyRouteKey == "" || admission.IdempotencyScopeKey == "" {
		return fmt.Errorf("%w: missing route identity", ErrInvalidJobDefinition)
	}
	identity, err := decodeRouteIdentity(admission.IdempotencyIdentity, definition.Extension.IdentitySchemaID)
	if err != nil || identity.RouteIdentity != admission.IdempotencyRouteKey+":"+admission.IdempotencyScopeKey || identity.ScopeKind != params.Scope.Kind {
		return fmt.Errorf("%w: invalid extension idempotency identity", ErrInvalidJobDefinition)
	}
	if identity.ActorKind == "user" {
		if params.SubmittedByUserID == uuid.Nil || *identity.ActorUserID != params.SubmittedByUserID.String() || params.OperatorOperationID != uuid.Nil {
			return fmt.Errorf("%w: submitting actor mismatch", ErrInvalidJobDefinition)
		}
	} else if params.SubmittedByUserID != uuid.Nil || params.OperatorOperationID == uuid.Nil || *identity.OperatorOperationID != params.OperatorOperationID.String() || params.AuthPolicy != AuthPolicyDeploymentAdmin {
		return fmt.Errorf("%w: local operation attribution mismatch", ErrInvalidJobDefinition)
	}
	if params.Scope.Kind == ScopeKindIncident && (params.Scope.IncidentID == nil || identity.ScopeID == nil || *identity.ScopeID != params.Scope.IncidentID.String()) {
		return fmt.Errorf("%w: extension incident scope mismatch", ErrInvalidJobDefinition)
	}

	return nil
}

func nullableJobSubmitter(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func extensionOwner(admission *ExtensionJobAdmission) *string {
	if admission == nil {
		return nil
	}
	return &admission.OwnerProfileID
}

func extensionIdempotencyIdentity(admission *ExtensionJobAdmission) json.RawMessage {
	if admission == nil {
		return nil
	}
	return admission.IdempotencyIdentity
}

func extensionRequestDigest(admission *ExtensionJobAdmission) *string {
	if admission == nil {
		return nil
	}
	return &admission.NormalizedRequestSHA256
}

func extensionIdempotencyRouteKey(admission *ExtensionJobAdmission) *string {
	if admission == nil || admission.IdempotencyRouteKey == "" {
		return nil
	}
	return &admission.IdempotencyRouteKey
}

func extensionIdempotencyScopeKey(admission *ExtensionJobAdmission) *string {
	if admission == nil || admission.IdempotencyScopeKey == "" {
		return nil
	}
	return &admission.IdempotencyScopeKey
}

func (m *Manager) Get(ctx context.Context, jobID uuid.UUID) (Resource, error) {
	if err := m.ensureConfigured(); err != nil {
		return Resource{}, err
	}
	now := m.now().UTC()
	stored, err := scanStoredJob(m.db.QueryRow(ctx, `
SELECT job_id, scope_kind, incident_id, status, cancelable, submitted_by_user_id,
       auth_policy,
       submitted_at, updated_at, progress_completed, progress_total, started_at,
       finished_at, retained_until, result_summary_json, error_summary_json, message,
       job_kind, progress_unit_id
  FROM jobs
 WHERE job_id = $1
   AND (retained_until IS NULL OR retained_until > $2)
`, jobID, now))
	if errors.Is(err, pgx.ErrNoRows) {
		return Resource{}, ErrNotFound
	}
	if err != nil {
		return Resource{}, err
	}
	definition, present := m.catalog.definition(stored.jobKind)
	if !present || stored.progressUnitID != definition.ProgressUnitID {
		return Resource{}, ErrInvalidJobDefinition
	}
	if stored.resource.Status == StatusSucceeded {
		if stored.resource.ResultSummary == nil || jobcontract.ValidateTerminalSuccess(definition.Terminal, *stored.resource.ResultSummary) != nil {
			return Resource{}, ErrInvalidJobDefinition
		}
	}
	return stored.publicResource(), nil
}

// Outcome is how far a job has come, as an owner that keeps state for its
// jobs needs it to reconcile that state.
type Outcome uint8

const (
	// OutcomePending is a job Jobs shows that has not ended.
	OutcomePending Outcome = iota + 1
	// OutcomeEnded is a job Jobs shows with its terminal status.
	OutcomeEnded
	// OutcomeExpired is a job Jobs no longer shows. Only an ended job
	// expires.
	OutcomeExpired
)

// Ended reports whether the job has a terminal outcome, shown or expired.
func (o Outcome) Ended() bool { return o == OutcomeEnded || o == OutcomeExpired }

// Outcomes answers, in one query, how far each given job has come. It reads
// only a job's status and retention, under Get's visibility rule, and
// validates neither its definition nor its summaries: a job whose kind is no
// longer registered still ends and expires. A job Jobs holds no row for is
// expired, as Get reports it not found. Every given job has an answer.
func (m *Manager) Outcomes(ctx context.Context, jobIDs []uuid.UUID) (map[uuid.UUID]Outcome, error) {
	if err := m.ensureConfigured(); err != nil {
		return nil, err
	}
	outcomes := make(map[uuid.UUID]Outcome, len(jobIDs))
	for _, jobID := range jobIDs {
		outcomes[jobID] = OutcomeExpired
	}
	if len(jobIDs) == 0 {
		return outcomes, nil
	}
	rows, err := m.db.Query(ctx, `
SELECT job_id, status = ANY($3::text[])
  FROM jobs
 WHERE job_id = ANY($1::uuid[])
   AND (retained_until IS NULL OR retained_until > $2)
`, jobIDs, m.now().UTC(), []string{StatusSucceeded, StatusFailed, StatusCanceled})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var jobID uuid.UUID
		var ended bool
		if err := rows.Scan(&jobID, &ended); err != nil {
			return nil, err
		}
		outcomes[jobID] = OutcomePending
		if ended {
			outcomes[jobID] = OutcomeEnded
		}
	}
	return outcomes, rows.Err()
}

func (m *Manager) ObserveExecution(ctx context.Context, execution Execution) (Resource, error) {
	if err := m.ensureConfigured(); err != nil {
		return Resource{}, err
	}
	return m.executionResource(ctx, execution)
}

func (m *Manager) UpdateProgress(ctx context.Context, execution Execution, progress Progress, message *string) (Resource, error) {
	if err := m.ensureConfigured(); err != nil {
		return Resource{}, err
	}
	tx, err := m.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Resource{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := m.validateExecutionTx(ctx, tx, execution, m.now().UTC()); err != nil {
		return Resource{}, err
	}
	mutation, err := transitionRunningTx(ctx, tx, execution.jobID, progress, message, m.now().UTC())
	if err != nil {
		return Resource{}, err
	}
	if mutation.changed {
		if err := m.transactions.appendProgressIntentTx(ctx, tx, mutation.resource); err != nil {
			return Resource{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Resource{}, err
	}
	return mutation.resource, nil
}

func (m *Manager) CompleteSucceeded(ctx context.Context, execution Execution, completion SuccessCompletion) (Resource, error) {
	summary := completion.ResultSummary
	return m.completeTerminal(ctx, execution, terminalTransition{
		JobID: execution.jobID, Progress: completion.Progress,
		ResultSummary: &summary, Message: completion.Message,
	}, StatusSucceeded)
}

func (m *Manager) CompleteFailed(ctx context.Context, execution Execution, completion FailureCompletion) (Resource, error) {
	summary := completion.ErrorSummary
	return m.completeTerminal(ctx, execution, terminalTransition{
		JobID: execution.jobID, Progress: completion.Progress,
		ErrorSummary: &summary, Message: completion.Message,
	}, StatusFailed)
}

func (m *Manager) CompleteCanceled(ctx context.Context, execution Execution, completion CancellationCompletion) (Resource, error) {
	summary := completion.ResultSummary
	if summary.Code == "" && summary.Message == "" {
		summary = ResultSummary{Code: "job_canceled", Message: "Job canceled."}
	}
	return m.completeTerminal(ctx, execution, terminalTransition{
		JobID: execution.jobID, Progress: completion.Progress,
		ResultSummary: &summary, Message: completion.Message,
	}, StatusCanceled)
}

// CompleteSucceededTx joins terminal job-result publication to an
// owner-controlled final transaction. Callers publish the returned resource to
// live progress subscribers only after the enclosing commit is proven.
func completeSucceededTx(ctx context.Context, tx pgx.Tx, params terminalTransition, now time.Time) (Resource, error) {
	return completeTerminalTx(ctx, tx, params, now, StatusSucceeded)
}

func completeTerminalTx(
	ctx context.Context,
	tx pgx.Tx,
	params terminalTransition,
	now time.Time,
	status string,
) (Resource, error) {
	if status == StatusCanceled && params.ResultSummary == nil {
		params.ResultSummary = &ResultSummary{Code: "job_canceled", Message: "Job canceled."}
	}
	mutation, err := transitionTerminalTx(ctx, tx, params, now, status)
	if err != nil {
		return Resource{}, err
	}
	return mutation.resource, nil
}

func (m *Manager) Cancel(ctx context.Context, params CancelParams) (CancelResult, error) {
	if err := m.ensureConfigured(); err != nil {
		return CancelResult{}, err
	}
	if params.JobID == uuid.Nil || params.ActorUserID == uuid.Nil || params.ClientTxnID == "" {
		return CancelResult{}, fmt.Errorf("%w: missing cancel key", ErrInvalidJobDefinition)
	}
	sum := sha256.Sum256(params.NormalizedRequest)
	requestHash := sum[:]
	key := RouteIdempotencyKey{
		RouteKey:    "jobs.cancel",
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.JobID.String(),
		ClientTxnID: params.ClientTxnID,
	}
	tx, err := m.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return CancelResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := m.now().UTC()
	// Every per-job lifecycle transaction takes the transition advisory lock
	// before it locks durable job or route-idempotency rows. Owner execution
	// validation uses the same order, so cancellation must not invert it.
	if err := lockTransitionTx(ctx, tx, params.JobID); err != nil {
		return CancelResult{}, err
	}
	if err := requireVisibleJobTx(ctx, tx, params.JobID, now); err != nil {
		return CancelResult{}, err
	}

	existing, present, err := m.transactions.routeIdempotency.LookupRouteIdempotencyTx(ctx, tx, key)
	if err != nil {
		return CancelResult{}, err
	}
	if present {
		if subtle.ConstantTimeCompare(existing.RequestHash, requestHash) != 1 {
			return CancelResult{}, ErrClientTxnConflict
		}
		resource, err := getJobTx(ctx, tx, params.JobID)
		if err != nil {
			return CancelResult{}, err
		}
		return CancelResult{Resource: resource, Replayed: true}, tx.Commit(ctx)
	}

	mutation, reason, err := transitionCancellationLockedTx(ctx, tx, params.JobID, now)
	if err != nil {
		return CancelResult{}, err
	}
	if reason != "" {
		return CancelResult{ReasonCode: reason}, ErrCancelRejected
	}
	resource := mutation.resource
	if err := m.transactions.appendProgressIntentTx(ctx, tx, resource); err != nil {
		return CancelResult{}, err
	}
	ownerProfileID, err := extensionOwnerProfileIDTx(ctx, tx, params.JobID)
	if err != nil {
		return CancelResult{}, err
	}
	if ownerProfileID != nil {
		if err := m.transactions.extensionCancellation.AppendExtensionCancellationObservationTx(ctx, tx, ExtensionCancellationObservation{
			Key: key, JobID: params.JobID, ObservedAt: resource.UpdatedAt,
		}); err != nil {
			return CancelResult{}, err
		}
	}
	if err := m.transactions.routeIdempotency.CommitRouteIdempotencyTx(ctx, tx, key, requestHash, 200, resource); err != nil {
		return CancelResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return CancelResult{}, err
	}
	return CancelResult{Resource: resource}, nil
}

func extensionOwnerProfileIDTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) (*string, error) {
	var ownerProfileID *string
	if err := tx.QueryRow(ctx, `
SELECT extension_owner_profile_id
  FROM jobs
 WHERE job_id = $1
`, jobID).Scan(&ownerProfileID); err != nil {
		return nil, err
	}
	return ownerProfileID, nil
}

func (m *Manager) completeTerminal(ctx context.Context, execution Execution, params terminalTransition, status string) (Resource, error) {
	if err := m.ensureConfigured(); err != nil {
		return Resource{}, err
	}
	now := m.now().UTC()
	tx, err := m.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Resource{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	validate := m.validateExecutionTx
	if status == StatusCanceled {
		validate = m.validateCancellationExecutionTx
	}
	if err := validate(ctx, tx, execution, now); err != nil {
		return Resource{}, err
	}
	if status == StatusSucceeded {
		kind, err := jobKindTx(ctx, tx, params.JobID)
		if err != nil {
			return Resource{}, err
		}
		definition, present := m.transactions.catalog.definition(kind)
		if !present || definition.Extension != nil {
			return Resource{}, ErrInvalidTransition
		}
		normalized, _, _, _, err := CanonicalTerminalSuccess(definition, params.ResultSummary)
		if err != nil {
			return Resource{}, err
		}
		params.ResultSummary = normalized
	}
	mutation, err := transitionTerminalTx(ctx, tx, params, now, status)
	if err != nil {
		return Resource{}, err
	}
	record := mutation.resource
	jobKind, kindErr := jobKindTx(ctx, tx, params.JobID)
	if kindErr != nil {
		return Resource{}, kindErr
	}
	jobKind = m.catalogJobKind(jobKind)
	if err := m.transactions.appendProgressIntentTx(ctx, tx, record); err != nil {
		return Resource{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Resource{}, err
	}
	result := resultForTerminalStatus(record.Status)
	m.recordJobDuration(ctx, record, jobKind, result)
	return record, nil
}

// lockTransitionTx serializes current-state checks and commits that can change
// a job's cancellation or terminal state. Owner transactions that commit work
// for a job must acquire this lock before revalidating the job status.
// errTransitionBusy reports that another transaction holds a Job's transition
// lock. The runner's own attempt may be that holder, so the runner never waits
// behind it while the handler runs (Core 01 REQ-01-453).
var errTransitionBusy = errors.New("jobs: execution transition lock is held")

// transitionLockSeed namespaces the Jobs transition advisory locks.
const transitionLockSeed int64 = 49006006

// tryLockTransitionTx takes the Job's transition lock only when it is free.
func tryLockTransitionTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) error {
	if tx == nil || jobID == uuid.Nil {
		return ErrInvalidJobDefinition
	}
	var acquired bool
	if err := tx.QueryRow(ctx, `
SELECT pg_try_advisory_xact_lock(hashtextextended($1::text, $2))
`, jobID, transitionLockSeed).Scan(&acquired); err != nil {
		return err
	}
	if !acquired {
		return errTransitionBusy
	}
	return nil
}

func lockTransitionTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) error {
	if tx == nil || jobID == uuid.Nil {
		return ErrInvalidJobDefinition
	}
	_, err := tx.Exec(ctx, `
SELECT pg_advisory_xact_lock(hashtextextended($1::text, $2))
`, jobID, transitionLockSeed)
	return err
}

func validateScope(scope Scope) error {
	switch scope.Kind {
	case ScopeKindIncident:
		if scope.IncidentID == nil || *scope.IncidentID == uuid.Nil {
			return fmt.Errorf("%w: missing incident_id", ErrInvalidJobDefinition)
		}
	case ScopeKindDeployment:
		if scope.IncidentID != nil {
			return fmt.Errorf("%w: deployment job has incident_id", ErrInvalidJobDefinition)
		}
	default:
		return fmt.Errorf("%w: unknown scope kind", ErrInvalidJobDefinition)
	}
	return nil
}

func normalizeAuthPolicy(scope Scope, authPolicy string) (string, error) {
	if authPolicy == "" {
		switch scope.Kind {
		case ScopeKindIncident:
			return AuthPolicyIncidentMembership, nil
		case ScopeKindDeployment:
			return AuthPolicySubmitterOrDeploymentAdmin, nil
		default:
			return "", fmt.Errorf("%w: unknown scope kind", ErrInvalidJobDefinition)
		}
	}
	switch scope.Kind {
	case ScopeKindIncident:
		if authPolicy == AuthPolicyIncidentMembership || authPolicy == AuthPolicyDeploymentAdminIncidentMembership {
			return authPolicy, nil
		}
	case ScopeKindDeployment:
		if authPolicy == AuthPolicySubmitterOrDeploymentAdmin || authPolicy == AuthPolicyDeploymentAdmin {
			return authPolicy, nil
		}
	}
	return "", fmt.Errorf("%w: auth policy %q not valid for %s job", ErrInvalidJobDefinition, authPolicy, scope.Kind)
}

func marshalSummaries(result *ResultSummary, failure *ErrorSummary, status string) ([]byte, []byte, error) {
	switch status {
	case StatusSucceeded, StatusCanceled:
		if result == nil || failure != nil {
			return nil, nil, fmt.Errorf("%w: terminal success requires result summary only", ErrInvalidJobDefinition)
		}
		if status == StatusCanceled && result.Code != "job_canceled" {
			return nil, nil, fmt.Errorf("%w: invalid cancellation result", ErrInvalidJobDefinition)
		}
	case StatusFailed:
		if failure == nil || result != nil {
			return nil, nil, fmt.Errorf("%w: terminal failure requires error summary only", ErrInvalidJobDefinition)
		}
	default:
		return nil, nil, fmt.Errorf("%w: unsupported terminal status", ErrInvalidTransition)
	}
	var resultJSON []byte
	var errorJSON []byte
	var err error
	if result != nil {
		normalized, validationErr := jobcontract.CanonicalCurrentSuccess(*result)
		if validationErr != nil {
			return nil, nil, fmt.Errorf("%w: invalid terminal result", ErrInvalidJobDefinition)
		}
		resultJSON, err = json.Marshal(normalized)
		if err != nil {
			return nil, nil, err
		}
	}
	if failure != nil {
		errorJSON, err = json.Marshal(failure)
		if err != nil {
			return nil, nil, err
		}
	}
	return resultJSON, errorJSON, nil
}
