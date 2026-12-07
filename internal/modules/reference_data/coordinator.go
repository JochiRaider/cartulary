package reference_data

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// referenceDependencies are the handles and policy one runtime shares between
// its admission, verification and incident-reference roles.
type referenceDependencies struct {
	lifetime     *VerificationLifetime
	observer     OperationObserver
	pool         dbport.DB
	storage      ArtifactStorage
	clockTrusted bool
	limits       Limits
	now          func() time.Time
	hooks        VerificationHooks
}

// Admission and preparation are complete components with distinct capabilities.
// Neither can execute or finalize a lifecycle Job by itself.
type importAdmission struct {
	*referenceDependencies
	admission referenceJobAdmission
}
type verificationService struct {
	*referenceDependencies
	operations referenceJobOperations
}

// Coordinator owns Reference Data application operations. Transport adapters
// supply admitted requests and actors; they do not choose trust inputs, perform
// verification, write owner rows or decide publication outcomes.
type Coordinator struct {
	*verificationService
	imports        *importAdmission
	finalizer      JobSuccessFinalizer
	executionGuard referenceJobExecutionGuard
	registryUsage  RegistryUsageReader
	// invalidate publishes definitive loss of a version's retained content.
	// It is the integrity service's operation.
	invalidate func(ctx context.Context, key, version string) error
}

type referenceJobExecutionGuard interface {
	ExtensionCancellationContextTx(context.Context, pgx.Tx, jobs.Execution) (jobs.ExtensionFinalizationContext, error)
}

type ImportAdmission interface {
	PrepareImport(context.Context, io.Reader) (*PendingImport, error)
}
type ImportAdmissionOptions struct {
	Lifetime     *VerificationLifetime
	Postgres     dbport.DB
	Storage      ArtifactStorage
	ClockTrusted bool
	Limits       Limits
	JobAdmission referenceJobAdmission
	Now          func() time.Time
}

func NewImportAdmission(options ImportAdmissionOptions) (ImportAdmission, error) {
	if options.Lifetime == nil || options.Postgres == nil || options.Storage == nil || options.JobAdmission == nil || options.Now == nil {
		return nil, errors.New("reference pack: incomplete import admission dependencies")
	}
	if err := options.Limits.Validate(); err != nil {
		return nil, err
	}
	return &importAdmission{referenceDependencies: &referenceDependencies{lifetime: options.Lifetime, pool: options.Postgres, storage: options.Storage, clockTrusted: options.ClockTrusted, limits: options.Limits, now: options.Now}, admission: options.JobAdmission}, nil
}

// VerificationRequest is a user's reverification or refresh request. Import
// admission reuses it for the request identity of an import; the admitted
// actor of an import, user or local operator, is in its operation admission.
type VerificationRequest struct {
	Kind         string
	ActorUserID  uuid.UUID
	ClientTxnID  string
	PackKeys     []string
	KeysProvided bool
	PackVersion  string
	Reason       *string
}

// PendingImport owns a prepared immutable upload until the complete transport
// envelope has been admitted. Its opaque state prevents an adapter from
// changing the selected bytes between multipart parsing and Job admission.
type PendingImport struct {
	endObservation func(string)
	owner          *importAdmission
	identity       importIdentity
	input          preparedObject
	finished       bool
}

// PrepareImport completes an immutable input object before admission. Its
// retained operation reference is committed with the Job, so queued inputs
// participate in backup and recovery. Replay removes only this newly prepared
// copy. PrepareImport followed by Accept or AcceptLocalOperator is the only
// production import path; it runs behind the upload envelope and media gates.
func (c *importAdmission) PrepareImport(ctx context.Context, source io.Reader) (*PendingImport, error) {
	ctx, end := observeReferenceOperation(ctx, c.observer, operationImport)
	identity, input, err := c.prepareImportInput(ctx, source)
	if err != nil {
		end(referenceOutcome(err))
		return nil, err
	}
	return &PendingImport{endObservation: end, owner: c, identity: identity, input: input}, nil
}
func (p *PendingImport) SHA256() string { return p.input.Digest }
func (p *PendingImport) Close() error {
	if p == nil || p.finished {
		return nil
	}
	p.finished = true
	err := errors.Join(p.owner.storage.RemovePublished(p.input.Reference), p.input.releasePublication())
	p.endObservation("rejected")
	return err
}
func (p *PendingImport) Identity() (string, string) { return p.identity.Key, p.identity.Version }
func (p *PendingImport) Accept(ctx context.Context, actor uuid.UUID, clientTxnID string) (JobAcceptedResult, error) {
	return p.accept(ctx, actor, uuid.Nil, clientTxnID)
}
func (p *PendingImport) AcceptLocalOperator(ctx context.Context, operationID uuid.UUID) (JobAcceptedResult, error) {
	if operationID == uuid.Nil {
		return JobAcceptedResult{}, errors.New("reference pack: local operation identity required")
	}
	return p.accept(ctx, uuid.Nil, operationID, operationID.String())
}
func (p *PendingImport) accept(ctx context.Context, actor, operatorOperation uuid.UUID, clientTxnID string) (JobAcceptedResult, error) {
	if p == nil || p.finished {
		return JobAcceptedResult{}, errors.New("reference pack: closed import preparation")
	}
	// The admission below is authoritative once it commits or replays. A lease
	// that then fails to release leaves cleanup work, not a failed operation.
	defer func() { _ = p.input.releasePublication() }()
	c := p.owner
	identity, input := p.identity, p.input
	request := VerificationRequest{Kind: "import", ActorUserID: actor, ClientTxnID: clientTxnID}
	a := operationAdmission{ID: uuid.New(), Kind: "import", ActorKind: "user", Actor: &actor, At: c.now().UTC(), Import: &identity, InputObject: &input, ContainerRef: &input.Reference, ContainerSHA: &input.Digest, ContainerBytes: &input.Size, ClockTrusted: c.clockTrusted, TimeoutSeconds: c.limits.ReferencePacks.MaxVerificationSeconds}
	if operatorOperation != uuid.Nil {
		a.ID = operatorOperation
		a.ActorKind = "local_operator"
		a.Actor = nil
	}
	result, uncertain, err := c.accept(ctx, request, a)
	p.finished = true
	if result.Replayed {
		// A proven admission replay is authoritative. Failure to remove this
		// unused copy leaves cleanup work, not a failed or uncertain operation.
		_ = c.storage.RemovePublished(input.Reference)
	} else if err != nil && !uncertain {
		err = errors.Join(err, c.storage.RemovePublished(input.Reference))
	}
	p.endObservation(referenceOutcome(err))
	return result, err
}

