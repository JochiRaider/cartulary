package facts

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SupersessionFact is one retained supersedes relation.
type SupersessionFact struct {
	SourceRecordID      uuid.UUID
	DestinationRecordID uuid.UUID
}

// LoadRetainedSupersessionTx includes endpoint-hidden relations, but excludes a
// relation's own tombstone. It never changes endpoint or relation state.
func (FactReader) LoadRetainedSupersessionTx(ctx context.Context, tx pgx.Tx, incidentID, recordID uuid.UUID) ([]SupersessionFact, error) {
	rows, err := tx.Query(ctx, `SELECT src_record_id,dst_record_id FROM record_links
WHERE incident_id=$1 AND (src_record_id=$2 OR dst_record_id=$2)
  AND link_type='supersedes' AND deleted_at IS NULL ORDER BY record_link_id`, incidentID, recordID)
	return collectFacts(rows, err, func(row pgx.CollectableRow) (SupersessionFact, error) {
		var fact SupersessionFact
		err := row.Scan(&fact.SourceRecordID, &fact.DestinationRecordID)
		return fact, err
	})
}
