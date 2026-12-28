package workbookassembly

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mutationadmission"
	incidentadmission "github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/tabularingest"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

const (
	workbookCreateOperation          = "workbook.rows.create"
	workbookPatchOperation           = "workbook.records.patch"
	workbookConflictResolveOperation = "workbook.records.conflicts.resolve"
)

type entityProviderSet struct {
	hostCreate       workbook.CreateProvider
	identityCreate   workbook.CreateProvider
	hostPatch        workbook.PatchProvider
	identityPatch    workbook.PatchProvider
	hostConflict     workbook.ConflictProvider
	identityConflict workbook.ConflictProvider
}

func newEntityProviderSet(owner *hostidentity.Store) (entityProviderSet, error) {
	if owner == nil {
		return entityProviderSet{}, fmt.Errorf("compose Entity Workbook adapters: owner is required")
	}
	hostCreate, err := newEntityCreateProvider(
		entitycontract.HostsViewSchemaID,
		owner.CreateHostRow,
	)
	if err != nil {
		return entityProviderSet{}, err
	}
	identityCreate, err := newEntityCreateProvider(
		entitycontract.IdentitiesViewSchemaID,
		owner.CreateIdentityRow,
	)
	if err != nil {
		return entityProviderSet{}, err
	}
	hostPatch, err := newEntityPatchProvider("host", entitycontract.HostsViewSchemaID, owner)
	if err != nil {
		return entityProviderSet{}, err
	}
	identityPatch, err := newEntityPatchProvider("identity", entitycontract.IdentitiesViewSchemaID, owner)
	if err != nil {
		return entityProviderSet{}, err
	}
	hostConflict, err := newEntityConflictProvider("host", entitycontract.HostsViewSchemaID, owner)
	if err != nil {
		return entityProviderSet{}, err
	}
	identityConflict, err := newEntityConflictProvider("identity", entitycontract.IdentitiesViewSchemaID, owner)
	if err != nil {
		return entityProviderSet{}, err
	}
	return entityProviderSet{
		hostCreate: hostCreate, identityCreate: identityCreate,
		hostPatch: hostPatch, identityPatch: identityPatch,
		hostConflict: hostConflict, identityConflict: identityConflict,
	}, nil
}

type entityCreateFunc func(
	context.Context,
	authn.UserRecord,
	uuid.UUID,
	hostidentity.CreateRequest,
	[]byte,
	string,
	time.Time,
) (hostidentity.MutationResult, error)

