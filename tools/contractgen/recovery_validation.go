package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dlclark/regexp2"
	jsonschema "github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	recoveryRegistrySchemaID           = "cartulary.recovery_contract_registry.v2"
	recoveryCatalogSchemaID            = "cartulary.recovery_state_catalog.v3"
	recoveryGenerationRegistrySchemaID = "cartulary.recovery_generation_registry.v1"
)

var (
	recoveryRegistryKeys = stringSet(
		"$schema",
		"schema_id",
		"canonicalization",
		"current_schema_ids",
		"codec_schemas",
		"limits",
		"schemas",
		"canonical_fixtures",
	)
	recoverySchemaIDsByPath = map[string]string{
		"recovery-target-state.v1.schema.json":                           "cartulary.recovery_target_state.v1",
		"extension-postgres-binding-proof.v1.schema.json":                "cartulary.extension_postgres_binding_proof.v1",
		"portable-restore-intent.v1.schema.json":                         "cartulary.portable_restore_intent.v1",
		"operator-recovery-progress.v2.schema.json":                      "cartulary.operator_recovery_progress.v2",
		"operator-recovery-result.v2.schema.json":                        "cartulary.operator_recovery_result.v2",
		"recovery-transfer-manifest.v1.schema.json":                      "cartulary.recovery_transfer_manifest.v1",
		"common.v2.schema.json":                                          "cartulary.recovery_common.v2",
		"backup-artifact-envelope.v3.schema.json":                        "cartulary.backup_artifact_envelope.v3",
		"backup-integrity-manifest.v4.schema.json":                       "cartulary.backup_integrity_manifest.v4",
		"graph-projection-restore-implementation-binding.v9.schema.json": "cartulary.graph_projection_restore_implementation_binding.v9",
		"graph-projection-restore-rebuild-result.v6.schema.json":         "cartulary.graph_projection_restore_rebuild_result.v6",
		"graph-projection-restore-source-registry.v6.schema.json":        "cartulary.graph_projection_restore_source_registry.v6",
		"object-store-backup-manifest.v2.schema.json":                    "cartulary.object_store_backup_manifest.v2",
		"object-store-backup-summary.v2.schema.json":                     "cartulary.object_store_backup_summary.v2",
		"operator-recovery-audit-summary.v3.schema.json":                 "cartulary.operator_recovery_audit_summary.v3",
		"operator-recovery-journal-payload.v7.schema.json":               "cartulary.operator_recovery_journal_payload.v7",
		"postgres-snapshot-artifact.v3.schema.json":                      "cartulary.postgres_snapshot_artifact.v3",
		"postgres-snapshot-unit.v1.schema.json":                          "cartulary.postgres_snapshot_unit.v1",
		"recovery-generation-registry.v1.schema.json":                    recoveryGenerationRegistrySchemaID,
		"recovery-state-catalog.v3.schema.json":                          recoveryCatalogSchemaID,
		"recovery-state-contribution.v1.schema.json":                     "cartulary.recovery_state_contribution.v1",
		"restore-target-marker.v5.schema.json":                           "cartulary.restore_target_marker.v5",
		"restore-verification.v5.schema.json":                            "cartulary.restore_verification.v5",
		"restore-workbook-probe-registration.v1.schema.json":             "cartulary.restore_workbook_probe_registration.v1",
	}
	recoveryFixtureIDsByPath = map[string]string{
		"fixtures/recovery-target-state.v1.json":                           "cartulary.recovery_target_state.v1",
		"fixtures/portable-restore-intent.v1.json":                         "cartulary.portable_restore_intent.v1",
		"fixtures/operator-recovery-progress.v2.json":                      "cartulary.operator_recovery_progress.v2",
		"fixtures/operator-recovery-result.v2.json":                        "cartulary.operator_recovery_result.v2",
		"fixtures/recovery-transfer-manifest.v1.json":                      "cartulary.recovery_transfer_manifest.v1",
		"fixtures/backup-artifact-envelope.v3.json":                        "cartulary.backup_artifact_envelope.v3",
		"fixtures/backup-integrity-manifest.v4.json":                       "cartulary.backup_integrity_manifest.v4",
		"fixtures/graph-projection-restore-implementation-binding.v9.json": "cartulary.graph_projection_restore_implementation_binding.v9",
		"fixtures/graph-projection-restore-rebuild-result.v6.json":         "cartulary.graph_projection_restore_rebuild_result.v6",
		"fixtures/graph-projection-restore-source-registry.v6.json":        "cartulary.graph_projection_restore_source_registry.v6",
		"fixtures/object-store-backup-manifest.v2.json":                    "cartulary.object_store_backup_manifest.v2",
		"fixtures/object-store-backup-summary.v2.json":                     "cartulary.object_store_backup_summary.v2",
		"fixtures/operator-recovery-audit-summary.v3.json":                 "cartulary.operator_recovery_audit_summary.v3",
		"fixtures/operator-recovery-journal-payload.v7.json":               "cartulary.operator_recovery_journal_payload.v7",
		"fixtures/postgres-snapshot-artifact.v3.json":                      "cartulary.postgres_snapshot_artifact.v3",
		"fixtures/postgres-snapshot-unit.v1.json":                          "cartulary.postgres_snapshot_unit.v1",
		"fixtures/recovery-generation-registry.v1.json":                    recoveryGenerationRegistrySchemaID,
		"fixtures/recovery-state-catalog.v3.json":                          recoveryCatalogSchemaID,
		"fixtures/recovery-state-contribution.v1.json":                     "cartulary.recovery_state_contribution.v1",
		"fixtures/restore-target-marker.v5.json":                           "cartulary.restore_target_marker.v5",
		"fixtures/restore-verification.v5.json":                            "cartulary.restore_verification.v5",
		"fixtures/restore-workbook-probe-registration.v1.json":             "cartulary.restore_workbook_probe_registration.v1",
	}
	createTablePattern = regexp.MustCompile(`(?i)\bCREATE\s+TABLE(?:\s+IF\s+NOT\s+EXISTS)?\s+(?:public\.)?([a-z][a-z0-9_]*)`)
	dropTablePattern   = regexp.MustCompile(`(?i)\bDROP\s+TABLE(?:\s+IF\s+EXISTS)?\s+(?:public\.)?([a-z][a-z0-9_]*)`)
)

