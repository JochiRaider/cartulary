package reporting

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// retainedPageSize is how many keys a readiness walk reads per page.
const retainedPageSize = 128

// retainedWalk names the retained rows one readiness walk reads, in key order.
type retainedWalk int

const (
	snapshotCreateJobs retainedWalk = iota
	compositionPreviewJobs
	releaseCreateJobs
	retainedSnapshots
	retainedPreviewOutputs
	retainedReleaseBundles
)

// keysetStatement reads one page of walk's keys: the first page, or with
// after the page that follows the key $2. Both take the page size as $1. The
// two pages have their own statements, so each is a plain range on the key's
// index under a generic plan, where one statement written as
// "$2 IS NULL OR key > $2" reads the whole index for every page (G-33, G-60).
func keysetStatement(walk retainedWalk, after bool) string {
	switch walk {
	case snapshotCreateJobs:
		if after {
			return `SELECT job_id FROM reporting_job_payloads WHERE job_kind='snapshot_create' AND job_id>$2 ORDER BY job_id LIMIT $1`
		}
		return `SELECT job_id FROM reporting_job_payloads WHERE job_kind='snapshot_create' ORDER BY job_id LIMIT $1`
	case compositionPreviewJobs:
		if after {
			return `SELECT job_id FROM reporting_job_payloads WHERE job_kind='composition_preview' AND job_id>$2 ORDER BY job_id LIMIT $1`
		}
		return `SELECT job_id FROM reporting_job_payloads WHERE job_kind='composition_preview' ORDER BY job_id LIMIT $1`
	case releaseCreateJobs:
		if after {
			return `SELECT job_id FROM reporting_job_payloads WHERE job_kind='release_create' AND job_id>$2 ORDER BY job_id LIMIT $1`
		}
		return `SELECT job_id FROM reporting_job_payloads WHERE job_kind='release_create' ORDER BY job_id LIMIT $1`
	case retainedSnapshots:
		if after {
			return `SELECT snapshot_id FROM reporting_snapshots WHERE snapshot_id>$2 ORDER BY snapshot_id LIMIT $1`
		}
		return `SELECT snapshot_id FROM reporting_snapshots ORDER BY snapshot_id LIMIT $1`
	case retainedPreviewOutputs:
		if after {
			return `SELECT preview_attempt_id FROM reporting_composition_preview_outputs WHERE preview_attempt_id>$2 ORDER BY preview_attempt_id LIMIT $1`
		}
		return `SELECT preview_attempt_id FROM reporting_composition_preview_outputs ORDER BY preview_attempt_id LIMIT $1`
	case retainedReleaseBundles:
		if after {
			return `SELECT release_id FROM reporting_render_bundles WHERE release_id>$2 ORDER BY release_id LIMIT $1`
		}
		return `SELECT release_id FROM reporting_render_bundles ORDER BY release_id LIMIT $1`
	}
	// A walk outside the list has no statement, and the empty query fails.
	return ""
}

// eachRetainedKeyTx visits every key of walk in key order, reading pages of
// pageSize. A page's rows are closed before any key is visited, so visit may
// read through the same transaction.
func eachRetainedKeyTx(ctx context.Context, tx pgx.Tx, walk retainedWalk, pageSize int, visit func(uuid.UUID) error) error {
	var after *uuid.UUID
	for {
		var rows pgx.Rows
		var err error
		if after == nil {
			rows, err = tx.Query(ctx, keysetStatement(walk, false), pageSize)
		} else {
			rows, err = tx.Query(ctx, keysetStatement(walk, true), pageSize, *after)
		}
		if err != nil {
			return err
		}
		keys, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
		if err != nil {
			return err
		}
		for _, id := range keys {
			if err := visit(id); err != nil {
				return err
			}
		}
		if len(keys) < pageSize {
			return nil
		}
		after = &keys[len(keys)-1]
	}
}
