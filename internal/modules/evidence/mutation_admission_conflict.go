package evidence

import (
	"crypto/sha256"
	"encoding/json"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

type conflictResolveRequest struct {
	ConflictToken  string
	ResolutionKind string
	ClientTxnID    string
	Patch          *patchRequest
	CanonicalValue any
}

// ConflictTokenAdmission is a conflict token whose context this owner admitted before the
// request body was read, as REQ-03-075 orders.
type ConflictTokenAdmission struct {
	token   string
	context ConflictAdmissionContext
}

// AdmitConflictToken admits a conflict token's context. The resolution body is decoded
// only under the admission it returns.
func AdmitConflictToken(token string, context ConflictAdmissionContext) (ConflictTokenAdmission, *AdmissionFailure) {
	if !validConflictAdmissionContext(context) {
		return ConflictTokenAdmission{}, newAdmissionFailure("conflict_token", mutationreason.InvalidValue)
	}
	return ConflictTokenAdmission{token: token, context: context}, nil
}

// AdmitConflictResolveJSON admits a conflict resolution together with the
// complete validated conflict-token context.
func AdmitConflictResolveJSON(raw map[string]json.RawMessage, admitted ConflictTokenAdmission) (ConflictResolveAdmission, *AdmissionFailure) {
	token, context := admitted.token, admitted.context
	allowed := map[string]struct{}{
		"conflict_token": {}, "resolution_kind": {}, "client_txn_id": {}, "resolved_value": {},
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return ConflictResolveAdmission{}, newAdmissionFailure(key, mutationreason.UnknownField)
		}
	}
	request := conflictResolveRequest{ConflictToken: token}
	if value, present := raw["conflict_token"]; !present {
		return ConflictResolveAdmission{}, newAdmissionFailure("conflict_token", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ConflictToken) != nil || request.ConflictToken != token {
		return ConflictResolveAdmission{}, newAdmissionFailure("conflict_token", mutationreason.InvalidValue)
	}
	if value, present := raw["resolution_kind"]; !present {
		return ConflictResolveAdmission{}, newAdmissionFailure("resolution_kind", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ResolutionKind) != nil {
		return ConflictResolveAdmission{}, newAdmissionFailure("resolution_kind", mutationreason.InvalidValue)
	}
	switch request.ResolutionKind {
	case "keep_saved", "use_unsaved", "merged_value":
	default:
		return ConflictResolveAdmission{}, newAdmissionFailure("resolution_kind", mutationreason.InvalidValue)
	}
	if value, present := raw["client_txn_id"]; !present {
		return ConflictResolveAdmission{}, newAdmissionFailure("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return ConflictResolveAdmission{}, newAdmissionFailure("client_txn_id", mutationreason.MissingRequiredField)
	}
	resolvedValue, present := raw["resolved_value"]
	if request.ResolutionKind == "keep_saved" {
		if present {
			return ConflictResolveAdmission{}, newAdmissionFailure("resolved_value", mutationreason.ForbiddenField)
		}
	} else {
		if !present {
			return ConflictResolveAdmission{}, newAdmissionFailure("resolved_value", mutationreason.MissingRequiredField)
		}
		field, ok := viewschema.LookupField(context.ViewSchemaID, context.FieldKey)
		if !ok || !field.Writable {
			return ConflictResolveAdmission{}, newAdmissionFailure("field_key", mutationreason.UnsupportedFieldKey)
		}
		value, canonical, valueFailure := decodeEvidenceValue(context.FieldKey, field, resolvedValue, true)
		if valueFailure != nil {
			return ConflictResolveAdmission{}, valueFailure
		}
		request.Patch = &patchRequest{
			ViewSchemaID: context.ViewSchemaID, BaseRowVersion: context.CurrentRowVersion,
			ClientTxnID: request.ClientTxnID,
			Changes:     []patchChange{{FieldKey: context.FieldKey, Value: &value, CanonicalValue: canonical}},
		}
		request.CanonicalValue = canonical
	}
	hash := conflictResolveAdmissionHash(context, request)
	return ConflictResolveAdmission{
		request: cloneConflictResolveRequest(request), context: context, hash: hash, admitted: true,
	}, nil
}

func validConflictAdmissionContext(context ConflictAdmissionContext) bool {
	if context.Version < 1 || context.RecordID == uuid.Nil || context.ViewSchemaID != ViewSchemaID ||
		context.RouteKey != string(OperationConflictResolve) || context.FieldKey == "" ||
		context.ConflictResolutionClass == "" || context.BaseRowVersion < 1 ||
		context.CurrentRowVersion < context.BaseRowVersion || context.OriginalRequestHash == "" ||
		context.IssuedAt.IsZero() || context.ExpiresAt.IsZero() || !context.ExpiresAt.After(context.IssuedAt) {
		return false
	}
	field, ok := viewschema.LookupField(context.ViewSchemaID, context.FieldKey)
	return ok && field.Writable && field.ConflictResolutionClass == context.ConflictResolutionClass
}

func conflictResolveAdmissionHash(context ConflictAdmissionContext, request conflictResolveRequest) [sha256.Size]byte {
	return sha256.Sum256(canonicalHashBytes(map[string]any{
		"conflict_token": request.ConflictToken, "resolution_kind": request.ResolutionKind,
		"record_id": context.RecordID, "view_schema_id": context.ViewSchemaID,
		"field_key": context.FieldKey, "current_row_version": context.CurrentRowVersion,
		"resolved_value": request.CanonicalValue,
	}))
}
