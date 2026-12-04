package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// viewSchemaDefinitionSchemaID names an authored view-schema definition:
	// every view-schema member except inspector_config.
	viewSchemaDefinitionSchemaID = "cartulary.view_schema_definition.v1"
	// composedViewSchemaSchemaID names the complete view schema the generator
	// emits and the runtime serves.
	composedViewSchemaSchemaID = "cartulary.view_schema_source.v1"

	optionalSurfaceStatus = "standardized_optional_workbook_surface"
)

// composedViewSchemaFamily is the view-schema family after composition.
type composedViewSchemaFamily struct {
	// byPath holds each emitted view schema by its repository-relative
	// definition path.
	byPath map[string]map[string]any
}

// loadComposedViewSchemaFamily reads the authored view-schema index and
// definitions, checks them against each other and against the Inspector
// registry, and composes every emitted view schema. It is the one path from
// authored view-schema inputs to emitted view schemas.
func loadComposedViewSchemaFamily(root string) (composedViewSchemaFamily, error) {
	registry, err := loadViewInspectorRegistry(root)
	if err != nil {
		return composedViewSchemaFamily{}, err
	}
	index, definitions, err := readViewSchemaDefinitions(root)
	if err != nil {
		return composedViewSchemaFamily{}, err
	}
	present, err := validateViewSchemaIndex(index, definitions, registry)
	if err != nil {
		return composedViewSchemaFamily{}, err
	}
	facts := map[string]inspectorViewFacts{}
	for _, definition := range definitions {
		viewSchemaID, _ := definition["view_schema_id"].(string)
		facts[viewSchemaID] = collectInspectorViewFacts(definition)
	}
	composed, err := composeViewSchemas(registry, definitions, present, facts)
	if err != nil {
		return composedViewSchemaFamily{}, err
	}
	closure, err := loadRecordContextClosure(root, facts)
	if err != nil {
		return composedViewSchemaFamily{}, err
	}
	if err := validateRecordContextEntryClosure(registry, closure); err != nil {
		return composedViewSchemaFamily{}, err
	}
	return composedViewSchemaFamily{byPath: composed}, nil
}

// loadRecordContextClosure reads the facts outside the registry that Core 01
// REQ-01-711 checks a record-context entry against: each profile's declared
// route families and workspaces, the Import view targets, the owners' typed
// entry-target declarations and the typed closed token sets.
func loadRecordContextClosure(root string, facts map[string]inspectorViewFacts) (recordContextClosure, error) {
	fragments, err := loadProfileFragmentFacts(root)
	if err != nil {
		return recordContextClosure{}, err
	}
	importTargets, err := loadImportViewTargets(root)
	if err != nil {
		return recordContextClosure{}, err
	}
	indicatorTypes, err := loadIndicatorTypeVocabulary(root)
	if err != nil {
		return recordContextClosure{}, err
	}
	networkFlowTargets, err := loadNetworkFlowEntryTargets(root)
	if err != nil {
		return recordContextClosure{}, err
	}
	return recordContextClosure{
		views:           facts,
		routeFamilies:   fragments.routeFamilies,
		workspaces:      fragments.workspaces,
		entryTargets:    networkFlowTargets.entryTargetsByWorkspace(),
		importTargets:   importTargets,
		closedTokenSets: map[string][]string{indicatorTypes.FieldKey: indicatorTypes.IndicatorTypes},
	}, nil
}

// readViewSchemaDefinitions decodes the view-schema index and every authored
// definition, keyed by repository-relative path.
func readViewSchemaDefinitions(root string) (map[string]any, map[string]map[string]any, error) {
	//cartulary:reads contracts/view-schemas
	baseDir := filepath.Join(root, "contracts", "view-schemas")
	contractRoot, err := os.OpenRoot(baseDir)
	if err != nil {
		return nil, nil, fmt.Errorf("open view schema root: %w", err)
	}
	defer contractRoot.Close()

	rawIndex, err := contractRoot.ReadFile("index.json")
	if err != nil {
		return nil, nil, fmt.Errorf("read view schema index: %w", err)
	}
	indexValue, err := decodeContract(rawIndex)
	if err != nil {
		return nil, nil, fmt.Errorf("decode view schema index: %w", err)
	}
	if err := validateViewSchemaIndexShape(indexValue, "contracts/view-schemas/index.json"); err != nil {
		return nil, nil, err
	}
	index, err := asObject(indexValue, "contracts/view-schemas/index.json")
	if err != nil {
		return nil, nil, err
	}

	definitions := map[string]map[string]any{}
	if err := filepath.WalkDir(baseDir, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || entry.Name() == "index.json" || !strings.HasSuffix(entry.Name(), ".json") {
			return nil
		}
		relToBase, err := filepath.Rel(baseDir, path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		raw, err := contractRoot.ReadFile(relToBase)
		if err != nil {
			return err
		}
		decoded, err := decodeContract(raw)
		if err != nil {
			return err
		}
		if err := validateViewSchemaDefinitionShape(decoded, filepath.ToSlash(relToBase)); err != nil {
			return err
		}
		definitions[filepath.ToSlash(rel)] = decoded.(map[string]any)
		return nil
	}); err != nil {
		return nil, nil, fmt.Errorf("collect view schemas: %w", err)
	}
	return index, definitions, nil
}

