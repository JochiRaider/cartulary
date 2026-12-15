package incidentbundles

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

var errNotFound = errors.New("incident bundle: not found")

// store holds the module's PostgreSQL reads and writes. It depends on the
// platform's narrow database port rather than a pool, so a test can supply a
// transaction whose COMMIT response is lost.
type store struct {
	db              dbport.DB
	jobTransactions JobTransactions
	// operationTimeout bounds the detached admission-resolution transaction.
	operationTimeout time.Duration
}

var errJobAdmissionIndeterminate = errors.New("incident bundle job admission is indeterminate")

type jobAcceptedResult struct {
	Job      jobs.Resource
	Replayed bool
}

// jobPayload is one job's payload row, decoded into the type of its kind.
type jobPayload interface {
	execute(context.Context, *incidentBundleWorker, jobs.Execution) error
}

// exportPayload is an export job's payload row.
type exportPayload struct {
	JobID       uuid.UUID
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	RequestJSON json.RawMessage
}

// importPayload is an import job's payload row. BundleStagingRef is nil once
// the staged upload has been removed.
type importPayload struct {
	JobID            uuid.UUID
	ActorUserID      uuid.UUID
	UploadedSHA256   string
	BundleStagingRef *BundleStagingRef
}

func (p exportPayload) execute(ctx context.Context, w *incidentBundleWorker, execution jobs.Execution) error {
	return w.executeExportJob(ctx, execution, p)
}

func (p importPayload) execute(ctx context.Context, w *incidentBundleWorker, execution jobs.Execution) error {
	return w.executeImportJob(ctx, execution, p)
}

type exportAcceptedParams struct {
	ActorUserID uuid.UUID
	Request     exportRequest
	Now         time.Time
}

type importAcceptedParams struct {
	ActorUserID      uuid.UUID
	Request          importMetadataRequest
	UploadedSHA256   string
	BundleStagingRef BundleStagingRef
	Now              time.Time
}

type exportCompleteParams struct {
	JobID                uuid.UUID
	IncidentID           uuid.UUID
	BundleID             uuid.UUID
	ExportedAt           time.Time
	ManifestSHA256       string
	ReferencePackMode    string
	OptionalSections     []string
	RequiredCapabilities []string
	BundleSHA256         string
	BundleByteSize       int64
	BundleStorageRef     BundleStorageRef
}

type descriptorRecord struct {
	BundleID             uuid.UUID
	IncidentID           uuid.UUID
	ExportedAt           time.Time
	ManifestSHA256       string
	ReferencePackMode    string
	HistoryMode          string
	BlobMode             string
	OptionalSections     []string
	RequiredCapabilities []string
	BundleSHA256         string
	BundleByteSize       int64
	BundleStorageRef     BundleStorageRef
}

func newStore(db dbport.DB, jobTransactions JobTransactions, operationTimeout time.Duration) *store {
	return &store{db: db, jobTransactions: jobTransactions, operationTimeout: operationTimeout}
}

// Route keys of the two admitted routes' idempotency receipts.
const (
	exportRouteKey = "incident_bundles.export"
	importRouteKey = "incident_bundles.import"
)

func (s *store) acceptExport(ctx context.Context, params exportAcceptedParams) (jobAcceptedResult, error) {
	incidentID := params.Request.IncidentID
	return s.acceptJob(ctx, jobAdmissionParams{
		Key: authn.RouteIdempotencyKey{
			RouteKey: exportRouteKey, ActorUserID: params.ActorUserID,
			ScopeKey: incidentID.String(), ClientTxnID: params.Request.ClientTxnID,
		},
		Normalized: params.Request.Normalized,
		Scope:      jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &incidentID},
		JobKind:    exportJobKind,
		AuthPolicy: jobs.AuthPolicyDeploymentAdminIncidentMembership,
		Now:        params.Now,
		InsertPayload: func(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) error {
			return insertJobPayloadTx(ctx, tx, jobID, exportJob, params.ActorUserID, &incidentID, nil, nil, params.Request.Normalized)
		},
	})
}

