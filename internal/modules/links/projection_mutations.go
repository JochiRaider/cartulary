package links

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// publishProjectionEffectsTx refreshes the projections of the records whose
// links a write changed. The write passes the endpoints of every link it
// created, patched or deleted; a write that changed no link passes none.
func (s *Store) publishProjectionEffectsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) error {
	if s.projections == nil || len(recordIDs) == 0 {
		return nil
	}
	ordered := slices.Clone(recordIDs)
	slices.SortFunc(ordered, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return s.projections.RefreshLinkedRecordsTx(ctx, tx, incidentID, slices.Compact(ordered))
}
