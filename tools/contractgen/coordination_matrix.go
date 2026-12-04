package main

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	coordinationMatrixFile     = "coordination-matrix.v1.json"
	coordinationMatrixPath     = "contracts/artifacts/" + coordinationMatrixFile
	coordinationMatrixSchemaID = "cartulary.artifacts.coordination_matrix.v1"
	coordinationMatrixGoOutput = "internal/gen/contractartifacts/coordination_matrix_gen.go"
	artifactsOwnerID           = "module.artifacts"
)

var (
	coordinationMatrixKeys       = stringSet("$schema", "schema_id", "owner_id", "note", "input_key", "sources")
	coordinationMatrixSourceKeys = stringSet("source_view_schema_id", "target_view_schema_ids")
)

// coordinationMatrix is the Artifacts-owned Core 01 REQ-01-674 matrix: which
// target coordination surfaces a record of each source surface may seed.
type coordinationMatrix struct {
	InputKey string
	Sources  []coordinationMatrixSource
}

type coordinationMatrixSource struct {
	SourceViewSchemaID  string
	TargetViewSchemaIDs []string
	// RecordType and ArtifactType identify the source surface's records. The
	// generator derives them from the source view-schema definition.
	RecordType   string
	ArtifactType string
}

type coordinationPair struct {
	source string
	target string
}

func parseCoordinationMatrix(value any) (coordinationMatrix, error) {
	const label = coordinationMatrixPath
	object, err := asObject(value, label)
	if err != nil {
		return coordinationMatrix{}, err
	}
	if err := requireAllowedKeys(object, coordinationMatrixKeys, label); err != nil {
		return coordinationMatrix{}, err
	}
	if err := requireDraftSchema(object, label); err != nil {
		return coordinationMatrix{}, err
	}
	if schemaID, err := requiredString(object, "schema_id", label); err != nil {
		return coordinationMatrix{}, err
	} else if schemaID != coordinationMatrixSchemaID {
		return coordinationMatrix{}, fmt.Errorf("%s.schema_id must be %s", label, coordinationMatrixSchemaID)
	}
	if ownerID, err := requiredString(object, "owner_id", label); err != nil {
		return coordinationMatrix{}, err
	} else if ownerID != artifactsOwnerID {
		return coordinationMatrix{}, fmt.Errorf("%s.owner_id must be %s", label, artifactsOwnerID)
	}
	if _, err := requiredString(object, "note", label); err != nil {
		return coordinationMatrix{}, err
	}
	inputKey, err := requiredString(object, "input_key", label)
	if err != nil {
		return coordinationMatrix{}, err
	}
	if !isInspectorFeatureKey(inputKey) || !strings.Contains(inputKey, ".") {
		return coordinationMatrix{}, fmt.Errorf("%s.input_key must be a dotted input key", label)
	}
	rows, err := objectArray(object["sources"], label+".sources")
	if err != nil {
		return coordinationMatrix{}, err
	}
	matrix := coordinationMatrix{InputKey: inputKey}
	seen := map[string]struct{}{}
	for index, row := range rows {
		rowLabel := fmt.Sprintf("%s.sources[%d]", label, index+1)
		if err := requireAllowedKeys(row, coordinationMatrixSourceKeys, rowLabel); err != nil {
			return coordinationMatrix{}, err
		}
		source, err := requiredString(row, "source_view_schema_id", rowLabel)
		if err != nil {
			return coordinationMatrix{}, err
		}
		if !isViewSchemaID(source) {
			return coordinationMatrix{}, fmt.Errorf("%s.source_view_schema_id must be a view schema id", rowLabel)
		}
		if _, duplicate := seen[source]; duplicate {
			return coordinationMatrix{}, fmt.Errorf("%s repeats source %s", rowLabel, source)
		}
		seen[source] = struct{}{}
		targets, err := stringArray(row["target_view_schema_ids"], rowLabel+".target_view_schema_ids", true)
		if err != nil {
			return coordinationMatrix{}, err
		}
		for _, target := range targets {
			if !isViewSchemaID(target) {
				return coordinationMatrix{}, fmt.Errorf("%s.target_view_schema_ids contains invalid view_schema_id %s", rowLabel, target)
			}
		}
		matrix.Sources = append(matrix.Sources, coordinationMatrixSource{SourceViewSchemaID: source, TargetViewSchemaIDs: targets})
	}
	return matrix, nil
}

