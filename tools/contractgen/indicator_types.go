package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	indicatorTypeVocabularyFile     = "indicator-types.v1.json"
	indicatorTypeVocabularyPath     = "contracts/indicators/" + indicatorTypeVocabularyFile
	indicatorTypeVocabularySchemaID = "cartulary.indicators.indicator_types.v1"
	indicatorsOwnerID               = "module.indicators"
	indicatorTypesGoOutput          = "internal/gen/contractindicators/indicator_types_gen.go"
)

var indicatorTypeVocabularyKeys = stringSet("$schema", "schema_id", "owner_id", "note", "field_key", "indicator_types")

// indicatorTypeVocabulary is the Indicators-owned closed Indicator type token
// set: the one authored copy that every other copy is checked against.
type indicatorTypeVocabulary struct {
	// FieldKey names the view field whose values the set closes.
	FieldKey       string
	IndicatorTypes []string
}

func validateIndicatorsContractInput(relativePath string, value any) error {
	switch relativePath {
	case indicatorTypeVocabularyFile:
		_, err := parseIndicatorTypeVocabulary(value)
		return err
	case "create-constraints.v2.json":
		// The protocol generator owns this document's shape.
		return nil
	default:
		return fmt.Errorf("unexpected Indicators contract artifact %s", relativePath)
	}
}

func parseIndicatorTypeVocabulary(value any) (indicatorTypeVocabulary, error) {
	const label = indicatorTypeVocabularyPath
	object, err := asObject(value, label)
	if err != nil {
		return indicatorTypeVocabulary{}, err
	}
	if err := requireAllowedKeys(object, indicatorTypeVocabularyKeys, label); err != nil {
		return indicatorTypeVocabulary{}, err
	}
	if err := requireDraftSchema(object, label); err != nil {
		return indicatorTypeVocabulary{}, err
	}
	if schemaID, err := requiredString(object, "schema_id", label); err != nil {
		return indicatorTypeVocabulary{}, err
	} else if schemaID != indicatorTypeVocabularySchemaID {
		return indicatorTypeVocabulary{}, fmt.Errorf("%s.schema_id must be %s", label, indicatorTypeVocabularySchemaID)
	}
	if ownerID, err := requiredString(object, "owner_id", label); err != nil {
		return indicatorTypeVocabulary{}, err
	} else if ownerID != indicatorsOwnerID {
		return indicatorTypeVocabulary{}, fmt.Errorf("%s.owner_id must be %s", label, indicatorsOwnerID)
	}
	if _, err := requiredString(object, "note", label); err != nil {
		return indicatorTypeVocabulary{}, err
	}
	fieldKey, err := requiredString(object, "field_key", label)
	if err != nil {
		return indicatorTypeVocabulary{}, err
	}
	if !isInspectorFeatureKey(fieldKey) || !strings.Contains(fieldKey, ".") {
		return indicatorTypeVocabulary{}, fmt.Errorf("%s.field_key must be a dotted field key", label)
	}
	types, err := stringArray(object["indicator_types"], label+".indicator_types", true)
	if err != nil {
		return indicatorTypeVocabulary{}, err
	}
	if err := validateInspectorTokenList(types, label+".indicator_types", false); err != nil {
		return indicatorTypeVocabulary{}, err
	}
	return indicatorTypeVocabulary{FieldKey: fieldKey, IndicatorTypes: types}, nil
}

func loadIndicatorTypeVocabulary(root string) (indicatorTypeVocabulary, error) {
	//cartulary:reads contracts/indicators/indicator-types.v1.json
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(indicatorTypeVocabularyPath)))
	if err != nil {
		return indicatorTypeVocabulary{}, fmt.Errorf("read Indicator type vocabulary: %w", err)
	}
	value, err := decodeContract(raw)
	if err != nil {
		return indicatorTypeVocabulary{}, fmt.Errorf("decode %s: %w", indicatorTypeVocabularyPath, err)
	}
	return parseIndicatorTypeVocabulary(value)
}

// indicatorTypeCopy is one place outside the vocabulary that restates the
// Indicator type set. An exact copy must hold the same set; a subset copy may
// name only members of it.
type indicatorTypeCopy struct {
	path    string
	pointer []string
	subset  bool
}

var indicatorTypeCopies = []indicatorTypeCopy{
	{path: "contracts/incident-bundles/indicators.row.v2.schema.json", pointer: []string{"properties", "indicator_type", "enum"}},
	{path: "contracts/incident-bundles/indicator_observations.row.v1.schema.json", pointer: []string{"properties", "parsed_indicator_type", "oneOf", "0", "enum"}},
	{path: "contracts/openapi-source/owners/module.indicators/openapi.json", pointer: []string{"components", "schemas", "IndicatorObservation", "properties", "parsed_indicator_type", "enum"}},
	{path: "contracts/openapi-source/owners/module.indicators/openapi.json", pointer: []string{"components", "schemas", "IndicatorObservationCreateRequest", "properties", "parsed_indicator_type", "enum"}},
	{path: "contracts/indicators/create-constraints.v2.json", pointer: []string{"hashForbiddenTypes"}, subset: true},
}

// indicatorDedupeKeyPattern is the bundle row pattern whose alternation names
// every Indicator type.
var indicatorDedupeKeyPattern = regexp.MustCompile(`^\^\(([a-z0-9_|]+)\):`)

