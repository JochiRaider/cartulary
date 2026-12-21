package links

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
)

// ProjectionDependentsTx includes both endpoints of current relationships.
// Endpoint deletion does not erase a relationship: using the active-links view
// here would miss precisely the counts that a record restore must refresh.
func (Coordinator) ProjectionDependentsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, changed []uuid.UUID) ([]uuid.UUID, error) {
	return rowstore.ListLinkedRecordIDsTx(ctx, tx, incidentID, changed)
}
