package reportcomposition

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The list page statements. Each reads decks of the incident in REQ-RC-031a
// order: active before retired, then updated_at descending, then
// composition_id, whose uuid order is the code point order of its canonical
// text. The order is the key of report_compositions_list_order_idx, so a page
// reads the index from the incident's first entry. The next page continues
// after the position the cursor carries; its key mixes directions, so the
// continuation is spelled out rather than compared as one row value.
const (
	listPageSelect = `
SELECT ` + metadataColumns + `
  FROM report_compositions
 WHERE incident_id = $1`
	listPageOrder = `
 ORDER BY (retired_at IS NOT NULL), updated_at DESC, composition_id
 LIMIT $2`
	listFirstPageQuery = listPageSelect + listPageOrder
	listNextPageQuery  = listPageSelect + `
   AND ((retired_at IS NOT NULL) > $3
        OR ((retired_at IS NOT NULL) = $3
            AND (updated_at < $4 OR (updated_at = $4 AND composition_id > $5))))` + listPageOrder
)

// listResourcePage reads at most limit decks of the incident after the
// position, or from the start when it is nil.
func (s *compositionStore) listResourcePage(ctx context.Context, incidentID uuid.UUID, after *listPosition, limit int) ([]listItemView, []listPosition, error) {
	var rows pgx.Rows
	var err error
	if after == nil {
		rows, err = s.db.Query(ctx, listFirstPageQuery, incidentID, limit)
	} else {
		rows, err = s.db.Query(ctx, listNextPageQuery, incidentID, limit, after.Retired, after.UpdatedAt, after.CompositionID)
	}
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	views := []listItemView{}
	positions := []listPosition{}
	for rows.Next() {
		record, err := scanMetadata(rows)
		if err != nil {
			return nil, nil, err
		}
		views = append(views, newListItemView(record))
		positions = append(positions, listPositionOf(record))
	}
	return views, positions, rows.Err()
}

// readResourceView is the read route's view: the deck of the incident with
// its document.
func (s *compositionStore) readResourceView(ctx context.Context, incidentID uuid.UUID, compositionID uuid.UUID) (resourceView, error) {
	record, err := scanResource(s.db.QueryRow(ctx, `
SELECT `+resourceColumns+`
  FROM report_compositions
 WHERE incident_id = $1
   AND composition_id = $2`, incidentID, compositionID))
	if err != nil {
		return resourceView{}, err
	}
	return newResourceView(record)
}