// validateIndicatorsContractFamily proves that every other copy of the
// Indicator type set agrees with the vocabulary.
func validateIndicatorsContractFamily(root string) error {
	vocabulary, err := loadIndicatorTypeVocabulary(root)
	if err != nil {
		return err
	}
	documents := map[string]any{}
	load := func(path string) (any, error) {
		if document, ok := documents[path]; ok {
			return document, nil
		}
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		document, err := decodeContract(raw)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		documents[path] = document
		return document, nil
	}
	for _, restated := range indicatorTypeCopies {
		document, err := load(restated.path)
		if err != nil {
			return err
		}
		label := restated.path + "#/" + strings.Join(restated.pointer, "/")
		node, err := jsonPointerValue(document, restated.pointer)
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		values, err := indicatorTypeTokens(node, label)
		if err != nil {
			return err
		}
		if err := compareIndicatorTypes(vocabulary.IndicatorTypes, values, label, restated.subset); err != nil {
			return err
		}
	}
	bundle, err := load("contracts/incident-bundles/indicators.row.v2.schema.json")
	if err != nil {
		return err
	}
	const dedupeLabel = "contracts/incident-bundles/indicators.row.v2.schema.json#/properties/dedupe_key/pattern"
	pattern, err := jsonPointerValue(bundle, []string{"properties", "dedupe_key", "pattern"})
	if err != nil {
		return fmt.Errorf("%s: %w", dedupeLabel, err)
	}
	text, _ := pattern.(string)
	match := indicatorDedupeKeyPattern.FindStringSubmatch(text)
	if match == nil {
		return fmt.Errorf("%s must begin with an alternation of the Indicator types", dedupeLabel)
	}
	if err := compareIndicatorTypes(vocabulary.IndicatorTypes, strings.Split(match[1], "|"), dedupeLabel, false); err != nil {
		return err
	}
	algorithms, err := load("contracts/reference-packs/indicator_algorithms.v1.json")
	if err != nil {
		return err
	}
	const algorithmsLabel = "contracts/reference-packs/indicator_algorithms.v1.json#/policies"
	policies, err := objectArray(algorithms.(map[string]any)["policies"], algorithmsLabel)
	if err != nil {
		return err
	}
	referenced := make([]string, 0, len(policies))
	for index, policy := range policies {
		typeID, err := requiredString(policy, "indicator_type_id", fmt.Sprintf("%s/%d", algorithmsLabel, index))
		if err != nil {
			return err
		}
		referenced = append(referenced, typeID)
	}
	return compareIndicatorTypes(vocabulary.IndicatorTypes, referenced, algorithmsLabel+"/*/indicator_type_id", true)
}

func indicatorTypeTokens(node any, label string) ([]string, error) {
	items, ok := node.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an array", label)
	}
	values := make([]string, 0, len(items))
	for _, item := range items {
		if item == nil {
			// A nullable enum admits null beside the set.
			continue
		}
		text, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s must hold Indicator type strings", label)
		}
		values = append(values, text)
	}
	return values, nil
}

// compareIndicatorTypes fails when values name a type outside the set, or,
// for an exact copy, omit one. Order carries no meaning outside the
// vocabulary.
func compareIndicatorTypes(set, values []string, label string, subset bool) error {
	declared := stringSet(set...)
	named := stringSet(values...)
	var outside, missing []string
	for _, value := range values {
		if _, ok := declared[value]; !ok {
			outside = append(outside, value)
		}
	}
	if !subset {
		for _, value := range set {
			if _, ok := named[value]; !ok {
				missing = append(missing, value)
			}
		}
	}
	if len(outside) > 0 || len(missing) > 0 {
		return fmt.Errorf("%s differs from %s: outside the set [%s], missing [%s]",
			label, indicatorTypeVocabularyPath, strings.Join(outside, ", "), strings.Join(missing, ", "))
	}
	return nil
}

// jsonPointerValue follows object members and array indexes.
func jsonPointerValue(document any, pointer []string) (any, error) {
	node := document
	for _, step := range pointer {
		switch current := node.(type) {
		case map[string]any:
			next, ok := current[step]
			if !ok {
				return nil, fmt.Errorf("member %s is missing", step)
			}
			node = next
		case []any:
			index, err := strconv.Atoi(step)
			if err != nil || index < 0 || index >= len(current) {
				return nil, fmt.Errorf("index %s is out of range", step)
			}
			node = current[index]
		default:
			return nil, fmt.Errorf("cannot follow %s", step)
		}
	}
	return node, nil
}

// writeIndicatorTypesGo emits the Go Indicator type set from the vocabulary.
func writeIndicatorTypesGo(root string) error {
	vocabulary, err := loadIndicatorTypeVocabulary(root)
	if err != nil {
		return err
	}
	var buffer bytes.Buffer
	buffer.WriteString("// Code generated by tools/contractgen from " + indicatorTypeVocabularyPath + "; DO NOT EDIT.\n\n")
	buffer.WriteString("package contractindicators\n\n")
	buffer.WriteString("// IndicatorTypeFieldKey names the view field whose values IndicatorTypes closes.\n")
	fmt.Fprintf(&buffer, "const IndicatorTypeFieldKey = %s\n\n", strconv.Quote(vocabulary.FieldKey))
	buffer.WriteString("// IndicatorTypes is the closed Indicator type token set, in registry order.\n")
	buffer.WriteString("var IndicatorTypes = [...]string{\n")
	for _, indicatorType := range vocabulary.IndicatorTypes {
		fmt.Fprintf(&buffer, "\t%s,\n", strconv.Quote(indicatorType))
	}
	buffer.WriteString("}\n")
	formatted, err := format.Source(buffer.Bytes())
	if err != nil {
		return fmt.Errorf("format generated Indicator types: %w", err)
	}
	return stageGeneratedFile(filepath.Join(root, filepath.FromSlash(indicatorTypesGoOutput)), formatted, 0o644)
}
