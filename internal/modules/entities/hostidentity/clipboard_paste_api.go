package hostidentity

import (
	"encoding/json"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mutationadmission"
	"github.com/JochiRaider/cartulary/internal/modules/tabularingest"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

type ClipboardPasteRequest struct {
	ViewSchemaID   string
	ClientTxnID    string
	ClipboardText  string
	Format         string
	HeaderMode     string
	StartFieldKey  string
	Columns        []string
	CreateOnlyRows int
}

func DecodeClipboardPasteRequest(raw map[string]json.RawMessage, pathViewSchemaID string) (ClipboardPasteRequest, *mutationadmission.Failure) {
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
			return ClipboardPasteRequest{}, invalidClipboardPastePayload(key, mutationreason.UnknownField)
		}
	}

	var request ClipboardPasteRequest
	if value, ok := raw["view_schema_id"]; !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("view_schema_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ViewSchemaID); err != nil || request.ViewSchemaID != pathViewSchemaID {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	if _, ok := viewschema.Lookup(request.ViewSchemaID); !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("view_schema_id", mutationreason.UnknownViewSchema)
	}
	if request.ViewSchemaID != entitycontract.HostsViewSchemaID && request.ViewSchemaID != entitycontract.IdentitiesViewSchemaID {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("view_schema_id", mutationreason.UnsupportedViewSchema)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	if value, ok := raw["clipboard_text"]; !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("clipboard_text", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClipboardText); err != nil || request.ClipboardText == "" || len(request.ClipboardText) > tabularingest.MaxClipboardBytes {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("clipboard_text", mutationreason.InvalidValue)
	}
	request.Format = "auto"
	request.HeaderMode = "auto"
	if value, ok := raw["header_mode"]; ok {
		if err := json.Unmarshal(value, &request.HeaderMode); err != nil || (request.HeaderMode != "auto" && request.HeaderMode != "none") {
			return ClipboardPasteRequest{}, invalidClipboardPastePayload("header_mode", mutationreason.InvalidValue)
		}
	}
	if value, ok := raw["format"]; ok {
		if err := json.Unmarshal(value, &request.Format); err != nil {
			return ClipboardPasteRequest{}, invalidClipboardPastePayload("format", mutationreason.InvalidValue)
		}
	}
	switch request.Format {
	case "", "auto", "tsv", "csv":
		if request.Format == "" {
			request.Format = "auto"
		}
	default:
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("format", mutationreason.InvalidValue)
	}
	if value, ok := raw["start_field_key"]; !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("start_field_key", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.StartFieldKey); err != nil || request.StartFieldKey == "" {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("start_field_key", mutationreason.InvalidValue)
	}
	if field, ok := viewschema.LookupField(request.ViewSchemaID, request.StartFieldKey); !ok || !field.Writable {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("start_field_key", mutationreason.UnsupportedFieldKey)
	}
	if value, ok := raw["columns"]; !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("columns", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.Columns); err != nil || len(request.Columns) == 0 || len(request.Columns) > tabularingest.MaxClipboardCols {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("columns", mutationreason.InvalidValue)
	}
	for _, fieldKey := range request.Columns {
		if _, ok := viewschema.LookupField(request.ViewSchemaID, fieldKey); !ok {
			return ClipboardPasteRequest{}, invalidClipboardPastePayload("columns", mutationreason.UnsupportedFieldKey)
		}
	}
	if value, ok := raw["targets"]; !ok {
		return ClipboardPasteRequest{}, invalidClipboardPastePayload("targets", mutationreason.MissingRequiredField)
	} else {
		var targets []map[string]json.RawMessage
		if err := json.Unmarshal(value, &targets); err != nil || len(targets) == 0 || len(targets) > tabularingest.MaxClipboardRows {
			return ClipboardPasteRequest{}, invalidClipboardPastePayload("targets", mutationreason.InvalidValue)
		}
		for _, target := range targets {
			if !clipboardPasteObjectHasOnlyFields(target, "kind") {
				return ClipboardPasteRequest{}, invalidClipboardPastePayload("targets", mutationreason.InvalidValue)
			}
			var kind string
			if err := json.Unmarshal(target["kind"], &kind); err != nil || kind != "create" {
				return ClipboardPasteRequest{}, invalidClipboardPastePayload("targets", mutationreason.InvalidValue)
			}
		}
		request.CreateOnlyRows = len(targets)
	}
	return request, nil
}

func BuildClipboardPastePlan(request ClipboardPasteRequest) (tabularingest.TabularRowPlanV1, error) {
	return tabularingest.BuildTabularRowPlanV1(request.mappingRequest())
}

func (request ClipboardPasteRequest) RequestHash() []byte {
	return entityClipboardPasteRequestHash(request.ViewSchemaID, request.ClientTxnID, request.ClipboardText, request.Format, request.StartFieldKey, request.Columns, request.HeaderMode)
}

func (request ClipboardPasteRequest) mappingRequest() tabularingest.MappingRequest {
	return tabularingest.MappingRequest{
		ViewSchemaID:   request.ViewSchemaID,
		ClientTxnID:    request.ClientTxnID,
		SourceKind:     "clipboard_paste",
		Text:           request.ClipboardText,
		Format:         request.Format,
		StartFieldKey:  request.StartFieldKey,
		Columns:        request.Columns,
		RequireTargets: request.CreateOnlyRows,
	}
}

func clipboardPasteObjectHasOnlyFields(object map[string]json.RawMessage, fields ...string) bool {
	allowed := make(map[string]struct{}, len(fields))
	for _, field := range fields {
		allowed[field] = struct{}{}
		if _, ok := object[field]; !ok {
			return false
		}
	}
	for key := range object {
		if _, ok := allowed[key]; !ok {
			return false
		}
	}
	return true
}

func invalidClipboardPastePayload(field string, reasonCode mutationreason.Reason) *mutationadmission.Failure {
	return mutationadmission.New(field, reasonCode)
}
