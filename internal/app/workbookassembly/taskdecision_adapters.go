package workbookassembly

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	incidentadmission "github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

type taskDecisionProviderSet struct {
	creates   map[string]workbook.CreateProvider
	patches   map[string]workbook.PatchProvider
	conflicts map[string]workbook.ConflictProvider
}

func newTaskDecisionProviderSet(owner *tasksdecisions.MutationFacade) (taskDecisionProviderSet, error) {
	if owner == nil {
		return taskDecisionProviderSet{}, fmt.Errorf("compose Tasks/Decisions Workbook adapters: owner is required")
	}
	result := taskDecisionProviderSet{
		creates:   make(map[string]workbook.CreateProvider, 2),
		patches:   make(map[string]workbook.PatchProvider, 2),
		conflicts: make(map[string]workbook.ConflictProvider, 2),
	}
	for _, binding := range []struct {
		surface    tasksdecisions.Surface
		recordType string
	}{
		{tasksdecisions.TaskRequestsSurface(), "task_request"},
		{tasksdecisions.DecisionsSurface(), "decision"},
	} {
		create, err := newTaskDecisionCreateProvider(binding.surface, owner)
		if err != nil {
			return taskDecisionProviderSet{}, err
		}
		patch, err := newTaskDecisionPatchProvider(binding.recordType, binding.surface, owner)
		if err != nil {
			return taskDecisionProviderSet{}, err
		}
		conflict, err := newTaskDecisionConflictProvider(binding.recordType, binding.surface, owner)
		if err != nil {
			return taskDecisionProviderSet{}, err
		}
		result.creates[binding.surface.ViewSchemaID()] = create
		result.patches[binding.recordType] = patch
		result.conflicts[binding.recordType] = conflict
	}
	return result, nil
}

