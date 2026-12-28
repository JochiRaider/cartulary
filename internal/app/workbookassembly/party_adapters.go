package workbookassembly

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	incidentadmission "github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
)

type partyProviderSet struct {
	create   workbook.CreateProvider
	patch    workbook.PatchProvider
	conflict workbook.ConflictProvider
}

func newPartyProviderSet(owner *parties.MutationFacade) (partyProviderSet, error) {
	if owner == nil {
		return partyProviderSet{}, fmt.Errorf("compose Party Workbook adapters: owner is required")
	}
	create, err := newPartyCreateProvider(owner)
	if err != nil {
		return partyProviderSet{}, err
	}
	patch, err := newPartyPatchProvider(owner)
	if err != nil {
		return partyProviderSet{}, err
	}
	conflict, err := newPartyConflictProvider(owner)
	if err != nil {
		return partyProviderSet{}, err
	}
	return partyProviderSet{create: create, patch: patch, conflict: conflict}, nil
}

func newPartyCreateProvider(owner *parties.MutationFacade) (workbook.CreateProvider, error) {
	return workbook.NewCreateProvider(
		func(members map[string]json.RawMessage) (parties.CreateAdmission, bool, *workbook.MutationFailure, error) {
			admission, admissionErr := parties.AdmitCreateJSON(members)
			if admissionErr != nil {
				return parties.CreateAdmission{}, false, partyAdmissionFailure(admissionErr), nil
			}
			return admission, true, nil, nil
		},
		func(ctx context.Context, command workbook.CreateCommand, admission parties.CreateAdmission) (workbook.MutationOutcome, error) {
			if command.ViewSchemaID != parties.ViewSchemaID {
				return workbook.RejectedMutation(
					workbook.InvalidPayloadFailure("view_schema_id", mutationreason.InvalidViewSchemaId),
				), nil
			}
			result, err := owner.Create(ctx, parties.CreateCommand{
				ActorUserID: command.Actor.ID, IncidentID: command.IncidentID, Admission: admission,
				RequestID: command.RequestID, Now: command.Now,
			})
			if failure, safe := partyMutationFailure(err, admission.ClientTransactionID()); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			converted, err := partyMutationResult(result, admission.ClientTransactionID())
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(converted), nil
		},
	)
}

func newPartyPatchProvider(owner *parties.MutationFacade) (workbook.PatchProvider, error) {
	return workbook.NewPatchProvider(
		func(members map[string]json.RawMessage) (parties.PatchAdmission, bool, *workbook.MutationFailure, error) {
			admission, admissionErr := parties.AdmitPatchJSON(members)
			if admissionErr != nil {
				return parties.PatchAdmission{}, false, partyAdmissionFailure(admissionErr), nil
			}
			return admission, true, nil, nil
		},
		func(parties.PatchAdmission) string { return parties.ViewSchemaID },
		func(ctx context.Context, command workbook.PatchCommand, admission parties.PatchAdmission) (workbook.MutationOutcome, error) {
			if command.AuthoritativeRecordType != parties.RecordType {
				return workbook.RejectedMutation(workbook.TargetNotFoundFailure()), nil
			}
			result, err := owner.Patch(ctx, parties.PatchCommand{
				ActorUserID: command.Actor.ID, RecordID: command.RecordID, Admission: admission,
				RequestID: command.RequestID, Now: command.Now,
			})
			if failure, safe := partyMutationFailure(err, admission.ClientTransactionID()); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			converted, err := partyMutationResult(result, admission.ClientTransactionID())
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(converted), nil
		},
	)
}

func newPartyConflictProvider(owner *parties.MutationFacade) (workbook.ConflictProvider, error) {
	return workbook.NewConflictProvider(
		func(token string, claims workbook.ConflictClaims) (parties.ConflictTokenAdmission, *workbook.MutationFailure) {
			if claims.RouteKey != workbookConflictResolveOperation || claims.ViewSchemaID != parties.ViewSchemaID {
				return parties.ConflictTokenAdmission{}, workbook.InvalidPayloadFailure("conflict_token", mutationreason.InvalidValue)
			}
			ownerClaims := parties.ConflictClaims{
				RecordID: claims.RecordID, ViewSchemaID: claims.ViewSchemaID,
				FieldKey: claims.FieldKey, CurrentRowVersion: claims.CurrentRowVersion,
			}
			admitted, admissionErr := parties.AdmitConflictToken(token, ownerClaims)
			if admissionErr != nil {
				return parties.ConflictTokenAdmission{}, partyAdmissionFailure(admissionErr)
			}
			return admitted, nil
		},
		func(members map[string]json.RawMessage, token parties.ConflictTokenAdmission) (parties.ConflictResolveAdmission, bool, *workbook.MutationFailure, error) {
			admission, admissionErr := parties.AdmitConflictResolveJSON(members, token)
			if admissionErr != nil {
				return parties.ConflictResolveAdmission{}, false, partyAdmissionFailure(admissionErr), nil
			}
			return admission, true, nil, nil
		},
		func(ctx context.Context, command workbook.ConflictCommand, admission parties.ConflictResolveAdmission) (workbook.MutationOutcome, error) {
			if command.AuthoritativeRecordType != parties.RecordType || command.RecordID != command.Claims.RecordID ||
				command.Claims.RouteKey != workbookConflictResolveOperation || command.Claims.ViewSchemaID != parties.ViewSchemaID {
				return workbook.RejectedMutation(workbook.TargetNotFoundFailure()), nil
			}
			result, err := owner.ResolveConflict(ctx, parties.ConflictCommand{
				ActorUserID: command.Actor.ID, Admission: admission,
				RequestID: command.RequestID, Now: command.Now,
			})
			if failure, safe := partyMutationFailure(err, admission.ClientTransactionID()); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			converted, err := partyMutationResult(result, admission.ClientTransactionID())
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(converted), nil
		},
	)
}

