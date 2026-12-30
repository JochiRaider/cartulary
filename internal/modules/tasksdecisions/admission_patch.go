package tasksdecisions

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func AdmitPatchJSON(raw map[string]json.RawMessage) (PatchRequest, *AdmissionFailure) {
	allowed := map[string]struct{}{
		"view_schema_id": {}, "base_row_version": {}, "client_txn_id": {}, "changes": {},
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return PatchRequest{}, invalidAdmission(key, mutationreason.UnknownField)
		}
	}
	var viewSchemaID string
	if value, present := raw["view_schema_id"]; !present {
		return PatchRequest{}, invalidAdmission("view_schema_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &viewSchemaID) != nil {
		return PatchRequest{}, invalidAdmission("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	surface, ok := surfaceForView(viewSchemaID)
	if !ok {
		return PatchRequest{}, invalidAdmission("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	request := PatchRequest{Surface: surface}
	if value, present := raw["base_row_version"]; !present {
		return PatchRequest{}, invalidAdmission("base_row_version", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.BaseRowVersion) != nil || request.BaseRowVersion < 1 {
		return PatchRequest{}, invalidAdmission("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	if value, present := raw["client_txn_id"]; !present {
		return PatchRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return PatchRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	}
	var rawChanges []json.RawMessage
	if value, present := raw["changes"]; !present {
		return PatchRequest{}, invalidAdmission("changes", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &rawChanges) != nil {
		return PatchRequest{}, invalidAdmission("changes", mutationreason.InvalidValue)
	}
	if len(rawChanges) == 0 {
		return PatchRequest{}, invalidAdmission("changes", mutationreason.EmptyChanges)
	}
	if len(rawChanges) > maxMutationPatchChanges {
		return PatchRequest{}, invalidCountAdmission(
			"changes", mutationreason.ChangeCountExceeded, len(rawChanges), maxMutationPatchChanges, "",
		)
	}
	seen := make(map[string]struct{}, len(rawChanges))
	for _, rawChange := range rawChanges {
		change, apiErr := decodeMutationPatchChange(surface, rawChange)
		if apiErr != nil {
			return PatchRequest{}, apiErr
		}
		if _, duplicate := seen[change.FieldKey]; duplicate {
			return PatchRequest{}, invalidAdmission("changes", mutationreason.DuplicateFieldKey)
		}
		seen[change.FieldKey] = struct{}{}
		request.Changes = append(request.Changes, change)
	}
	slices.SortFunc(request.Changes, func(left, right PatchChange) int {
		return strings.Compare(left.FieldKey, right.FieldKey)
	})
	return request, nil
}

func decodeMutationPatchChange(surface Surface, raw json.RawMessage) (PatchChange, *AdmissionFailure) {
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil {
		return PatchChange{}, invalidAdmission("changes", mutationreason.InvalidChange)
	}
	allowed := map[string]struct{}{"field_key": {}, "value": {}, "action_payload": {}}
	for key := range object {
		if _, admitted := allowed[key]; !admitted {
			return PatchChange{}, invalidAdmission("changes", mutationreason.UnknownField)
		}
	}
	var fieldKey string
	if value, present := object["field_key"]; !present {
		return PatchChange{}, invalidAdmission("changes", mutationreason.MissingFieldKey)
	} else if json.Unmarshal(value, &fieldKey) != nil {
		return PatchChange{}, invalidAdmission("field_key", mutationreason.InvalidValue)
	}
	field, ok := viewschema.LookupField(surface.ViewSchemaID(), fieldKey)
	if !ok || !field.Writable {
		return PatchChange{}, invalidAdmission(fieldKey, mutationreason.UnsupportedFieldKey)
	}
	value, hasValue := object["value"]
	actionPayload, hasActionPayload := object["action_payload"]
	if hasValue == hasActionPayload {
		return PatchChange{}, invalidAdmission("changes", mutationreason.InvalidChange)
	}
	change := PatchChange{FieldKey: fieldKey}
	if field.ConflictResolutionClass == "collection_review" {
		if !hasActionPayload {
			return PatchChange{}, invalidAdmission("action_payload", mutationreason.MissingRequiredField)
		}
		payload, apiErr := decodeMutationCollectionPayload(fieldKey, actionPayload)
		if apiErr != nil {
			return PatchChange{}, apiErr
		}
		change.Collection, change.CanonicalValue = &payload, canonicalMutationCollection(payload)
		return change, nil
	}
	if !hasValue {
		return PatchChange{}, invalidAdmission("value", mutationreason.MissingRequiredField)
	}
	direct, canonical, apiErr := decodeMutationValue(fieldKey, field, value, true)
	if apiErr != nil {
		return PatchChange{}, apiErr
	}
	change.Value, change.CanonicalValue = &direct, canonical
	return change, nil
}