func (s *store) acceptImport(ctx context.Context, params importAcceptedParams) (jobAcceptedResult, error) {
	return s.acceptJob(ctx, jobAdmissionParams{
		Key: authn.RouteIdempotencyKey{
			RouteKey: importRouteKey, ActorUserID: params.ActorUserID,
			ScopeKey: "deployment", ClientTxnID: params.Request.ClientTxnID,
		},
		Normalized: params.Request.Normalized,
		Scope:      jobs.Scope{Kind: jobs.ScopeKindDeployment},
		JobKind:    importJobKind,
		AuthPolicy: jobs.AuthPolicyDeploymentAdmin,
		Now:        params.Now,
		InsertPayload: func(ctx context.Context, tx pgx.Tx, jobID uuid.UUID) error {
			uploadedSHA, stagingReference := params.UploadedSHA256, params.BundleStagingRef
			return insertJobPayloadTx(ctx, tx, jobID, importJob, params.ActorUserID, nil, &uploadedSHA, &stagingReference, nil)
		},
	})
}

// jobAdmissionParams admits one job of either kind: its idempotency key and
// normalized request, the queued job, and the payload row the job's run reads.
type jobAdmissionParams struct {
	Key           authn.RouteIdempotencyKey
	Normalized    []byte
	Scope         jobs.Scope
	JobKind       string
	AuthPolicy    string
	Now           time.Time
	InsertPayload func(context.Context, pgx.Tx, uuid.UUID) error
}

// createJob queues the job and inserts its payload row in the admission
// transaction.
func (s *store) createJob(ctx context.Context, tx pgx.Tx, params jobAdmissionParams) (jobs.Resource, error) {
	admission, err := jobs.NewExtensionJobAdmission(
		ProfileID,
		jobs.NewRouteIdempotencyKey(params.Key.RouteKey, params.Key.ActorUserID, params.Key.ScopeKey, params.Key.ClientTxnID),
		params.Scope,
		params.Normalized,
	)
	if err != nil {
		return jobs.Resource{}, err
	}
	job, err := s.jobTransactions.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{
		JobKind:           params.JobKind,
		Scope:             params.Scope,
		SubmittedByUserID: params.Key.ActorUserID,
		AuthPolicy:        params.AuthPolicy,
		Cancelable:        true,
		Progress:          jobs.Progress{Completed: 0, Total: intPtr(1)},
		Extension:         admission,
	}, params.Now)
	if err != nil {
		return jobs.Resource{}, err
	}
	jobID, err := uuid.Parse(job.JobID)
	if err != nil {
		return jobs.Resource{}, err
	}
	if err := params.InsertPayload(ctx, tx, jobID); err != nil {
		return jobs.Resource{}, err
	}
	return job, nil
}

func (s *store) acceptJob(ctx context.Context, params jobAdmissionParams) (jobAcceptedResult, error) {
	requestHash := hashBytes(params.Normalized)
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return jobAcceptedResult{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := authn.LockRouteIdempotencyTx(ctx, tx, params.Key); err != nil {
		return jobAcceptedResult{}, err
	}
	if existing, err := authn.GetRouteIdempotencyTx(ctx, tx, params.Key); err == nil {
		if !bytes.Equal(existing.RequestHash, requestHash) {
			return jobAcceptedResult{}, authn.ErrClientTxnConflict
		}
		var job jobs.Resource
		if err := json.Unmarshal(existing.ResponseJSON, &job); err != nil {
			return jobAcceptedResult{}, err
		}
		return jobAcceptedResult{Job: job, Replayed: true}, nil
	} else if !errors.Is(err, authn.ErrNotFound) {
		return jobAcceptedResult{}, err
	}
	job, err := s.createJob(ctx, tx, params)
	if err != nil {
		return jobAcceptedResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, params.Key, nil, requestHash, http.StatusAccepted, job); err != nil {
		return jobAcceptedResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		if errors.Is(err, pgx.ErrTxCommitRollback) {
			return jobAcceptedResult{}, err
		}
		return s.resolveJobAdmission(ctx, params, job, err)
	}
	return jobAcceptedResult{Job: job}, nil
}

// Acquire the same admission lock before resolving a lost COMMIT response. A
// receipt read without this barrier could race an original commit still running
// on the server and wrongly authorize deleting the committed upload.
func (s *store) resolveJobAdmission(parent context.Context, params jobAdmissionParams, attempted jobs.Resource, commitErr error) (jobAcceptedResult, error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(parent), s.operationTimeout)
	defer cancel()
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return jobAcceptedResult{}, errJobAdmissionIndeterminate
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := authn.LockRouteIdempotencyTx(ctx, tx, params.Key); err != nil {
		return jobAcceptedResult{}, errJobAdmissionIndeterminate
	}
	receipt, err := authn.GetRouteIdempotencyTx(ctx, tx, params.Key)
	if errors.Is(err, authn.ErrNotFound) {
		return jobAcceptedResult{}, commitErr
	}
	if err != nil {
		return jobAcceptedResult{}, errJobAdmissionIndeterminate
	}
	if !bytes.Equal(receipt.RequestHash, hashBytes(params.Normalized)) {
		return jobAcceptedResult{}, authn.ErrClientTxnConflict
	}
	var job jobs.Resource
	if json.Unmarshal(receipt.ResponseJSON, &job) != nil || job.JobID == "" {
		return jobAcceptedResult{}, errJobAdmissionIndeterminate
	}
	return jobAcceptedResult{Job: job, Replayed: job.JobID != attempted.JobID}, nil
}

