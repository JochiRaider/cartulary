package packformat

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
)

type consumerContract struct {
	request, result *shape
	order           []string
	required        []string
}

var consumerContracts = loadConsumerContracts()
var genericConsumerShape = compileProjection("profiles/dataset.object.v1.schema.json")

func loadConsumerContracts() map[string]consumerContract {
	var catalog struct {
		Schema     string `json:"schema_id"`
		Operations []struct {
			Operation string   `json:"operation"`
			Request   string   `json:"request_schema"`
			Result    string   `json:"result_schema"`
			Order     []string `json:"field_order"`
		} `json:"operations"`
	}
	decoder := json.NewDecoder(bytes.NewReader(projection("consumer_operations.v3.json")))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&catalog); err != nil || catalog.Schema != "cartulary.reference_pack_consumer_operations.v3" || len(catalog.Operations) != 6 {
		panic("invalid consumer operation projection")
	}
	contracts := map[string]consumerContract{}
	for _, op := range catalog.Operations {
		if !projectionReferencePattern.MatchString(op.Request) || !projectionReferencePattern.MatchString(op.Result) {
			panic("invalid consumer schema reference")
		}
		request, result := compileProjection(op.Request), compileProjection(op.Result)
		var declaration struct {
			Type                 string                     `json:"type"`
			AdditionalProperties bool                       `json:"additionalProperties"`
			Properties           map[string]json.RawMessage `json:"properties"`
			Required             []string                   `json:"required"`
		}
		if err := json.Unmarshal(projection(op.Request), &declaration); err != nil {
			panic("invalid consumer request declaration")
		}
		if declaration.Type != "object" || declaration.AdditionalProperties || len(declaration.Properties) != len(op.Order) {
			panic("consumer request must be closed and ordered")
		}
		seen := map[string]bool{}
		for _, field := range op.Order {
			if request.property(field) == nil || seen[field] {
				panic("invalid consumer field order")
			}
			seen[field] = true
		}
		if _, exists := contracts[op.Operation]; exists {
			panic("duplicate consumer operation")
		}
		contracts[op.Operation] = consumerContract{request, result, op.Order, declaration.Required}
	}
	for _, operation := range []string{"ResolveCurrentPackSet", "GetPackEntry", "LookupPackEntries", "EvaluateIndicatorValue", "GetPackProvenance", "GetPackDescriptor"} {
		if _, ok := contracts[operation]; !ok {
			panic("missing consumer operation")
		}
	}
	return contracts
}

// ValidateConsumerRequest is shared by native callers and strict JSON adapters.
// Shape and scalar checks precede any retained-set or profile resolution. Field
// order comes from the owner projection; hostile names/values never enter errors.
func ValidateConsumerRequest(operation string, value any) error {
	contract, known := consumerContracts[operation]
	object, ok := value.(map[string]any)
	if !known || !ok {
		return fail("invalid_pack_request")
	}
	for key, item := range object {
		if contract.request.property(key) == nil || item == nil {
			return fail("invalid_pack_request")
		}
	}
	for _, key := range contract.required {
		if _, exists := object[key]; !exists {
			return fail("invalid_pack_request")
		}
	}
	for _, key := range contract.order {
		item, present := object[key]
		if !present {
			continue
		}
		if !contract.request.property(key).matches(item) {
			if operation == "EvaluateIndicatorValue" && key == "raw_value" {
				if raw, ok := item.(string); ok && utf8.ValidString(raw) && utf8.RuneCountInString(raw) > 8192 {
					return fail("indicator_input_too_long")
				}
			}
			return fail("invalid_pack_request")
		}
	}
	return nil
}

func AdmitConsumerRequest(operation string, data []byte) error {
	value, err := canonicaljson.DecodeStrict(data)
	if err != nil {
		return fail("invalid_pack_request")
	}
	return ValidateConsumerRequest(operation, value)
}

// ValidateConsumerResult checks the exact serialized projection against the
// compiled result shape. Production has no caller: indexed content and
// provenance are validated on publication. It stays in production code as a
// documented test oracle because owner integration tests check actual
// consumer output against the same unexported compiled shapes that admit
// requests, and a test copy would let the two drift.
func ValidateConsumerResult(operation string, data []byte) error {
	contract, ok := consumerContracts[operation]
	value, err := canonicaljson.DecodeStrict(data)
	if !ok || err != nil || !contract.result.matches(value) {
		return errors.New("reference pack: invalid consumer result")
	}
	// A successful entry/page must carry its own selected profile, not merely
	// an arbitrary valid object from another member of the closed item union.
	envelope := value.(map[string]any)
	if envelope["error"] != nil {
		return nil
	}
	switch operation {
	case "GetPackEntry", "LookupPackEntries":
		success := envelope["value"].(map[string]any)
		provenance := success["provenance"].(map[string]any)
		profile, found := ProfileForKey(provenance["pack_key"].(string))
		if !found {
			return errors.New("reference pack: invalid consumer result")
		}
		kind := "entry"
		if profile.Shape == "objects_relationships" || profile.Shape == "dataset" {
			kind = "object"
		}
		check := func(item any) bool {
			if profile.Shape == "dataset" {
				return genericConsumerShape.matches(item)
			}
			return contentShapes[profile.Key+"/"+kind].matches(item)
		}
		if operation == "GetPackEntry" {
			if !check(success["item"]) {
				return errors.New("reference pack: invalid consumer result")
			}
		} else {
			for _, item := range success["items"].([]any) {
				if !check(item) {
					return errors.New("reference pack: invalid consumer result")
				}
			}
		}
	case "EvaluateIndicatorValue":
		success := envelope["value"].(map[string]any)
		if success["provenance"].(map[string]any)["pack_key"] != "type_registry.indicator" {
			return errors.New("reference pack: invalid consumer result")
		}
	}
	return nil
}
