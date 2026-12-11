package hostidentity

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// LiveRowReader serves the current Hosts or Identities row of one record, the
// same row the Workbook query returns, from the same projection page and source
// hydration. Revisions reads it as disposable material for the outputs of a
// destructive history operation. A record that the view does not serve, because
// it is tombstoned or merged away, reads as pgx.ErrNoRows.
type LiveRowReader struct {
	projections projectionports.QueryReader
}

func NewLiveRowReader(projections projectionports.QueryReader) (*LiveRowReader, error) {
	if isNilStoreDependency(projections) {
		return nil, fmt.Errorf("compose Host/Identity live row reader: ProjectionQueryReader is required")
	}
	return &LiveRowReader{projections: projections}, nil
}

// ViewSchemaIDs lists the record views that this reader serves.
func (r *LiveRowReader) ViewSchemaIDs() []string {
	return []string{entitycontract.HostsViewSchemaID, entitycontract.IdentitiesViewSchemaID}
}

func (r *LiveRowReader) Supports(viewSchemaID string) bool {
	return isEntityPatchSurface(viewSchemaID)
}

func (r *LiveRowReader) LoadRowTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordID uuid.UUID) (map[string]any, error) {
	// The page reads only the target record; the page builder still requires an
	// ordering, and record_id is total.
	query := viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}}
	window := querypage.Window{Limit: 1, TargetRecordID: recordID.String()}
	var (
		incidentID uuid.UUID
		page       querypage.Result
		err        error
	)
	switch viewSchemaID {
	case entitycontract.HostsViewSchemaID:
		if err = tx.QueryRow(ctx, `SELECT incident_id FROM hosts WHERE record_id = $1`, recordID).Scan(&incidentID); err == nil {
			page, err = queryHostRowsPageTx(ctx, tx, r.projections, incidentID, query, window)
		}
	case entitycontract.IdentitiesViewSchemaID:
		if err = tx.QueryRow(ctx, `SELECT incident_id FROM identities WHERE record_id = $1`, recordID).Scan(&incidentID); err == nil {
			page, err = queryIdentityRowsPageTx(ctx, tx, r.projections, incidentID, query, window)
		}
	default:
		err = fmt.Errorf("host/identity live rows do not serve view %q", viewSchemaID)
	}
	if err != nil {
		return nil, err
	}
	if len(page.Rows) != 1 {
		return nil, pgx.ErrNoRows
	}
	return page.Rows[0], nil
}
