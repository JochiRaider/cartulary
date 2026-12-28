package tasksdecisions

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/sourcecatalog"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/internal/textpolicy"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func decodeMutationValue(fieldKey string, field viewschema.Field, raw json.RawMessage, patch bool) (FieldValue, any, *AdmissionFailure) {
	if string(raw) == "null" {
		if field.StringContractID != nil && !field.Clearable {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.FieldNotNullable)
		}
		if !patch || field.Clearable {
			return FieldValue{}, nil, nil
		}
		return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.FieldNotNullable)
	}
	if field.DirectScalarContractID != nil && *field.DirectScalarContractID == "timestamp_instant_v1" {
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		normalized, ok := fieldnorm.NormalizeTimestampInstant(text)
		if !ok {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		return FieldValue{Timestamp: &normalized}, normalized.Format(time.RFC3339Nano), nil
	}
	if field.DirectReferenceContractID != nil || strings.HasSuffix(fieldKey, "_user_id") {
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		parsed, err := uuid.Parse(strings.TrimSpace(text))
		if err != nil || (field.DirectReferenceContractID != nil && parsed.String() != text) {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		return FieldValue{UUID: &parsed}, parsed.String(), nil
	}
	if field.ReadKind == "number" {
		value, ok := decodeMutationInteger(raw)
		if !ok {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		return FieldValue{Number: &value}, value, nil
	}
	if field.ReadKind == "boolean" {
		var value bool
		if json.Unmarshal(raw, &value) != nil {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		return FieldValue{Bool: &value}, value, nil
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
	}
	if field.StringContractID != nil {
		normalized, valid := textpolicy.Normalize(text, *field.StringContractID)
		if !valid {
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		if normalized == "" {
			if field.Clearable {
				return FieldValue{}, nil, nil
			}
			return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		return FieldValue{Text: &normalized}, normalized, nil
	}
	normalized, ok := fieldnorm.NormalizeLine(text)
	if !ok {
		return FieldValue{}, nil, invalidAdmission(fieldKey, mutationreason.InvalidValue)
	}
	return FieldValue{Text: &normalized}, normalized, nil
}

func decodeMutationCollectionPayload(fieldKey string, raw json.RawMessage) (CollectionActionPayload, *AdmissionFailure) {
	if !isRecordRefCollectionField(fieldKey) {
		return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(raw, &object) != nil || !mutationObjectHasOnlyFields(object, "kind", "actions") {
		return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
	}
	var kind string
	if json.Unmarshal(object["kind"], &kind) != nil || kind != "collection_actions_v1" {
		return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
	}
	var rawActions []json.RawMessage
	if json.Unmarshal(object["actions"], &rawActions) != nil {
		return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
	}
	if len(rawActions) == 0 {
		return CollectionActionPayload{}, invalidCollectionAdmission(
			fieldKey+".actions", mutationreason.EmptyCollectionActions, fieldKey,
		)
	}
	if len(rawActions) > maxMutationCollectionActions {
		return CollectionActionPayload{}, invalidCountAdmission(
			fieldKey+".actions", mutationreason.CollectionActionCountExceeded,
			len(rawActions), maxMutationCollectionActions, fieldKey,
		)
	}
	payload := CollectionActionPayload{Actions: make([]CollectionAction, 0, len(rawActions))}
	for _, rawAction := range rawActions {
		var object map[string]json.RawMessage
		if json.Unmarshal(rawAction, &object) != nil {
			return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		var op string
		if json.Unmarshal(object["op"], &op) != nil || !allowsCollectionOp(fieldKey, op) {
			return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
		}
		action := CollectionAction{Op: op}
		switch op {
		case "add_record_ref":
			if !mutationObjectHasOnlyFields(object, "op", "linked_record_id") {
				return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
			}
			var text string
			if json.Unmarshal(object["linked_record_id"], &text) != nil {
				return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
			}
			id, err := uuid.Parse(text)
			if err != nil || id.String() != text {
				return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
			}
			action.LinkedRecordID = &id
		case "remove_record_ref":
			if !mutationObjectHasOnlyFields(object, "op", "item_ref") {
				return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
			}
			if json.Unmarshal(object["item_ref"], &action.ItemRef) != nil {
				return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
			}
			if _, err := links.ParseRecordRefItemRef(action.ItemRef); err != nil {
				return CollectionActionPayload{}, invalidAdmission(fieldKey, mutationreason.InvalidValue)
			}
		}
		payload.Actions = append(payload.Actions, action)
	}
	return payload, nil
}

func isMutationView(viewSchemaID string) bool {
	catalog, err := sourcecatalog.Load()
	if err != nil {
		return false
	}
	_, ok := catalog.SurfaceByViewID(viewSchemaID)
	return ok
}

func mutationObjectHasOnlyFields(object map[string]json.RawMessage, fields ...string) bool {
	allowed := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		allowed[field] = struct{}{}
		if _, present := object[field]; !present {
			return false
		}
	}
	for key := range object {
		if _, admitted := allowed[key]; !admitted {
			return false
		}
	}
	return true
}

func decodeMutationInteger(raw json.RawMessage) (int64, bool) {
	var value int64
	if json.Unmarshal(raw, &value) == nil {
		return value, true
	}
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return 0, false
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	return parsed, err == nil
}
