package parties

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
)

type createValueAdmissionError struct {
	field      string
	reasonCode mutationreason.Reason
}

// admitCreateValues is the sole Party create default/admission routine for
// Workbook and Imports. inputs holds registry field keys only; both callers
// reject any other key first. A field present in inputs carries its submitted
// text, and nil means an explicit null. It iterates the generated registry,
// supplies optional null defaults, and returns one immutable value per field.
func admitCreateValues(inputs map[string]*string) (map[string]policy.Value, *createValueAdmissionError) {
	values := make(map[string]policy.Value, len(policy.FieldKeys()))
	for _, fieldKey := range policy.FieldKeys() {
		field, _ := policy.LookupField(fieldKey)
		text, present := inputs[fieldKey]
		if !present && field.Required {
			return nil, &createValueAdmissionError{field: fieldKey, reasonCode: mutationreason.MissingRequiredField}
		}
		value, admissionErr := policy.Admit(fieldKey, text)
		if admissionErr != nil {
			return nil, &createValueAdmissionError{field: fieldKey, reasonCode: admissionErr.ReasonCode}
		}
		values[fieldKey] = value
	}
	return values, nil
}

// createOrReuseResult is the Party a create made or reused, with its projected
// row as it now stands: at row version 1 for a new Party, and at its current
// version for a reused one.
type createOrReuseResult struct {
	recordID   uuid.UUID
	operation  partyOperation
	row        map[string]any
	rowVersion int64
}

// createOrReusePartyTx is the sole caller-transaction Party create body.
// Workbook owns its transaction; Imports borrows its outer unit transaction.
func createOrReusePartyTx(
	ctx context.Context,
	tx pgx.Tx,
	recordsStore RecordInserter,
	projections partyprojection.Rows,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	values map[string]policy.Value,
	now time.Time,
) (createOrReuseResult, error) {
	result, err := createOrReusePartySourceTx(ctx, tx, recordsStore, incidentID, actorUserID, values, now)
	if err != nil {
		return createOrReuseResult{}, err
	}
	if err := projections.RefreshPartyTx(ctx, tx, result.recordID); err != nil {
		return createOrReuseResult{}, fmt.Errorf("refresh party row after create: %w", err)
	}
	result.row, err = projections.LoadPartyTx(ctx, tx, result.recordID)
	if err != nil {
		return createOrReuseResult{}, fmt.Errorf("load party row after create: %w", err)
	}
	result.rowVersion, err = rowVersionFromGenericRow(result.row)
	if err != nil {
		return createOrReuseResult{}, err
	}
	return result, nil
}

// createOrReusePartySourceTx writes the Party source: it reuses the active
// Party the values' claims match, or inserts a new envelope and source row.
func createOrReusePartySourceTx(
	ctx context.Context,
	tx pgx.Tx,
	recordsStore RecordInserter,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	values map[string]policy.Value,
	now time.Time,
) (createOrReuseResult, error) {
	recordID, found, err := partysource.FindReusablePartyTx(ctx, tx, incidentID, values)
	if err != nil {
		return createOrReuseResult{}, err
	}
	if found {
		return createOrReuseResult{recordID: recordID, operation: partyOperationReuse}, nil
	}
	recordID, err = recordsStore.InsertTx(ctx, tx, records.InsertParams{
		IncidentID:      incidentID,
		RecordType:      RecordType,
		CreatedByUserID: actorUserID,
		CreatedAt:       now,
		UpdatedByUserID: actorUserID,
		UpdatedAt:       now,
		RowVersion:      1,
	})
	if err != nil {
		return createOrReuseResult{}, fmt.Errorf("insert party record envelope: %w", err)
	}
	if err := partysource.InsertPartyTx(ctx, tx, recordID, incidentID, values); err != nil {
		return createOrReuseResult{}, err
	}
	return createOrReuseResult{recordID: recordID, operation: partyOperationCreate}, nil
}
