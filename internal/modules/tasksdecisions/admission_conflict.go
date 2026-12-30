package tasksdecisions

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// ConflictTokenAdmission is a conflict token whose claims this owner admitted before the
// request body was read, as REQ-03-075 orders.
type ConflictTokenAdmission struct {
	token   string
	claims  ConflictClaims
	surface Surface
}

// AdmitConflictToken admits a conflict token's claims. The resolution body is decoded
// only under the admission it returns.
func AdmitConflictToken(token string, claims ConflictClaims) (ConflictTokenAdmission, *AdmissionFailure) {
	surface, ok := surfaceForView(claims.ViewSchemaID)
	if claims.RecordID == uuid.Nil || !ok || claims.CurrentRowVersion < 1 {
		return ConflictTokenAdmission{}, invalidAdmission("conflict_token", mutationreason.InvalidValue)
	}
	return ConflictTokenAdmission{token: token, claims: claims, surface: surface}, nil
}

func AdmitConflictResolveJSON(raw map[string]json.RawMessage, admitted ConflictTokenAdmission) (ConflictResolveRequest, *AdmissionFailure) {
	token, claims := admitted.token, admitted.claims
	allowed := map[string]struct{}{
		"conflict_token": {}, "resolution_kind": {}, "client_txn_id": {}, "resolved_value": {},
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return ConflictResolveRequest{}, invalidAdmission(key, mutationreason.UnknownField)
		}
	}
	request := ConflictResolveRequest{ConflictToken: token}
	if value, present := raw["conflict_token"]; !present {
		return ConflictResolveRequest{}, invalidAdmission("conflict_token", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ConflictToken) != nil || request.ConflictToken != token {
		return ConflictResolveRequest{}, invalidAdmission("conflict_token", mutationreason.InvalidValue)
	}
	if value, present := raw["resolution_kind"]; !present {
		return ConflictResolveRequest{}, invalidAdmission("resolution_kind", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ResolutionKind) != nil {
		return ConflictResolveRequest{}, invalidAdmission("resolution_kind", mutationreason.InvalidValue)
	}
	switch request.ResolutionKind {
	case "keep_saved", "use_unsaved", "merged_value":
	default:
		return ConflictResolveRequest{}, invalidAdmission("resolution_kind", mutationreason.InvalidValue)
	}
	if value, present := raw["client_txn_id"]; !present {
		return ConflictResolveRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return ConflictResolveRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	}
	resolved, present := raw["resolved_value"]
	if request.ResolutionKind == "keep_saved" {
		if present {
			return ConflictResolveRequest{}, invalidAdmission("resolved_value", mutationreason.ForbiddenField)
		}
		return request, nil
	}
	if !present {
		return ConflictResolveRequest{}, invalidAdmission("resolved_value", mutationreason.MissingRequiredField)
	}
	field, ok := viewschema.LookupField(claims.ViewSchemaID, claims.FieldKey)
	if !ok || !field.Writable {
		return ConflictResolveRequest{}, invalidAdmission("field_key", mutationreason.UnsupportedFieldKey)
	}
	change := PatchChange{FieldKey: claims.FieldKey}
	if field.ConflictResolutionClass == "collection_review" {
		payload, apiErr := decodeMutationCollectionPayload(claims.FieldKey, resolved)
		if apiErr != nil {
			return ConflictResolveRequest{}, apiErr
		}
		change.Collection = &payload
		change.CanonicalValue = canonicalMutationCollection(payload)
	} else {
		value, canonical, apiErr := decodeMutationValue(claims.FieldKey, field, resolved, true)
		if apiErr != nil {
			return ConflictResolveRequest{}, apiErr
		}
		change.Value, change.CanonicalValue = &value, canonical
	}
	request.Patch = &PatchRequest{
		Surface: admitted.surface, BaseRowVersion: claims.CurrentRowVersion,
		ClientTxnID: request.ClientTxnID, Changes: []PatchChange{change},
	}
	request.CanonicalValue = change.CanonicalValue
	return request, nil
}
