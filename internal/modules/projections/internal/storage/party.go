package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
)

// partyProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// partyProjectionRowArguments, one array each.
const partyProjectionRowsSQL = `
INSERT INTO party_grid_projection (
    record_id, incident_id, row_version, display_name, party_kind,
    organization_name, role_title, primary_email, timezone_name,
    external_ref, notes, updated_at
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::text[], $7::text[], $8::text[], $9::text[], $10::text[],
    $11::text[], $12::timestamptz[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    display_name = EXCLUDED.display_name,
    party_kind = EXCLUDED.party_kind,
    organization_name = EXCLUDED.organization_name,
    role_title = EXCLUDED.role_title,
    primary_email = EXCLUDED.primary_email,
    timezone_name = EXCLUDED.timezone_name,
    external_ref = EXCLUDED.external_ref,
    notes = EXCLUDED.notes,
    updated_at = EXCLUDED.updated_at
`

func partyProjectionRowArguments(input partyprojection.ProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.DisplayName,
		input.PartyKind, input.OrganizationName, input.RoleTitle,
		input.PrimaryEmail, input.TimezoneName, input.ExternalRef, input.Notes,
		input.UpdatedAt.UTC(),
	}, nil
}

// UpsertPartyRowsTx writes a set of rows with one statement.
func (store *Store) UpsertPartyRowsTx(ctx context.Context, tx pgx.Tx, inputs []partyprojection.ProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, partyProjectionRowArguments, "Party")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, partyProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "Party")
}

// DeletePartyRowsTx removes the rows of a set of records.
func (store *Store) DeletePartyRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM party_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete Party projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeletePartyIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM party_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear Party projection rows: %w", err)
	}
	return nil
}
