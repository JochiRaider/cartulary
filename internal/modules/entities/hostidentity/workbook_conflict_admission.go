package hostidentity

import (
	"crypto/sha256"
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mutationadmission"
)

type WorkbookConflictClaims struct {
	RecordID          uuid.UUID
	ViewSchemaID      string
	FieldKey          string
	CurrentRowVersion int64
}

type WorkbookConflictResolveRequest struct {
	ConflictToken  string
	ResolutionKind string
	ClientTxnID    string
	Patch          *PatchRequest
	CanonicalValue any
}

// WorkbookConflictTokenAdmission is a conflict token whose claims this owner admitted before the
// request body was read, as REQ-03-075 orders.
type WorkbookConflictTokenAdmission struct {
	token  string
	claims WorkbookConflictClaims
}

// AdmitWorkbookConflictToken admits a conflict token's claims. The resolution body is decoded
// only under the admission it returns.
func AdmitWorkbookConflictToken(token string, claims WorkbookConflictClaims) (WorkbookConflictTokenAdmission, *mutationadmission.Failure) {
	if claims.RecordID == uuid.Nil || !isEntityPatchSurface(claims.ViewSchemaID) ||
		claims.CurrentRowVersion < 1 {
		return WorkbookConflictTokenAdmission{}, invalidMutationPayload("conflict_token", mutationreason.InvalidValue)
	}
	return WorkbookConflictTokenAdmission{token: token, claims: claims}, nil
}

func DecodeWorkbookConflictResolveRequest(raw map[string]json.RawMessage, admitted WorkbookConflictTokenAdmission) (WorkbookConflictResolveRequest, *mutationadmission.Failure) {
	token, claims := admitted.token, admitted.claims
	allowed := map[string]struct{}{
		"conflict_token": {}, "resolution_kind": {}, "client_txn_id": {}, "resolved_value": {},
	}
	for field := range raw {
		if _, ok := allowed[field]; !ok {
			return WorkbookConflictResolveRequest{}, invalidMutationPayload(field, mutationreason.UnknownField)
		}
	}

	request := WorkbookConflictResolveRequest{ConflictToken: token}
	if value, ok := raw["conflict_token"]; !ok {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("conflict_token", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ConflictToken) != nil || request.ConflictToken != token {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("conflict_token", mutationreason.InvalidValue)
	}
	if value, ok := raw["resolution_kind"]; !ok {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("resolution_kind", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ResolutionKind) != nil {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("resolution_kind", mutationreason.InvalidValue)
	}
	switch request.ResolutionKind {
	case "keep_saved", "use_unsaved", "merged_value":
	default:
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("resolution_kind", mutationreason.InvalidValue)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	resolvedValue, hasResolvedValue := raw["resolved_value"]
	if request.ResolutionKind == "keep_saved" {
		if hasResolvedValue {
			return WorkbookConflictResolveRequest{}, invalidMutationPayload("resolved_value", mutationreason.ForbiddenField)
		}
		return request, nil
	}
	if !hasResolvedValue {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("resolved_value", mutationreason.MissingRequiredField)
	}

	descriptor, ok := entityFields.lookup(claims.ViewSchemaID, claims.FieldKey)
	if !ok || !descriptor.owner.Writable || descriptor.patch == entityFieldPatchNone {
		return WorkbookConflictResolveRequest{}, invalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
	}
	change := PatchChange{FieldKey: claims.FieldKey}
	if descriptor.patch == entityFieldPatchCollection {
		var actions []CollectionAction
		var ok bool
		if isPartyAssignmentField(claims.FieldKey) {
			actions, ok = decodePartyAssignmentActions(resolvedValue)
		} else {
			actions, ok = decodeAliasPatchActionPayload(claims.ViewSchemaID, claims.FieldKey, resolvedValue)
		}
		if !ok {
			return WorkbookConflictResolveRequest{}, invalidMutationPayload(claims.FieldKey, mutationreason.InvalidValue)
		}
		change.CollectionActions = actions
		request.CanonicalValue = canonicalCollectionActions(actions)
	} else {
		value, apiErr := decodeEntityScalarValue(claims.FieldKey, descriptor.owner, resolvedValue)
		if apiErr != nil {
			return WorkbookConflictResolveRequest{}, apiErr
		}
		change.Value = value
		request.CanonicalValue = canonicalPatchValue(value)
	}
	request.Patch = &PatchRequest{
		ViewSchemaID: claims.ViewSchemaID, BaseRowVersion: claims.CurrentRowVersion,
		ClientTxnID: request.ClientTxnID, Changes: []PatchChange{change},
	}
	return request, nil
}

func WorkbookConflictResolveRequestHash(
	claims WorkbookConflictClaims,
	request WorkbookConflictResolveRequest,
) []byte {
	data, _ := json.Marshal(map[string]any{
		"conflict_token": request.ConflictToken, "resolution_kind": request.ResolutionKind,
		"record_id": claims.RecordID, "view_schema_id": claims.ViewSchemaID,
		"field_key": claims.FieldKey, "current_row_version": claims.CurrentRowVersion,
		"resolved_value": request.CanonicalValue,
	})
	sum := sha256.Sum256(data)
	return append([]byte(nil), sum[:]...)
}
