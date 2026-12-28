package workbook

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// maxPatchChanges is the bound Core 01 REQ-01-058 puts on one patch's
// changes[].
const maxPatchChanges = 32

// readOnlyPatchSurfaces maps each record type that public views serve, and
// for which no view declares a patch-writable field, to those views. A record
// type with a writable surface has a patch owner instead.
func readOnlyPatchSurfaces() map[string][]string {
	writable := expectedPatchSurfaces()
	readOnly := map[string][]string{}
	for _, resource := range viewschema.ListPublicResources() {
		for _, recordType := range resource.SourceRecordTypes {
			if _, owned := writable[recordType]; !owned {
				readOnly[recordType] = append(readOnly[recordType], resource.ViewSchemaID)
			}
		}
	}
	for recordType := range readOnly {
		slices.Sort(readOnly[recordType])
	}
	return readOnly
}

// rejectReadOnlyPatch answers a patch to a record whose views declare no
// patch-writable field. It admits the request envelope of Core 01 REQ-01-058
// and REQ-01-059, then names the first requested field as REQ-01-310
// requires: a field the addressed view declares reports its own key, and any
// other name reports `field_key`, both as unsupported. The answer depends on
// the schema registry alone, so no source owner takes part. It never returns
// nil, because such a record admits no change.
func rejectReadOnlyPatch(viewSchemaIDs []string, raw map[string]json.RawMessage) *httpapi.APIError {
	for _, member := range slices.Sorted(maps.Keys(raw)) {
		if !slices.Contains([]string{"view_schema_id", "base_row_version", "client_txn_id", "changes"}, member) {
			return httpapi.InvalidMutationPayload(member, mutationreason.UnknownField)
		}
	}
	var viewSchemaID string
	if value, present := raw["view_schema_id"]; !present {
		return httpapi.InvalidMutationPayload("view_schema_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &viewSchemaID) != nil || !slices.Contains(viewSchemaIDs, viewSchemaID) {
		return httpapi.InvalidMutationPayload("view_schema_id", mutationreason.InvalidViewSchemaId)
	}
	var baseRowVersion int64
	if value, present := raw["base_row_version"]; !present {
		return httpapi.InvalidMutationPayload("base_row_version", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &baseRowVersion) != nil || baseRowVersion < 1 {
		return httpapi.InvalidMutationPayload("base_row_version", mutationreason.InvalidBaseRowVersion)
	}
	var clientTxnID string
	if value, present := raw["client_txn_id"]; !present || json.Unmarshal(value, &clientTxnID) != nil || strings.TrimSpace(clientTxnID) == "" {
		return httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	var changes []json.RawMessage
	if value, present := raw["changes"]; !present {
		return httpapi.InvalidMutationPayload("changes", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &changes) != nil {
		return httpapi.InvalidMutationPayload("changes", mutationreason.InvalidValue)
	}
	if len(changes) == 0 {
		return httpapi.InvalidMutationPayload("changes", mutationreason.EmptyChanges)
	}
	if len(changes) > maxPatchChanges {
		return httpapi.InvalidMutationPayloadWith("changes", mutationreason.ChangeCountExceeded, map[string]any{
			"requested_count": len(changes), "max_count": maxPatchChanges,
		})
	}
	// The first change decides: a well-formed change names a field, and no
	// field of the view is writable.
	var change map[string]json.RawMessage
	if json.Unmarshal(changes[0], &change) != nil {
		return httpapi.InvalidMutationPayload("changes", mutationreason.InvalidChange)
	}
	for member := range change {
		if !slices.Contains([]string{"field_key", "value", "action_payload"}, member) {
			return httpapi.InvalidMutationPayload("changes", mutationreason.UnknownField)
		}
	}
	var fieldKey string
	if value, present := change["field_key"]; !present {
		return httpapi.InvalidMutationPayload("changes", mutationreason.MissingFieldKey)
	} else if json.Unmarshal(value, &fieldKey) != nil {
		return httpapi.InvalidMutationPayload("field_key", mutationreason.InvalidValue)
	}
	if _, declared := viewschema.LookupField(viewSchemaID, fieldKey); declared {
		return httpapi.InvalidMutationPayload(fieldKey, mutationreason.UnsupportedFieldKey)
	}
	return httpapi.InvalidMutationPayload("field_key", mutationreason.UnsupportedFieldKey)
}