func validateRecoveryContractInput(relativePath string, value any) error {
	switch {
	case relativePath == "index.json":
		return validateRecoveryRegistry(value)
	case strings.HasSuffix(relativePath, ".schema.json"):
		expectedID, ok := recoverySchemaIDsByPath[relativePath]
		if !ok {
			return fmt.Errorf("unexpected recovery schema %s", relativePath)
		}
		object, err := asObject(value, "contracts/recovery/"+relativePath)
		if err != nil {
			return err
		}
		if err := requireDraftSchema(object, "contracts/recovery/"+relativePath); err != nil {
			return err
		}
		actualID, err := requiredString(object, "$id", "contracts/recovery/"+relativePath)
		if err != nil {
			return err
		}
		if actualID != expectedID {
			return fmt.Errorf("contracts/recovery/%s.$id must be %s", relativePath, expectedID)
		}
		return nil
	case strings.HasPrefix(relativePath, "fixtures/"):
		expectedID, ok := recoveryFixtureIDsByPath[relativePath]
		if !ok {
			return fmt.Errorf("unexpected recovery fixture %s", relativePath)
		}
		object, err := asObject(value, "contracts/recovery/"+relativePath)
		if err != nil {
			return err
		}
		actualID, err := requiredString(object, "schema_id", "contracts/recovery/"+relativePath)
		if err != nil {
			return err
		}
		if actualID != expectedID {
			return fmt.Errorf("contracts/recovery/%s.schema_id must be %s", relativePath, expectedID)
		}
		return nil
	default:
		return fmt.Errorf("unexpected recovery artifact %s", relativePath)
	}
}