func (s *store) completeExportDescriptorTx(ctx context.Context, tx pgx.Tx, params exportCompleteParams) error {
	_, err := tx.Exec(ctx, `
INSERT INTO incident_bundle_exports (
    bundle_id, incident_id, export_job_id, exported_at, manifest_sha256,
    reference_pack_mode, history_mode, blob_mode, optional_sections, required_capabilities,
    bundle_sha256, bundle_byte_size, bundle_storage_ref
)
VALUES ($1, $2, $3, $4, $5, $6, 'full', 'full', $7, $8, $9, $10, $11)
`, params.BundleID, params.IncidentID, params.JobID, params.ExportedAt, params.ManifestSHA256, params.ReferencePackMode, params.OptionalSections, params.RequiredCapabilities, params.BundleSHA256, params.BundleByteSize, params.BundleStorageRef.String())
	return err
}

// recordExportIntent records the bundle an export attempt is about to
// publish, before it writes anything. The execution is validated in the same
// transaction, so an attempt that has lost its job records nothing and
// publishes nothing. Reconciliation attributes a published archive to its job
// through this record.
func (s *store) recordExportIntent(ctx context.Context, execution jobs.Execution, jobID uuid.UUID, bundleID uuid.UUID) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := s.jobTransactions.ValidateExecutionTx(ctx, tx, execution); err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `
UPDATE incident_bundle_job_payloads
   SET bundle_id = $2
 WHERE job_id = $1 AND job_kind = 'export'
`, jobID, bundleID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errNotFound
	}
	return tx.Commit(ctx)
}

