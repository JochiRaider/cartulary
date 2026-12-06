package reference_data

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// errIntegrityScanIncomplete ends a pass in which the check of at least one
// version stopped on an operational fault. The next pass checks it again.
var errIntegrityScanIncomplete = errors.New("reference pack: integrity scan incomplete")

// scanRetainedVersions is one integrity-scan pass. It checks the retained
// bytes of every version that consumers can still read: a non-removed member
// of the current set or of a pinned set whose recorded condition permits
// reads. Consumer operations answered from the index open no retained object,
// so this pass is what detects loss they do not touch.
//
// Versions are visited one at a time in key and version order. A content
// finding is published by InvalidateUnavailablePack, which rechecks outside
// publication locks and keeps the first attestation. An operational fault
// changes no health and does not stop the pass.
func (c *integrityService) scanRetainedVersions(ctx context.Context) (resultErr error) {
	ctx, end := observeReferenceOperation(ctx, c.observer, "reference_pack.integrity_scan")
	defer func() { end(integrityScanOutcome(resultErr)) }()
	key, version := "", ""
	incomplete := false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := c.pool.QueryRow(ctx, `SELECT c.pack_key,c.pack_version FROM reference_pack_candidates c
 WHERE (c.pack_key COLLATE "C",c.pack_version COLLATE "C")>($1::text COLLATE "C",$2::text COLLATE "C")
 AND NOT c.removed AND c.current_envelope_id IS NOT NULL
 AND (c.health='verified_available' OR (c.health='failed' AND c.last_failure_code='metadata_expired'))
 AND EXISTS(SELECT 1 FROM reference_pack_set_members m WHERE m.pack_key=c.pack_key AND m.pack_version=c.pack_version
 AND (EXISTS(SELECT 1 FROM reference_pack_current_set s WHERE s.pack_set_id=m.pack_set_id)
 OR EXISTS(SELECT 1 FROM reference_pack_pins p WHERE p.pack_set_id=m.pack_set_id)))
 ORDER BY c.pack_key COLLATE "C",c.pack_version COLLATE "C" LIMIT 1`, key, version).Scan(&key, &version)
		if errors.Is(err, pgx.ErrNoRows) {
			break
		}
		if err != nil {
			return err
		}
		if err := c.scanVersion(ctx, key, version); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			incomplete = true
		}
	}
	if incomplete {
		return errIntegrityScanIncomplete
	}
	return nil
}

// scanVersion checks one version within the verification budget and publishes
// a content finding. It returns nil for intact or invalidated content, and for
// a finding that a concurrent mutation of the key superseded. An error is a
// fault that left the version unjudged.
func (c *integrityService) scanVersion(ctx context.Context, key, version string) error {
	check, cancel := context.WithTimeout(ctx, c.limits.verificationTimeout())
	err := c.checkRetainedMembers(check, frozenMember{Key: key, Version: version})
	cancel()
	var rejected *ContentRejection
	if !errors.As(err, &rejected) {
		return err
	}
	err = c.InvalidateUnavailablePack(ctx, key, version)
	// A stale observation, or a candidate that is gone, is no operational
	// abort: a concurrent mutation of the key owns the version's outcome.
	var stale *OperationRejection
	if errors.Is(err, errNotFound) || errors.As(err, &stale) && stale.Reason == "stale_admission_state" {
		return nil
	}
	return err
}

// integrityScanOutcome maps a pass to its closed result. Only shutdown cancels
// a pass; every other incomplete pass is failed.
func integrityScanOutcome(err error) string {
	switch {
	case err == nil:
		return "success"
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return "failed"
	}
}