func validateRecoveryRegistry(value any) error {
	object, err := asObject(value, "contracts/recovery/index.json")
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(object, recoveryRegistryKeys, "contracts/recovery/index.json"); err != nil {
		return err
	}
	if err := requireDraftSchema(object, "contracts/recovery/index.json"); err != nil {
		return err
	}
	schemaID, err := requiredString(object, "schema_id", "contracts/recovery/index.json")
	if err != nil {
		return err
	}
	if schemaID != recoveryRegistrySchemaID {
		return fmt.Errorf("contracts/recovery/index.json.schema_id must be %s", recoveryRegistrySchemaID)
	}
	canonicalization, err := requiredString(object, "canonicalization", "contracts/recovery/index.json")
	if err != nil {
		return err
	}
	if canonicalization != "cartulary.recovery_canonical_json.v1" {
		return fmt.Errorf("contracts/recovery/index.json.canonicalization is unsupported")
	}
	for _, field := range []string{
		"current_schema_ids",
		"schemas",
		"canonical_fixtures",
	} {
		values, err := stringArray(object[field], "contracts/recovery/index.json."+field, true)
		if err != nil {
			return err
		}
		if err := requireSortedUniqueStrings(values, "contracts/recovery/index.json."+field); err != nil {
			return err
		}
	}
	if _, err := asObject(object["limits"], "contracts/recovery/index.json.limits"); err != nil {
		return err
	}
	_, err = requiredRecoveryCodecSchemas(object)
	return err
}

func requireSortedUniqueStrings(values []string, label string) error {
	for index := 1; index < len(values); index++ {
		if values[index-1] >= values[index] {
			return fmt.Errorf("%s must be unique and sorted by ascending UTF-8 bytes", label)
		}
	}
	return nil
}

func validateRecoveryContractFamily(root string) error {
	base := filepath.Join(root, "contracts", "recovery")
	registry, err := readRecoveryObject(base, "index.json")
	if err != nil {
		return err
	}
	if err := validateRecoveryRegistry(registry); err != nil {
		return err
	}
	if err := validateRecoveryRegistryPaths(base, registry); err != nil {
		return err
	}
	if err := validateRecoverySnapshotSchemaBounds(base, registry); err != nil {
		return err
	}
	if err := validateGraphProjectionRestoreContracts(base); err != nil {
		return err
	}
	if err := validateRecoveryGenerationRegistry(base); err != nil {
		return err
	}
	if err := validateRecoveryFixtureSchemas(base); err != nil {
		return err
	}
	catalog, err := readRecoveryObject(base, "fixtures/recovery-state-catalog.v3.json")
	if err != nil {
		return err
	}
	requiredTables, err := validateRecoveryCatalog(root, catalog)
	if err != nil {
		return err
	}
	snapshot, err := readRecoveryObject(base, "fixtures/postgres-snapshot-artifact.v3.json")
	if err != nil {
		return err
	}
	return validateRecoverySnapshotFixture(snapshot, requiredTables)
}

// validateRecoveryFixtureSchemas validates every canonical fixture against the
// schema its schema_id names, so a schema cannot drift from its example.
// Patterns use the ECMA-262 dialect that JSON Schema specifies.
func validateRecoveryFixtureSchemas(base string) error {
	const resourceBase = "https://recovery.invalid/"
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(jsonschema.SchemeURLLoader{})
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	compiler.UseRegexpEngine(func(pattern string) (jsonschema.Regexp, error) {
		expression, err := regexp2.Compile(pattern, regexp2.ECMAScript)
		if err != nil {
			return nil, err
		}
		expression.MatchTimeout = time.Second
		return ecmaSchemaRegexp{expression}, nil
	})
	schemaPaths := make(map[string]string, len(recoverySchemaIDsByPath))
	for path, schemaID := range recoverySchemaIDsByPath {
		schema, err := readRecoveryObject(base, path)
		if err != nil {
			return err
		}
		if err := compiler.AddResource(resourceBase+path, schema); err != nil {
			return fmt.Errorf("contracts/recovery/%s is not a schema resource: %w", path, err)
		}
		schemaPaths[schemaID] = path
	}
	fixturePaths := make([]string, 0, len(recoveryFixtureIDsByPath))
	for path := range recoveryFixtureIDsByPath {
		fixturePaths = append(fixturePaths, path)
	}
	sort.Strings(fixturePaths)
	for _, path := range fixturePaths {
		schemaPath, ok := schemaPaths[recoveryFixtureIDsByPath[path]]
		if !ok {
			return fmt.Errorf("contracts/recovery/%s names no Recovery schema", path)
		}
		schema, err := compiler.Compile(resourceBase + schemaPath)
		if err != nil {
			return fmt.Errorf("compile contracts/recovery/%s: %w", schemaPath, err)
		}
		fixture, err := readRecoveryObject(base, path)
		if err != nil {
			return err
		}
		if err := schema.Validate(fixture); err != nil {
			return fmt.Errorf("contracts/recovery/%s does not satisfy contracts/recovery/%s: %v", path, schemaPath, err)
		}
	}
	return nil
}

