package admission

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/tabularingest"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/mutationpolicy"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/valuecodec"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

type ClipboardPasteRequest struct {
	ViewSchemaID  string
	ClientTxnID   string
	ClipboardText string
	Format        string
	HeaderMode    string
	StartFieldKey string
	Columns       []string
	Targets       []timeline.OwnerBatchTargetV1
}

func DecodeClipboardPasteRequest(raw map[string]json.RawMessage) (ClipboardPasteRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"view_schema_id":  {},
		"client_txn_id":   {},
		"clipboard_text":  {},
		"format":          {},
		"header_mode":     {},
		"start_field_key": {},
		"columns":         {},
		"targets":         {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}
	var request ClipboardPasteRequest
	if value, ok := raw["view_schema_id"]; !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ViewSchemaID); err != nil || request.ViewSchemaID != timeline.TimelineViewSchemaID {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	if value, ok := raw["clipboard_text"]; !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("clipboard_text", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClipboardText); err != nil || request.ClipboardText == "" || len(request.ClipboardText) > tabularingest.MaxClipboardBytes {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("clipboard_text", mutationreason.InvalidValue)
	}
	request.Format = "auto"
	request.HeaderMode = "auto"
	if value, ok := raw["header_mode"]; ok {
		if err := json.Unmarshal(value, &request.HeaderMode); err != nil || (request.HeaderMode != "auto" && request.HeaderMode != "none") {
			return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("header_mode", mutationreason.InvalidValue)
		}
	}
	if value, ok := raw["format"]; ok {
		if err := json.Unmarshal(value, &request.Format); err != nil {
			return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("format", mutationreason.InvalidValue)
		}
	}
	switch request.Format {
	case "", "auto", tabularingest.SourceFormatTSV, tabularingest.SourceFormatCSV:
		if request.Format == "" {
			request.Format = "auto"
		}
	default:
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("format", mutationreason.InvalidValue)
	}
	if value, ok := raw["start_field_key"]; !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("start_field_key", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.StartFieldKey); err != nil || request.StartFieldKey == "" {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("start_field_key", mutationreason.InvalidValue)
	}
	if _, ok := viewschema.LookupField(timeline.TimelineViewSchemaID, request.StartFieldKey); !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("start_field_key", mutationreason.UnsupportedFieldKey)
	}
	if value, ok := raw["columns"]; !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("columns", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.Columns); err != nil || len(request.Columns) == 0 || len(request.Columns) > tabularingest.MaxClipboardCols {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("columns", mutationreason.InvalidValue)
	}
	for _, fieldKey := range request.Columns {
		if _, ok := viewschema.LookupField(timeline.TimelineViewSchemaID, fieldKey); !ok {
			return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("columns", mutationreason.UnsupportedFieldKey)
		}
	}
	if value, ok := raw["targets"]; !ok {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("targets", mutationreason.MissingRequiredField)
	} else if reason := decodeBatchTargets(value, true, &request.Targets); !reason.IsZero() {
		return ClipboardPasteRequest{}, httpapi.InvalidMutationPayload("targets", reason)
	}
	return request, nil
}

func BuildClipboardPlan(request ClipboardPasteRequest) (tabularingest.TabularRowPlanV1, error) {
	exactHeaderLabels, exactHeaderFieldKeys, err := timelineV2ExactHeaders()
	if err != nil {
		return tabularingest.TabularRowPlanV1{}, err
	}
	if request.HeaderMode == "none" {
		exactHeaderLabels, exactHeaderFieldKeys = nil, nil
	}
	return tabularingest.BuildTabularRowPlanV1(tabularingest.MappingRequest{
		ViewSchemaID:         request.ViewSchemaID,
		ClientTxnID:          request.ClientTxnID,
		SourceKind:           "clipboard_paste",
		Text:                 request.ClipboardText,
		Format:               request.Format,
		StartFieldKey:        request.StartFieldKey,
		Columns:              request.Columns,
		ExactHeaderLabels:    exactHeaderLabels,
		ExactHeaderFieldKeys: exactHeaderFieldKeys,
		RequireTargets:       len(request.Targets),
	})
}