func newEntityCreateProvider(viewSchemaID string, create entityCreateFunc) (workbook.CreateProvider, error) {
	if !isEntityViewSchema(viewSchemaID) || create == nil {
		return nil, fmt.Errorf("compose Entity create adapter: complete binding is required")
	}
	return workbook.NewCreateProvider(
		func(members map[string]json.RawMessage) (hostidentity.CreateRequest, bool, *workbook.MutationFailure, error) {
			request, failure := hostidentity.DecodeCreateRequest(viewSchemaID, members)
			if failure != nil {
				return hostidentity.CreateRequest{}, false, entityAdmissionFailure(failure), nil
			}
			return request, true, nil, nil
		},
		func(ctx context.Context, command workbook.CreateCommand, request hostidentity.CreateRequest) (workbook.MutationOutcome, error) {
			if command.ViewSchemaID != viewSchemaID {
				return workbook.RejectedMutation(
					workbook.InvalidPayloadFailure("view_schema_id", mutationreason.InvalidViewSchemaId),
				), nil
			}
			result, err := create(
				ctx,
				command.Actor,
				command.IncidentID,
				request,
				hostidentity.CreateRequestHash(viewSchemaID, request),
				command.RequestID,
				command.Now,
			)
			if failure, safe := entityMutationFailure(err, request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(entityCreateResult(
				result,
				viewSchemaID,
				command.IncidentID,
				request.ClientTxnID,
			)), nil
		},
	)
}

func newEntityPatchProvider(
	recordType string,
	viewSchemaID string,
	owner *hostidentity.Store,
) (workbook.PatchProvider, error) {
	if !validEntityBinding(recordType, viewSchemaID) || owner == nil {
		return nil, fmt.Errorf("compose Entity patch adapter: complete binding is required")
	}
	return workbook.NewPatchProvider(
		func(members map[string]json.RawMessage) (hostidentity.PatchRequest, bool, *workbook.MutationFailure, error) {
			request, failure := hostidentity.DecodePatchRequest(members)
			if failure != nil {
				return hostidentity.PatchRequest{}, false, entityAdmissionFailure(failure), nil
			}
			return request, true, nil, nil
		},
		func(request hostidentity.PatchRequest) string { return request.ViewSchemaID },
		func(ctx context.Context, command workbook.PatchCommand, request hostidentity.PatchRequest) (workbook.MutationOutcome, error) {
			if command.AuthoritativeRecordType != recordType || request.ViewSchemaID != viewSchemaID {
				return workbook.RejectedMutation(workbook.TargetNotFoundFailure()), nil
			}
			result, err := owner.PatchEntityRow(
				ctx,
				command.Actor,
				command.RecordID,
				request,
				hostidentity.PatchRequestHash(request),
				command.RequestID,
				command.Now,
				workbookPatchOperation,
			)
			if failure, safe := entityMutationFailure(err, request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(entityPatchResult(result, viewSchemaID)), nil
		},
	)
}

type entityConflictValue struct {
	request hostidentity.WorkbookConflictResolveRequest
	claims  hostidentity.WorkbookConflictClaims
}

// entityConflictToken is the admitted token and the claims its resolution
// runs under.
type entityConflictToken struct {
	admitted hostidentity.WorkbookConflictTokenAdmission
	claims   hostidentity.WorkbookConflictClaims
}

func newEntityConflictProvider(
	recordType string,
	viewSchemaID string,
	owner *hostidentity.Store,
) (workbook.ConflictProvider, error) {
	if !validEntityBinding(recordType, viewSchemaID) || owner == nil {
		return nil, fmt.Errorf("compose Entity conflict adapter: complete binding is required")
	}
	return workbook.NewConflictProvider(
		func(token string, claims workbook.ConflictClaims) (entityConflictToken, *workbook.MutationFailure) {
			if claims.RouteKey != workbookConflictResolveOperation ||
				claims.ViewSchemaID != viewSchemaID {
				return entityConflictToken{}, workbook.InvalidPayloadFailure("conflict_token", mutationreason.InvalidValue)
			}
			ownerClaims := hostidentity.WorkbookConflictClaims{
				RecordID: claims.RecordID, ViewSchemaID: claims.ViewSchemaID,
				FieldKey: claims.FieldKey, CurrentRowVersion: claims.CurrentRowVersion,
			}
			admitted, failure := hostidentity.AdmitWorkbookConflictToken(token, ownerClaims)
			if failure != nil {
				return entityConflictToken{}, entityAdmissionFailure(failure)
			}
			return entityConflictToken{admitted: admitted, claims: ownerClaims}, nil
		},
		func(members map[string]json.RawMessage, token entityConflictToken) (entityConflictValue, bool, *workbook.MutationFailure, error) {
			request, failure := hostidentity.DecodeWorkbookConflictResolveRequest(members, token.admitted)
			if failure != nil {
				return entityConflictValue{}, false, entityAdmissionFailure(failure), nil
			}
			return entityConflictValue{request: request, claims: token.claims}, true, nil, nil
		},
		func(ctx context.Context, command workbook.ConflictCommand, admitted entityConflictValue) (workbook.MutationOutcome, error) {
			if command.AuthoritativeRecordType != recordType ||
				command.RecordID != command.Claims.RecordID ||
				command.Claims.RouteKey != workbookConflictResolveOperation ||
				command.Claims.ViewSchemaID != viewSchemaID {
				return workbook.RejectedMutation(workbook.TargetNotFoundFailure()), nil
			}
			requestHash := hostidentity.WorkbookConflictResolveRequestHash(admitted.claims, admitted.request)
			result, err := owner.ResolveWorkbookConflict(ctx, hostidentity.ConflictCommand{
				Mechanics: conflicttokens.Command{
					ActorUserID: command.Actor.ID,
					RecordID:    command.RecordID,
					Claims:      entityConflictClaims(command.Claims),
					ClientTxnID: admitted.request.ClientTxnID,
					RequestHash: requestHash,
					RequestID:   command.RequestID,
					RouteKey:    command.Claims.RouteKey,
				},
				Actor:          command.Actor,
				ResolutionKind: admitted.request.ResolutionKind,
				Patch:          admitted.request.Patch,
				Now:            command.Now,
			})
			if failure, safe := entityMutationFailure(err, admitted.request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulRowMutation(entityPatchResult(result, viewSchemaID)), nil
		},
	)
}

type entityClipboardValue struct {
	request hostidentity.ClipboardPasteRequest
}

type entityClipboardPasteFunc func(
	context.Context,
	authn.UserRecord,
	uuid.UUID,
	hostidentity.ClipboardPasteRequest,
	string,
	time.Time,
) (hostidentity.ClipboardPasteResult, error)

func newEntityClipboardProvider(viewSchemaID string, paste entityClipboardPasteFunc) (workbook.ClipboardProvider, error) {
	if !isEntityViewSchema(viewSchemaID) || paste == nil {
		return nil, fmt.Errorf("compose Entity clipboard adapter: complete binding is required")
	}
	return workbook.NewClipboardProvider(
		func(members map[string]json.RawMessage) (entityClipboardValue, bool, *workbook.MutationFailure, error) {
			request, failure := hostidentity.DecodeClipboardPasteRequest(members, viewSchemaID)
			if failure != nil {
				return entityClipboardValue{}, false, entityAdmissionFailure(failure), nil
			}
			return entityClipboardValue{request: request}, true, nil, nil
		},
		func(ctx context.Context, command workbook.ClipboardCommand, admitted entityClipboardValue) (workbook.MutationOutcome, error) {
			if command.ViewSchemaID != viewSchemaID || admitted.request.ViewSchemaID != viewSchemaID {
				return workbook.RejectedMutation(
					workbook.InvalidPayloadFailure("view_schema_id", mutationreason.InvalidViewSchemaId),
				), nil
			}
			result, err := paste(
				ctx,
				command.Actor,
				command.IncidentID,
				admitted.request,
				command.RequestID,
				command.Now,
			)
			if failure, refused := batchChangeSetLimitFailure(err); refused {
				return workbook.RejectedMutation(failure), nil
			}
			if failure, safe := entityMutationFailure(err, admitted.request.ClientTxnID); safe {
				return workbook.RejectedMutation(failure), nil
			}
			if err != nil {
				return workbook.MutationOutcome{}, err
			}
			return workbook.SuccessfulBatchMutation(entityBatchResult(result)), nil
		},
	)
}

func entityMutationFailure(err error, clientTxnID string) (*workbook.MutationFailure, bool) {
	if errors.Is(err, tabularingest.ErrInvalidClipboard) {
		return workbook.InvalidPayloadFailure("clipboard_text", mutationreason.InvalidValue), true
	}
	if err == nil {
		return nil, false
	}
	if errors.Is(err, authn.ErrClientTxnConflict) || errors.Is(err, conflicttokens.ErrClientTxnConflict) {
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
	if errors.Is(err, hostidentity.ErrInvalidCreateRequest) {
		return workbook.InvalidPayloadFailure("payload", mutationreason.MinimumCreateSignalMissing), true
	}
	if errors.Is(err, hostidentity.ErrNoEffectivePatchChange) {
		return workbook.NoEffectiveChangeFailure("changes"), true
	}
	if errors.Is(err, hostidentity.ErrInvalidAliasReference) {
		return workbook.InvalidPayloadFailure("action_payload", mutationreason.InvalidValue), true
	}
	var admissionFailure *mutationadmission.Failure
	if errors.As(err, &admissionFailure) {
		return entityAdmissionFailure(admissionFailure), true
	}
	var sameConflict *hostidentity.SameFieldConflictError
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
	var rowConflict *hostidentity.RowVersionConflictError
	if errors.As(err, &rowConflict) {
		return workbook.RowVersionConflictFailure(
			rowConflict.RecordID,
			rowConflict.BaseRowVersion,
			rowConflict.CurrentRowVersion,
		), true
	}
	var matchConflict *hostidentity.ExactMatchConflictError
	if errors.As(err, &matchConflict) {
		return workbook.EntityMatchConflictFailure(
			matchConflict.EntityType,
			matchConflict.IdentifierClass,
			matchConflict.CandidateRecords,
		), true
	}
	return nil, false
}

func entityAdmissionFailure(failure *mutationadmission.Failure) *workbook.MutationFailure {
	if failure == nil {
		return nil
	}
	field, _ := failure.Field()
	collectionField, hasCollectionField := failure.CollectionField()
	requestedCount, hasRequestedCount := failure.RequestedCount()
	maximumCount, hasMaximumCount := failure.MaximumCount()
	reason := failure.ReasonCode()
	if hasRequestedCount || hasMaximumCount {
		return workbook.InvalidPayloadLimitFailure(
			field,
			reason,
			requestedCount,
			maximumCount,
			collectionField,
		)
	}
	if hasCollectionField {
		return workbook.InvalidPayloadCollectionFailure(field, reason, collectionField)
	}
	return workbook.InvalidPayloadFailure(field, reason)
}

func entityCreateResult(
	result hostidentity.MutationResult,
	viewSchemaID string,
	incidentID uuid.UUID,
	clientTxnID string,
) workbook.MutationResult {
	return workbook.MutationResult{
		Payload: result.Payload, StatusCode: result.StatusCode, Replayed: result.Replayed,
		IncidentID: incidentID, RecordID: result.RecordID, ChangeSetID: result.ChangeSetID,
		ClientTxnID: clientTxnID, RowVersion: result.RowVersion, ViewSchemaID: viewSchemaID,
	}
}

func entityPatchResult(result hostidentity.PatchMutationResult, viewSchemaID string) workbook.MutationResult {
	return workbook.MutationResult{
		Payload: result.Payload, StatusCode: result.StatusCode, Replayed: result.Replayed,
		IncidentID: result.IncidentID, RecordID: result.RecordID, ChangeSetID: result.ChangeSetID,
		ClientTxnID: result.ClientTxnID, RowVersion: result.RowVersion, ViewSchemaID: viewSchemaID,
		ChangedFieldKeys: append([]string(nil), result.ChangedFieldKeys...),
	}
}

func entityBatchResult(result hostidentity.ClipboardPasteResult) workbook.MutationResult {
	return workbook.MutationResult{
		Payload: result.Payload, StatusCode: result.StatusCode, Replayed: result.Replayed,
		IncidentID: result.IncidentID, ChangeSetID: result.ChangeSetID, ClientTxnID: result.ClientTxnID,
	}
}

func entityConflictClaims(claims workbook.ConflictClaims) conflicttokens.ConflictTokenClaims {
	return conflicttokens.ConflictTokenClaims{
		Version: claims.Version, RecordID: claims.RecordID.String(),
		ViewSchemaID: claims.ViewSchemaID, RouteKey: claims.RouteKey,
		FieldKey: claims.FieldKey, ConflictResolutionClass: claims.ConflictResolutionClass,
		BaseRowVersion: claims.BaseRowVersion, CurrentRowVersion: claims.CurrentRowVersion,
		RequestHash: claims.RequestHash, IssuedAt: claims.IssuedAt, ExpiresAt: claims.ExpiresAt,
	}
}

func validEntityBinding(recordType string, viewSchemaID string) bool {
	return (recordType == "host" && viewSchemaID == entitycontract.HostsViewSchemaID) ||
		(recordType == "identity" && viewSchemaID == entitycontract.IdentitiesViewSchemaID)
}

func isEntityViewSchema(viewSchemaID string) bool {
	return viewSchemaID == entitycontract.HostsViewSchemaID ||
		viewSchemaID == entitycontract.IdentitiesViewSchemaID
}
