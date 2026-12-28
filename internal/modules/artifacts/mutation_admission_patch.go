package artifacts

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func AdmitPatch(raw map[string]json.RawMessage) (PatchAdmission, *AdmissionError) {
	allowed := map[string]struct{}{
		"view_schema_id": {}, "base_row_version": {}, "client_txn_id": {}, "changes": {},
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return PatchAdmission{}, newAdmissionError(key, mutationreason.UnknownField)
		}
	}
	var request patchRequest
	if value, present := raw["view_schema_id"]; !present {
		return PatchAdmission{}, newAdmissionError("view_schema_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ViewSchemaID) != nil || !isArtifactBackedView(request.ViewSchemaID) {
		return PatchAdmission{}, newAdmissionError("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	if value, present := raw["base_row_version"]; !present {
		return PatchAdmission{}, newAdmissionError("base_row_version", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.BaseRowVersion) != nil || request.BaseRowVersion < 1 {
		return PatchAdmission{}, newAdmissionError("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	if value, present := raw["client_txn_id"]; !present {
		return PatchAdmission{}, newAdmissionError("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return PatchAdmission{}, newAdmissionError("client_txn_id", mutationreason.MissingRequiredField)
	}
	rawChanges, admissionErr := decodeArtifactRawChanges(raw["changes"])
	if admissionErr != nil {
		return PatchAdmission{}, admissionErr
	}
	seen := make(map[string]struct{}, len(rawChanges))
	for _, rawChange := range rawChanges {
		change, admissionErr := decodeArtifactPatchChange(request.ViewSchemaID, rawChange)
		if admissionErr != nil {
			return PatchAdmission{}, admissionErr
		}
		if _, duplicate := seen[change.FieldKey]; duplicate {
			return PatchAdmission{}, newAdmissionError("changes", mutationreason.DuplicateFieldKey)
		}
		seen[change.FieldKey] = struct{}{}
		request.Changes = append(request.Changes, change)
	}
	slices.SortFunc(request.Changes, func(left patchChange, right patchChange) int {
		return strings.Compare(left.FieldKey, right.FieldKey)
	})
	hash := patchAdmissionHash(request)
	return PatchAdmission{request: clonePatchRequest(request), hash: hash, admitted: true}, nil
}

func decodeArtifactRawChanges(raw json.RawMessage) ([]json.RawMessage, *AdmissionError) {
	if raw == nil {
		return nil, newAdmissionError("changes", mutationreason.MissingRequiredField)
	}
	var changes []json.RawMessage
	if json.Unmarshal(raw, &changes) != nil {
		return nil, newAdmissionError("changes", mutationreason.InvalidValue)
	}
	if len(changes) == 0 {
		return nil, newAdmissionError("changes", mutationreason.EmptyChanges)
	}
	if len(changes) > maxMutationPatchChanges {
		return nil, newAdmissionLimitError("changes", "", mutationreason.ChangeCountExceeded, len(changes), maxMutationPatchChanges)
	}
	return changes, nil
}

func decodeArtifactPatchChange(viewSchemaID string, raw json.RawMessage) (patchChange, *AdmissionError) {
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil {
		return patchChange{}, newAdmissionError("changes", mutationreason.InvalidChange)
	}
	allowed := map[string]struct{}{"field_key": {}, "value": {}, "action_payload": {}}
	for key := range object {
		if _, admitted := allowed[key]; !admitted {
			return patchChange{}, newAdmissionError("changes", mutationreason.UnknownField)
		}
	}
	var fieldKey string
	if value, present := object["field_key"]; !present {
		return patchChange{}, newAdmissionError("changes", mutationreason.MissingFieldKey)
	} else if json.Unmarshal(value, &fieldKey) != nil {
		return patchChange{}, newAdmissionError("field_key", mutationreason.InvalidValue)
	}
	field, ok := viewschema.LookupField(viewSchemaID, fieldKey)
	if !ok || !field.Writable {
		return patchChange{}, newAdmissionError(fieldKey, mutationreason.UnsupportedFieldKey)
	}
	value, hasValue := object["value"]
	actionPayload, hasActionPayload := object["action_payload"]
	if hasValue == hasActionPayload {
		return patchChange{}, newAdmissionError("changes", mutationreason.InvalidChange)
	}
	change := patchChange{FieldKey: fieldKey}
	if field.ConflictResolutionClass == "collection_review" {
		if !hasActionPayload {
			return patchChange{}, newAdmissionError("action_payload", mutationreason.MissingRequiredField)
		}
		payload, admissionErr := decodeArtifactCollectionActionPayload(fieldKey, actionPayload)
		if admissionErr != nil {
			return patchChange{}, admissionErr
		}
		change.Collection = &payload
		change.CanonicalValue = canonicalArtifactCollectionPayload(payload)
		return change, nil
	}
	if !hasValue {
		return patchChange{}, newAdmissionError("value", mutationreason.MissingRequiredField)
	}
	direct, canonical, admissionErr := decodeArtifactValue(fieldKey, field, value, true)
	if admissionErr != nil {
		return patchChange{}, admissionErr
	}
	change.Value = &direct
	change.CanonicalValue = canonical
	return change, nil
}
