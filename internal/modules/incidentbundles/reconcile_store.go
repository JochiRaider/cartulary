package incidentbundles

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
)

// The payload and descriptor queries of storage reconciliation. Only the
// reconciler calls them, except describedBundles, which the content read
// shares and which stays with the descriptor reads in store.go.

// tryRemovalFence takes the Recovery capture fence for archive removal.
func (s *store) tryRemovalFence(ctx context.Context) (io.Closer, bool, error) {
	return recovery.TryRemovalFence(ctx, s.db)
}

// exportIntents returns, for each given bundle that an export attempt
// recorded, the export job whose latest attempt recorded it.
func (s *store) exportIntents(ctx context.Context, bundleIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := s.db.Query(ctx, `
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

// stagedInput is an import payload whose upload may still be stored.
type stagedInput struct {
	jobID uuid.UUID
	ref   BundleStagingRef
}

// stagedInputs returns up to limit payloads that still name a staged upload,
// in job order after the given job.
func (s *store) stagedInputs(ctx context.Context, after uuid.UUID, limit int) ([]stagedInput, error) {
	rows, err := s.db.Query(ctx, `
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
	_, err := s.db.Exec(ctx, `
UPDATE incident_bundle_job_payloads
   SET bundle_staging_ref = NULL
 WHERE job_id = $1 AND bundle_staging_ref = $2
`, input.jobID, input.ref.String())
	return err
}

// settledJobs returns up to limit jobs whose payload names no staged upload,
// in job order after the given job: the jobs whose state retention may
// delete once Jobs no longer shows them.
func (s *store) settledJobs(ctx context.Context, after uuid.UUID, limit int) ([]uuid.UUID, error) {
	rows, err := s.db.Query(ctx, `
SELECT job_id
  FROM incident_bundle_job_payloads
 WHERE bundle_staging_ref IS NULL AND job_id > $1
 ORDER BY job_id
 LIMIT $2
`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobIDs := make([]uuid.UUID, 0, limit)
	for rows.Next() {
		var jobID uuid.UUID
		if err := rows.Scan(&jobID); err != nil {
			return nil, err
		}
		jobIDs = append(jobIDs, jobID)
	}
	return jobIDs, rows.Err()
}

// deleteJobState deletes, in one transaction, the export descriptor a job
// committed and the job's payload row (Core 01 REQ-01-685). The caller has
// proven that Jobs no longer shows the job. A payload that names a staged
// upload is kept: its input is reclaimed first.
func (s *store) deleteJobState(ctx context.Context, jobID uuid.UUID) error {
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	if _, err := tx.Exec(ctx, `DELETE FROM incident_bundle_exports WHERE export_job_id = $1`, jobID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM incident_bundle_job_payloads WHERE job_id = $1 AND bundle_staging_ref IS NULL`, jobID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// recordedStagedInputs returns which of the given uploads a payload names.
func (s *store) recordedStagedInputs(ctx context.Context, references []BundleStagingRef) (map[BundleStagingRef]bool, error) {
	raw := make([]string, len(references))
	for i, reference := range references {
		raw[i] = reference.String()
	}
	rows, err := s.db.Query(ctx, `SELECT bundle_staging_ref FROM incident_bundle_job_payloads WHERE bundle_staging_ref = ANY($1::text[])`, raw)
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
