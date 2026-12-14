package indicators

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/internal/providers/projection"
	"github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
)

func NewProjectionContribution() (workbookprojection.Contribution, error) {
	return workbookprojection.NewContribution(projectionSource{})
}

type projectionSource struct{}

func (projectionSource) LoadProjectionInputsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
) ([]workbookprojection.ProjectionInput, error) {
	return indicatorprojection.LoadProjectionInputsTx(ctx, tx, recordIDs)
}

func (projectionSource) ListProjectionInputsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	afterRecordID *uuid.UUID,
	limit int,
) (workbookprojection.ProjectionInputPage, error) {
	return indicatorprojection.ListProjectionInputsTx(ctx, tx, incidentID, afterRecordID, limit)
}
