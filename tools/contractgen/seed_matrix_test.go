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
	matrix, err := loadSeedMatrix(root, coordinationMatrixSpec)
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
		widened.Sources = append([]seedMatrixSource(nil), matrix.Sources...)
		last := &widened.Sources[len(widened.Sources)-1]
		last.TargetViewSchemaIDs = append(append([]string(nil), last.TargetViewSchemaIDs...), "cartulary.view.fixture.v1")
		err := validateSeedMatrixAgainstRegistry(coordinationMatrixSpec, widened, loadTestViewInspectorRegistry(t))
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
		err := validateSeedMatrixAgainstRegistry(coordinationMatrixSpec, matrix, registry)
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
		err := validateSeedMatrixAgainstRegistry(coordinationMatrixSpec, matrix, registry)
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
		retargeted := seedMatrix{InputKey: matrix.InputKey, Sources: []seedMatrixSource{{
			SourceViewSchemaID: "cartulary.view.timeline.v2", TargetViewSchemaIDs: []string{"cartulary.view.hosts.v1"},
		}}}
		err = resolveSeedMatrixSources(coordinationMatrixSpec, &retargeted, byID)
		requireErrorContains(t, err, "targets cartulary.view.hosts.v1, which declares no create input coordination.source_record_id")
	})
}

// TestEvidenceAnchorMatrixResolvesAnchorSurfaces proves the Core 01
// REQ-01-713 anchor matrix names single-record-type surfaces and a target
// that declares the anchor input, and that generation fails when the
// Inspector registry's anchor bindings differ from it in either direction.
func TestEvidenceAnchorMatrixResolvesAnchorSurfaces(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	matrix, err := loadEvidenceAnchorMatrix(root)
	if err != nil {
		t.Fatalf("the checked-in anchor matrix must resolve: %v", err)
	}
	if matrix.InputKey != "evidence.anchor_record_id" {
		t.Fatalf("anchor input = %q", matrix.InputKey)
	}
	for _, source := range matrix.Sources {
		if source.RecordType == "" || source.ArtifactType != "" {
			t.Fatalf("anchor %s resolved to record type %q and artifact type %q", source.SourceViewSchemaID, source.RecordType, source.ArtifactType)
		}
	}

	t.Run("registry omits an anchor surface the matrix admits", func(t *testing.T) {
		registry := loadTestViewInspectorRegistry(t)
		removed := ""
		for index := range registry.Features {
			for bindingIndex := range registry.Features[index].Bindings {
				binding := &registry.Features[index].Bindings[bindingIndex]
				for _, raw := range binding.SeedBindings {
					if raw.(map[string]any)["target_input_key"] == matrix.InputKey && removed == "" {
						removed = binding.ViewSchemaIDs[len(binding.ViewSchemaIDs)-1]
						binding.ViewSchemaIDs = append([]string(nil), binding.ViewSchemaIDs[:len(binding.ViewSchemaIDs)-1]...)
					}
				}
			}
		}
		if removed == "" {
			t.Fatal("the registry declares no binding seeding the anchor")
		}
		err := validateSeedMatrixAgainstRegistry(evidenceAnchorMatrixSpec, matrix, registry)
		requireErrorContains(t, err, "admitted but not offered ["+removed+" -> cartulary.view.evidence.v1], offered but not admitted []")
	})

	t.Run("registry offers an anchor surface the matrix does not admit", func(t *testing.T) {
		registry := loadTestViewInspectorRegistry(t)
		for index := range registry.Features {
			for bindingIndex := range registry.Features[index].Bindings {
				binding := &registry.Features[index].Bindings[bindingIndex]
				for _, raw := range binding.SeedBindings {
					if raw.(map[string]any)["target_input_key"] == matrix.InputKey {
						binding.ViewSchemaIDs = append(append([]string(nil), binding.ViewSchemaIDs...), "cartulary.view.notes.v1")
					}
				}
			}
		}
		err := validateSeedMatrixAgainstRegistry(evidenceAnchorMatrixSpec, matrix, registry)
		requireErrorContains(t, err, "offered but not admitted [cartulary.view.notes.v1 -> cartulary.view.evidence.v1]")
	})

	t.Run("a document of another owner is rejected", func(t *testing.T) {
		_, err := parseSeedMatrix(evidenceAnchorMatrixSpec, map[string]any{
			"$schema": "https://json-schema.org/draft/2020-12/schema", "schema_id": evidenceAnchorMatrixSpec.SchemaID,
			"owner_id": "module.artifacts", "note": "n", "input_key": matrix.InputKey, "sources": []any{},
		})
		requireErrorContains(t, err, "owner_id must be module.evidence")
	})

	t.Run("an anchor target must declare the input", func(t *testing.T) {
		_, definitions, err := readViewSchemaDefinitions(root)
		if err != nil {
			t.Fatal(err)
		}
		byID := map[string]map[string]any{}
		for _, definition := range definitions {
			byID[definition["view_schema_id"].(string)] = definition
		}
		retargeted := seedMatrix{InputKey: matrix.InputKey, Sources: []seedMatrixSource{{
			SourceViewSchemaID: "cartulary.view.hosts.v1", TargetViewSchemaIDs: []string{"cartulary.view.notes.v1"},
		}}}
		err = resolveSeedMatrixSources(evidenceAnchorMatrixSpec, &retargeted, byID)
		requireErrorContains(t, err, "targets cartulary.view.notes.v1, which declares no create input evidence.anchor_record_id")
	})
}
