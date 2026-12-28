package tasksdecisions

import (
	"encoding/json"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func AdmitCreateJSON(viewSchemaID string, raw map[string]json.RawMessage) (CreateRequest, *AdmissionFailure) {
	schema, ok := viewschema.Lookup(viewSchemaID)
	if !ok || !schema.CreateCapable || !isMutationView(viewSchemaID) {
		return CreateRequest{}, invalidAdmission("view_schema_id", mutationreason.UnknownViewSchema)
	}
	allowed := map[string]struct{}{"client_txn_id": {}}
	for fieldKey, field := range schema.Fields() {
		if field.Writable || field.CreateWritable {
			allowed[fieldKey] = struct{}{}
		}
	}
	for key := range raw {
		if _, admitted := allowed[key]; !admitted {
			return CreateRequest{}, invalidAdmission(key, mutationreason.UnknownField)
		}
	}
	request := CreateRequest{
		ViewSchemaID: viewSchemaID,
		Values:       map[string]FieldValue{},
		Collections:  map[string]CollectionActionPayload{},
	}
	if value, present := raw["client_txn_id"]; !present {
		return CreateRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	} else if json.Unmarshal(value, &request.ClientTxnID) != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return CreateRequest{}, invalidAdmission("client_txn_id", mutationreason.MissingRequiredField)
	}
	for fieldKey, field := range schema.Fields() {
		value, present := raw[fieldKey]
		if !present {
			continue
		}
		if field.ConflictResolutionClass == "collection_review" {
			payload, apiErr := decodeMutationCollectionPayload(fieldKey, value)
			if apiErr != nil {
				return CreateRequest{}, apiErr
			}
			request.Collections[fieldKey] = payload
			continue
		}
		admitted, _, apiErr := decodeMutationValue(fieldKey, field, value, false)
		if apiErr != nil {
			return CreateRequest{}, apiErr
		}
		request.Values[fieldKey] = admitted
	}
	return request, nil
}
