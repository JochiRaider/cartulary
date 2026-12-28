package parties

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// AdmitCreateJSON admits the closed Party create surface, calculates all four
// normalized representations once, and binds the named owner request hash.
func AdmitCreateJSON(raw map[string]json.RawMessage) (CreateAdmission, *AdmissionError) {
	if key, unknown := firstUnknownMember(raw, append([]string{"client_txn_id"}, policy.FieldKeys()...)...); unknown {
		return CreateAdmission{}, invalidMutationPayload(key, mutationreason.UnknownField)
	}
	clientTxnID, apiErr := decodeClientTxnID(raw)
	if apiErr != nil {
		return CreateAdmission{}, apiErr
	}
	admission := CreateAdmission{clientTxnID: clientTxnID}
	inputs := make(map[string]*string, len(raw)-1)
	for _, fieldKey := range policy.FieldKeys() {
		rawValue, present := raw[fieldKey]
		if !present {
			continue
		}
		var text *string
		if json.Unmarshal(rawValue, &text) != nil {
			return CreateAdmission{}, invalidMutationPayload(fieldKey, mutationreason.InvalidValue)
		}
		inputs[fieldKey] = text
	}
	values, valueErr := admitCreateValues(inputs)
	if valueErr != nil {
		return CreateAdmission{}, invalidMutationPayload(valueErr.field, valueErr.reasonCode)
	}
	admission.values = values
	hash, hashErr := createMutationRequestHash(admission.values)
	if hashErr != nil {
		return CreateAdmission{}, invalidMutationPayload("payload", mutationreason.InvalidValue)
	}
	admission.requestHash = hash
	admission.admitted = true
	return admission, nil
}

