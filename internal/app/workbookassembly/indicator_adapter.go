package workbookassembly

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	indicatoradmission "github.com/JochiRaider/cartulary/internal/modules/indicators/admission"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

func newIndicatorCreateProvider(owner *indicators.Application) (workbook.CreateProvider, error) {
	if owner == nil {
		return nil, fmt.Errorf("compose Indicator Workbook adapter: owner is required")
	}
	return workbook.NewCreateProvider(
		func(members map[string]json.RawMessage) (indicators.CreateCommand, bool, *workbook.MutationFailure, error) {
			request, validation := indicatoradmission.DecodeCreateRequest(members)
			if validation != nil {
				return indicators.CreateCommand{}, false, indicatorValidationFailure(validation), nil
			}
			return request, true, nil, nil
		},
		func(ctx context.Context, command workbook.CreateCommand, request indicators.CreateCommand) (workbook.MutationOutcome, error) {
			if command.ViewSchemaID != indicators.ViewSchemaID {
				return workbook.RejectedMutation(
					workbook.InvalidPayloadFailure("view_schema_id", mutationreason.InvalidViewSchemaId),
				), nil
			}
			result, err := owner.CreateIndicatorRow(
				ctx,
				command.Actor.ID,
				command.IncidentID,
				request,
				command.RequestID,
			)
			if failure, safe := indicatorCreateFailure(err, request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(indicatorMutationResult(
				result,
				command.IncidentID,
				request.ClientTxnID,
			)), nil
		},
	)
}

func indicatorCreateFailure(err error, clientTxnID string) (*workbook.MutationFailure, bool) {
	if err == nil {
		return nil, false
	}
	if errors.Is(err, authn.ErrClientTxnConflict) {
		return workbook.ClientTxnConflictFailure(clientTxnID), true
	}
	if admission.IsDenied(err, admission.DenialIncidentClosed) {
		return workbook.IncidentClosedFailure(), true
	}
	if errors.Is(err, indicators.ErrInvalidCreateRequest) {
		return workbook.InvalidPayloadFailure("payload", mutationreason.MinimumCreateSignalMissing), true
	}
	var validation *indicators.IndicatorCreateValidationError
	if errors.As(err, &validation) {
		return indicatorValidationFailure(validation), true
	}
	return nil, false
}

func indicatorValidationFailure(validation *indicators.IndicatorCreateValidationError) *workbook.MutationFailure {
	if validation == nil {
		return nil
	}
	return workbook.InvalidPayloadFailure(validation.Field, validation.ReasonCode)
}

func indicatorMutationResult(
	result indicators.CreateResult,
	incidentID uuid.UUID,
	clientTxnID string,
) workbook.MutationResult {
	statusCode := http.StatusCreated
	if result.Replayed {
		statusCode = http.StatusOK
	}
	return workbook.MutationResult{
		Payload: workbook.BuildMutationPayload(
			indicators.ViewSchemaID,
			result.ChangeSetID,
			result.CanonicalRow,
		),
		StatusCode:   statusCode,
		Replayed:     result.Replayed,
		IncidentID:   incidentID,
		RecordID:     result.RecordID,
		ChangeSetID:  result.ChangeSetID,
		ClientTxnID:  clientTxnID,
		RowVersion:   result.RowVersion,
		ViewSchemaID: indicators.ViewSchemaID,
	}
}
