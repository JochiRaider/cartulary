package projection

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
)

type Source struct{}

func NewSource() *Source { return &Source{} }

// LoadProjectionInputsTx reads the live Parties among a set of records with one
// statement, in record order. Absent and deleted records are left out.
func (*Source) LoadProjectionInputsTx(
	ctx context.Context,
	tx pgx.Tx,
	recordIDs []uuid.UUID,
) ([]partyprojection.ProjectionInput, error) {
	if len(recordIDs) == 0 {
		return []partyprojection.ProjectionInput{}, nil
	}
	rows, err := tx.Query(ctx, partyProjectionSourceSQL+`
 WHERE p.record_id = ANY($1::uuid[])
 ORDER BY p.record_id
`, recordIDs)
	if err != nil {
		return nil, fmt.Errorf("load Party projection inputs: %w", err)
	}
	inputs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (partyprojection.ProjectionInput, error) {
		return scanProjectionInput(row)
	})
	if err != nil {
		return nil, fmt.Errorf("scan Party projection input: %w", err)
	}
	return inputs, nil
}

func (*Source) ListProjectionInputsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	afterRecordID *uuid.UUID,
	limit int,
) (partyprojection.ProjectionInputPage, error) {
	if limit < 1 || limit > 1000 {
		return partyprojection.ProjectionInputPage{}, fmt.Errorf("party projection source page limit %d is outside 1..1000", limit)
	}
	rows, err := tx.Query(ctx, partyProjectionSourceSQL+`
 WHERE p.incident_id = $1
   AND ($2::uuid IS NULL OR p.record_id > $2)
 ORDER BY p.record_id
 LIMIT $3
`, incidentID, afterRecordID, limit+1)
	if err != nil {
		return partyprojection.ProjectionInputPage{}, fmt.Errorf("list Party projection inputs: %w", err)
	}
	defer rows.Close()

	inputs := make([]partyprojection.ProjectionInput, 0, limit+1)
	for rows.Next() {
		input, scanErr := scanProjectionInput(rows)
		if scanErr != nil {
			return partyprojection.ProjectionInputPage{}, fmt.Errorf("scan Party projection input: %w", scanErr)
		}
		inputs = append(inputs, input)
	}
	if err := rows.Err(); err != nil {
		return partyprojection.ProjectionInputPage{}, fmt.Errorf("iterate Party projection inputs: %w", err)
	}
	page := partyprojection.ProjectionInputPage{Inputs: inputs}
	if len(inputs) > limit {
		page.Inputs = inputs[:limit]
		next := page.Inputs[len(page.Inputs)-1].RecordID
		page.NextRecordID = &next
	}
	return page, nil
}

// scanProjectionInput scans partyProjectionSourceSQL. The Party values scan in
// registry order straight into the typed input; SQL NULL becomes nil.
// TestProjectionSourceFollowsRegistry pins the column list and this target
// order to the registry.
func scanProjectionInput(scanner interface{ Scan(...any) error }) (partyprojection.ProjectionInput, error) {
	var input partyprojection.ProjectionInput
	if err := scanner.Scan(
		&input.RecordID, &input.IncidentID, &input.RowVersion,
		&input.DisplayName, &input.PartyKind, &input.OrganizationName, &input.RoleTitle,
		&input.PrimaryEmail, &input.TimezoneName, &input.ExternalRef, &input.Notes,
		&input.UpdatedAt,
	); err != nil {
		return partyprojection.ProjectionInput{}, err
	}
	input.UpdatedAt = input.UpdatedAt.UTC()
	return input, nil
}

const partyProjectionSourceSQL = `
SELECT
    p.record_id,
    p.incident_id,
    r.row_version,
    p.display_name,
    p.party_kind,
    p.organization_name,
    p.role_title,
    p.primary_email,
    p.timezone_name,
    p.external_ref,
    p.notes,
    r.updated_at
  FROM parties p
  JOIN records r
    ON r.incident_id = p.incident_id
   AND r.record_id = p.record_id
   AND r.deleted_at IS NULL`