// AdmitPatchJSON admits the closed Party patch surface and binds the named
// owner request hash. A clear remains present as a change with value null.
func AdmitPatchJSON(raw map[string]json.RawMessage) (PatchAdmission, *AdmissionError) {
	if key, unknown := firstUnknownMember(raw, "view_schema_id", "base_row_version", "client_txn_id", "changes"); unknown {
		return PatchAdmission{}, invalidMutationPayload(key, mutationreason.UnknownField)
	}
	var viewSchemaID string
	if value, present := raw["view_schema_id"]; !present {
		return PatchAdmission{}, invalidMutationPayload("view_schema_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &viewSchemaID) != nil || viewSchemaID != ViewSchemaID {
		return PatchAdmission{}, invalidMutationPayload("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	admission := PatchAdmission{operationID: workbookPatchOperation}
	if value, present := raw["base_row_version"]; !present {
		return PatchAdmission{}, invalidMutationPayload("base_row_version", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &admission.baseRowVersion) != nil || admission.baseRowVersion < 1 {
		return PatchAdmission{}, invalidMutationPayload("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	clientTxnID, apiErr := decodeClientTxnID(raw)
	if apiErr != nil {
		return PatchAdmission{}, apiErr
	}
	admission.clientTxnID = clientTxnID
	rawChanges, apiErr := decodeRawChanges(raw["changes"])
	if apiErr != nil {
		return PatchAdmission{}, apiErr
	}
	seen := make(map[string]struct{}, len(rawChanges))
	for _, rawChange := range rawChanges {
		change, apiErr := decodePartyPatchChange(rawChange)
		if apiErr != nil {
			return PatchAdmission{}, apiErr
		}
		if _, duplicate := seen[change.fieldKey]; duplicate {
			return PatchAdmission{}, invalidMutationPayload("changes", mutationreason.DuplicateFieldKey)
		}
		seen[change.fieldKey] = struct{}{}
		admission.changes = append(admission.changes, change)
	}
	slices.SortFunc(admission.changes, func(left, right patchChange) int {
		return strings.Compare(left.fieldKey, right.fieldKey)
	})
	hash, hashErr := patchMutationRequestHash(admission.baseRowVersion, admission.changes)
	if hashErr != nil {
		return PatchAdmission{}, invalidMutationPayload("payload", mutationreason.InvalidValue)
	}
	admission.requestHash = hash
	admission.admitted = true
	return admission, nil
}

// ConflictTokenAdmission is a conflict token whose claims this owner admitted before the
// request body was read, as REQ-03-075 orders.
type ConflictTokenAdmission struct {
	token  string
	claims ConflictClaims
}

// AdmitConflictToken admits a conflict token's claims. The resolution body is decoded
// only under the admission it returns.
func AdmitConflictToken(token string, claims ConflictClaims) (ConflictTokenAdmission, *AdmissionError) {
	if claims.RecordID == uuid.Nil || claims.ViewSchemaID != ViewSchemaID || claims.FieldKey == "" || claims.CurrentRowVersion < 1 {
		return ConflictTokenAdmission{}, invalidMutationPayload("conflict_token", mutationreason.InvalidValue)
	}
	return ConflictTokenAdmission{token: token, claims: claims}, nil
}

// AdmitConflictResolveJSON admits the closed conflict-resolution surface for a
// verified token and its claims, and binds the named owner request hash.
// keep_saved forbids resolved_value. use_unsaved and merged_value require it
// and become a patch of the claimed field at the claimed row version.
func AdmitConflictResolveJSON(raw map[string]json.RawMessage, admitted ConflictTokenAdmission) (ConflictResolveAdmission, *AdmissionError) {
	token, claims := admitted.token, admitted.claims
	if key, unknown := firstUnknownMember(raw, "conflict_token", "resolution_kind", "client_txn_id", "resolved_value"); unknown {
		return ConflictResolveAdmission{}, invalidMutationPayload(key, mutationreason.UnknownField)
	}
	admission := ConflictResolveAdmission{conflictToken: token, claims: claims}
	if value, present := raw["conflict_token"]; !present {
		return ConflictResolveAdmission{}, invalidMutationPayload("conflict_token", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &admission.conflictToken) != nil || admission.conflictToken != token {
		return ConflictResolveAdmission{}, invalidMutationPayload("conflict_token", mutationreason.InvalidValue)
	}
	if value, present := raw["resolution_kind"]; !present {
		return ConflictResolveAdmission{}, invalidMutationPayload("resolution_kind", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &admission.resolutionKind) != nil {
		return ConflictResolveAdmission{}, invalidMutationPayload("resolution_kind", mutationreason.InvalidValue)
	}
	switch admission.resolutionKind {
	case "keep_saved", "use_unsaved", "merged_value":
	default:
		return ConflictResolveAdmission{}, invalidMutationPayload("resolution_kind", mutationreason.InvalidValue)
	}
	clientTxnID, apiErr := decodeClientTxnID(raw)
	if apiErr != nil {
		return ConflictResolveAdmission{}, apiErr
	}
	admission.clientTxnID = clientTxnID
	resolvedValue, present := raw["resolved_value"]
	if admission.resolutionKind == "keep_saved" {
		if present {
			return ConflictResolveAdmission{}, invalidMutationPayload("resolved_value", mutationreason.ForbiddenField)
		}
	} else {
		if !present {
			return ConflictResolveAdmission{}, invalidMutationPayload("resolved_value", mutationreason.MissingRequiredField)
		}
		if _, ok := policy.LookupField(claims.FieldKey); !ok {
			return ConflictResolveAdmission{}, invalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
		}
		value, apiErr := admitPartyJSONValue(claims.FieldKey, resolvedValue)
		if apiErr != nil {
			return ConflictResolveAdmission{}, apiErr
		}
		admission.resolvedValue = value.CanonicalHashValue()
		admission.patch = &PatchAdmission{
			admitted:       true,
			operationID:    workbookConflictResolveOperation,
			baseRowVersion: claims.CurrentRowVersion,
			clientTxnID:    admission.clientTxnID,
			changes:        []patchChange{{fieldKey: claims.FieldKey, value: value}},
		}
	}
	hash, hashErr := conflictMutationRequestHash(admission)
	if hashErr != nil {
		return ConflictResolveAdmission{}, invalidMutationPayload("payload", mutationreason.InvalidValue)
	}
	admission.requestHash = hash
	if admission.patch != nil {
		admission.patch.requestHash = hash
	}
	admission.admitted = true
	return admission, nil
}

// firstUnknownMember returns the first member of raw, in sorted order, that
// allowed does not name, so a request with several unknown members always
// reports the same one.
func firstUnknownMember(raw map[string]json.RawMessage, allowed ...string) (string, bool) {
	for _, key := range slices.Sorted(maps.Keys(raw)) {
		if !slices.Contains(allowed, key) {
			return key, true
		}
	}
	return "", false
}

// decodeClientTxnID decodes the required, non-blank client transaction ID.
func decodeClientTxnID(raw map[string]json.RawMessage) (string, *AdmissionError) {
	var clientTxnID string
	value, present := raw["client_txn_id"]
	if !present || json.Unmarshal(value, &clientTxnID) != nil || strings.TrimSpace(clientTxnID) == "" {
		return "", invalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	return clientTxnID, nil
}

func decodeRawChanges(raw json.RawMessage) ([]json.RawMessage, *AdmissionError) {
	if raw == nil {
		return nil, invalidMutationPayload("changes", mutationreason.MissingRequiredField)
	}
	var changes []json.RawMessage
	if json.Unmarshal(raw, &changes) != nil {
		return nil, invalidMutationPayload("changes", mutationreason.InvalidValue)
	}
	if len(changes) == 0 {
		return nil, invalidMutationPayload("changes", mutationreason.EmptyChanges)
	}
	if len(changes) > maxPatchChanges {
		return nil, invalidMutationLimit("changes", mutationreason.ChangeCountExceeded, len(changes), maxPatchChanges)
	}
	return changes, nil
}

func decodePartyPatchChange(raw json.RawMessage) (patchChange, *AdmissionError) {
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil {
		return patchChange{}, invalidMutationPayload("changes", mutationreason.InvalidChange)
	}
	if _, unknown := firstUnknownMember(object, "field_key", "value"); unknown {
		return patchChange{}, invalidMutationPayload("changes", mutationreason.UnknownField)
	}
	var fieldKey string
	if value, present := object["field_key"]; !present {
		return patchChange{}, invalidMutationPayload("changes", mutationreason.MissingFieldKey)
	} else if json.Unmarshal(value, &fieldKey) != nil {
		return patchChange{}, invalidMutationPayload("field_key", mutationreason.InvalidValue)
	}
	if _, ok := policy.LookupField(fieldKey); !ok {
		return patchChange{}, invalidMutationPayload(fieldKey, mutationreason.UnsupportedFieldKey)
	}
	value, hasValue := object["value"]
	if !hasValue {
		return patchChange{}, invalidMutationPayload("value", mutationreason.MissingRequiredField)
	}
	normalized, apiErr := admitPartyJSONValue(fieldKey, value)
	if apiErr != nil {
		return patchChange{}, apiErr
	}
	return patchChange{fieldKey: fieldKey, value: normalized}, nil
}

func admitPartyJSONValue(fieldKey string, raw json.RawMessage) (policy.Value, *AdmissionError) {
	var text *string
	if json.Unmarshal(raw, &text) != nil {
		return policy.Value{}, invalidMutationPayload(fieldKey, mutationreason.InvalidValue)
	}
	value, admissionErr := policy.Admit(fieldKey, text)
	if admissionErr != nil {
		return policy.Value{}, invalidMutationPayload(fieldKey, admissionErr.ReasonCode)
	}
	return value, nil
}