// describedBundles returns which of the given bundles have a descriptor.
func (s *store) describedBundles(ctx context.Context, bundleIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := s.db.Query(ctx, `SELECT bundle_id FROM incident_bundle_exports WHERE bundle_id = ANY($1::uuid[])`, bundleIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	described := make(map[uuid.UUID]bool, len(bundleIDs))
	for rows.Next() {
		var bundleID uuid.UUID
		if err := rows.Scan(&bundleID); err != nil {
			return nil, err
		}
		described[bundleID] = true
	}
	return described, rows.Err()
}

func (s *store) getDescriptor(ctx context.Context, bundleID uuid.UUID) (descriptorRecord, error) {
	var record descriptorRecord
	err := s.db.QueryRow(ctx, `
SELECT bundle_id, incident_id, exported_at, manifest_sha256, reference_pack_mode,
       history_mode, blob_mode, optional_sections, required_capabilities,
       bundle_sha256, bundle_byte_size, bundle_storage_ref
  FROM incident_bundle_exports
 WHERE bundle_id = $1
`, bundleID).Scan(&record.BundleID, &record.IncidentID, &record.ExportedAt, &record.ManifestSHA256, &record.ReferencePackMode, &record.HistoryMode, &record.BlobMode, &record.OptionalSections, &record.RequiredCapabilities, &record.BundleSHA256, &record.BundleByteSize, &record.BundleStorageRef.value)
	if errors.Is(err, pgx.ErrNoRows) {
		return descriptorRecord{}, errNotFound
	}
	if err != nil {
		return descriptorRecord{}, err
	}
	if _, err := ParseBundleStorageRef(record.BundleStorageRef.value); err != nil {
		return descriptorRecord{}, fmt.Errorf("decode incident bundle storage reference: %w", err)
	}
	if record.OptionalSections == nil {
		record.OptionalSections = []string{}
	}
	if record.RequiredCapabilities == nil {
		record.RequiredCapabilities = []string{}
	}
	return record, nil
}

// getJobPayload decodes a job's payload row into its kind's type.
// incident_bundle_payload_kind_ck gives an export row its incident and an
// import row its upload digest, so every stored row decodes.
func (s *store) getJobPayload(ctx context.Context, jobID uuid.UUID) (jobPayload, error) {
	var (
		kind                       string
		actorUserID                uuid.UUID
		incidentID                 *uuid.UUID
		uploadedSHA256, stagingRef *string
		request                    json.RawMessage
	)
	err := s.db.QueryRow(ctx, `
SELECT job_kind, actor_user_id, incident_id, uploaded_sha256, bundle_staging_ref, request_json
  FROM incident_bundle_job_payloads
 WHERE job_id = $1
`, jobID).Scan(&kind, &actorUserID, &incidentID, &uploadedSHA256, &stagingRef, &request)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	switch {
	case kind == exportJob && incidentID != nil:
		return exportPayload{JobID: jobID, ActorUserID: actorUserID, IncidentID: *incidentID, RequestJSON: request}, nil
	case kind == importJob && uploadedSHA256 != nil:
		payload := importPayload{JobID: jobID, ActorUserID: actorUserID, UploadedSHA256: *uploadedSHA256}
		if stagingRef != nil {
			reference, err := ParseBundleStagingRef(*stagingRef)
			if err != nil {
				return nil, fmt.Errorf("decode incident bundle staging reference of job %s: %w", jobID, err)
			}
			payload.BundleStagingRef = &reference
		}
		return payload, nil
	}
	return nil, fmt.Errorf("incident bundle job %s has a payload of no known kind", jobID)
}

func (r descriptorRecord) resource() map[string]any {
	return map[string]any{
		"bundle_id":             r.BundleID.String(),
		"incident_id":           r.IncidentID.String(),
		"exported_at":           r.ExportedAt,
		"manifest_sha256":       r.ManifestSHA256,
		"reference_pack_mode":   r.ReferencePackMode,
		"history_mode":          r.HistoryMode,
		"blob_mode":             r.BlobMode,
		"optional_sections":     r.OptionalSections,
		"required_capabilities": r.RequiredCapabilities,
	}
}

// insertJobPayloadTx inserts a job's payload row. Only an export keeps its
// normalized request, which its run reads; an import's request named only the
// upload digest the row already holds, so request is nil for an import and
// incident_bundle_payload_kind_ck holds each kind to its columns.
func insertJobPayloadTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID, jobKind string, actorUserID uuid.UUID, incidentID *uuid.UUID, uploadedSHA *string, stagingReference *BundleStagingRef, request []byte) error {
	var requestValue any
	if request != nil {
		requestValue = json.RawMessage(request)
	}
	_, err := tx.Exec(ctx, `
INSERT INTO incident_bundle_job_payloads (
    job_id, job_kind, actor_user_id, incident_id, uploaded_sha256,
    bundle_staging_ref, request_json
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`, jobID, jobKind, actorUserID, incidentID, uploadedSHA, storageReferenceValue(stagingReference), requestValue)
	return err
}

func storageReferenceValue(reference *BundleStagingRef) any {
	if reference == nil {
		return nil
	}
	return reference.String()
}

func intPtr(value int) *int {
	return &value
}
