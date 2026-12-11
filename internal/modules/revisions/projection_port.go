package revisions

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ProjectionRefresher interface {
	RefreshRowTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordID uuid.UUID) error
}

// LiveRecordReader serves the current row of a record in a record view: the
// row the Workbook query returns, as disposable material for destructive
// outputs. Values returned here never become retained revision history.
// Application composition admits one reader that serves every admitted record
// view. LoadRowTx reports a record that its view does not serve, such as a
// tombstoned or merged-away record, with pgx.ErrNoRows.
type LiveRecordReader interface {
	Supports(viewSchemaID string) bool
	LoadRowTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordID uuid.UUID) (map[string]any, error)
}

// loadServedRowTx returns the record's current served row in the view, or nil
// when the view does not serve the record.
func (s *commandStore) loadServedRowTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordID uuid.UUID) (map[string]any, error) {
	row, err := s.liveRecords.LoadRowTx(ctx, tx, viewSchemaID, recordID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load served %s row %s: %w", viewSchemaID, recordID, err)
	}
	return row, nil
}