func timelineV2ExactHeaders() ([]string, []string, error) {
	resource, ok := viewschema.LookupPublicResource(timeline.TimelineViewSchemaID)
	if !ok {
		return nil, nil, fmt.Errorf("timeline public view schema is unavailable")
	}
	labels := make([]string, 0, len(resource.Fields))
	fieldKeys := make([]string, 0, len(resource.Fields))
	for _, field := range resource.Fields {
		if field.DefaultHidden || !field.GridEditable {
			continue
		}
		labels = append(labels, field.Label)
		fieldKeys = append(fieldKeys, field.FieldKey)
	}
	return labels, fieldKeys, nil
}

func ClipboardPasteRequestHash(request ClipboardPasteRequest) []byte {
	targets := make([]map[string]any, 0, len(request.Targets))
	for _, target := range request.Targets {
		entry := map[string]any{"kind": target.Kind}
		if target.Kind == "record" {
			entry["record_id"] = target.RecordID.String()
			entry["base_row_version"] = target.BaseRowVersion
		}
		targets = append(targets, entry)
	}
	value := map[string]any{
		"view_schema_id":  request.ViewSchemaID,
		"clipboard_text":  request.ClipboardText,
		"format":          request.Format,
		"start_field_key": request.StartFieldKey,
		"columns":         request.Columns,
		"targets":         targets,
	}
	if request.HeaderMode == "none" {
		value["header_mode"] = "none"
	}
	return valuecodec.CanonicalJSONSHA256(value)
}

type BulkMutationRequest struct {
	ViewSchemaID  string
	ClientTxnID   string
	Kind          string
	FieldKey      string
	FieldKeys     []string
	Value         string
	TagName       string
	NormalizedTag string
	Targets       []timeline.OwnerBatchTargetV1
}