type ecmaSchemaRegexp struct{ *regexp2.Regexp }

func (expression ecmaSchemaRegexp) MatchString(value string) bool {
	matched, err := expression.Regexp.MatchString(value)
	return err == nil && matched
}

func validateRecoveryGenerationRegistry(base string) error {
	registry, err := readRecoveryObject(base, "fixtures/recovery-generation-registry.v1.json")
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(registry, stringSet("schema_id", "generations"), "Recovery generation registry"); err != nil {
		return err
	}
	if registry["schema_id"] != recoveryGenerationRegistrySchemaID {
		return fmt.Errorf("recovery generation registry has the wrong schema_id")
	}
	generations, err := objectArray(registry["generations"], "Recovery generation registry generations")
	if err != nil {
		return err
	}
	if len(generations) != 1 {
		return fmt.Errorf("recovery generation registry must contain exactly one current generation")
	}
	generation := generations[0]
	label := "Recovery generation registry generations[1]"
	if err := requireAllowedKeys(generation, stringSet("generation_id", "catalog", "codec_registry", "graph"), label); err != nil {
		return err
	}
	// The authored registry names the opaque generation identity. Codec and
	// artifact bindings below establish current compatibility.
	if _, err := requiredString(generation, "generation_id", label); err != nil {
		return err
	}
	catalog, err := asObject(generation["catalog"], label+".catalog")
	if err != nil {
		return err
	}
	catalogDigest, err := validateRecoveryGenerationCatalogBinding(
		base,
		catalog,
		"fixtures/recovery-state-catalog.v3.json",
		label+".catalog",
	)
	if err != nil {
		return err
	}
	codecs, err := asObject(generation["codec_registry"], label+".codec_registry")
	if err != nil {
		return err
	}
	requiredCodecs, err := resolveRecoveryCodecSchemas(base)
	if err != nil {
		return err
	}
	if _, err := validateRecoveryGenerationCodecBinding(codecs, requiredCodecs, label+".codec_registry"); err != nil {
		return err
	}
	graph, err := asObject(generation["graph"], label+".graph")
	if err != nil {
		return err
	}
	if err := validateRecoveryGenerationGraphBinding(
		base,
		graph,
		"fixtures/graph-projection-restore-implementation-binding.v9.json",
		catalogDigest,
		label+".graph",
	); err != nil {
		return err
	}
	return nil
}

func validateRecoveryGenerationCatalogBinding(
	base string,
	binding map[string]any,
	wantPath string,
	label string,
) (string, error) {
	keys := stringSet(
		"artifact_path", "schema_id", "canonical_sha256", "catalog_digest_sha256",
		"contribution_count", "authored_table_count", "required_table_count", "object_family_count",
	)
	if err := requireAllowedKeys(binding, keys, label); err != nil {
		return "", err
	}
	path, err := requiredString(binding, "artifact_path", label)
	if err != nil {
		return "", err
	}
	if path != wantPath || binding["schema_id"] != recoveryCatalogSchemaID {
		return "", fmt.Errorf("%s does not bind the required immutable catalog", label)
	}
	catalog, canonicalSHA256, err := readRecoveryCanonicalArtifact(base, path)
	if err != nil {
		return "", err
	}
	if binding["canonical_sha256"] != canonicalSHA256 || catalog["schema_id"] != recoveryCatalogSchemaID {
		return "", fmt.Errorf("%s catalog canonical bytes or schema mismatch: want %s", label, canonicalSHA256)
	}
	catalogDigest, err := requiredString(catalog, "catalog_digest_sha256", "contracts/recovery/"+path)
	if err != nil {
		return "", err
	}
	if binding["catalog_digest_sha256"] != catalogDigest {
		return "", fmt.Errorf("%s catalog digest does not match the frozen document", label)
	}
	contributions, err := objectArray(catalog["contribution_digests"], label+" contribution digests")
	if err != nil {
		return "", err
	}
	tables, err := objectArray(catalog["tables"], label+" tables")
	if err != nil {
		return "", err
	}
	objects, err := objectArray(catalog["object_families"], label+" object families")
	if err != nil {
		return "", err
	}
	required := int64(0)
	for _, table := range tables {
		if table["backup_inclusion"] == "authoritative_required" {
			required++
		}
	}
	wantCounts := map[string]int64{
		"contribution_count":   int64(len(contributions)),
		"authored_table_count": int64(len(tables)),
		"required_table_count": required,
		"object_family_count":  int64(len(objects)),
	}
	for field, want := range wantCounts {
		got, err := requiredInt(binding, field, label)
		if err != nil {
			return "", err
		}
		if got != want {
			return "", fmt.Errorf("%s.%s = %d, want %d from frozen catalog", label, field, got, want)
		}
	}
	return catalogDigest, nil
}

