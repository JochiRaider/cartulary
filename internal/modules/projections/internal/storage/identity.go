package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	entitycontract "github.com/JochiRaider/cartulary/internal/modules/entities/projectioncontract"
)

// identityProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// identityProjectionRowArguments, one array each.
const identityProjectionRowsSQL = `
INSERT INTO identity_grid_projection (
    record_id, incident_id, row_version, display_name, upn, email,
    sam_account_name, identity_state, linked_event_count, evidence_count,
    privilege_level, mfa_state, reset_status, edited_at
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::text[], $7::text[], $8::text[], $9::integer[], $10::integer[],
    $11::text[], $12::text[], $13::text[], $14::timestamptz[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    display_name = EXCLUDED.display_name,
    upn = EXCLUDED.upn,
    email = EXCLUDED.email,
    sam_account_name = EXCLUDED.sam_account_name,
    identity_state = EXCLUDED.identity_state,
    linked_event_count = EXCLUDED.linked_event_count,
    evidence_count = EXCLUDED.evidence_count,
    privilege_level = EXCLUDED.privilege_level,
    mfa_state = EXCLUDED.mfa_state,
    reset_status = EXCLUDED.reset_status,
    edited_at = EXCLUDED.edited_at
`

func identityProjectionRowArguments(input entitycontract.IdentityProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.DisplayName,
		input.UPN, input.Email, input.SamAccountName, input.IdentityState,
		input.LinkedEventCount, input.EvidenceCount, input.PrivilegeLevel,
		input.MFAState, input.ResetStatus, input.EditedAt.UTC(),
	}, nil
}

// UpsertIdentityRowsTx writes a set of rows with one statement.
func (store *Store) UpsertIdentityRowsTx(ctx context.Context, tx pgx.Tx, inputs []entitycontract.IdentityProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, identityProjectionRowArguments, "identity")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, identityProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "identity")
}

// DeleteIdentityRowsTx removes the rows of a set of records.
func (store *Store) DeleteIdentityRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM identity_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete identity projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteIdentityIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM identity_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear identity projection rows: %w", err)
	}
	return nil
}

func (store *Store) LoadIdentityEvidenceAssociationStateTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (int64, int64, error) {
	var rowVersion int64
	var evidenceCount int64
	if err := tx.QueryRow(ctx, `
SELECT row_version, evidence_count
  FROM identity_grid_projection
 WHERE record_id = $1
`, recordID).Scan(&rowVersion, &evidenceCount); err != nil {
		return 0, 0, err
	}
	return rowVersion, evidenceCount, nil
}