func partyMutationFailure(err error, clientTxnID string) (*workbook.MutationFailure, bool) {
	if err == nil {
		return nil, false
	}
	if errors.Is(err, parties.ErrClientTxnConflict) {
		return workbook.ClientTxnConflictFailure(clientTxnID), true
	}
	if incidentadmission.IsDenied(err, incidentadmission.DenialIncidentClosed) {
		return workbook.IncidentClosedFailure(), true
	}
	if failure, classified := recordTargetFailure(err); classified {
		return failure, true
	}
	if errors.Is(err, parties.ErrPartyNotFound) || incidentadmission.IsDenied(err, incidentadmission.DenialNotVisible) {
		return workbook.TargetNotFoundFailure(), true
	}
	var validation *parties.ValidationError
	if errors.As(err, &validation) {
		return workbook.InvalidPayloadFailure(validation.Field, validation.ReasonCode), true
	}
	var matchConflict *parties.PartyMatchConflictError
	if errors.As(err, &matchConflict) {
		return workbook.PartyMatchConflictFailure(
			matchConflict.ReasonCode,
			matchConflict.ConflictingFieldKeys,
		), true
	}
	var rowConflict *parties.RowVersionConflictError
	if errors.As(err, &rowConflict) {
		return workbook.RowVersionConflictFailure(
			rowConflict.RecordID, rowConflict.BaseRowVersion, rowConflict.CurrentRowVersion,
		), true
	}
	var sameConflict *parties.SameFieldConflictError
	if errors.As(err, &sameConflict) {
		conflict := sameConflict.Conflict
		failure, conversionErr := workbook.SameFieldConflictFailure(workbook.SameFieldConflictInput{
			ConflictToken: conflict.ConflictToken, RecordID: conflict.RecordID,
			FieldKey:                conflict.FieldKey,
			ConflictResolutionClass: workbook.SameFieldConflictClass(conflict.ConflictResolutionClass),
			BaseRowVersion:          conflict.BaseRowVersion, CurrentRowVersion: conflict.CurrentRowVersion,
			ClientValue: conflict.ClientValue, ServerValue: conflict.ServerValue,
			BaseValue: workbook.OptionalConflictValue{
				Present: conflict.BaseValue.Present, Value: conflict.BaseValue.Value,
			},
			ServerUpdatedBy: conflict.ServerUpdatedBy, ServerUpdatedAt: conflict.ServerUpdatedAt,
			SuggestedMergedValue: workbook.OptionalConflictValue{
				Present: conflict.SuggestedMergedValue.Present, Value: conflict.SuggestedMergedValue.Value,
			},
		})
		return failure, conversionErr == nil
	}
	return nil, false
}

func partyAdmissionFailure(err *parties.AdmissionError) *workbook.MutationFailure {
	if requestedCount, maxCount, ok := err.Limit(); ok {
		return workbook.InvalidPayloadLimitFailure(
			err.Field, err.ReasonCode, requestedCount, maxCount, "",
		)
	}
	return workbook.InvalidPayloadFailure(err.Field, err.ReasonCode)
}

func partyMutationResult(result parties.MutationResult, clientTxnID string) (workbook.MutationResult, error) {
	status := http.StatusOK
	switch result.Outcome {
	case parties.MutationCreated:
		status = http.StatusCreated
	case parties.MutationReused, parties.MutationUpdated, parties.MutationKeptSaved, parties.MutationReplayed:
	default:
		return workbook.MutationResult{}, fmt.Errorf("compose Party Workbook result: unknown outcome %q", result.Outcome)
	}
	payload := map[string]any{"view_schema_id": parties.ViewSchemaID, "row": result.Row}
	changeSetID := uuid.Nil
	if result.ChangeSetID != nil {
		changeSetID = *result.ChangeSetID
		payload["change_set_id"] = changeSetID.String()
	}
	return workbook.MutationResult{
		Payload: payload, StatusCode: status, Replayed: result.Outcome == parties.MutationReplayed,
		IncidentID: result.IncidentID, RecordID: result.RecordID, ChangeSetID: changeSetID,
		ClientTxnID: clientTxnID, RowVersion: result.RowVersion, ViewSchemaID: parties.ViewSchemaID,
		ChangedFieldKeys: append([]string(nil), result.ChangedFieldKeys...),
	}, nil
}