func validateRecoveryGenerationCodecBinding(binding map[string]any, requiredCodecs []string, label string) (string, error) {
	if err := requireAllowedKeys(binding, stringSet("schema_ids", "digest_sha256"), label); err != nil {
		return "", err
	}
	schemaIDs, err := stringArray(binding["schema_ids"], label+".schema_ids", true)
	if err != nil {
		return "", err
	}
	if err := requireSortedUniqueStrings(schemaIDs, label+".schema_ids"); err != nil {
		return "", err
	}
	if err := compareStringSlices(requiredCodecs, schemaIDs, label+" required current codecs"); err != nil {
		return "", err
	}
	digest, err := requiredString(binding, "digest_sha256", label)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte("CARTULARY-RECOVERY-CODEC-REGISTRY-V1\n" + strings.Join(schemaIDs, "\n") + "\n"))
	if digest != hex.EncodeToString(sum[:]) {
		return "", fmt.Errorf("%s digest does not match its sorted schema IDs", label)
	}
	return digest, nil
}

func validateRecoveryGenerationGraphBinding(
	base string,
	graph map[string]any,
	wantBindingPath string,
	catalogDigest string,
	label string,
) error {
	if err := requireAllowedKeys(graph, stringSet("algorithm_id", "source_registry", "implementation_binding"), label); err != nil {
		return err
	}
	algorithmID, err := requiredString(graph, "algorithm_id", label)
	if err != nil {
		return err
	}
	for field, wantPath := range map[string]string{
		"source_registry":        graphGenerationSourceRegistryPath,
		"implementation_binding": wantBindingPath,
	} {
		binding, err := asObject(graph[field], label+"."+field)
		if err != nil {
			return err
		}
		if err := requireAllowedKeys(binding, stringSet("artifact_path", "schema_id", "canonical_sha256"), label+"."+field); err != nil {
			return err
		}
		path, err := requiredString(binding, "artifact_path", label+"."+field)
		if err != nil {
			return err
		}
		if path != wantPath {
			return fmt.Errorf("%s.%s does not bind the exact frozen artifact", label, field)
		}
		artifact, canonicalSHA256, err := readRecoveryCanonicalArtifact(base, path)
		if err != nil {
			return err
		}
		if binding["canonical_sha256"] != canonicalSHA256 || binding["schema_id"] != artifact["schema_id"] {
			return fmt.Errorf("%s.%s canonical bytes or schema mismatch", label, field)
		}
		if field == "implementation_binding" &&
			(artifact["algorithm_id"] != algorithmID || artifact["recovery_state_catalog_sha256"] != catalogDigest) {
			return fmt.Errorf("%s implementation binding does not match its algorithm and catalog", label)
		}
	}
	return nil
}

const graphGenerationSourceRegistryPath = "fixtures/graph-projection-restore-source-registry.v6.json"

func readRecoveryCanonicalArtifact(base string, relativePath string) (map[string]any, string, error) {
	artifact, err := readRecoveryObject(base, relativePath)
	if err != nil {
		return nil, "", err
	}
	canonical, err := canonicalizeDecoded(artifact)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256([]byte(canonical))
	return artifact, hex.EncodeToString(sum[:]), nil
}

