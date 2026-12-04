package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// TestValidateIndicatorsContractFamilyRejectsDivergentCopies proves that the
// Indicators-owned vocabulary is the one Indicator type set: generation fails
// when a bundle schema, the OpenAPI owner source or a reference-pack
// algorithm restates it differently.
func TestValidateIndicatorsContractFamilyRejectsDivergentCopies(t *testing.T) {
	ownerRoot, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateIndicatorsContractFamily(ownerRoot); err != nil {
		t.Fatalf("the checked-in copies must agree: %v", err)
	}
	const (
		bundleRow    = "contracts/incident-bundles/indicators.row.v2.schema.json"
		observations = "contracts/incident-bundles/indicator_observations.row.v1.schema.json"
		openAPI      = "contracts/openapi-source/owners/module.indicators/openapi.json"
		algorithms   = "contracts/reference-packs/indicator_algorithms.v1.json"
		constraints  = "contracts/indicators/create-constraints.v2.json"
	)
	inputs := []string{indicatorTypeVocabularyPath, bundleRow, observations, openAPI, algorithms, constraints}
	fixture := func(t *testing.T, path string, mutate func(map[string]any)) string {
		t.Helper()
		root := t.TempDir()
		for _, input := range inputs {
			//cartulary:reads contracts/indicators contracts/incident-bundles/indicators.row.v2.schema.json contracts/incident-bundles/indicator_observations.row.v1.schema.json contracts/openapi-source/owners/module.indicators/openapi.json contracts/reference-packs/indicator_algorithms.v1.json
			raw, err := os.ReadFile(filepath.Join(ownerRoot, filepath.FromSlash(input)))
			if err != nil {
				t.Fatal(err)
			}
			if input != path {
				target := filepath.Join(root, filepath.FromSlash(input))
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, raw, 0o644); err != nil {
					t.Fatal(err)
				}
				continue
			}
			document, err := decodeContract(raw)
			if err != nil {
				t.Fatal(err)
			}
			mutate(document.(map[string]any))
			writeJSONFile(t, filepath.Join(root, filepath.FromSlash(input)), document)
		}
		return root
	}
	property := func(document map[string]any, path ...string) map[string]any {
		node, err := jsonPointerValue(document, path)
		if err != nil {
			t.Fatal(err)
		}
		return node.(map[string]any)
	}
	for name, tc := range map[string]struct {
		path   string
		mutate func(map[string]any)
		want   string
	}{
		"vocabulary drops a type": {indicatorTypeVocabularyPath, func(document map[string]any) {
			types := document["indicator_types"].([]any)
			document["indicator_types"] = types[:len(types)-1]
		}, bundleRow + "#/properties/indicator_type/enum differs from contracts/indicators/indicator-types.v1.json: outside the set [text]"},
		"bundle schema adds a type": {bundleRow, func(document map[string]any) {
			field := property(document, "properties", "indicator_type")
			field["enum"] = append(field["enum"].([]any), "mac_addr")
		}, "outside the set [mac_addr], missing []"},
		"bundle dedupe key omits a type": {bundleRow, func(document map[string]any) {
			field := property(document, "properties", "dedupe_key")
			field["pattern"] = "^(ipv4_addr|ipv6_addr):[^\\u0000]+$"
		}, bundleRow + "#/properties/dedupe_key/pattern differs"},
		"observation schema omits a type": {observations, func(document map[string]any) {
			variant := property(document, "properties", "parsed_indicator_type", "oneOf", "0")
			variant["enum"] = variant["enum"].([]any)[1:]
		}, "missing [ipv4_addr]"},
		"OpenAPI enum omits a type": {openAPI, func(document map[string]any) {
			field := property(document, "components", "schemas", "IndicatorObservationCreateRequest", "properties", "parsed_indicator_type")
			field["enum"] = slices.DeleteFunc(slices.Clone(field["enum"].([]any)), func(value any) bool { return value == "url" })
		}, "IndicatorObservationCreateRequest/properties/parsed_indicator_type/enum differs"},
		"reference pack names an unknown type": {algorithms, func(document map[string]any) {
			policy := document["policies"].([]any)[0].(map[string]any)
			policy["indicator_type_id"] = "mac_addr"
		}, "indicator_algorithms.v1.json#/policies/*/indicator_type_id differs from contracts/indicators/indicator-types.v1.json: outside the set [mac_addr]"},
		"create constraints name an unknown type": {constraints, func(document map[string]any) {
			document["hashForbiddenTypes"] = []any{"mac_addr"}
		}, "create-constraints.v2.json#/hashForbiddenTypes differs"},
	} {
		t.Run(name, func(t *testing.T) {
			requireErrorContains(t, validateIndicatorsContractFamily(fixture(t, tc.path, tc.mutate)), tc.want)
		})
	}
}
