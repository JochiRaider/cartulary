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

// seedMatrixSpec describes one owner-declared matrix of a create-only input
// that names a record of another surface: which source surfaces may seed the
// input for which target surfaces. The owner's server admits exactly the
// matrix, and generation fails when the Inspector registry's bindings that
// seed the input offer a different set of pairs.
type seedMatrixSpec struct {
	File     string
	Path     string
	SchemaID string
	OwnerID  string
	// Requirement names the adopted requirement the matrix projects.
	Requirement string
	GoOutput    string
	GoPackage   string
	// InputConst, SourceType and SourcesVar name the generated Go identifiers.
	InputConst string
	SourceType string
	SourcesVar string
}

var coordinationMatrixSpec = seedMatrixSpec{
	File:        "coordination-matrix.v1.json",
	Path:        "contracts/artifacts/coordination-matrix.v1.json",
	SchemaID:    "cartulary.artifacts.coordination_matrix.v1",
	OwnerID:     "module.artifacts",
	Requirement: "Core 01 REQ-01-674",
	GoOutput:    "internal/gen/contractartifacts/coordination_matrix_gen.go",
	GoPackage:   "contractartifacts",
	InputConst:  "CoordinationSourceInputKey",
	SourceType:  "CoordinationSource",
	SourcesVar:  "CoordinationSources",
}

var evidenceAnchorMatrixSpec = seedMatrixSpec{
	File:        "anchor-matrix.v1.json",
	Path:        "contracts/evidence/anchor-matrix.v1.json",
	SchemaID:    "cartulary.evidence.anchor_matrix.v1",
	OwnerID:     "module.evidence",
	Requirement: "Core 01 REQ-01-713",
	GoOutput:    "internal/gen/contractevidence/anchor_matrix_gen.go",
	GoPackage:   "contractevidence",
	InputConst:  "AnchorInputKey",
	SourceType:  "AnchorSource",
	SourcesVar:  "AnchorSources",
}

var (
	seedMatrixKeys       = stringSet("$schema", "schema_id", "owner_id", "note", "input_key", "sources")
	seedMatrixSourceKeys = stringSet("source_view_schema_id", "target_view_schema_ids")
)

// seedMatrix is the parsed matrix: which target surfaces a record of each
// source surface may seed.
type seedMatrix struct {
	InputKey string
	Sources  []seedMatrixSource
}

type seedMatrixSource struct {
	SourceViewSchemaID  string
	TargetViewSchemaIDs []string
	// RecordType and ArtifactType identify the source surface's records. The
	// generator derives them from the source view-schema definition.
	RecordType   string
	ArtifactType string
}

type seedPair struct {
	source string
	target string
}