func validateGraphProjectionRestoreContracts(base string) error {
	registry, err := readRecoveryObject(base, "fixtures/graph-projection-restore-source-registry.v6.json")
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(registry, stringSet("schema_id", "entries"), "Graph Projection v5 restore source registry"); err != nil {
		return err
	}
	entries, err := objectArray(registry["entries"], "Graph Projection v5 restore source registry entries")
	if err != nil {
		return err
	}
	if len(entries) != 1 {
		return fmt.Errorf("current Graph Projection v5 restore registry must contain one Network Flow owner binding")
	}
	entry := entries[0]
	entryKeys := stringSet(
		"source_registration_id", "source_owner_id", "authoritative_family_id", "enumerator_binding_id",
		"semantic_query_schema_ids", "projection_input_contract_id",
		"projection_result_contract_id", "status",
	)
	if err := requireAllowedKeys(entry, entryKeys, "Graph Projection v5 restore source registry entry"); err != nil {
		return err
	}
	semanticQuerySchemaIDs, err := stringArray(entry["semantic_query_schema_ids"], "Graph Projection v5 semantic query schemas", true)
	if err != nil {
		return err
	}
	if err := compareStringSlices([]string{
		"cartulary.network_flow.graph_semantic_query.v3",
	}, semanticQuerySchemaIDs, "Graph Projection v5 semantic query schemas"); err != nil {
		return err
	}
	if entry["source_registration_id"] != "network_flow_activity.graph_views.v1" ||
		entry["source_owner_id"] != "network_flow_activity" ||
		entry["authoritative_family_id"] != "network_flow_activity.graph_views" ||
		entry["projection_input_contract_id"] != "graph_projection.v2" ||
		entry["projection_result_contract_id"] != "graph_projection_result.v2" ||
		entry["status"] != "active" {
		return fmt.Errorf("current Graph Projection v5 restore registry has drifted from its v2-only owner binding")
	}
	registryJSON, err := canonicalizeDecoded(registry)
	if err != nil {
		return err
	}
	registrySum := sha256.Sum256([]byte(registryJSON))
	registrySHA256 := hex.EncodeToString(registrySum[:])

	binding, err := readRecoveryObject(base, "fixtures/graph-projection-restore-implementation-binding.v9.json")
	if err != nil {
		return err
	}
	bindingKeys := stringSet(
		"schema_id", "algorithm_id", "binding_id", "projection_schema_id", "semantic_query_schema_ids",
		"recovery_state_catalog_sha256", "source_registry_sha256",
		"graph_table_ids",
	)
	if err := requireAllowedKeys(binding, bindingKeys, "Graph Projection v5 restore implementation binding"); err != nil {
		return err
	}
	if len(binding) != len(bindingKeys) ||
		binding["schema_id"] != "cartulary.graph_projection_restore_implementation_binding.v9" ||
		binding["algorithm_id"] != "graphprojection.restore_rebuild.v5" ||
		binding["binding_id"] != "graphprojection.restore_rebuild.network_flow_graph_views.v8" ||
		binding["projection_schema_id"] != "graph_projection.v2" ||
		binding["source_registry_sha256"] != registrySHA256 {
		return fmt.Errorf("current Graph Projection v5 restore implementation binding has drifted from its authored source set")
	}
	bindingSemanticSchemas, err := stringArray(binding["semantic_query_schema_ids"], "Graph Projection v5 binding semantic query schemas", true)
	if err != nil {
		return err
	}
	if err := compareStringSlices(semanticQuerySchemaIDs, bindingSemanticSchemas, "Graph Projection v5 registry/binding semantic query schemas"); err != nil {
		return err
	}
	wantGraphTables := []string{
		"graph_projection_result_edges",
		"graph_projection_result_vertices",
		"graph_projection_results",
	}
	graphTables, err := stringArray(binding["graph_table_ids"], "Graph Projection v5 restore graph_table_ids", true)
	if err != nil {
		return err
	}
	if err := compareStringSlices(wantGraphTables, graphTables, "Graph Projection v5 restore graph tables"); err != nil {
		return err
	}
	bindingJSON, err := canonicalizeDecoded(binding)
	if err != nil {
		return err
	}
	bindingSum := sha256.Sum256([]byte(bindingJSON))
	bindingSHA256 := hex.EncodeToString(bindingSum[:])

	result, err := readRecoveryObject(base, "fixtures/graph-projection-restore-rebuild-result.v6.json")
	if err != nil {
		return err
	}
	resultKeys := stringSet(
		"schema_id", "restore_operation_id", "target_generation_id", "status", "readiness_outcome",
		"algorithm_id", "implementation_binding_sha256", "source_registry_sha256", "cleared_table_ids",
		"rebuilt_views", "reconciled_nonterminal_job_count", "postcondition_sha256",
		"warnings", "errors",
	)
	if err := requireAllowedKeys(result, resultKeys, "Graph Projection v5 restore result"); err != nil {
		return err
	}
	if len(result) != len(resultKeys) || result["schema_id"] != "cartulary.graph_projection_restore_rebuild_result.v6" ||
		result["algorithm_id"] != "graphprojection.restore_rebuild.v5" || result["status"] != "succeeded" ||
		result["readiness_outcome"] != "ready" || result["source_registry_sha256"] != registrySHA256 ||
		result["implementation_binding_sha256"] != bindingSHA256 {
		return fmt.Errorf(
			"graph projection v5 restore result fixture must bind source registry %s and implementation %s",
			registrySHA256,
			bindingSHA256,
		)
	}
	views, err := objectArray(result["rebuilt_views"], "Graph Projection v5 rebuilt views")
	if err != nil {
		return err
	}
	for _, view := range views {
		if view["semantic_query_schema_id"] != "cartulary.network_flow.graph_semantic_query.v3" {
			return fmt.Errorf("graph projection v5 result fixture must contain semantic-query v3 only")
		}
	}
	cleared, err := stringArray(result["cleared_table_ids"], "Graph Projection v5 restore cleared tables", true)
	if err != nil {
		return err
	}
	return compareStringSlices(wantGraphTables, cleared, "Graph Projection v5 restore cleared tables")
}

