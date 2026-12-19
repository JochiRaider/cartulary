package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	entitycontract "github.com/JochiRaider/cartulary/internal/modules/entities/projectioncontract"
)

// hostProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// hostProjectionRowArguments, one array each.
const hostProjectionRowsSQL = `
INSERT INTO host_grid_projection (
    record_id, incident_id, row_version, display_name, hostname, host_state,
    linked_event_count, evidence_count, location, os_platform,
    business_owner, criticality, containment_status, edited_at, fqdn
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::text[], $7::integer[], $8::integer[], $9::text[], $10::text[],
    $11::text[], $12::text[], $13::text[], $14::timestamptz[], $15::text[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    display_name = EXCLUDED.display_name,
    hostname = EXCLUDED.hostname,
    fqdn = EXCLUDED.fqdn,
    host_state = EXCLUDED.host_state,
    linked_event_count = EXCLUDED.linked_event_count,
    evidence_count = EXCLUDED.evidence_count,
    location = EXCLUDED.location,
    os_platform = EXCLUDED.os_platform,
    business_owner = EXCLUDED.business_owner,
    criticality = EXCLUDED.criticality,
    containment_status = EXCLUDED.containment_status,
    edited_at = EXCLUDED.edited_at
`

func hostProjectionRowArguments(input entitycontract.HostProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.DisplayName,
		input.Hostname, input.HostState, input.LinkedEventCount, input.EvidenceCount,
		input.Location, input.OSPlatform, input.BusinessOwner, input.Criticality,
		input.ContainmentStatus, input.EditedAt.UTC(), input.FQDN,
	}, nil
}

// UpsertHostRowsTx writes a set of rows with one statement.
func (store *Store) UpsertHostRowsTx(ctx context.Context, tx pgx.Tx, inputs []entitycontract.HostProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, hostProjectionRowArguments, "host")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, hostProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "host")
}

// DeleteHostRowsTx removes the rows of a set of records.
func (store *Store) DeleteHostRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM host_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete host projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteHostIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM host_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear host projection rows: %w", err)
	}
	return nil
}

func (store *Store) LoadHostEvidenceAssociationStateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (int64, int64, error) {
	var rowVersion int64
	var evidenceCount int64
	if err := tx.QueryRow(ctx, `
SELECT row_version, evidence_count
  FROM host_grid_projection
 WHERE record_id = $1
`, recordID).Scan(&rowVersion, &evidenceCount); err != nil {
		return 0, 0, err
	}
	return rowVersion, evidenceCount, nil
}