// validateViewSchemaIndex ties the index to the definitions and to the
// registry's optional surfaces. It returns the view schemas the distribution
// implements: exactly those the index lists.
func validateViewSchemaIndex(
	index map[string]any,
	definitions map[string]map[string]any,
	registry viewInspectorRegistry,
) (map[string]struct{}, error) {
	entries, err := objectArray(index["view_schemas"], "view_schemas")
	if err != nil {
		return nil, err
	}
	optional := stringSet(registry.OptionalViewSchemaIDs...)
	present := map[string]struct{}{}
	indexed := map[string]string{}
	for entryIndex, entry := range entries {
		label := fmt.Sprintf("view_schemas[%d]", entryIndex+1)
		artifactPath, err := requiredString(entry, "artifact_path", label)
		if err != nil {
			return nil, err
		}
		schema, ok := definitions[artifactPath]
		if !ok {
			return nil, fmt.Errorf("%s.artifact_path references missing artifact %s", label, artifactPath)
		}
		viewSchemaID, err := requiredString(entry, "view_schema_id", label)
		if err != nil {
			return nil, err
		}
		if previous, exists := indexed[viewSchemaID]; exists {
			return nil, fmt.Errorf("duplicate view schema index id %s in %s and %s", viewSchemaID, previous, artifactPath)
		}
		indexed[viewSchemaID] = artifactPath
		present[viewSchemaID] = struct{}{}
		if schemaID, err := requiredString(schema, "view_schema_id", artifactPath); err != nil {
			return nil, err
		} else if schemaID != viewSchemaID {
			return nil, fmt.Errorf("%s.view_schema_id must match %s", label, artifactPath)
		}
		status, err := requiredString(entry, "surface_status", label)
		if err != nil {
			return nil, err
		}
		if _, isOptional := optional[viewSchemaID]; isOptional != (status == optionalSurfaceStatus) {
			return nil, fmt.Errorf("%s.surface_status %s disagrees with the Inspector registry's optional surfaces for %s", label, status, viewSchemaID)
		}
		for _, key := range []string{"title", "surface_kind"} {
			indexValue, err := requiredString(entry, key, label)
			if err != nil {
				return nil, err
			}
			schemaValue, err := requiredString(schema, key, artifactPath)
			if err != nil {
				return nil, err
			}
			if indexValue != schemaValue {
				return nil, fmt.Errorf("%s.%s must match %s.%s", label, key, artifactPath, key)
			}
		}
		for _, key := range []string{"source_record_types", "required_reference_pack_keys"} {
			indexValues, err := stringArray(entry[key], label+"."+key, key == "source_record_types")
			if err != nil {
				return nil, err
			}
			schemaValues, err := stringArray(schema[key], artifactPath+"."+key, key == "source_record_types")
			if err != nil {
				return nil, err
			}
			if strings.Join(indexValues, "\x00") != strings.Join(schemaValues, "\x00") {
				return nil, fmt.Errorf("%s.%s must match %s.%s", label, key, artifactPath, key)
			}
		}
	}
	if len(indexed) != len(definitions) {
		missing := make([]string, 0, len(definitions))
		for path, schema := range definitions {
			id, _ := requiredString(schema, "view_schema_id", path)
			if _, ok := indexed[id]; !ok {
				missing = append(missing, path)
			}
		}
		sort.Strings(missing)
		return nil, fmt.Errorf("view schema index missing artifacts: %s", strings.Join(missing, ", "))
	}
	return present, nil
}