func newTaskDecisionCreateProvider(surface tasksdecisions.Surface, owner *tasksdecisions.MutationFacade) (workbook.CreateProvider, error) {
	return workbook.NewCreateProvider(
		func(members map[string]json.RawMessage) (tasksdecisions.CreateRequest, bool, *workbook.MutationFailure, error) {
			request, admissionFailure := tasksdecisions.AdmitCreateJSON(surface, members)
			if admissionFailure != nil {
				return tasksdecisions.CreateRequest{}, false, taskDecisionAdmissionFailure(admissionFailure), nil
			}
			return request, true, nil, nil
		},
		func(ctx context.Context, command workbook.CreateCommand, request tasksdecisions.CreateRequest) (workbook.MutationOutcome, error) {
			if command.ViewSchemaID != surface.ViewSchemaID() {
				return workbook.RejectedMutation(workbook.InvalidPayloadFailure("view_schema_id", mutationreason.InvalidViewSchemaId)), nil
			}
			result, err := owner.Create(ctx, tasksdecisions.CreateCommand{
				ActorUserID: command.Actor.ID, IncidentID: command.IncidentID, Request: request,
				RequestHash: tasksdecisions.CreateRequestHash(request),
				RequestID:   command.RequestID, RouteKey: workbookCreateOperation, Now: command.Now,
			})
			if failure, safe := taskDecisionMutationFailure(err, request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(taskDecisionMutationResult(result)), nil
		},
	)
}

func newTaskDecisionPatchProvider(recordType string, surface tasksdecisions.Surface, owner *tasksdecisions.MutationFacade) (workbook.PatchProvider, error) {
	return workbook.NewPatchProvider(
		func(members map[string]json.RawMessage) (tasksdecisions.PatchRequest, bool, *workbook.MutationFailure, error) {
			request, admissionFailure := tasksdecisions.AdmitPatchJSON(members)
			if admissionFailure != nil {
				return tasksdecisions.PatchRequest{}, false, taskDecisionAdmissionFailure(admissionFailure), nil
			}
			return request, true, nil, nil
		},
		func(request tasksdecisions.PatchRequest) string { return request.Surface.ViewSchemaID() },
		func(ctx context.Context, command workbook.PatchCommand, request tasksdecisions.PatchRequest) (workbook.MutationOutcome, error) {
			if command.AuthoritativeRecordType != recordType || request.Surface != surface {
				return workbook.RejectedMutation(workbook.TargetNotFoundFailure()), nil
			}
			result, err := owner.Patch(ctx, tasksdecisions.PatchCommand{
				ActorUserID: command.Actor.ID, RecordID: command.RecordID, Request: request,
				RequestHash: tasksdecisions.PatchRequestHash(request),
				RequestID:   command.RequestID, RouteKey: workbookPatchOperation,
				ConflictRouteKey: workbookConflictResolveOperation, Now: command.Now,
			})
			if failure, safe := taskDecisionMutationFailure(err, request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(taskDecisionMutationResult(result)), nil
		},
	)
}

type taskDecisionConflictValue struct {
	request tasksdecisions.ConflictResolveRequest
	claims  tasksdecisions.ConflictClaims
}

// taskDecisionConflictToken is the admitted token and the claims its
// resolution runs under.
type taskDecisionConflictToken struct {
	admitted tasksdecisions.ConflictTokenAdmission
	claims   tasksdecisions.ConflictClaims
}

func newTaskDecisionConflictProvider(recordType string, surface tasksdecisions.Surface, owner *tasksdecisions.MutationFacade) (workbook.ConflictProvider, error) {
	return workbook.NewConflictProvider(
		func(token string, claims workbook.ConflictClaims) (taskDecisionConflictToken, *workbook.MutationFailure) {
			if claims.RouteKey != workbookConflictResolveOperation || claims.ViewSchemaID != surface.ViewSchemaID() {
				return taskDecisionConflictToken{}, workbook.InvalidPayloadFailure("conflict_token", mutationreason.InvalidValue)
			}
			ownerClaims := tasksdecisions.ConflictClaims{
				RecordID: claims.RecordID, ViewSchemaID: claims.ViewSchemaID,
				FieldKey: claims.FieldKey, CurrentRowVersion: claims.CurrentRowVersion,
			}
			admitted, admissionFailure := tasksdecisions.AdmitConflictToken(token, ownerClaims)
			if admissionFailure != nil {
				return taskDecisionConflictToken{}, taskDecisionAdmissionFailure(admissionFailure)
			}
			return taskDecisionConflictToken{admitted: admitted, claims: ownerClaims}, nil
		},
		func(members map[string]json.RawMessage, token taskDecisionConflictToken) (taskDecisionConflictValue, bool, *workbook.MutationFailure, error) {
			request, admissionFailure := tasksdecisions.AdmitConflictResolveJSON(members, token.admitted)
			if admissionFailure != nil {
				return taskDecisionConflictValue{}, false, taskDecisionAdmissionFailure(admissionFailure), nil
			}
			return taskDecisionConflictValue{request: request, claims: token.claims}, true, nil, nil
		},
		func(ctx context.Context, command workbook.ConflictCommand, admitted taskDecisionConflictValue) (workbook.MutationOutcome, error) {
			if command.AuthoritativeRecordType != recordType || command.RecordID != command.Claims.RecordID ||
				command.Claims.RouteKey != workbookConflictResolveOperation || command.Claims.ViewSchemaID != surface.ViewSchemaID() {
				return workbook.RejectedMutation(workbook.TargetNotFoundFailure()), nil
			}
			requestHash := tasksdecisions.ConflictResolveRequestHash(admitted.claims, admitted.request)
			result, err := owner.ResolveConflict(ctx, tasksdecisions.ConflictCommand{
				Mechanics: conflicttokens.Command{
					ActorUserID: command.Actor.ID, RecordID: command.RecordID,
					Claims: taskDecisionConflictTokenClaims(command.Claims), ClientTxnID: admitted.request.ClientTxnID,
					RequestHash: requestHash, RequestID: command.RequestID, RouteKey: command.Claims.RouteKey,
				},
				ResolutionKind: admitted.request.ResolutionKind, Patch: admitted.request.Patch, Now: command.Now,
			})
			if failure, safe := taskDecisionMutationFailure(err, admitted.request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(taskDecisionMutationResult(result)), nil
		},
	)
}

func taskDecisionAdmissionFailure(failure *tasksdecisions.AdmissionFailure) *workbook.MutationFailure {
	if failure == nil {
		return nil
	}
	fieldKey, hasFieldKey := failure.CollectionFieldKey()
	if requestedCount, maxCount, hasLimit := failure.CountLimit(); hasLimit {
		return workbook.InvalidPayloadLimitFailure(
			failure.Field(), failure.ReasonCode(), requestedCount, maxCount, fieldKey,
		)
	}
	if hasFieldKey {
		return workbook.InvalidPayloadCollectionFailure(
			failure.Field(), failure.ReasonCode(), fieldKey,
		)
	}
	return workbook.InvalidPayloadFailure(failure.Field(), failure.ReasonCode())
}

func taskDecisionMutationFailure(err error, clientTxnID string) (*workbook.MutationFailure, bool) {
	if err == nil {
		return nil, false
	}
	if errors.Is(err, tasksdecisions.ErrClientTxnConflict) || errors.Is(err, authn.ErrClientTxnConflict) ||
		errors.Is(err, conflicttokens.ErrClientTxnConflict) {
		return workbook.ClientTxnConflictFailure(clientTxnID), true
	}
	if incidentadmission.IsDenied(err, incidentadmission.DenialIncidentClosed) {
		return workbook.IncidentClosedFailure(), true
	}
	if failure, classified := recordTargetFailure(err); classified {
		return failure, true
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return workbook.TargetNotFoundFailure(), true
	}
	var validation *tasksdecisions.ValidationError
	if errors.As(err, &validation) {
		return workbook.InvalidPayloadFailure(validation.Field, validation.ReasonCode), true
	}
	var collection *links.CollectionValidationError
	if errors.As(err, &collection) {
		return workbook.InvalidPayloadFailure(collection.Field, mutationreason.InvalidValue), true
	}
	var lifecycle *tasksdecisions.LifecycleValidationError
	if errors.As(err, &lifecycle) {
		return workbook.IllegalTransitionFailure(lifecycle.FromStatus, lifecycle.ToStatus, lifecycle.ReasonCode, lifecycle.ViolatedGuards), true
	}
	var rowConflict *tasksdecisions.RowVersionConflictError
	if errors.As(err, &rowConflict) {
		return workbook.RowVersionConflictFailure(rowConflict.RecordID, rowConflict.BaseRowVersion, rowConflict.CurrentRowVersion), true
	}
	var sameConflict *tasksdecisions.SameFieldConflictError
	if errors.As(err, &sameConflict) {
		conflict := sameConflict.Conflict
		failure, conversionErr := workbook.SameFieldConflictFailure(workbook.SameFieldConflictInput{
			ConflictToken: conflict.ConflictToken, RecordID: conflict.RecordID, FieldKey: conflict.FieldKey,
			ConflictResolutionClass: workbook.SameFieldConflictClass(conflict.ConflictResolutionClass),
			BaseRowVersion:          conflict.BaseRowVersion, CurrentRowVersion: conflict.CurrentRowVersion,
			ClientValue: conflict.ClientValue, ServerValue: conflict.ServerValue,
			BaseValue:       workbook.OptionalConflictValue{Present: conflict.BaseValue.Present, Value: conflict.BaseValue.Value},
			ServerUpdatedBy: conflict.ServerUpdatedBy, ServerUpdatedAt: conflict.ServerUpdatedAt,
			SuggestedMergedValue: workbook.OptionalConflictValue{
				Present: conflict.SuggestedMergedValue.Present, Value: conflict.SuggestedMergedValue.Value,
			},
		})
		return failure, conversionErr == nil
	}
	return nil, false
}

func taskDecisionMutationResult(result tasksdecisions.MutationResult) workbook.MutationResult {
	payload := map[string]any{"view_schema_id": result.ViewSchemaID, "row": result.Row}
	if result.ChangeSetID != uuid.Nil {
		payload["change_set_id"] = result.ChangeSetID.String()
	}
	status := http.StatusOK
	if result.Created && !result.Replayed {
		status = http.StatusCreated
	}
	return workbook.MutationResult{
		Payload: payload, StatusCode: status, Replayed: result.Replayed,
		IncidentID: result.IncidentID, RecordID: result.RecordID, ChangeSetID: result.ChangeSetID,
		ClientTxnID: result.ClientTxnID, RowVersion: result.RowVersion, ViewSchemaID: result.ViewSchemaID,
		ChangedFieldKeys: append([]string(nil), result.ChangedFieldKeys...),
	}
}

func taskDecisionConflictTokenClaims(claims workbook.ConflictClaims) conflicttokens.ConflictTokenClaims {
	return conflicttokens.ConflictTokenClaims{
		Version: claims.Version, RecordID: claims.RecordID.String(), ViewSchemaID: claims.ViewSchemaID,
		RouteKey: claims.RouteKey, FieldKey: claims.FieldKey,
		ConflictResolutionClass: claims.ConflictResolutionClass,
		BaseRowVersion:          claims.BaseRowVersion, CurrentRowVersion: claims.CurrentRowVersion,
		RequestHash: claims.RequestHash, IssuedAt: claims.IssuedAt, ExpiresAt: claims.ExpiresAt,
	}
}
