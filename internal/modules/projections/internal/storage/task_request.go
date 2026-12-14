package storage

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	taskprojection "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectioncontract"
)

// taskRequestProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// taskRequestProjectionRowArguments, one array each.
const taskRequestProjectionRowsSQL = `
INSERT INTO task_request_grid_projection (
    record_id, incident_id, row_version, title, status, owner_user_id,
    priority, task_kind, workstream, due_at, requester_party_text,
    requester_party_id, blocked_reason, completed_at, external_ticket_ref,
    closure_summary, decision_record_id, linked_record_count, updated_at,
    no_owner
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::uuid[], $7::text[], $8::text[], $9::text[], $10::timestamptz[],
    $11::text[], $12::uuid[], $13::text[], $14::timestamptz[], $15::text[],
    $16::text[], $17::uuid[], $18::integer[], $19::timestamptz[],
    $20::boolean[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    title = EXCLUDED.title,
    status = EXCLUDED.status,
    owner_user_id = EXCLUDED.owner_user_id,
    priority = EXCLUDED.priority,
    task_kind = EXCLUDED.task_kind,
    workstream = EXCLUDED.workstream,
    due_at = EXCLUDED.due_at,
    requester_party_text = EXCLUDED.requester_party_text,
    requester_party_id = EXCLUDED.requester_party_id,
    blocked_reason = EXCLUDED.blocked_reason,
    completed_at = EXCLUDED.completed_at,
    external_ticket_ref = EXCLUDED.external_ticket_ref,
    closure_summary = EXCLUDED.closure_summary,
    decision_record_id = EXCLUDED.decision_record_id,
    linked_record_count = EXCLUDED.linked_record_count,
    updated_at = EXCLUDED.updated_at,
    no_owner = EXCLUDED.no_owner
`

func taskRequestProjectionRowArguments(input taskprojection.TaskRequestProjectionInput) ([]any, error) {
	return []any{
		input.RecordID, input.IncidentID, input.RowVersion, input.Title,
		input.Status, input.OwnerUserID, input.Priority, input.TaskKind,
		input.Workstream, input.DueAt, input.RequesterPartyText,
		input.RequesterPartyID, input.BlockedReason, input.CompletedAt,
		input.ExternalTicketRef, input.ClosureSummary, input.DecisionRecordID,
		input.LinkedRecordCount, input.UpdatedAt.UTC(), input.NoOwner,
	}, nil
}

// UpsertTaskRequestRowsTx writes a set of rows with one statement.
func (store *Store) UpsertTaskRequestRowsTx(ctx context.Context, tx pgx.Tx, inputs []taskprojection.TaskRequestProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, taskRequestProjectionRowArguments, "Task-request")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, taskRequestProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "Task-request")
}

// DeleteTaskRequestRowsTx removes the rows of a set of records.
func (store *Store) DeleteTaskRequestRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM task_request_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete Task-request projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteTaskRequestIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM task_request_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear Task-request projection rows: %w", err)
	}
	return nil
}