// loadCoordinationMatrix reads the matrix, resolves each source surface's
// record identity, and proves that the Inspector registry offers exactly the
// matrix's pairs.
func loadCoordinationMatrix(root string) (coordinationMatrix, error) {
	//cartulary:reads contracts/artifacts/coordination-matrix.v1.json
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(coordinationMatrixPath)))
	if err != nil {
		return coordinationMatrix{}, fmt.Errorf("read coordination matrix: %w", err)
	}
	value, err := decodeContract(raw)
	if err != nil {
		return coordinationMatrix{}, fmt.Errorf("decode %s: %w", coordinationMatrixPath, err)
	}
	matrix, err := parseCoordinationMatrix(value)
	if err != nil {
		return coordinationMatrix{}, err
	}
	_, definitions, err := readViewSchemaDefinitions(root)
	if err != nil {
		return coordinationMatrix{}, err
	}
	byID := map[string]map[string]any{}
	for _, definition := range definitions {
		viewSchemaID, _ := definition["view_schema_id"].(string)
		byID[viewSchemaID] = definition
	}
	if err := resolveCoordinationSources(&matrix, byID); err != nil {
		return coordinationMatrix{}, err
	}
	registry, err := loadViewInspectorRegistry(root)
	if err != nil {
		return coordinationMatrix{}, err
	}
	if err := validateCoordinationMatrixAgainstRegistry(matrix, registry); err != nil {
		return coordinationMatrix{}, err
	}
	return matrix, nil
}

// resolveCoordinationSources sets each source's record type and artifact
// subtype from its view-schema definition, and requires every target to
// declare the matrix's create input.
func resolveCoordinationSources(matrix *coordinationMatrix, definitions map[string]map[string]any) error {
	for index := range matrix.Sources {
		source := &matrix.Sources[index]
		label := fmt.Sprintf("%s source %s", coordinationMatrixPath, source.SourceViewSchemaID)
		definition, ok := definitions[source.SourceViewSchemaID]
		if !ok {
			return fmt.Errorf("%s is not a discovered view schema", label)
		}
		recordTypes, err := stringArray(definition["source_record_types"], label+".source_record_types", true)
		if err != nil {
			return err
		}
		if len(recordTypes) != 1 {
			return fmt.Errorf("%s must read exactly one record type to identify a source record", label)
		}
		source.RecordType = recordTypes[0]
		if filter, ok := definition["canonical_source_filter"].(map[string]any); ok {
			if filter["kind"] != "artifact_type" {
				return fmt.Errorf("%s has a canonical source filter the matrix cannot identify", label)
			}
			source.ArtifactType, _ = filter["value"].(string)
		}
		for _, target := range source.TargetViewSchemaIDs {
			targetDefinition, ok := definitions[target]
			if !ok {
				return fmt.Errorf("%s targets %s, which is not a discovered view schema", label, target)
			}
			if _, declared := collectInspectorViewFacts(targetDefinition).inputs[matrix.InputKey]; !declared {
				return fmt.Errorf("%s targets %s, which declares no create input %s", label, target, matrix.InputKey)
			}
		}
	}
	return nil
}

