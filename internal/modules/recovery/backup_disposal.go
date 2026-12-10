package recovery

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
)

// BackupSetRetained reports whether a backup set is still published.
func (s *Store) BackupSetRetained(ctx context.Context, backupSetID uuid.UUID) (bool, error) {
	if s == nil || s.pool == nil {
		return false, fmt.Errorf("look up backup set: store is unavailable")
	}
	var retained bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.backup_sets WHERE backup_set_id = $1)`, backupSetID).Scan(&retained); err != nil {
		return false, fmt.Errorf("look up backup set: %w", err)
	}
	return retained, nil
}

// DisposeExpiredBackupSets is step 4 of prune (Core 01 REQ-01-573). In one
// statement, and so in one transaction, it deletes every published backup set
// whose retained_until has passed and that is older than newest in the
// ordinary selection order, together with its restore-verification runs,
// which cascade. It returns the disposed IDs in ascending order; their
// artifacts are still stored.
//
// The selection order is consistency_point_at, then created_at, then
// backup_set_id, all descending, so "older" is the row comparison below. A
// set at or newer than newest is never deleted, however long ago it expired.
func (s *Store) DisposeExpiredBackupSets(ctx context.Context, asOf time.Time, newest BackupSet) ([]uuid.UUID, error) {
	if s == nil || s.pool == nil {
		return nil, fmt.Errorf("dispose of expired backup sets: store is unavailable")
	}
	if newest.BackupSetID == uuid.Nil || newest.ConsistencyPointAt.IsZero() || newest.CreatedAt.IsZero() {
		return nil, fmt.Errorf("dispose of expired backup sets: the newest intact set is required")
	}
	rows, err := s.pool.Query(ctx, `DELETE FROM public.backup_sets
 WHERE retained_until < $1
   AND (consistency_point_at, created_at, backup_set_id) < ($2::timestamptz, $3::timestamptz, $4::uuid)
 RETURNING backup_set_id`, normalizeAsOf(asOf), newest.ConsistencyPointAt.UTC(), newest.CreatedAt.UTC(), newest.BackupSetID)
	if err != nil {
		return nil, fmt.Errorf("dispose of expired backup sets: %w", err)
	}
	defer rows.Close()
	disposed := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("dispose of expired backup sets: %w", err)
		}
		disposed = append(disposed, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("dispose of expired backup sets: %w", err)
	}
	slices.SortFunc(disposed, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	return disposed, nil
}