func parseSeedMatrix(spec seedMatrixSpec, value any) (seedMatrix, error) {
	label := spec.Path
	object, err := asObject(value, label)
	if err != nil {
		return seedMatrix{}, err
	}
	if err := requireAllowedKeys(object, seedMatrixKeys, label); err != nil {
		return seedMatrix{}, err
	}
	if err := requireDraftSchema(object, label); err != nil {
		return seedMatrix{}, err
	}
	if schemaID, err := requiredString(object, "schema_id", label); err != nil {
		return seedMatrix{}, err
	} else if schemaID != spec.SchemaID {
		return seedMatrix{}, fmt.Errorf("%s.schema_id must be %s", label, spec.SchemaID)
	}
	if ownerID, err := requiredString(object, "owner_id", label); err != nil {
		return seedMatrix{}, err
	} else if ownerID != spec.OwnerID {
		return seedMatrix{}, fmt.Errorf("%s.owner_id must be %s", label, spec.OwnerID)
	}
	if _, err := requiredString(object, "note", label); err != nil {
		return seedMatrix{}, err
	}
	inputKey, err := requiredString(object, "input_key", label)
	if err != nil {
		return seedMatrix{}, err
	}
	if !isInspectorFeatureKey(inputKey) || !strings.Contains(inputKey, ".") {
		return seedMatrix{}, fmt.Errorf("%s.input_key must be a dotted input key", label)
	}
	rows, err := objectArray(object["sources"], label+".sources")
	if err != nil {
		return seedMatrix{}, err
	}
	matrix := seedMatrix{InputKey: inputKey}
	seen := map[string]struct{}{}
	for index, row := range rows {
		rowLabel := fmt.Sprintf("%s.sources[%d]", label, index+1)
		if err := requireAllowedKeys(row, seedMatrixSourceKeys, rowLabel); err != nil {
			return seedMatrix{}, err
		}
		source, err := requiredString(row, "source_view_schema_id", rowLabel)
		if err != nil {
			return seedMatrix{}, err
		}
		if !isViewSchemaID(source) {
			return seedMatrix{}, fmt.Errorf("%s.source_view_schema_id must be a view schema id", rowLabel)
		}
		if _, duplicate := seen[source]; duplicate {
			return seedMatrix{}, fmt.Errorf("%s repeats source %s", rowLabel, source)
		}
		seen[source] = struct{}{}
		targets, err := stringArray(row["target_view_schema_ids"], rowLabel+".target_view_schema_ids", true)
		if err != nil {
			return seedMatrix{}, err
		}
		for _, target := range targets {
			if !isViewSchemaID(target) {
				return seedMatrix{}, fmt.Errorf("%s.target_view_schema_ids contains invalid view_schema_id %s", rowLabel, target)
			}
		}
		matrix.Sources = append(matrix.Sources, seedMatrixSource{SourceViewSchemaID: source, TargetViewSchemaIDs: targets})
	}
	return matrix, nil
}

// loadSeedMatrix reads the matrix, resolves each source surface's record
// identity, and proves that the Inspector registry offers exactly the
// matrix's pairs.
func loadSeedMatrix(root string, spec seedMatrixSpec) (seedMatrix, error) {
	matrix, err := loadResolvedSeedMatrix(root, spec)
	if err != nil {
		return seedMatrix{}, err
	}
	registry, err := loadViewInspectorRegistry(root)
	if err != nil {
		return seedMatrix{}, err
	}
	if err := validateSeedMatrixAgainstRegistry(spec, matrix, registry); err != nil {
		return seedMatrix{}, err
	}
	return matrix, nil
}

func loadResolvedSeedMatrix(root string, spec seedMatrixSpec) (seedMatrix, error) {
	//cartulary:reads contracts/artifacts/coordination-matrix.v1.json
	//cartulary:reads contracts/evidence/anchor-matrix.v1.json
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(spec.Path)))
	if err != nil {
		return seedMatrix{}, fmt.Errorf("read %s: %w", spec.Path, err)
	}
	value, err := decodeContract(raw)
	if err != nil {
		return seedMatrix{}, fmt.Errorf("decode %s: %w", spec.Path, err)
	}
	matrix, err := parseSeedMatrix(spec, value)
	if err != nil {
		return seedMatrix{}, err
	}
	_, definitions, err := readViewSchemaDefinitions(root)
	if err != nil {
		return seedMatrix{}, err
	}
	byID := map[string]map[string]any{}
	for _, definition := range definitions {
		viewSchemaID, _ := definition["view_schema_id"].(string)
		byID[viewSchemaID] = definition
	}
	if err := resolveSeedMatrixSources(spec, &matrix, byID); err != nil {
		return seedMatrix{}, err
	}
	return matrix, nil
}

