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

// LiveRowReader serves the current Hosts or Identities rows of records, the
// same rows the Workbook query returns, from the same projection page and
// source hydration. Revisions reads them as disposable material for the outputs
// of a destructive history operation. A record that the view does not serve,
// because it is tombstoned or merged away, has no row.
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

// LoadRowsTx reads the current rows of records in the Hosts or Identities
// view, keyed by record, with one page read for each incident the records
// belong to. A record that the view does not serve is absent.
func (r *LiveRowReader) LoadRowsTx(ctx context.Context, tx pgx.Tx, viewSchemaID string, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	var (
		incidentsSQL string
		readPage     func(context.Context, pgx.Tx, projectionports.QueryReader, uuid.UUID, viewschema.QueryMeta, querypage.Window) (querypage.Result, error)
	)
	switch viewSchemaID {
	case entitycontract.HostsViewSchemaID:
		incidentsSQL, readPage = `SELECT record_id, incident_id FROM hosts WHERE record_id = ANY($1::uuid[]) ORDER BY record_id`, queryHostRowsPageTx
	case entitycontract.IdentitiesViewSchemaID:
		incidentsSQL, readPage = `SELECT record_id, incident_id FROM identities WHERE record_id = ANY($1::uuid[]) ORDER BY record_id`, queryIdentityRowsPageTx
	default:
		return nil, fmt.Errorf("host/identity live rows do not serve view %q", viewSchemaID)
	}
	rows, err := tx.Query(ctx, incidentsSQL, recordIDs)
	if err != nil {
		return nil, err
	}
	var incidents []uuid.UUID
	targets := map[uuid.UUID][]string{}
	for rows.Next() {
		var recordID, incidentID uuid.UUID
		if err := rows.Scan(&recordID, &incidentID); err != nil {
			rows.Close()
			return nil, err
		}
		if _, seen := targets[incidentID]; !seen {
			incidents = append(incidents, incidentID)
		}
		targets[incidentID] = append(targets[incidentID], recordID.String())
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// The page reads only the target records; the page builder still requires
	// an ordering, and record_id is total.
	query := viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}}
	loaded := make(map[uuid.UUID]map[string]any, len(recordIDs))
	for _, incidentID := range incidents {
		window := querypage.Window{Limit: len(targets[incidentID]), TargetRecordIDs: targets[incidentID]}
		page, err := readPage(ctx, tx, r.projections, incidentID, query, window)
		if err != nil {
			return nil, err
		}
		for _, row := range page.Rows {
			recordID, err := uuid.Parse(row["record_id"].(string))
			if err != nil {
				return nil, err
			}
			loaded[recordID] = row
		}
	}
	return loaded, nil
}