func DecodeBulkMutationRequest(raw map[string]json.RawMessage, pathViewSchemaID string) (BulkMutationRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"view_schema_id": {},
		"client_txn_id":  {},
		"kind":           {},
		"field_key":      {},
		"field_keys":     {},
		"value":          {},
		"tag_name":       {},
		"targets":        {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}
	var request BulkMutationRequest
	if value, ok := raw["view_schema_id"]; !ok {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ViewSchemaID); err != nil || request.ViewSchemaID != pathViewSchemaID {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	if request.ViewSchemaID != timeline.TimelineViewSchemaID {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.UnsupportedViewSchema)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	if value, ok := raw["kind"]; !ok {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("kind", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.Kind); err != nil {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("kind", mutationreason.InvalidValue)
	}
	switch request.Kind {
	case timeline.OwnerBatchOperationClearCellsV1:
		for _, forbidden := range []string{"field_key", "value", "tag_name"} {
			if _, present := raw[forbidden]; present {
				return BulkMutationRequest{}, httpapi.InvalidMutationPayload(forbidden, mutationreason.ForbiddenField)
			}
		}
		if value, ok := raw["field_keys"]; !ok {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_keys", mutationreason.MissingRequiredField)
		} else if err := json.Unmarshal(value, &request.FieldKeys); err != nil || !mutationpolicy.ValidClearFields(request.FieldKeys) {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_keys", mutationreason.InvalidValue)
		}
	case timeline.OwnerBatchOperationFillDownV1:
		if _, hasTag := raw["tag_name"]; hasTag {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("tag_name", mutationreason.ForbiddenField)
		}
		if value, ok := raw["field_key"]; !ok {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_key", mutationreason.MissingRequiredField)
		} else if err := json.Unmarshal(value, &request.FieldKey); err != nil || request.FieldKey == "" {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_key", mutationreason.InvalidValue)
		}
		field, ok := viewschema.LookupField(request.ViewSchemaID, request.FieldKey)
		if !ok || !field.Writable || field.ConflictResolutionClass == "collection_review" {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
		}
		if value, ok := raw["value"]; !ok {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("value", mutationreason.MissingRequiredField)
		} else if err := json.Unmarshal(value, &request.Value); err != nil {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("value", mutationreason.InvalidValue)
		}
	case timeline.OwnerBatchOperationMultiRowTagAssignmentV1:
		if _, hasField := raw["field_key"]; hasField {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_key", mutationreason.ForbiddenField)
		}
		if _, hasValue := raw["value"]; hasValue {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("value", mutationreason.ForbiddenField)
		}
		if value, ok := raw["tag_name"]; !ok {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("tag_name", mutationreason.MissingRequiredField)
		} else if err := json.Unmarshal(value, &request.TagName); err != nil {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("tag_name", mutationreason.InvalidValue)
		}
		label, normalized, ok := fieldnorm.NormalizeTagLabel(request.TagName)
		if !ok {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("tag_name", mutationreason.InvalidValue)
		}
		request.TagName = label
		request.NormalizedTag = normalized
	default:
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("kind", mutationreason.InvalidValue)
	}
	if request.Kind != timeline.OwnerBatchOperationClearCellsV1 {
		if _, present := raw["field_keys"]; present {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("field_keys", mutationreason.ForbiddenField)
		}
	}
	if value, ok := raw["targets"]; !ok {
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("targets", mutationreason.MissingRequiredField)
	} else if reason := decodeBatchTargets(value, false, &request.Targets); !reason.IsZero() {
		if reason == mutationreason.InvalidBaseRowVersion {
			return BulkMutationRequest{}, httpapi.InvalidMutationPayload("base_row_version", reason)
		}
		return BulkMutationRequest{}, httpapi.InvalidMutationPayload("targets", reason)
	}
	if request.Kind == timeline.OwnerBatchOperationClearCellsV1 {
		seen := make(map[uuid.UUID]bool, len(request.Targets))
		for _, target := range request.Targets {
			if seen[target.RecordID] {
				return BulkMutationRequest{}, httpapi.InvalidMutationPayload("targets", mutationreason.DuplicateTarget)
			}
			seen[target.RecordID] = true
		}
	}
	return request, nil
}

func BulkMutationRequestHash(request BulkMutationRequest) []byte {
	targets := make([]map[string]any, 0, len(request.Targets))
	for _, target := range request.Targets {
		targets = append(targets, map[string]any{
			"record_id":        target.RecordID.String(),
			"base_row_version": target.BaseRowVersion,
		})
	}
	if request.Kind == timeline.OwnerBatchOperationClearCellsV1 {
		return valuecodec.CanonicalJSONSHA256(map[string]any{
			"view_schema_id": request.ViewSchemaID,
			"kind":           request.Kind,
			"field_keys":     request.FieldKeys,
			"targets":        targets,
		})
	}
	fieldKey := request.FieldKey
	value := request.Value
	if request.Kind == timeline.OwnerBatchOperationMultiRowTagAssignmentV1 {
		fieldKey = "timeline.tags"
		value = request.TagName
	}
	return valuecodec.CanonicalJSONSHA256(map[string]any{
		"view_schema_id": request.ViewSchemaID,
		"kind":           request.Kind,
		"field_key":      fieldKey,
		"value":          value,
		"tag_name":       request.TagName,
		"targets":        targets,
	})
}

// decodeBatchTargets fills out from the targets member. It returns the zero
// Reason on success and the reason of the first inadmissible target otherwise.
func decodeBatchTargets(raw json.RawMessage, allowCreate bool, out *[]timeline.OwnerBatchTargetV1) mutationreason.Reason {
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil || len(items) == 0 || len(items) > mutationpolicy.MaxOwnerBatchTargets {
		return mutationreason.InvalidValue
	}
	targets := make([]timeline.OwnerBatchTargetV1, 0, len(items))
	for _, item := range items {
		if allowCreate {
			if !objectHasOnlyFields(item, "kind") && !objectHasOnlyFields(item, "kind", "record_id", "base_row_version") {
				return mutationreason.InvalidValue
			}
		} else if !objectHasOnlyFields(item, "record_id", "base_row_version") {
			return mutationreason.InvalidValue
		}
		target := timeline.OwnerBatchTargetV1{}
		if rawKind, ok := item["kind"]; ok {
			if err := json.Unmarshal(rawKind, &target.Kind); err != nil {
				return mutationreason.InvalidValue
			}
		} else if !allowCreate {
			target.Kind = "record"
		}
		switch target.Kind {
		case "create":
			if !allowCreate || len(item) != 1 {
				return mutationreason.InvalidValue
			}
		case "record":
			var rawID string
			if err := json.Unmarshal(item["record_id"], &rawID); err != nil {
				return mutationreason.InvalidValue
			}
			recordID, err := uuid.Parse(rawID)
			if err != nil || recordID == uuid.Nil {
				return mutationreason.InvalidValue
			}
			target.RecordID = recordID
			if err := json.Unmarshal(item["base_row_version"], &target.BaseRowVersion); err != nil || target.BaseRowVersion < 1 {
				return mutationreason.InvalidBaseRowVersion
			}
		default:
			return mutationreason.InvalidValue
		}
		targets = append(targets, target)
	}
	*out = targets
	return mutationreason.Reason{}
}
