package incidentbundles

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

var errNotFound = errors.New("incident bundle: not found")

type store struct {
	pool            *pgxpool.Pool
	jobTransactions JobTransactions
	// operationTimeout bounds the detached admission-resolution transaction.
	operationTimeout time.Duration
}

var errJobAdmissionIndeterminate = errors.New("incident bundle job admission is indeterminate")

type jobAcceptedResult struct {
	Job      jobs.Resource
	Replayed bool
}

type jobPayload struct {
	JobID            uuid.UUID
	JobKind          string
	ActorUserID      uuid.UUID
	IncidentID       *uuid.UUID
	UploadedSHA256   *string
	BundleStagingRef *BundleStagingRef
	RequestJSON      json.RawMessage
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
	ActorUserID          uuid.UUID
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
	ManifestFiles        []manifestFile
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

func newStore(pool *pgxpool.Pool, jobTransactions JobTransactions, operationTimeout time.Duration) *store {
	return &store{pool: pool, jobTransactions: jobTransactions, operationTimeout: operationTimeout}
}

func (s *store) acceptExport(ctx context.Context, params exportAcceptedParams) (jobAcceptedResult, error) {
	requestHash := hashBytes(params.Request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    "incident_bundles.export",
		ActorUserID: params.ActorUserID,
		ScopeKey:    params.Request.IncidentID.String(),
		ClientTxnID: params.Request.ClientTxnID,
	}
	return s.acceptJob(ctx, jobAdmissionParams{
		Key:         key,
		RequestHash: requestHash,
		Create: func(ctx context.Context, tx pgx.Tx) (jobs.Resource, error) {
			scope := jobs.Scope{Kind: jobs.ScopeKindIncident, IncidentID: &params.Request.IncidentID}
			admission, err := jobs.NewExtensionJobAdmission(
				ProfileID,
				jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID),
				scope,
				params.Request.Normalized,
			)
			if err != nil {
				return jobs.Resource{}, err
			}
			job, err := s.jobTransactions.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{
				JobKind:           exportJobKind,
				Scope:             scope,
				SubmittedByUserID: params.ActorUserID,
				AuthPolicy:        jobs.AuthPolicyDeploymentAdminIncidentMembership,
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
			if err := insertJobPayloadTx(ctx, tx, jobID, "export", params.ActorUserID, &params.Request.IncidentID, nil, nil, params.Request.Normalized); err != nil {
				return jobs.Resource{}, err
			}
			return job, nil
		},
	})
}

func (s *store) acceptImport(ctx context.Context, params importAcceptedParams) (jobAcceptedResult, error) {
	requestHash := hashBytes(params.Request.Normalized)
	key := authn.RouteIdempotencyKey{
		RouteKey:    "incident_bundles.import",
		ActorUserID: params.ActorUserID,
		ScopeKey:    "deployment",
		ClientTxnID: params.Request.ClientTxnID,
	}
	return s.acceptJob(ctx, jobAdmissionParams{
		Key:         key,
		RequestHash: requestHash,
		Create: func(ctx context.Context, tx pgx.Tx) (jobs.Resource, error) {
			scope := jobs.Scope{Kind: jobs.ScopeKindDeployment}
			admission, err := jobs.NewExtensionJobAdmission(
				ProfileID,
				jobs.NewRouteIdempotencyKey(key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID),
				scope,
				params.Request.Normalized,
			)
			if err != nil {
				return jobs.Resource{}, err
			}
			job, err := s.jobTransactions.CreateQueuedTx(ctx, tx, jobs.EnqueueParams{
				JobKind:           importJobKind,
				Scope:             scope,
				SubmittedByUserID: params.ActorUserID,
				AuthPolicy:        jobs.AuthPolicyDeploymentAdmin,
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
			uploadedSHA := params.UploadedSHA256
			stagingReference := params.BundleStagingRef
			if err := insertJobPayloadTx(ctx, tx, jobID, "import", params.ActorUserID, nil, &uploadedSHA, &stagingReference, params.Request.Normalized); err != nil {
				return jobs.Resource{}, err
			}
			return job, nil
		},
	})
}

type jobAdmissionParams struct {
	Key         authn.RouteIdempotencyKey
	RequestHash []byte
	Create      func(context.Context, pgx.Tx) (jobs.Resource, error)
}

func (s *store) acceptJob(ctx context.Context, params jobAdmissionParams) (jobAcceptedResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return jobAcceptedResult{}, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if err := authn.LockRouteIdempotencyTx(ctx, tx, params.Key); err != nil {
		return jobAcceptedResult{}, err
	}
	if existing, err := authn.GetRouteIdempotencyTx(ctx, tx, params.Key); err == nil {
		if !bytes.Equal(existing.RequestHash, params.RequestHash) {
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
	job, err := params.Create(ctx, tx)
	if err != nil {
		return jobAcceptedResult{}, err
	}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, params.Key, nil, params.RequestHash, http.StatusAccepted, job); err != nil {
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
	tx, err := s.pool.Begin(ctx)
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
	if !bytes.Equal(receipt.RequestHash, params.RequestHash) {
		return jobAcceptedResult{}, authn.ErrClientTxnConflict
	}
	var job jobs.Resource
	if json.Unmarshal(receipt.ResponseJSON, &job) != nil || job.JobID == "" {
		return jobAcceptedResult{}, errJobAdmissionIndeterminate
	}
	return jobAcceptedResult{Job: job, Replayed: job.JobID != attempted.JobID}, nil
}

func (s *store) completeExportDescriptorTx(ctx context.Context, tx pgx.Tx, params exportCompleteParams) error {
	if tx == nil {
		return errors.New("incident bundle export transaction unavailable")
	}
	_, err := tx.Exec(ctx, `
INSERT INTO incident_bundle_exports (
    bundle_id, incident_id, export_job_id, exported_by_user_id, exported_at, manifest_sha256,
    reference_pack_mode, history_mode, blob_mode, optional_sections, required_capabilities,
    bundle_sha256, bundle_byte_size, bundle_storage_ref, created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'full', 'full', $8, $9, $10, $11, $12, $5)
`, params.BundleID, params.IncidentID, params.JobID, params.ActorUserID, params.ExportedAt, params.ManifestSHA256, params.ReferencePackMode, params.OptionalSections, params.RequiredCapabilities, params.BundleSHA256, params.BundleByteSize, params.BundleStorageRef.String())
	if err != nil {
		return err
	}
	for _, file := range params.ManifestFiles {
		sha := strings.TrimPrefix(file.SHA256, "sha256:")
		_, err := tx.Exec(ctx, `
INSERT INTO incident_bundle_manifest_files (bundle_id, path, sha256, size_bytes, required)
VALUES ($1, $2, $3, $4, $5)
`, params.BundleID, file.Path, sha, file.SizeBytes, file.Required)
		if err != nil {
			return err
		}
	}
	return nil
}

// recordExportIntent records the bundle an export attempt is about to
// publish, before it writes anything. The execution is validated in the same
// transaction, so an attempt that has lost its job records nothing and
// publishes nothing. Reconciliation attributes a published archive to its job
// through this record.
func (s *store) recordExportIntent(ctx context.Context, execution jobs.Execution, jobID uuid.UUID, bundleID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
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

// exportIntents returns, for each given bundle that an export attempt
// recorded, the export job whose latest attempt recorded it.
func (s *store) exportIntents(ctx context.Context, bundleIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := s.pool.Query(ctx, `
SELECT bundle_id, job_id
  FROM incident_bundle_job_payloads
 WHERE job_kind = 'export' AND bundle_id = ANY($1::uuid[])
`, bundleIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	intents := make(map[uuid.UUID]uuid.UUID, len(bundleIDs))
	for rows.Next() {
		var bundleID, jobID uuid.UUID
		if err := rows.Scan(&bundleID, &jobID); err != nil {
			return nil, err
		}
		intents[bundleID] = jobID
	}
	return intents, rows.Err()
}

// describedBundles returns which of the given bundles have a descriptor.
func (s *store) describedBundles(ctx context.Context, bundleIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := s.pool.Query(ctx, `SELECT bundle_id FROM incident_bundle_exports WHERE bundle_id = ANY($1::uuid[])`, bundleIDs)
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

// stagedInput is an import payload whose upload may still be stored.
type stagedInput struct {
	jobID uuid.UUID
	ref   BundleStagingRef
}

// stagedInputs returns up to limit payloads that still name a staged upload,
// in job order after the given job.
func (s *store) stagedInputs(ctx context.Context, after uuid.UUID, limit int) ([]stagedInput, error) {
	rows, err := s.pool.Query(ctx, `
SELECT job_id, bundle_staging_ref
  FROM incident_bundle_job_payloads
 WHERE bundle_staging_ref IS NOT NULL AND job_id > $1
 ORDER BY job_id
 LIMIT $2
`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	inputs := make([]stagedInput, 0, limit)
	for rows.Next() {
		var input stagedInput
		var raw string
		if err := rows.Scan(&input.jobID, &raw); err != nil {
			return nil, err
		}
		if input.ref, err = ParseBundleStagingRef(raw); err != nil {
			return nil, fmt.Errorf("decode incident bundle staging reference of job %s: %w", input.jobID, err)
		}
		inputs = append(inputs, input)
	}
	return inputs, rows.Err()
}

// clearStagedInput records that a payload's upload is gone. It clears only
// the reference it was given.
func (s *store) clearStagedInput(ctx context.Context, input stagedInput) error {
	_, err := s.pool.Exec(ctx, `
UPDATE incident_bundle_job_payloads
   SET bundle_staging_ref = NULL
 WHERE job_id = $1 AND bundle_staging_ref = $2
`, input.jobID, input.ref.String())
	return err
}

// recordedStagedInputs returns which of the given uploads a payload names.
func (s *store) recordedStagedInputs(ctx context.Context, references []BundleStagingRef) (map[BundleStagingRef]bool, error) {
	raw := make([]string, len(references))
	for i, reference := range references {
		raw[i] = reference.String()
	}
	rows, err := s.pool.Query(ctx, `SELECT bundle_staging_ref FROM incident_bundle_job_payloads WHERE bundle_staging_ref = ANY($1::text[])`, raw)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	recorded := make(map[BundleStagingRef]bool, len(references))
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		reference, err := ParseBundleStagingRef(value)
		if err != nil {
			return nil, err
		}
		recorded[reference] = true
	}
	return recorded, rows.Err()
}

func (s *store) getDescriptor(ctx context.Context, bundleID uuid.UUID) (descriptorRecord, error) {
	record, err := getDescriptorTx(ctx, s.pool, bundleID)
	if errors.Is(err, pgx.ErrNoRows) {
		return descriptorRecord{}, errNotFound
	}
	return record, err
}

func (s *store) getJobPayload(ctx context.Context, jobID uuid.UUID) (jobPayload, error) {
	payload, err := getJobPayloadTx(ctx, s.pool, jobID)
	if errors.Is(err, pgx.ErrNoRows) {
		return jobPayload{}, errNotFound
	}
	return payload, err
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

type rowQuerier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func getDescriptorTx(ctx context.Context, q rowQuerier, bundleID uuid.UUID) (descriptorRecord, error) {
	var record descriptorRecord
	err := q.QueryRow(ctx, `
SELECT bundle_id, incident_id, exported_at, manifest_sha256, reference_pack_mode,
       history_mode, blob_mode, optional_sections, required_capabilities,
       bundle_sha256, bundle_byte_size, bundle_storage_ref
  FROM incident_bundle_exports
 WHERE bundle_id = $1
`, bundleID).Scan(&record.BundleID, &record.IncidentID, &record.ExportedAt, &record.ManifestSHA256, &record.ReferencePackMode, &record.HistoryMode, &record.BlobMode, &record.OptionalSections, &record.RequiredCapabilities, &record.BundleSHA256, &record.BundleByteSize, &record.BundleStorageRef.value)
	if err == nil {
		if _, parseErr := ParseBundleStorageRef(record.BundleStorageRef.value); parseErr != nil {
			return descriptorRecord{}, fmt.Errorf("decode incident bundle storage reference: %w", parseErr)
		}
	}
	if record.OptionalSections == nil {
		record.OptionalSections = []string{}
	}
	if record.RequiredCapabilities == nil {
		record.RequiredCapabilities = []string{}
	}
	return record, err
}

func insertJobPayloadTx(ctx context.Context, tx pgx.Tx, jobID uuid.UUID, jobKind string, actorUserID uuid.UUID, incidentID *uuid.UUID, uploadedSHA *string, stagingReference *BundleStagingRef, normalizedRequest []byte) error {
	_, err := tx.Exec(ctx, `
INSERT INTO incident_bundle_job_payloads (
    job_id, job_kind, actor_user_id, incident_id, uploaded_sha256,
    bundle_staging_ref, request_json
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`, jobID, jobKind, actorUserID, incidentID, uploadedSHA, storageReferenceValue(stagingReference), json.RawMessage(normalizedRequest))
	return err
}

func getJobPayloadTx(ctx context.Context, q rowQuerier, jobID uuid.UUID) (jobPayload, error) {
	var payload jobPayload
	var incidentID sql.NullString
	var uploadedSHA sql.NullString
	var stagingPath sql.NullString
	err := q.QueryRow(ctx, `
SELECT job_id, job_kind, actor_user_id, incident_id::text, uploaded_sha256,
       bundle_staging_ref, request_json
  FROM incident_bundle_job_payloads
 WHERE job_id = $1
`, jobID).Scan(&payload.JobID, &payload.JobKind, &payload.ActorUserID, &incidentID, &uploadedSHA, &stagingPath, &payload.RequestJSON)
	if err != nil {
		return jobPayload{}, err
	}
	payload.IncidentID = uuidPtrFromNullString(incidentID)
	payload.UploadedSHA256 = stringPtrFromNull(uploadedSHA)
	if stagingPath.Valid {
		reference, parseErr := ParseBundleStagingRef(stagingPath.String)
		if parseErr != nil {
			return jobPayload{}, fmt.Errorf("decode incident bundle staging reference: %w", parseErr)
		}
		payload.BundleStagingRef = &reference
	}
	return payload, nil
}

func uuidPtrFromNullString(value sql.NullString) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	parsed, err := uuid.Parse(value.String)
	if err != nil {
		return nil
	}
	return &parsed
}

func stringPtrFromNull(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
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
