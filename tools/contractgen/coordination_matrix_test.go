package main

import (
	"testing"
)

// TestCoordinationMatrixMatchesInspectorRegistry proves the Core 01
// REQ-01-674 matrix has one authored home: generation fails when the
// Inspector registry's coordination bindings and the Artifacts-owned matrix
// differ in either direction.
func TestCoordinationMatrixMatchesInspectorRegistry(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	matrix, err := loadCoordinationMatrix(root)
	if err != nil {
		t.Fatalf("the checked-in matrix must match the registry: %v", err)
	}
	for _, source := range matrix.Sources {
		if source.RecordType == "" || (source.RecordType == "artifact") == (source.ArtifactType == "") {
			t.Fatalf("source %s resolved to record type %q and artifact type %q", source.SourceViewSchemaID, source.RecordType, source.ArtifactType)
		}
	}

	t.Run("matrix admits a pair the registry does not offer", func(t *testing.T) {
		widened := matrix
		widened.Sources = append([]coordinationMatrixSource(nil), matrix.Sources...)
		last := &widened.Sources[len(widened.Sources)-1]
		last.TargetViewSchemaIDs = append(append([]string(nil), last.TargetViewSchemaIDs...), "cartulary.view.fixture.v1")
		err := validateCoordinationMatrixAgainstRegistry(widened, loadTestViewInspectorRegistry(t))
		requireErrorContains(t, err, "admitted but not offered ["+last.SourceViewSchemaID+" -> cartulary.view.fixture.v1], offered but not admitted []")
	})

	t.Run("registry offers a pair the matrix does not admit", func(t *testing.T) {
		registry := loadTestViewInspectorRegistry(t)
		var target string
		for index := range registry.Features {
			for bindingIndex := range registry.Features[index].Bindings {
				binding := &registry.Features[index].Bindings[bindingIndex]
				for _, raw := range binding.SeedBindings {
					if raw.(map[string]any)["target_input_key"] == matrix.InputKey && target == "" {
						target, _ = binding.RouteBinding["target_view_schema_id"].(string)
						binding.ViewSchemaIDs = append(append([]string(nil), binding.ViewSchemaIDs...), "cartulary.view.fixture.v1")
					}
				}
			}
		}
		err := validateCoordinationMatrixAgainstRegistry(matrix, registry)
		requireErrorContains(t, err, "offered but not admitted [cartulary.view.fixture.v1 -> "+target+"]")
	})

	t.Run("a coordination binding seeds only the source", func(t *testing.T) {
		registry := loadTestViewInspectorRegistry(t)
		for index := range registry.Features {
			for bindingIndex := range registry.Features[index].Bindings {
				binding := &registry.Features[index].Bindings[bindingIndex]
				if len(binding.SeedBindings) == 1 && binding.SeedBindings[0].(map[string]any)["target_input_key"] == matrix.InputKey {
					binding.SeedBindings = append(append([]any(nil), binding.SeedBindings...), map[string]any{
						"target_field_key": "comm_log.summary", "source": map[string]any{"kind": "selected_field_value", "source_field_key": "timeline.summary"},
					})
				}
			}
		}
		err := validateCoordinationMatrixAgainstRegistry(matrix, registry)
		requireErrorContains(t, err, "must declare exactly one seed: coordination.source_record_id from selected_record_id")
	})

	t.Run("every target declares the input", func(t *testing.T) {
		_, definitions, err := readViewSchemaDefinitions(root)
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]map[string]any{}
		for _, definition := range definitions {
			byID[definition["view_schema_id"].(string)] = definition
		}
		retargeted := coordinationMatrix{InputKey: matrix.InputKey, Sources: []coordinationMatrixSource{{
			SourceViewSchemaID: "cartulary.view.timeline.v2", TargetViewSchemaIDs: []string{"cartulary.view.hosts.v1"},
		}}}
		err = resolveCoordinationSources(&retargeted, byID)
		requireErrorContains(t, err, "targets cartulary.view.hosts.v1, which declares no create input coordination.source_record_id")
	})
}