// composeViewSchemas emits every present view schema: its definition with the
// composed schema identifier and the inspector_config the registry projects.
func composeViewSchemas(
	registry viewInspectorRegistry,
	definitions map[string]map[string]any,
	present map[string]struct{},
	facts map[string]inspectorViewFacts,
) (map[string]map[string]any, error) {
	if err := validateRegistrySurfaces(registry, present); err != nil {
		return nil, err
	}
	composed := make(map[string]map[string]any, len(definitions))
	paths := make([]string, 0, len(definitions))
	for path := range definitions {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		definition := definitions[path]
		viewSchemaID, _ := definition["view_schema_id"].(string)
		config, groups, panelIDs := composeInspectorConfig(registry, viewSchemaID, present)
		schema := make(map[string]any, len(definition)+1)
		for key, value := range definition {
			schema[key] = value
		}
		schema["schema_id"] = composedViewSchemaSchemaID
		schema["inspector_config"] = config
		if err := validateComposedViewSchemaShape(schema, path); err != nil {
			return nil, err
		}
		if err := validateInspectorConfigStructure(groups, panelIDs, viewSchemaID, facts); err != nil {
			return nil, err
		}
		composed[path] = schema
	}
	return composed, nil
}

// validateRegistrySurfaces requires every present view schema to carry
// registry rows, and every surface the registry names to be present unless it
// is a standardized optional surface this distribution omits.
func validateRegistrySurfaces(registry viewInspectorRegistry, present map[string]struct{}) error {
	optional := stringSet(registry.OptionalViewSchemaIDs...)
	registered := map[string]struct{}{}
	for _, feature := range registry.Features {
		for _, binding := range feature.Bindings {
			for _, viewSchemaID := range binding.ViewSchemaIDs {
				registered[viewSchemaID] = struct{}{}
			}
		}
	}
	for _, viewSchemaID := range sortedKeys(registered) {
		_, isPresent := present[viewSchemaID]
		_, isOptional := optional[viewSchemaID]
		if !isPresent && !isOptional {
			return fmt.Errorf("view Inspector registry names %s, which is not a discovered view schema", viewSchemaID)
		}
	}
	for _, viewSchemaID := range sortedKeys(present) {
		if _, ok := registered[viewSchemaID]; !ok {
			return fmt.Errorf("view Inspector registry missing %s", viewSchemaID)
		}
	}
	return nil
}

// composeInspectorConfig projects the inspector_config_v1 of one present
// surface: the registry's fixed members, the surface's feature groups in
// key-table order, and the panels those groups use in panel order. A
// view_row_create group whose target is an omitted optional surface is
// omitted, per Core 01 §7.4.1A.
func composeInspectorConfig(
	registry viewInspectorRegistry,
	viewSchemaID string,
	present map[string]struct{},
) (map[string]any, []map[string]any, []string) {
	optional := stringSet(registry.OptionalViewSchemaIDs...)
	groups := []map[string]any{}
	usedPanels := map[string]struct{}{}
	for _, group := range expectedInspectorGroups(registry, viewSchemaID) {
		route := group["route_binding"].(map[string]any)
		if target, ok := route["target_view_schema_id"].(string); ok && route["kind"] == "view_row_create" {
			_, isPresent := present[target]
			_, isOptional := optional[target]
			if !isPresent && isOptional {
				continue
			}
		}
		groups = append(groups, group)
		usedPanels[group["panel_id"].(string)] = struct{}{}
	}
	panels := []any{}
	panelIDs := []string{}
	for _, panel := range registry.Vocabularies.Panels {
		if _, used := usedPanels[panel.PanelID]; !used {
			continue
		}
		panels = append(panels, map[string]any{"panel_id": panel.PanelID, "label": panel.Label})
		panelIDs = append(panelIDs, panel.PanelID)
	}
	featureGroups := make([]any, 0, len(groups))
	for _, group := range groups {
		featureGroups = append(featureGroups, group)
	}
	defaults := registry.InspectorConfigDefaults
	config := map[string]any{
		"inspector_config_schema_id":   defaults.InspectorConfigSchemaID,
		"view_schema_id":               viewSchemaID,
		"default_open":                 defaults.DefaultOpen,
		"subject_binding":              map[string]any{"kind": defaults.SubjectBinding.Kind},
		"no_row_state":                 defaults.NoRowState,
		"unsupported_feature_behavior": defaults.UnsupportedFeatureBehavior,
		"panels":                       panels,
		"feature_groups":               featureGroups,
	}
	return config, groups, panelIDs
}

func sortedKeys(set map[string]struct{}) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