func readRecoveryObject(base, relativePath string) (map[string]any, error) {
	raw, err := os.ReadFile(filepath.Join(base, filepath.FromSlash(relativePath)))
	if err != nil {
		return nil, fmt.Errorf("read contracts/recovery/%s: %w", relativePath, err)
	}
	decoded, err := decodeContract(raw)
	if err != nil {
		return nil, fmt.Errorf("decode contracts/recovery/%s: %w", relativePath, err)
	}
	return asObject(decoded, "contracts/recovery/"+relativePath)
}

func validateRecoveryRegistryPaths(base string, registry map[string]any) error {
	expected := map[string]struct{}{"index.json": {}}
	for _, field := range []string{"schemas", "canonical_fixtures"} {
		paths, _ := stringArray(registry[field], field, true)
		for _, path := range paths {
			expected[path] = struct{}{}
			info, err := os.Stat(filepath.Join(base, filepath.FromSlash(path)))
			if err != nil {
				return fmt.Errorf("contracts/recovery/index.json references missing %s: %w", path, err)
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("contracts/recovery/index.json path %s is not a regular file", path)
			}
		}
	}
	actual := map[string]struct{}{}
	if err := filepath.WalkDir(base, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			return nil
		}
		relative, err := filepath.Rel(base, path)
		if err != nil {
			return err
		}
		actual[filepath.ToSlash(relative)] = struct{}{}
		return nil
	}); err != nil {
		return err
	}
	return compareStringSets(expected, actual, "recovery registry paths")
}