// validateCoordinationMatrixAgainstRegistry fails when the registry's
// bindings that seed the matrix input offer a pair the matrix does not admit,
// or omit one it admits.
func validateCoordinationMatrixAgainstRegistry(matrix coordinationMatrix, registry viewInspectorRegistry) error {
	admitted := map[coordinationPair]struct{}{}
	for _, source := range matrix.Sources {
		for _, target := range source.TargetViewSchemaIDs {
			admitted[coordinationPair{source.SourceViewSchemaID, target}] = struct{}{}
		}
	}
	offered := map[coordinationPair]struct{}{}
	for _, feature := range registry.Features {
		for bindingIndex, binding := range feature.Bindings {
			seedsInput := false
			for _, raw := range binding.SeedBindings {
				seed, _ := raw.(map[string]any)
				seedsInput = seedsInput || seed["target_input_key"] == matrix.InputKey
			}
			if !seedsInput {
				continue
			}
			label := fmt.Sprintf("view Inspector registry %s binding %d", feature.FeatureGroupKey, bindingIndex+1)
			seed, _ := binding.SeedBindings[0].(map[string]any)
			source, _ := seed["source"].(map[string]any)
			if len(binding.SeedBindings) != 1 || source["kind"] != "selected_record_id" {
				return fmt.Errorf("%s must declare exactly one seed: %s from selected_record_id", label, matrix.InputKey)
			}
			target, _ := binding.RouteBinding["target_view_schema_id"].(string)
			if binding.RouteBinding["kind"] != "view_row_create" || target == "" {
				return fmt.Errorf("%s seeds %s outside a view_row_create binding", label, matrix.InputKey)
			}
			for _, viewSchemaID := range binding.ViewSchemaIDs {
				offered[coordinationPair{viewSchemaID, target}] = struct{}{}
			}
		}
	}
	var missing, extra []string
	for pair := range admitted {
		if _, ok := offered[pair]; !ok {
			missing = append(missing, pair.source+" -> "+pair.target)
		}
	}
	for pair := range offered {
		if _, ok := admitted[pair]; !ok {
			extra = append(extra, pair.source+" -> "+pair.target)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 || len(extra) > 0 {
		return fmt.Errorf("view Inspector registry coordination bindings differ from %s: admitted but not offered [%s], offered but not admitted [%s]",
			coordinationMatrixPath, strings.Join(missing, ", "), strings.Join(extra, ", "))
	}
	return nil
}

// writeCoordinationMatrixGo emits the matrix the Artifacts server validates
// against.
func writeCoordinationMatrixGo(root string) error {
	matrix, err := loadCoordinationMatrix(root)
	if err != nil {
		return err
	}
	var buffer bytes.Buffer
	buffer.WriteString("// Code generated by tools/contractgen from " + coordinationMatrixPath + "; DO NOT EDIT.\n\n")
	buffer.WriteString("package contractartifacts\n\n")
	buffer.WriteString("// CoordinationSourceInputKey is the create-only input that names a coordination source.\n")
	fmt.Fprintf(&buffer, "const CoordinationSourceInputKey = %s\n\n", strconv.Quote(matrix.InputKey))
	buffer.WriteString("// CoordinationSource is one source surface of the Core 01 REQ-01-674 matrix.\n")
	buffer.WriteString("type CoordinationSource struct {\n\tViewSchemaID string\n\tRecordType string\n")
	buffer.WriteString("\t// ArtifactType is the artifact subtype of an artifact-backed source, or empty.\n\tArtifactType string\n")
	buffer.WriteString("\tTargetViewSchemaIDs []string\n}\n\n")
	buffer.WriteString("// CoordinationSources is the exhaustive source/target matrix.\n")
	buffer.WriteString("var CoordinationSources = []CoordinationSource{\n")
	for _, source := range matrix.Sources {
		fmt.Fprintf(&buffer, "\t{ViewSchemaID: %s, RecordType: %s, ArtifactType: %s, TargetViewSchemaIDs: []string{",
			strconv.Quote(source.SourceViewSchemaID), strconv.Quote(source.RecordType), strconv.Quote(source.ArtifactType))
		for index, target := range source.TargetViewSchemaIDs {
			if index > 0 {
				buffer.WriteString(", ")
			}
			buffer.WriteString(strconv.Quote(target))
		}
		buffer.WriteString("}},\n")
	}
	buffer.WriteString("}\n")
	formatted, err := format.Source(buffer.Bytes())
	if err != nil {
		return fmt.Errorf("format generated coordination matrix: %w", err)
	}
	return stageGeneratedFile(filepath.Join(root, filepath.FromSlash(coordinationMatrixGoOutput)), formatted, 0o644)
}