func (c *referenceDependencies) prepareImportInput(ctx context.Context, source io.Reader) (identity importIdentity, input preparedObject, resultErr error) {
	resultErr = c.lifetime.Run(ctx, func(ctx context.Context) error {
		var err error
		identity, input, err = c.prepareImportInputScoped(ctx, source)
		return err
	})
	return
}

func (c *referenceDependencies) prepareImportInputScoped(ctx context.Context, source io.Reader) (identity importIdentity, input preparedObject, resultErr error) {
	ref, digest, size, err := c.storage.StageStream(ctx, source, c.limits.ReferencePacks.MaxContainerBytes)
	if err != nil {
		return identity, input, importStagingError(ctx, err)
	}
	defer func() {
		cleanupErr := c.storage.RemoveStaged(ref)
		if (resultErr != nil || cleanupErr != nil) && input.ID != uuid.Nil {
			cleanupErr = errors.Join(cleanupErr, c.storage.RemovePublished(input.Reference), input.releasePublication())
		}
		// An operational cleanup failure cannot carry a publishable transport
		// rejection through errors.Is/As from a joined lower-level failure.
		if cleanupErr != nil {
			resultErr = verificationCleanupError(resultErr, cleanupErr)
		}
	}()
	identity, err = probeContainerIdentity(ctx, c.storage, ref, c.limits.verificationArchiveLimits())
	if err != nil {
		return identity, input, err
	}
	reader, actual, err := c.storage.OpenStaged(ctx, ref)
	if err != nil {
		return identity, input, &ImportStorageError{Err: err}
	}
	if actual != size {
		_ = reader.Close()
		return identity, input, errors.New("reference pack: staged container changed")
	}
	retained, lease, writeErr := c.storage.PublishStream(ctx, digest, size, io.NewSectionReader(reader, 0, size))
	closeErr := reader.Close()
	if writeErr != nil {
		return identity, input, &ImportStorageError{Err: errors.Join(writeErr, closeErr)}
	}
	if closeErr != nil {
		return identity, input, &ImportStorageError{Err: errors.Join(closeErr, c.storage.RemovePublished(retained), lease.Close())}
	}
	input = preparedObject{ID: uuid.New(), Path: "input/container", Digest: digest, Size: size, Reference: retained, publication: lease}
	return identity, input, nil
}

func (c *importAdmission) VerifyRetained(ctx context.Context, request VerificationRequest) (JobAcceptedResult, error) {
	if request.Kind != "reverify" && request.Kind != "refresh" {
		return JobAcceptedResult{}, errors.New("reference pack: invalid verification operation")
	}
	a := operationAdmission{ID: uuid.New(), Kind: request.Kind, ActorKind: "user", Actor: &request.ActorUserID, At: c.now().UTC(), Keys: request.PackKeys, Version: request.PackVersion, ClockTrusted: c.clockTrusted, TimeoutSeconds: c.limits.ReferencePacks.MaxVerificationSeconds}
	result, _, err := c.accept(ctx, request, a)
	return result, err
}

// malformedPackKeyRejection classifies a pack key that violates the canonical
// key syntax. A refresh selector member is request data and fails with
// invalid_reference_pack_request/invalid_pack_keys (AC-369, AC-614). A reverify
// key is the pack_key path parameter, whose declared pattern makes a malformed
// value the route's not-found response, identical to a well-formed key that
// names no pack (REQ-01-707).
func malformedPackKeyRejection(kind string) error {
	if kind == "refresh" {
		return &requestRejection{Field: "pack_keys", Reason: "invalid_pack_keys"}
	}
	return errNotFound
}