func validateRecoveryCatalog(root string, catalog map[string]any) ([]string, error) {
	schemaID, err := requiredString(catalog, "schema_id", "recovery catalog")
	if err != nil {
		return nil, err
	}
	if schemaID != recoveryCatalogSchemaID {
		return nil, fmt.Errorf("recovery catalog schema_id must be %s", recoveryCatalogSchemaID)
	}
	tables, err := objectArray(catalog["tables"], "recovery catalog tables")
	if err != nil {
		return nil, err
	}
	catalogNames := make([]string, 0, len(tables))
	requiredNames := []string{}
	for index, table := range tables {
		label := fmt.Sprintf("recovery catalog tables[%d]", index+1)
		name, err := requiredString(table, "table_name", label)
		if err != nil {
			return nil, err
		}
		catalogNames = append(catalogNames, name)
		inclusion, err := requiredString(table, "backup_inclusion", label)
		if err != nil {
			return nil, err
		}
		if inclusion == "authoritative_required" {
			requiredNames = append(requiredNames, name)
		}
	}
	if err := requireSortedUniqueStrings(catalogNames, "recovery catalog tables"); err != nil {
		return nil, err
	}
	authoredNames, err := authoredMigrationTableNames(root)
	if err != nil {
		return nil, err
	}
	if err := compareStringSlices(authoredNames, catalogNames, "authored migration tables and recovery catalog"); err != nil {
		return nil, err
	}
	objects, err := objectArray(catalog["object_families"], "recovery catalog object_families")
	if err != nil {
		return nil, err
	}
	wantObjectFamilies := []string{
		"evidence.blobs",
		"extensions.staged_objects",
		"imports.committed_sources",
		"imports.source_streams",
		"incident_bundles.files",
		"reference_packs.members",
		"reporting.render_preview_members",
	}
	gotObjectFamilies := make([]string, 0, len(objects))
	for index, object := range objects {
		familyID, err := requiredString(object, "object_family_id", fmt.Sprintf("object_families[%d]", index+1))
		if err != nil {
			return nil, err
		}
		gotObjectFamilies = append(gotObjectFamilies, familyID)
	}
	sort.Strings(gotObjectFamilies)
	if err := compareStringSlices(wantObjectFamilies, gotObjectFamilies, "recovery object families"); err != nil {
		return nil, err
	}
	return requiredNames, nil
}

func authoredMigrationTableNames(root string) ([]string, error) {
	//cartulary:reads db/migrations
	migrationRoot := filepath.Join(root, "db", "migrations")
	entries, err := os.ReadDir(migrationRoot)
	if err != nil {
		return nil, fmt.Errorf("read migration root: %w", err)
	}
	names := map[string]struct{}{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(migrationRoot, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		up := strings.SplitN(string(raw), "-- +goose Down", 2)[0]
		for _, match := range createTablePattern.FindAllStringSubmatch(up, -1) {
			names[strings.ToLower(match[1])] = struct{}{}
		}
		for _, match := range dropTablePattern.FindAllStringSubmatch(up, -1) {
			delete(names, strings.ToLower(match[1]))
		}
	}
	result := make([]string, 0, len(names))
	for name := range names {
		result = append(result, name)
	}
	sort.Strings(result)
	return result, nil
}

func validateRecoverySnapshotFixture(snapshot map[string]any, requiredTables []string) error {
	units, err := objectArray(snapshot["units"], "postgres snapshot units")
	if err != nil {
		return err
	}
	names := make([]string, 0, len(units))
	for index, unit := range units {
		name, err := requiredString(unit, "table_name", fmt.Sprintf("postgres snapshot units[%d]", index+1))
		if err != nil {
			return err
		}
		names = append(names, name)
	}
	return compareStringSlices(requiredTables, names, "recovery catalog required tables and postgres snapshot units")
}

func compareStringSets(expected, actual map[string]struct{}, label string) error {
	expectedValues := make([]string, 0, len(expected))
	actualValues := make([]string, 0, len(actual))
	for value := range expected {
		expectedValues = append(expectedValues, value)
	}
	for value := range actual {
		actualValues = append(actualValues, value)
	}
	sort.Strings(expectedValues)
	sort.Strings(actualValues)
	return compareStringSlices(expectedValues, actualValues, label)
}

func compareStringSlices(expected, actual []string, label string) error {
	if len(expected) != len(actual) {
		return fmt.Errorf("%s differ: expected %d values, got %d", label, len(expected), len(actual))
	}
	for index := range expected {
		if expected[index] != actual[index] {
			return fmt.Errorf("%s differ at index %d: expected %s, got %s", label, index, expected[index], actual[index])
		}
	}
	return nil
}
