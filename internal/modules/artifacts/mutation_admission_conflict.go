package artifacts

import (
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// ConflictTokenAdmission is a conflict token whose context this owner admitted before the
// request body was read, as REQ-03-075 orders.
type ConflictTokenAdmission struct {
	token   string
	context ConflictAdmissionContext
}

// AdmitConflictToken admits a conflict token's context. The resolution body is decoded
// only under the admission it returns.
func AdmitConflictToken(token string, context ConflictAdmissionContext) (ConflictTokenAdmission, *AdmissionError) {
	if !validConflictAdmissionContext(context) {
		return ConflictTokenAdmission{}, newAdmissionError("conflict_token", mutationreason.InvalidValue)
	}
	return ConflictTokenAdmission{token: token, context: context}, nil
}

func AdmitConflictResolution(raw map[string]json.RawMessage, admitted ConflictTokenAdmission) (ConflictResolveAdmission, *AdmissionError) {
	token, context := admitted.token, admitted.context
	allowed := map[string]struct{}{
		"conflict_token": {}, "resolution_kind": {}, "client_txn_id": {}, "resolved_value": {},
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return ConflictResolveAdmission{}, newAdmissionError(key, mutationreason.UnknownField)
		}
	}
	request := conflictResolveRequest{ConflictToken: token}
	if value, present := raw["conflict_token"]; !present {
		return ConflictResolveAdmission{}, newAdmissionError("conflict_token", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ConflictToken) != nil || request.ConflictToken != token {
		return ConflictResolveAdmission{}, newAdmissionError("conflict_token", mutationreason.InvalidValue)
	}
	if value, present := raw["resolution_kind"]; !present {
		return ConflictResolveAdmission{}, newAdmissionError("resolution_kind", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ResolutionKind) != nil {
		return ConflictResolveAdmission{}, newAdmissionError("resolution_kind", mutationreason.InvalidValue)
	}
	switch request.ResolutionKind {
	case "keep_saved", "use_unsaved", "merged_value":
	default:
		return ConflictResolveAdmission{}, newAdmissionError("resolution_kind", mutationreason.InvalidValue)
	}
	if value, present := raw["client_txn_id"]; !present {
		return ConflictResolveAdmission{}, newAdmissionError("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return ConflictResolveAdmission{}, newAdmissionError("client_txn_id", mutationreason.MissingRequiredField)
	}
	resolvedValue, present := raw["resolved_value"]
	if request.ResolutionKind == "keep_saved" {
		if present {
			return ConflictResolveAdmission{}, newAdmissionError("resolved_value", mutationreason.ForbiddenField)
		}
	} else {
		if !present {
			return ConflictResolveAdmission{}, newAdmissionError("resolved_value", mutationreason.MissingRequiredField)
		}
		field, ok := viewschema.LookupField(context.ViewSchemaID, context.FieldKey)
		if !ok || !field.Writable {
			return ConflictResolveAdmission{}, newAdmissionError("field_key", mutationreason.UnsupportedFieldKey)
		}
		change := patchChange{FieldKey: context.FieldKey}
		if field.ConflictResolutionClass == "collection_review" {
			payload, admissionErr := decodeArtifactCollectionActionPayload(context.FieldKey, resolvedValue)
			if admissionErr != nil {
				return ConflictResolveAdmission{}, admissionErr
			}
			change.Collection = &payload
			change.CanonicalValue = canonicalArtifactCollectionPayload(payload)
		} else {
			value, canonical, admissionErr := decodeArtifactValue(context.FieldKey, field, resolvedValue, true)
			if admissionErr != nil {
				return ConflictResolveAdmission{}, admissionErr
			}
			change.Value = &value
			change.CanonicalValue = canonical
		}
		request.Patch = &patchRequest{
			ViewSchemaID: context.ViewSchemaID, BaseRowVersion: context.CurrentRowVersion,
			ClientTxnID: request.ClientTxnID, Changes: []patchChange{change},
		}
		request.CanonicalValue = change.CanonicalValue
	}
	hash := conflictResolutionAdmissionHash(context, request)
	return ConflictResolveAdmission{
		request: cloneConflictResolveRequest(request), context: context, hash: hash, admitted: true,
	}, nil
}

func validConflictAdmissionContext(context ConflictAdmissionContext) bool {
	if context.Version < 1 || context.RecordID == uuid.Nil || !isArtifactBackedView(context.ViewSchemaID) ||
		context.RouteKey != string(OperationConflictResolve) || context.FieldKey == "" || context.ConflictResolutionClass == "" ||
		context.BaseRowVersion < 1 || context.CurrentRowVersion < context.BaseRowVersion ||
		context.OriginalRequestHash == "" || context.IssuedAt.IsZero() ||
		context.ExpiresAt.IsZero() || !context.ExpiresAt.After(context.IssuedAt) {
		return false
	}
	field, ok := viewschema.LookupField(context.ViewSchemaID, context.FieldKey)
	return ok && field.Writable && field.ConflictResolutionClass == context.ConflictResolutionClass
}