// resolveSeedMatrixSources sets each source's record type and artifact
// subtype from its view-schema definition, and requires every target to
// declare the matrix's create input.
func resolveSeedMatrixSources(spec seedMatrixSpec, matrix *seedMatrix, definitions map[string]map[string]any) error {
	for index := range matrix.Sources {
		source := &matrix.Sources[index]
		label := fmt.Sprintf("%s source %s", spec.Path, source.SourceViewSchemaID)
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

// validateSeedMatrixAgainstRegistry fails when the registry's bindings that
// seed the matrix input offer a pair the matrix does not admit, or omit one
// it admits.
func validateSeedMatrixAgainstRegistry(spec seedMatrixSpec, matrix seedMatrix, registry viewInspectorRegistry) error {
	admitted := map[seedPair]struct{}{}
	for _, source := range matrix.Sources {
		for _, target := range source.TargetViewSchemaIDs {
			admitted[seedPair{source.SourceViewSchemaID, target}] = struct{}{}
		}
	}
	offered := map[seedPair]struct{}{}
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
				offered[seedPair{viewSchemaID, target}] = struct{}{}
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
		return fmt.Errorf("view Inspector registry bindings seeding %s differ from %s: admitted but not offered [%s], offered but not admitted [%s]",
			matrix.InputKey, spec.Path, strings.Join(missing, ", "), strings.Join(extra, ", "))
	}
	return nil
}

// writeSeedMatrixGo emits the matrix the owner's server validates against.
func writeSeedMatrixGo(root string, spec seedMatrixSpec, matrix seedMatrix) error {
	var buffer bytes.Buffer
	buffer.WriteString("// Code generated by tools/contractgen from " + spec.Path + "; DO NOT EDIT.\n\n")
	buffer.WriteString("package " + spec.GoPackage + "\n\n")
	fmt.Fprintf(&buffer, "// %s is the create-only input of the %s matrix.\n", spec.InputConst, spec.Requirement)
	fmt.Fprintf(&buffer, "const %s = %s\n\n", spec.InputConst, strconv.Quote(matrix.InputKey))
	fmt.Fprintf(&buffer, "// %s is one source surface of the %s matrix.\n", spec.SourceType, spec.Requirement)
	fmt.Fprintf(&buffer, "type %s struct {\n\tViewSchemaID string\n\tRecordType string\n", spec.SourceType)
	buffer.WriteString("\t// ArtifactType is the artifact subtype of an artifact-backed source, or empty.\n\tArtifactType string\n")
	buffer.WriteString("\tTargetViewSchemaIDs []string\n}\n\n")
	fmt.Fprintf(&buffer, "// %s is the exhaustive source/target matrix.\n", spec.SourcesVar)
	fmt.Fprintf(&buffer, "var %s = []%s{\n", spec.SourcesVar, spec.SourceType)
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
		return fmt.Errorf("format generated %s: %w", spec.GoOutput, err)
	}
	return stageGeneratedFile(filepath.Join(root, filepath.FromSlash(spec.GoOutput)), formatted, 0o644)
}

// writeSeedMatricesGo emits every owner-declared seed matrix.
func writeSeedMatricesGo(root string) error {
	coordination, err := loadSeedMatrix(root, coordinationMatrixSpec)
	if err != nil {
		return err
	}
	if err := writeSeedMatrixGo(root, coordinationMatrixSpec, coordination); err != nil {
		return err
	}
	anchors, err := loadEvidenceAnchorMatrix(root)
	if err != nil {
		return err
	}
	return writeSeedMatrixGo(root, evidenceAnchorMatrixSpec, anchors)
}

// loadEvidenceAnchorMatrix reads the Evidence anchor matrix and proves the
// registry offers exactly its anchor surfaces; every anchor surface reads one
// record type without an artifact subtype.
func loadEvidenceAnchorMatrix(root string) (seedMatrix, error) {
	matrix, err := loadSeedMatrix(root, evidenceAnchorMatrixSpec)
	if err != nil {
		return seedMatrix{}, err
	}
	for _, source := range matrix.Sources {
		if source.ArtifactType != "" {
			return seedMatrix{}, fmt.Errorf("%s source %s must not be an artifact-backed surface", evidenceAnchorMatrixSpec.Path, source.SourceViewSchemaID)
		}
	}
	return matrix, nil
}

// validateEvidenceContractInput admits the Evidence family's one authored
// contract.
func validateEvidenceContractInput(relativePath string, value any) error {
	if relativePath != evidenceAnchorMatrixSpec.File {
		return fmt.Errorf("unexpected Evidence contract artifact %s", relativePath)
	}
	_, err := parseSeedMatrix(evidenceAnchorMatrixSpec, value)
	return err
}

func validateEvidenceContractFamily(root string) error {
	_, err := loadEvidenceAnchorMatrix(root)
	return err
}
