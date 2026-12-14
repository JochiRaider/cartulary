package revisions

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ProjectionRefresher brings a view's rows for a set of records in line with
// their source, at a cost that does not grow with the number of records.
type ProjectionRefresher interface {
	RefreshRowsTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordIDs []uuid.UUID) error
}

// LiveRecordReader serves the current rows of records in a record view: the
// rows the Workbook query returns, as disposable material for destructive
// outputs. Values returned here never become retained revision history.
// Application composition admits one reader that serves every admitted record
// view. LoadRowsTx reads the rows of the given records in one view with one
// read and omits a record that the view does not serve, such as a tombstoned
// or merged-away record.
type LiveRecordReader interface {
	Supports(viewSchemaID string) bool
	LoadRowsTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error)
}

// loadServedRowTx returns the record's current served row in the view, or nil
// when the view does not serve the record.
func (s *commandStore) loadServedRowTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordID uuid.UUID) (map[string]any, error) {
	rows, err := s.loadServedRowsTx(ctx, tx, viewSchemaID, []uuid.UUID{recordID})
	if err != nil {
		return nil, err
	}
	return rows[recordID], nil
}

// loadServedRowsTx returns the current served rows of records in one view; a
// record the view does not serve is absent.
func (s *commandStore) loadServedRowsTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	rows, err := s.liveRecords.LoadRowsTx(ctx, tx, viewSchemaID, recordIDs)
	if err != nil {
		return nil, fmt.Errorf("load served %s rows: %w", viewSchemaID, err)
	}
	return rows, nil
}

// servedRowRequest names a record and the view whose served row is wanted.
type servedRowRequest struct {
	recordID     uuid.UUID
	viewSchemaID string
}

// loadServedRowsByViewTx returns the served rows of records that may sit in
// different views, with one read for each view; a record its view does not
// serve is absent.
func (s *commandStore) loadServedRowsByViewTx(ctx context.Context, tx pgx.Tx, requests []servedRowRequest) (map[uuid.UUID]map[string]any, error) {
	var views []string
	recordsByView := map[string][]uuid.UUID{}
	for _, request := range requests {
		if _, seen := recordsByView[request.viewSchemaID]; !seen {
			views = append(views, request.viewSchemaID)
		}
		recordsByView[request.viewSchemaID] = append(recordsByView[request.viewSchemaID], request.recordID)
	}
	served := make(map[uuid.UUID]map[string]any, len(requests))
	for _, view := range views {
		rows, err := s.loadServedRowsTx(ctx, tx, view, recordsByView[view])
		if err != nil {
			return nil, err
		}
		for recordID, row := range rows {
			served[recordID] = row
		}
	}
	return served, nil
}
