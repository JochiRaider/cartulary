package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectioncontract"
)

// evidenceProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// evidenceProjectionRowArguments, one array each.
const evidenceProjectionRowsSQL = `
INSERT INTO evidence_grid_projection (
    record_id, incident_id, row_version, title, lifecycle_state,
    requested_at, received_at, storage_ref, blob_hash, collector_party_text,
    collector_party_id, source_party_text, source_party_id, upload_state,
    linked_record_count, edited_at, owner_user_id
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::timestamptz[], $7::timestamptz[], $8::text[], $9::text[],
    $10::text[], $11::uuid[], $12::text[], $13::uuid[], $14::text[],
    $15::integer[], $16::timestamptz[], $17::uuid[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    title = EXCLUDED.title,
    lifecycle_state = EXCLUDED.lifecycle_state,
    requested_at = EXCLUDED.requested_at,
    received_at = EXCLUDED.received_at,
    storage_ref = EXCLUDED.storage_ref,
    blob_hash = EXCLUDED.blob_hash,
    collector_party_text = EXCLUDED.collector_party_text,
    collector_party_id = EXCLUDED.collector_party_id,
    source_party_text = EXCLUDED.source_party_text,
    source_party_id = EXCLUDED.source_party_id,
    upload_state = EXCLUDED.upload_state,
    linked_record_count = EXCLUDED.linked_record_count,
    edited_at = EXCLUDED.edited_at,
    owner_user_id = EXCLUDED.owner_user_id
`

func evidenceProjectionRowArguments(input evidenceprojection.ProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.Title,
		input.LifecycleState, input.RequestedAt, input.ReceivedAt,
		input.StorageRef, input.BlobHash, input.CollectorPartyText,
		input.CollectorPartyID, input.SourcePartyText, input.SourcePartyID,
		input.UploadState, input.LinkedRecordCount, input.EditedAt.UTC(), input.OwnerUserID,
	}, nil
}

// UpsertEvidenceRowsTx writes a set of rows with one statement.
func (store *Store) UpsertEvidenceRowsTx(ctx context.Context, tx pgx.Tx, inputs []evidenceprojection.ProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, evidenceProjectionRowArguments, "Evidence")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, evidenceProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "Evidence")
}

// DeleteEvidenceRowsTx removes the rows of a set of records.
func (store *Store) DeleteEvidenceRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM evidence_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete Evidence projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteEvidenceIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM evidence_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear Evidence projection rows: %w", err)
	}
	return nil
}