// accept admits one lifecycle Job. The operation admission names the actor: a
// local operator's operation is its own identity and idempotency key, and it
// has no user and no receipt.
func (c *importAdmission) accept(ctx context.Context, request VerificationRequest, a operationAdmission) (JobAcceptedResult, bool, error) {
	local := a.ActorKind == "local_operator"
	if request.ClientTxnID == "" || (local && (request.Kind != "import" || request.ActorUserID != uuid.Nil || request.ClientTxnID != a.ID.String() || a.Actor != nil)) || (!local && request.ActorUserID == uuid.Nil) {
		return JobAcceptedResult{}, false, errors.New("reference pack: missing admitted actor or idempotency identity")
	}
	var operatorOperation uuid.UUID
	if local {
		operatorOperation = a.ID
	}
	identity, err := verificationRequestIdentity(request, a.ContainerSHA)
	if err != nil {
		return JobAcceptedResult{}, false, err
	}
	keys, normalized, key := identity.Keys, identity.Canonical, identity.Receipt
	tx, err := c.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return JobAcceptedResult{}, false, err
	}
	defer rollbackTx(ctx, tx)
	if !local {
		if err := lockReceiptTx(ctx, tx, key); err != nil {
			return JobAcceptedResult{}, false, err
		}
		if prior, err := readReceipt(ctx, tx, key); err == nil {
			if !bytes.Equal(prior.RequestHash, hashBytes(normalized)) {
				return JobAcceptedResult{}, false, errClientTxnConflict
			}
			var job jobs.Resource
			if err := json.Unmarshal(prior.ResponseJSON, &job); err != nil {
				return JobAcceptedResult{}, false, err
			}
			return JobAcceptedResult{Job: job, Replayed: true}, false, nil
		} else if !errors.Is(err, errNotFound) {
			return JobAcceptedResult{}, false, err
		}
	}
	for _, key := range keys {
		_, known := packformat.ProfileForKey(key)
		if !known {
			return JobAcceptedResult{}, false, &requestRejection{Field: "pack_keys", Reason: "invalid_pack_keys"}
		}
	}
	a.Keys = keys
	if request.Kind == "refresh" && !request.KeysProvided {
		rows, err := tx.Query(ctx, `SELECT DISTINCT pack_key COLLATE "C" FROM reference_pack_candidates WHERE distribution_kind='operator_imported' AND current_envelope_id IS NOT NULL AND NOT removed ORDER BY 1`)
		if err != nil {
			return JobAcceptedResult{}, false, err
		}
		a.Keys = []string{}
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				rows.Close()
				return JobAcceptedResult{}, false, err
			}
			a.Keys = append(a.Keys, k)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return JobAcceptedResult{}, false, err
		}
	}
	scope := jobs.Scope{Kind: jobs.ScopeKindDeployment}
	var admission *jobs.ExtensionJobAdmission
	if request.Kind == "import" {
		admission, err = jobs.NewAttributedExtensionJobAdmission(ProfileID, jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID), scope, operatorOperation, normalized)
	} else {
		admission, err = jobs.NewExtensionJobAdmission(ProfileID, jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID), scope, normalized)
	}
	if err != nil {
		return JobAcceptedResult{}, false, err
	}
	job, err := c.admission.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{JobKind: referenceCatalogJobKind(request.Kind), Scope: scope, SubmittedByUserID: request.ActorUserID, OperatorOperationID: operatorOperation, AuthPolicy: jobs.AuthPolicyDeploymentAdmin, Cancelable: true, Progress: jobs.Progress{Completed: 0, Total: intPtr(1)}, Extension: admission}, a.At)
	if err != nil {
		return JobAcceptedResult{}, false, err
	}
	id, err := uuid.Parse(job.JobID)
	if err != nil {
		return JobAcceptedResult{}, false, err
	}
	a.JobID = &id
	if _, err := admitOperationTx(ctx, tx, a); err != nil {
		return JobAcceptedResult{}, false, err
	}
	if err := appendPackAuditTx(ctx, tx, a.ID, a.Kind+"_admitted", "admitted", a.At, "", "", nil); err != nil {
		return JobAcceptedResult{}, false, err
	}
	if !local {
		if err := writeReceiptTx(ctx, tx, key, hashBytes(normalized), receiptAccepted, job); err != nil {
			return JobAcceptedResult{}, false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		absent := tx.Rollback(ctx) == nil || errors.Is(err, pgx.ErrTxCommitRollback)
		return JobAcceptedResult{}, !absent, err
	}
	return JobAcceptedResult{Job: job}, false, nil
}

func (c *Coordinator) PrepareImport(ctx context.Context, source io.Reader) (*PendingImport, error) {
	return c.imports.PrepareImport(ctx, source)
}
func (c *Coordinator) VerifyRetained(ctx context.Context, request VerificationRequest) (JobAcceptedResult, error) {
	return c.imports.VerifyRetained(ctx, request)
}
