package parties

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
	"github.com/JochiRaider/cartulary/internal/modules/records"
)

type createValueAdmissionError struct {
	field      string
	reasonCode string
}

// admitCreateValues is the sole Party create default/admission routine for
// Workbook and Imports. A field present in inputs carries its submitted text,
// and nil means an explicit null. It iterates the generated registry, supplies
// optional null defaults, and returns one immutable value per field.
func admitCreateValues(inputs map[string]*string) (map[string]policy.Value, *createValueAdmissionError) {
	for fieldKey := range inputs {
		if _, ok := policy.LookupField(fieldKey); !ok {
			return nil, &createValueAdmissionError{field: fieldKey, reasonCode: "unsupported_field_key"}
		}
	}
	values := make(map[string]policy.Value, len(policy.FieldKeys()))
	for _, fieldKey := range policy.FieldKeys() {
		field, _ := policy.LookupField(fieldKey)
		text, present := inputs[fieldKey]
		if !present && field.Required {
			return nil, &createValueAdmissionError{field: fieldKey, reasonCode: "missing_required_field"}
		}
		value, admissionErr := policy.Admit(fieldKey, text)
		if admissionErr != nil {
			return nil, &createValueAdmissionError{field: fieldKey, reasonCode: admissionErr.ReasonCode}
		}
		values[fieldKey] = value
	}
	return values, nil
}

type createOrReuseResult struct {
	recordID  uuid.UUID
	operation partyOperation
}

// createOrReusePartyTx is the sole caller-transaction Party create body.
// Workbook owns its transaction; Imports borrows its outer unit transaction.
func createOrReusePartyTx(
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
		RecordType:      "party",
		CreatedByUserID: actorUserID,
		CreatedAt:       now,
		UpdatedByUserID: actorUserID,
		UpdatedAt:       now,
		RowVersion:      1,
	})
	if err != nil {
		return createOrReuseResult{}, err
	}
	if err := partysource.InsertPartyTx(ctx, tx, recordID, incidentID, values); err != nil {
		return createOrReuseResult{}, err
	}
	return createOrReuseResult{recordID: recordID, operation: partyOperationCreate}, nil
}
