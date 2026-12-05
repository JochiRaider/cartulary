package references

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The two locking statements: wait for a conflicting lock, or fail at once.
const (
	lockSourceSQL       = "SELECT record_id FROM parties WHERE incident_id=$1 AND record_id=$2 FOR SHARE"
	lockSourceNowaitSQL = lockSourceSQL + " NOWAIT"
)

// SourceLocker protects typed Party presence in the borrowed transaction.
// The caller protects and admits the authoritative envelope first.
type SourceLocker struct{}

// LockSourceTx share-locks the Party source row of recordID in incidentID and
// reports whether it exists. With nowait, a conflicting lock fails at once
// with the driver's lock error instead of waiting.
func (SourceLocker) LockSourceTx(ctx context.Context, tx pgx.Tx, incidentID, recordID uuid.UUID, nowait bool) (bool, error) {
	query := lockSourceSQL
	if nowait {
		query = lockSourceNowaitSQL
	}
	var found uuid.UUID
	err := tx.QueryRow(ctx, query, incidentID, recordID).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock Party source row: %w", err)
	}
	return true, nil
}
