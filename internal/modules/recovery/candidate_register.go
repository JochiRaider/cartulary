package recovery

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

// BackupSetKeyPrefix is the key segment under which every backup set's
// artifacts are stored, one child segment per backup_set_id.
const BackupSetKeyPrefix = "backup_sets"

type candidateRegisterWriter interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

// RecordBackupCandidate adds one allocated backup_set_id to this database's
// backup candidate register, inside the caller's transaction (Core 01
// REQ-01-596 step 2). The register is a control table: capture, restore and
// verification reset never touch it, so it holds only the candidates this
// database allocated.
func RecordBackupCandidate(ctx context.Context, tx candidateRegisterWriter, backupSetID uuid.UUID, operationID uuid.UUID, allocatedAt time.Time) error {
	if backupSetID == uuid.Nil || operationID == uuid.Nil || allocatedAt.IsZero() {
		return fmt.Errorf("record backup candidate: identity and allocation time are required")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.recovery_backup_candidates (backup_set_id, operation_id, allocated_at) VALUES ($1, $2, $3)`,
		backupSetID, operationID, allocatedAt.UTC()); err != nil {
		return fmt.Errorf("record backup candidate: %w", err)
	}
	return nil
}

// UnpublishedBackupCandidates returns, in ascending order, each ID among ids
// that this database's candidate register holds and no published backup set
// names. Only such an ID's stored artifacts are leftovers that prune may
// remove (Core 01 REQ-01-573 step 3).
func (s *Store) UnpublishedBackupCandidates(ctx context.Context, ids []uuid.UUID) ([]uuid.UUID, error) {
	if s == nil || s.pool == nil {
		return nil, fmt.Errorf("list unpublished backup candidates: store is unavailable")
	}
	if len(ids) == 0 {
		return []uuid.UUID{}, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT candidate.backup_set_id
 FROM public.recovery_backup_candidates AS candidate
 WHERE candidate.backup_set_id = ANY($1::uuid[])
   AND NOT EXISTS (SELECT 1 FROM public.backup_sets AS published WHERE published.backup_set_id = candidate.backup_set_id)
 ORDER BY candidate.backup_set_id`, ids)
	if err != nil {
		return nil, fmt.Errorf("list unpublished backup candidates: %w", err)
	}
	defer rows.Close()
	unpublished := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("list unpublished backup candidates: %w", err)
		}
		unpublished = append(unpublished, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list unpublished backup candidates: %w", err)
	}
	return unpublished, nil
}
