package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

var fixtureExtensionProfiles = []string{
	"enterprise_authentication",
	"import",
	"incident_portability",
	"network_flow_activity",
	"reference_pack",
	"snapshot_reporting",
}

func TestDecodeContractRejectsDuplicateJSONMembers(t *testing.T) {
	for _, tc := range []struct {
		name string
		body []byte
		want error
	}{
		{"nested duplicate", []byte(`{"nested":{"value":1,"value":2}}`), canonicaljson.ErrDuplicateMember},
		{"escaped duplicate", []byte(`{"value":1,"\u0076alue":2}`), canonicaljson.ErrDuplicateMember},
		{"unsafe duplicate key", []byte(`{"private-contract-value":1,"private-contract-value":2}`), canonicaljson.ErrDuplicateMember},
		{"invalid UTF8", []byte("{\"value\":\"\xff\"}"), canonicaljson.ErrInvalidUnicode},
		{"isolated high surrogate", []byte(`{"value":"\ud800"}`), canonicaljson.ErrInvalidUnicode},
		{"isolated low surrogate", []byte(`{"value":"\udc00"}`), canonicaljson.ErrInvalidUnicode},
		{"trailing value", []byte(`{"value":"ok"} {}`), canonicaljson.ErrInvalidJSON},
		{"trailing invalid content", []byte(`{"value":"ok"} private-contract-value`), canonicaljson.ErrInvalidJSON},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeContract(tc.body)
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "private-contract-value") {
				t.Fatalf("common reader did not safely classify malformed bytes: %v", err)
			}
			path := filepath.Join(t.TempDir(), "contract.json")
			if err := os.WriteFile(path, tc.body, 0o600); err != nil {
				t.Fatal(err)
			}
			var document struct {
				Value string `json:"value"`
			}
			err = decodeStrictContractFile(path, &document)
			if !errors.Is(err, tc.want) || strings.Contains(err.Error(), "private-contract-value") {
				t.Fatalf("typed reader did not safely classify malformed bytes: %v", err)
			}
		})
	}
	t.Run("valid Unicode and exact number spelling", func(t *testing.T) {
		value, err := decodeContract([]byte(`{"value":"\ud83d\ude00","number":1e+02,"large":9007199254740993,"literal":"�"}`))
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := canonicalizeDecoded(value)
		if err != nil || encoded != `{"large":9007199254740993,"literal":"�","number":1e+02,"value":"😀"}` {
			t.Fatalf("valid contract bytes changed: %s, %v", encoded, err)
		}
	})
	t.Run("typed shape error does not expose unknown keys", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "contract.json")
		if err := os.WriteFile(path, []byte(`{"private-contract-value":"ignored"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		var document struct {
			Value string `json:"value"`
		}
		err := decodeStrictContractFile(path, &document)
		if err == nil || strings.Contains(err.Error(), "private-contract-value") {
			t.Fatalf("unsafe typed shape error: %v", err)
		}
	})
	t.Run("partial Party view reader rejects malformed ignored values", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "contracts", "view-schemas", "cartulary.view.parties.v1.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(`{"view_schema_id":"cartulary.view.parties.v1","fields":[],"description":"\ud800"}`), 0o600); err != nil {
			t.Fatal(err)
		}
		err := validatePartyViewClearability(root, partyFieldRegistry{ViewSchemaID: partyViewSchemaID})
		if !errors.Is(err, canonicaljson.ErrInvalidUnicode) {
			t.Fatalf("partial reader repaired malformed bytes: %v", err)
		}
	})
}

func TestValidateRecoveryRegistryRejectsUnsortedSchemaIDs(t *testing.T) {
	registry := map[string]any{
		"$schema":            contractDraft202012Schema,
		"schema_id":          recoveryRegistrySchemaID,
		"current_schema_ids": []any{"cartulary.z.v1", "cartulary.a.v1"},
		"limits":             map[string]any{"maximum_tables": json.Number("4096")},
		"schemas":            []any{"schema.v1.schema.json"},
		"canonical_fixtures": []any{"fixtures/schema.v1.json"},
	}
	requireErrorContains(
		t,
		validateRecoveryRegistry(registry),
		"current_schema_ids must be unique and sorted",
	)

	// Core 01 REQ-01-648 defines canonical bytes per Recovery document family,
	// so the registry names no single canonicalization of its own.
	registry["canonicalization"] = "cartulary.recovery_canonical_json.v1"
	requireErrorContains(t, validateRecoveryRegistry(registry), "unknown key canonicalization")
}

func TestValidateExtensionDependencyDeclarationsRejectsOmittedAndNullArrays(t *testing.T) {
	valid := validExtensionDependencyDeclarationSet()
	dependencies := valid["dependencies"].([]any)

	for _, key := range []string{"imported_schema_ids", "imported_algorithm_ids", "imported_artifacts"} {
		t.Run("omitted "+key, func(t *testing.T) {
			row := cloneJSONMap(t, dependencies[0].(map[string]any))
			delete(row, key)
			copySet := cloneJSONMap(t, valid)
			copyRows := append([]any(nil), dependencies...)
			copyRows[0] = row
			copySet["dependencies"] = copyRows
			requireErrorContains(t, validateExtensionDependencyDeclarations(copySet), key)
		})
		t.Run("null "+key, func(t *testing.T) {
			row := cloneJSONMap(t, dependencies[0].(map[string]any))
			row[key] = nil
			copySet := cloneJSONMap(t, valid)
			copyRows := append([]any(nil), dependencies...)
			copyRows[0] = row
			copySet["dependencies"] = copyRows
			requireErrorContains(t, validateExtensionDependencyDeclarations(copySet), key)
		})
	}
}

func TestValidateExtensionOwnerFragmentRejectsCapabilities(t *testing.T) {
	fragment := map[string]any{
		"schema_id":         "cartulary.extension_owner_fragment.v3",
		"owner_fragment_id": "test.fragment.v1",
		"owner_id":          "test",
		"facts": []any{map[string]any{
			"fact_kind":     "capability",
			"profile_id":    "test",
			"capability_id": "test.capability",
		}},
	}
	requireErrorContains(t, validateExtensionOwnerFragment(fragment, "fragment.json"), "capability facts are prohibited")
}

func TestValidateExtensionConfigurationRequiresInertSchemaReference(t *testing.T) {
	contract := validExtensionConfigurationContract()
	contract["keys"].([]any)[0].(map[string]any)["inactive_policy"] = "syntax_only"
	requireErrorContains(t, validateExtensionConfigurationContract(contract, "configuration.json"), "syntax_only requires a non-null inactive_value_schema_id")
}

func TestValidateExtensionConfigurationRequiresClosedCanonicalRows(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(map[string]any)
		expects string
	}{
		{
			name: "missing value schema",
			mutate: func(contract map[string]any) {
				delete(contract["keys"].([]any)[0].(map[string]any), "value_schema_id")
			},
			expects: "missing required key value_schema_id",
		},
		{
			name: "wrong namespace schema",
			mutate: func(contract map[string]any) {
				contract["namespace_schema_id"] = "cartulary.other.configuration_namespace.v1"
			},
			expects: "namespace_schema_id must match",
		},
		{
			name: "unknown omission member",
			mutate: func(contract map[string]any) {
				contract["keys"].([]any)[0].(map[string]any)["omission_policy"].(map[string]any)["value"] = "unexpected"
			},
			expects: "unknown key value",
		},
		{
			name: "unsorted keys",
			mutate: func(contract map[string]any) {
				second := cloneJSONMap(t, contract["keys"].([]any)[0].(map[string]any))
				second["key"] = "test.alpha"
				contract["keys"] = append(contract["keys"].([]any), second)
			},
			expects: "keys must be sorted and unique",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			contract := validExtensionConfigurationContract()
			test.mutate(contract)
			requireErrorContains(t, validateExtensionConfigurationContract(contract, "configuration.json"), test.expects)
		})
	}
}

func TestValidateExtensionConfigurationReferencesRejectsUnresolvedSchema(t *testing.T) {
	contract := validExtensionConfigurationContract()
	indexed := map[string]map[string]any{
		"profiles/test/configuration.json": contract,
		"specification/contract-definitions.json": {
			"definitions": []any{},
		},
		"specification/inactive-value-schemas.json": {
			"schemas": []any{},
		},
	}
	requireErrorContains(t, validateExtensionConfigurationReferences(indexed), "value_schema_id cartulary.test_value.v1 is unresolved")
}

func TestValidateExtensionProfileFactClosureRejectsStaleConfigurationDigest(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	indexed, err := readExtensionInputCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, object := range indexed {
		if object["schema_id"] != "cartulary.extension_owner_fragment.v3" {
			continue
		}
		for _, raw := range object["facts"].([]any) {
			fact := raw.(map[string]any)
			if fact["fact_kind"] == "claim_configuration" && fact["profile_id"] == "import" {
				fact["configuration_contract_sha256"] = strings.Repeat("0", 64)
			}
		}
	}
	requireErrorContains(t, validateExtensionProfileFactClosure(indexed), "stale contract digest")
}

func validExtensionConfigurationContract() map[string]any {
	return map[string]any{
		"schema_id":                    "cartulary.extension_profile_configuration_contract.v4",
		"configuration_contract_id":    "test.configuration.v1",
		"profile_id":                   "test",
		"configuration_contract_major": json.Number("1"),
		"configuration_namespace":      "test",
		"namespace_schema_id":          "cartulary.test.configuration_namespace.v1",
		"keys": []any{map[string]any{
			"key":                      "test.value",
			"value_schema_id":          "cartulary.test_value.v1",
			"omission_policy":          map[string]any{"kind": "required"},
			"inactive_policy":          "forbidden",
			"resolution_kind":          "plain",
			"diagnostic_policy":        "name_only",
			"inactive_value_schema_id": nil,
		}},
	}
}

func TestExtensionCanonicalDigestIncludesRequiredFinalLF(t *testing.T) {
	t.Run("strict authored bytes", func(t *testing.T) {
		for _, raw := range []string{"{\"v\":\"\xff\"}", `{"v":"\ud800"}`, `{"v":1,"v":2}`, "{}!"} {
			if _, err := decodeContract([]byte(raw)); err == nil {
				t.Errorf("malformed authored bytes %q accepted", raw)
			}
		}
	})
	t.Run("exact Unicode bytes", func(t *testing.T) {
		value := map[string]any{"text": "<>&/\u2028\u2029\x01", "\ue000": json.Number("9223372036854775807"), "😀": json.Number("-9223372036854775808")}
		want := "{\"text\":\"<>&/\u2028\u2029\\u0001\",\"\ue000\":9223372036854775807,\"😀\":-9223372036854775808}\n"
		digest, err := extensionCanonicalDigest(value)
		expected := sha256.Sum256([]byte(want))
		if err != nil || digest != hex.EncodeToString(expected[:]) {
			t.Fatalf("canonical digest = %s, error %v", digest, err)
		}
		artifact, err := extensionGeneratedArtifact("canonical-vector.json", value)
		if err != nil || artifact.JSON != want || artifact.SHA256 != digest {
			t.Fatalf("generated canonical artifact disagrees with the fixed vector: %v", err)
		}
	})
	value := map[string]any{"schema_id": "test.v1"}
	digest, err := extensionCanonicalDigest(value)
	if err != nil {
		t.Fatalf("digest extension artifact: %v", err)
	}
	if digest != "a03b53978fe4447e8fd7539e7778e4764686c694690529ce76b9fe2e3b51f9ae" {
		t.Fatalf("unexpected extension canonical digest %s", digest)
	}
}

func TestValidateExtensionBindingSourcesRejectsUnsortedContributions(t *testing.T) {
	bindings := make([]any, 0, len(fixtureExtensionProfiles))
	for _, profileID := range fixtureExtensionProfiles {
		bindings = append(bindings, map[string]any{
			"profile_id":                   profileID,
			"contract_major":               json.Number("1"),
			"implementation_id":            "cartulary." + profileID + ".v1",
			"state_ownership_kind":         "core_managed",
			"implemented_contribution_ids": []any{},
			"implemented_job_kinds":        []any{},
			"implemented_worker_kinds":     []any{},
			"algorithm_ids":                []any{},
			"participant_implementations":  []any{},
		})
	}
	source := map[string]any{
		"schema_id": "cartulary.extension_implementation_binding_source_set.v1",
		"bindings":  bindings,
	}
	bindings[0].(map[string]any)["implemented_contribution_ids"] = []any{"z", "a"}
	requireErrorContains(t, validateExtensionBindingSources(source), "must be sorted and unique")
}

func TestValidateExtensionParticipantContractEnforcesAggregateCeiling(t *testing.T) {
	contract := portabilitySpecializationFixture()
	contract["operations"].([]any)[0].(map[string]any)["max_input_bytes"] = json.Number("67108865")
	requireErrorContains(t, validateExtensionParticipantSpecialization(contract, "participant.json"), "max_input_bytes")
	for _, id := range []string{"cartulary.extension_participant_specialization.v3", "cartulary.extension_snapshot_reporting_participant_context.v1", "cartulary.extension_snapshot_reporting_participant_result.v1", "cartulary.extension_backup_participant_context.v1", "cartulary.extension_backup_participant_result.v1", "cartulary.extension_backup_restore_participant_context.v1", "cartulary.extension_backup_restore_participant_result.v1", "cartulary.extension_participant_contract.v1"} {
		requireErrorContains(t, validateExtensionArtifactShape(map[string]any{"schema_id": id}, "retired.json"), "retired participant contract")
		_, err := materializeExtensionSchemas(map[string]any{"schema_id": "cartulary.extension_generated_schema_source_set.v4", "schemas": []any{map[string]any{"$id": id, "$schema": "https://json-schema.org/draft/2020-12/schema", "type": "object"}}})
		requireErrorContains(t, err, "retired participant schema")
	}
}

func TestValidateExtensionParticipantSpecializationRejectsWrongSharedResult(t *testing.T) {
	contract := portabilitySpecializationFixture()
	contract["operations"].([]any)[0].(map[string]any)["result_schema_id"] = "cartulary.obsolete_result.v1"
	requireErrorContains(t, validateExtensionParticipantSpecialization(contract, "participant.json"), "result_schema_id does not match")
}

func TestDeriveExtensionArtifactsIsDeterministicAndPhaseFree(t *testing.T) {
	t.Run("owner fact duplicate normalization", checkOwnerFactNormalization)
	t.Run("current backup codec admission", func(t *testing.T) {
		for name, mutate := range map[string]func(map[string]any){
			"current":       func(map[string]any) {},
			"retired v3":    func(v map[string]any) { v["schema_id"] = "cartulary.extension_backup_binding_codec.v3" },
			"future schema": func(v map[string]any) { v["schema_id"] = "cartulary.extension_backup_binding_codec.v99" },
			"empty history": func(v map[string]any) { v["historical_restore_codecs"] = []any{} },
			"null history":  func(v map[string]any) { v["historical_restore_codecs"] = nil },
			"missing ref":   func(v map[string]any) { delete(v, "codec_contract_ref") },
			"null ref":      func(v map[string]any) { v["codec_contract_ref"] = nil },
		} {
			t.Run(name, func(t *testing.T) {
				codec := map[string]any{
					"schema_id": "cartulary.extension_backup_binding_codec.v4", "backup_codec_id": "test.codec.v1",
					"binding_id": "test.binding", "storage_kind": "postgres", "codec_contract_ref": "test.rows.v1",
					"logical_identity_algorithm_id": "test.identity.v1", "content_encoding_algorithm_id": "extension_registry_canonical_json_v1",
					"max_items": json.Number("10"), "max_entry_bytes": json.Number("128"), "max_binding_bytes": json.Number("1024"),
				}
				mutate(codec)
				err := validateExtensionArtifactShape(codec, "codec.json")
				if (err == nil) != (name == "current") {
					t.Fatalf("codec admission error = %v", err)
				}
			})
		}
	})
	root, err := repoRoot()
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	t.Run("actual producer collision admission", func(t *testing.T) { checkGeneratorCollisionEntry(t, root) })
	t.Run("complete collision matrix", func(t *testing.T) { checkGeneratorCollisionMatrix(t, root) })
	t.Run("owner input limits", func(t *testing.T) { checkGeneratorInputLimits(t, root) })
	t.Run("owner input findings", func(t *testing.T) { checkOwnerInputGenerationDiagnostics(t, root) })
	t.Run("current owner identity schemas", func(t *testing.T) { checkOwnerIdentitySchemaGeneration(t, root) })
	t.Run("single transaction limit source", func(t *testing.T) { checkTransactionLimitProjection(t, root) })
	t.Run("empty recognized catalog", func(t *testing.T) { checkEmptyExtensionGeneration(t, root) })
	t.Run("recognized profiles without implementations", func(t *testing.T) { checkUnavailableExtensionGeneration(t, root) })
	t.Run("job policy variants", func(t *testing.T) { checkExtensionJobPolicyGeneration(t, root) })
	t.Run("operational dependency references", func(t *testing.T) { checkExtensionImportReferences(t, root) })
	first, err := deriveExtensionArtifacts(root)
	if err != nil {
		t.Fatalf("derive extension artifacts: %v", err)
	}
	t.Run("shared binding result schema", func(t *testing.T) { checkBindingRestoreResultSchema(t, first) })
	t.Run("confined generator provenance", func(t *testing.T) {
		directory := t.TempDir()
		if err := os.MkdirAll(directory+"/tools/real", 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(directory+"/tools/real/source.go", []byte("source bytes"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("real/source.go", directory+"/tools/link.go"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("real", directory+"/tools/alias"); err != nil {
			t.Fatal(err)
		}
		body, err := readExtensionSourceFile(directory, "tools/real/source.go")
		if err != nil || string(body) != "source bytes" {
			t.Fatalf("regular source read: %v", err)
		}
		for _, ref := range []string{"tools/../outside.go", "/absolute.go", "tools/real//source.go", "tools/real/./source.go", "tools/link.go", "tools/alias/source.go", "tools/real", "unrelated/source.go", "tools/source.txt"} {
			if _, err := readExtensionSourceFile(directory, ref); err == nil {
				t.Fatalf("invalid source path %q admitted", ref)
			}
		}
		inputs, err := readExtensionInputCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		rows, err := extensionGeneratorSources(root, inputs)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, row := range rows {
			ref := stringValue(row["source_ref"])
			seen[ref] = true
			raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ref)))
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(raw)
			if row["source_sha256"] != hex.EncodeToString(sum[:]) {
				t.Fatal("provenance digest does not match source bytes")
			}
		}
		for _, ref := range []string{"contracts/extensions/index.json", "contracts/index.json", "go.mod", "go.sum", "tools/toolchain_pins.json", "tools/contractgen/families.go", "tools/contractgen/extensions_transaction.go"} {
			if !seen[ref] {
				t.Fatalf("unbound generator control input %s", ref)
			}
		}
	})
	t.Run("runtime protocol integrity", func(t *testing.T) {
		inputs, err := readExtensionInputCatalog(root)
		if err != nil {
			t.Fatal(err)
		}
		digest, err := extensionCanonicalDigest(inputs["specification/shared-protocols.json"])
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, artifact := range first {
			if artifact.Path != generatedExtensionPrefix+"registry-integrity.json" {
				continue
			}
			value, err := decodeContract([]byte(artifact.JSON))
			if err != nil {
				t.Fatal(err)
			}
			rows, err := objectArray(value.(map[string]any)["supporting_contract_artifact_digests"], "supporting")
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range rows {
				if row["artifact_id"] == "specification.shared-protocols" {
					found = row["artifact_sha256"] == digest && row["schema_id"] == "cartulary.extension_shared_protocol_contract_set.v5"
				}
			}
		}
		if !found || !extensionRuntimeArtifactPath("contracts/extensions/specification/shared-protocols.json") {
			t.Fatal("runtime protocol is not digest-bound")
		}
	})

	t.Run("packaged owner fragment parity", func(t *testing.T) {
		artifacts, err := collectArtifacts(root, "extensions")
		if err != nil {
			t.Fatal(err)
		}
		fragments := map[string]artifact{}
		var ownerInput map[string]any
		for _, artifact := range artifacts {
			value, err := decodeContract([]byte(artifact.JSON))
			if err != nil {
				t.Fatal(err)
			}
			object := value.(map[string]any)
			if object["schema_id"] == "cartulary.extension_owner_fragment.v3" {
				fragments[stringValue(object["owner_fragment_id"])] = artifact
			}
			if object["schema_id"] == "cartulary.extension_owner_input_registry.v2" {
				ownerInput = object
			}
		}
		rows, err := objectArray(ownerInput["owner_fragments"], "fragments")
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != len(fragments) {
			t.Fatal("packaged fragment set mismatch")
		}
		for _, row := range rows {
			digest, err := extensionCanonicalDigest(row)
			if err != nil {
				t.Fatal(err)
			}
			if fragments[stringValue(row["owner_fragment_id"])].SHA256 != digest {
				t.Fatal("embedded and packaged owner fragment bytes differ")
			}
			if !strings.HasPrefix(stringValue(row["owner_fragment_id"]), stringValue(row["owner_id"])+".") {
				t.Fatal("fragment ID does not use its owner prefix")
			}
		}
	})
	t.Run("logical codec resolution", func(t *testing.T) {
		for name, mutate := range map[string]func(map[string]map[string]any){
			"missing definition": func(inputs map[string]map[string]any) {
				delete(inputs, "profiles/network_flow_activity/postgres-rows.json")
			},
			"unresolved reference": func(inputs map[string]map[string]any) {
				inputs["profiles/network_flow_activity/tables-codec.json"]["codec_contract_ref"] = "cartulary.unknown.rows.v1"
			},
			"unsupported encoding": func(inputs map[string]map[string]any) {
				inputs["profiles/network_flow_activity/tables-codec.json"]["content_encoding_algorithm_id"] = "database_native_json"
			},
			"missing mapping": func(inputs map[string]map[string]any) { delete(inputs, "build/network-flow-tables-mapping.json") },
			"ambiguous definition": func(inputs map[string]map[string]any) {
				inputs["duplicate.json"] = cloneObject(inputs["profiles/network_flow_activity/postgres-rows.json"])
			},
			"unbound mapping": func(inputs map[string]map[string]any) {
				extra := cloneObject(inputs["build/network-flow-tables-mapping.json"])
				extra["binding_id"] = "network_flow_activity.unused"
				inputs["extra.json"] = extra
			},
			"nondeclarative mapping": func(inputs map[string]map[string]any) {
				inputs["build/network-flow-tables-mapping.json"]["table_name"] = "table; SELECT secret"
			},
		} {
			t.Run(name, func(t *testing.T) {
				inputs, err := readExtensionInputCatalog(root)
				if err != nil {
					t.Fatal(err)
				}
				mutate(inputs)
				bindings, err := objectArray(inputs["build/network-flow-state-binding.json"]["bindings"], "bindings")
				if err != nil {
					t.Fatal(err)
				}
				if _, _, err := extensionLogicalBackupArtifacts("network_flow_activity", bindings, inputs); err == nil {
					t.Fatal("invalid logical codec resolution accepted")
				}
			})
		}
	})
	second, err := deriveExtensionArtifacts(root)
	if err != nil {
		t.Fatalf("derive extension artifacts again: %v", err)
	}
	if len(first) == 0 || len(first) != len(second) {
		t.Fatalf("unexpected derived artifact counts %d and %d", len(first), len(second))
	}
	seen := map[string]artifact{}
	for index := range first {
		if first[index] != second[index] {
			t.Fatalf("derived artifact %d is not byte-stable", index)
		}
		if strings.Contains(first[index].Path, "phase2") || strings.Contains(first[index].JSON, "cartulary.extensions.phase2.v1") {
			t.Fatalf("derived artifact retains phase-shaped identity: %s", first[index].Path)
		}
		seen[first[index].Path] = first[index]
	}
	for _, requiredPath := range []string{
		generatedExtensionPrefix + "profile-registry.json",
		generatedExtensionPrefix + "registry-integrity.json",
		generatedExtensionPrefix + "validation-condition-registry.json",
		generatedExtensionPrefix + "implementation-bindings/network_flow_activity.json",
		generatedExtensionPrefix + "job-contracts/import/import.apply_v1.json",
		generatedExtensionPrefix + "job-contracts/import/import.discovery_v1.json",
		generatedExtensionPrefix + "job-contracts/incident_portability/incident_portability.export_v2.json",
		generatedExtensionPrefix + "job-contracts/incident_portability/incident_portability.import_v2.json",
		generatedExtensionPrefix + "job-contracts/reference_pack/reference_pack.import_v2.json",
		generatedExtensionPrefix + "job-contracts/reference_pack/reference_pack.refresh_v2.json",
		generatedExtensionPrefix + "job-contracts/reference_pack/reference_pack.reverify_v2.json",
		generatedExtensionPrefix + "job-contracts/snapshot_reporting/snapshot_reporting.release_create_v5.json",
		generatedExtensionPrefix + "job-contracts/snapshot_reporting/snapshot_reporting.snapshot_create_v4.json",
	} {
		if _, exists := seen[requiredPath]; !exists {
			t.Fatalf("missing generated artifact %s", requiredPath)
		}
	}
	registry := seen[generatedExtensionPrefix+"profile-registry.json"]
	if !strings.HasSuffix(registry.JSON, "\n") || strings.HasSuffix(registry.JSON, "\n\n") {
		t.Fatalf("registry does not use exactly one final LF")
	}

	var stateRegistry map[string]any
	if err := json.Unmarshal([]byte(seen[generatedExtensionPrefix+"state-registry.json"].JSON), &stateRegistry); err != nil {
		t.Fatalf("decode generated state registry: %v", err)
	}
	profiles, ok := stateRegistry["profiles"].([]any)
	if !ok || len(profiles) != 1 {
		t.Fatalf("generated state profiles = %#v", stateRegistry["profiles"])
	}
	networkFlow, ok := profiles[0].(map[string]any)
	if !ok ||
		networkFlow["profile_id"] != "network_flow_activity" ||
		networkFlow["initialization_kind"] != "empty" ||
		networkFlow["initialization_algorithm_id"] != nil ||
		networkFlow["initialization_algorithm_definition_sha256"] != nil ||
		networkFlow["initialization_definition_sha256"] == "" ||
		networkFlow["implementation_binding_sha256"] == "" {
		t.Fatalf("generated Network Flow state projection = %#v", profiles[0])
	}
}

func validExtensionDependencyDeclarationSet() map[string]any {
	rows := make([]any, 0, len(requiredExtensionDependencies))
	for _, dependencyID := range requiredExtensionDependencies {
		rows = append(rows, map[string]any{
			"dependency_id":          dependencyID,
			"imported_schema_ids":    []any{},
			"imported_algorithm_ids": []any{},
			"imported_artifacts":     []any{},
		})
	}
	return map[string]any{
		"schema_id":    "cartulary.extension_dependency_declaration_set.v3",
		"dependencies": rows,
	}
}

func cloneJSONMap(t *testing.T, value map[string]any) map[string]any {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal clone: %v", err)
	}
	var cloned map[string]any
	decoder := json.NewDecoder(strings.NewReader(string(encoded)))
	decoder.UseNumber()
	if err := decoder.Decode(&cloned); err != nil {
		t.Fatalf("decode clone: %v", err)
	}
	return cloned
}

func TestValidateViewSchemaRejectsUnknownKeys(t *testing.T) {
	schema := validViewSchema("cartulary.view.test.v1")
	schema["legacy_key"] = true

	err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
	requireErrorContains(t, err, "unknown key legacy_key")
}

func TestValidateViewSchemaRejectsMissingRequiredFields(t *testing.T) {
	schema := validViewSchema("cartulary.view.test.v1")
	delete(schema, "inline_create")

	err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
	requireErrorContains(t, err, "inline_create must be an object")
}

func TestValidateViewSchemaRejectsInvalidCreateOnlyOverride(t *testing.T) {
	t.Run("false override", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		field := schema["fields"].([]any)[0].(map[string]any)
		field["create_writable"] = false

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "create-only override and may only be declared as true")
	})

	t.Run("ordinary writable field", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		field := schema["fields"].([]any)[0].(map[string]any)
		field["create_writable"] = true

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "requires a create-only non-read-only field")
	})

	t.Run("read-only field", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		field := schema["fields"].([]any)[0].(map[string]any)
		field["writable"] = false
		field["write_kind"] = "read_only"
		field["grid_editable"] = false
		field["create_writable"] = true
		delete(field, "write_target")

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "requires a create-only non-read-only field")
	})
}

func TestValidateErrorRegistryRejectsDuplicateCodes(t *testing.T) {
	registry := validErrorRegistry()
	registry["errors"] = []any{
		validErrorEntry("cartulary.test.duplicate", "409"),
		validErrorEntry("cartulary.test.duplicate", "400"),
	}

	err := validateErrorRegistry(registry)
	requireErrorContains(t, err, "duplicate error code cartulary.test.duplicate")
}

func TestValidateErrorRegistryRejectsInvalidReasonRegistries(t *testing.T) {
	t.Run("unknown error code", func(t *testing.T) {
		registry := validErrorRegistry()
		registry["reason_registries"] = []any{
			validReasonRegistry("cartulary.test.missing", "reason"),
		}

		err := validateErrorRegistry(registry)
		requireErrorContains(t, err, "references unknown error code cartulary.test.missing")
	})

	t.Run("duplicate reason code", func(t *testing.T) {
		registry := validErrorRegistry()
		registry["reason_registries"] = []any{
			map[string]any{
				"error_code": "cartulary.test.conflict",
				"reason_codes": []any{
					validReasonCode("duplicate"),
					validReasonCode("duplicate"),
				},
			},
		}

		err := validateErrorRegistry(registry)
		requireErrorContains(t, err, "contains duplicate reason code duplicate")
	})

	t.Run("typed reason values admit no string", func(t *testing.T) {
		family := typedReasonFamily{ErrorCode: "cartulary.test.conflict", Package: "testreason"}
		source, err := renderTypedReasons(family, []string{"first_reason", "second_reason"})
		if err != nil {
			t.Fatalf("render typed reasons: %v", err)
		}
		check := func(client string) error {
			fileSet := token.NewFileSet()
			generated, err := parser.ParseFile(fileSet, "reasons_gen.go", source, 0)
			if err != nil {
				t.Fatalf("parse generated source: %v", err)
			}
			clientFile, err := parser.ParseFile(fileSet, "client.go", "package testreason\n"+client+"\n", 0)
			if err != nil {
				t.Fatalf("parse client %q: %v", client, err)
			}
			_, err = (&types.Config{}).Check("testreason", fileSet, []*ast.File{generated, clientFile}, nil)
			return err
		}
		if err := check("var _ Reason = FirstReason\nvar _, _ = Lookup(\"second_reason\")\nvar _ string = SecondReason.String()\nvar _ = ErrorCode + All()[0].String()"); err != nil {
			t.Fatalf("a registered reason does not type-check: %v", err)
		}
		for _, planted := range []string{
			`var _ Reason = "first_reason"`,
			`var _ = Reason("first_reason")`,
			"const planted = \"first_reason\"\nvar _ Reason = planted",
			`func planted() Reason { return "first_reason" }`,
			`var _ = FirstReason == "first_reason"`,
			`var _ Reason = ThirdReason`,
		} {
			if err := check(planted); err == nil {
				t.Fatalf("client %q type-checks; a string or an unregistered reason passed as a Reason", planted)
			}
		}
	})

	t.Run("typed reason family rejects codes that cannot be named", func(t *testing.T) {
		family := typedReasonFamily{ErrorCode: "cartulary.test.conflict", Package: "testreason"}
		for name, tc := range map[string]struct {
			codes []string
			want  string
		}{
			"no codes":       {nil, "has no reason codes"},
			"not snake case": {[]string{"Bad-Code"}, "is not a lower snake token"},
			"one Go name":    {[]string{"a_1b", "a1b"}, "yield one Go name A1b"},
			"reserved name":  {[]string{"lookup"}, "yields the reserved Go name Lookup"},
		} {
			t.Run(name, func(t *testing.T) {
				_, err := renderTypedReasons(family, tc.codes)
				requireErrorContains(t, err, tc.want)
			})
		}
	})
}

func TestValidateErrorRegistryLifecycleGuards(t *testing.T) {
	guard := func(code string, machines ...any) map[string]any {
		return map[string]any{"code": code, "machines": machines, "summary": "Condition."}
	}
	t.Run("valid", func(t *testing.T) {
		registry := validErrorRegistry()
		registry["lifecycle_guards"] = []any{guard("a_guard", "task_request.status"), guard("b_guard", "decision.status", "timeline.capture_state")}
		if err := validateErrorRegistry(registry); err != nil {
			t.Fatalf("valid lifecycle guards rejected: %v", err)
		}
	})
	for name, tc := range map[string]struct {
		guards []any
		want   string
	}{
		"duplicate code":  {[]any{guard("dup", "task_request.status"), guard("dup", "decision.status")}, "duplicate lifecycle guard dup"},
		"empty machines":  {[]any{guard("empty")}, "lifecycle_guards[1].machines must be a non-empty array"},
		"blank machine":   {[]any{guard("blank", "")}, "lifecycle_guards[1].machines[1] must be a non-empty string"},
		"unknown key":     {[]any{map[string]any{"code": "x", "machines": []any{"task_request.status"}, "summary": "s", "extra": true}}, "extra"},
		"missing summary": {[]any{map[string]any{"code": "x", "machines": []any{"task_request.status"}}}, "summary"},
	} {
		t.Run(name, func(t *testing.T) {
			registry := validErrorRegistry()
			registry["lifecycle_guards"] = tc.guards
			requireErrorContains(t, validateErrorRegistry(registry), tc.want)
		})
	}
}

func TestValidateViewSchemaRejectsDuplicateFieldKeys(t *testing.T) {
	schema := validViewSchema("cartulary.view.test.v1")
	schema["fields"] = []any{
		validViewField("name"),
		validViewField("name"),
	}

	err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
	requireErrorContains(t, err, "duplicate field_key name")
}

func TestValidateViewSchemaIndexRejectsStaleArtifactPaths(t *testing.T) {
	root := t.TempDir()
	ownerRoot, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	//cartulary:reads contracts/view-inspector/index.json
	registryBytes, err := os.ReadFile(filepath.Join(ownerRoot, "contracts", "view-inspector", "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	registry, err := decodeContract(registryBytes)
	if err != nil {
		t.Fatal(err)
	}
	writeJSONFile(t, filepath.Join(root, "contracts", "view-inspector", "index.json"), registry)

	writeJSONFile(t, filepath.Join(root, "contracts", "view-schemas", "index.json"), map[string]any{
		"$schema":     contractDraft202012Schema,
		"registry_id": "cartulary.view_schemas.v1",
		"note":        "test index",
		"view_schemas": []any{
			map[string]any{
				"view_schema_id":               "cartulary.view.test.v1",
				"title":                        "Test View",
				"surface_kind":                 "built_in_sheet",
				"surface_status":               "required_built_in_sheet",
				"source_record_types":          []any{"note"},
				"required_reference_pack_keys": []any{},
				"artifact_path":                "contracts/view-schemas/missing.json",
			},
		},
	})
	writeJSONFile(
		t,
		filepath.Join(root, "contracts", "view-schemas", "cartulary.view.test.v1.json"),
		validViewSchema("cartulary.view.test.v1"),
	)

	err = validateContractFamily(root, "view-schemas")
	requireErrorContains(t, err, "references missing artifact contracts/view-schemas/missing.json")
}

func TestLoadFamiliesUsesActiveRegistryEntries(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"contracts/openapi", "contracts/network-flow"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatalf("create contract dir: %v", err)
		}
	}
	writeJSONFile(t, filepath.Join(root, "contracts", "index.json"), map[string]any{
		"$schema":     contractDraft202012Schema,
		"schema_id":   contractFamilyRegistrySchemaID,
		"registry_id": contractFamilyRegistryID,
		"note":        "test registry",
		"families": []any{
			validContractFamilyEntry("openapi", "contracts/openapi", "active", "OpenAPIArtifacts", 0, nil),
			validContractFamilyEntry("network-flow", "contracts/network-flow", "planned", "NetworkFlowArtifacts", 1, []any{"NFA-GEN-002"}),
		},
	})

	families, err := loadFamilies(root)
	if err != nil {
		t.Fatalf("load families: %v", err)
	}
	if len(families) != 1 {
		t.Fatalf("expected one active family, got %d", len(families))
	}
	if families[0].Dir != "openapi" || families[0].GoName != "OpenAPIArtifacts" {
		t.Fatalf("unexpected active family: %#v", families[0])
	}
}

func TestLoadFamiliesRejectsUnsafeOrAmbiguousRegistry(t *testing.T) {
	t.Run("strict registry bytes", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "contracts", "errors"), 0o700); err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(validProjectionRegistry())
		if err != nil {
			t.Fatal(err)
		}
		base := string(body)
		for _, tc := range []struct {
			name, body string
			want       error
		}{
			{"duplicate root", `{"note":"private-contract-value",` + base[1:], canonicaljson.ErrDuplicateMember},
			{"escaped duplicate", `{"\u006eote":"private-contract-value",` + base[1:], canonicaljson.ErrDuplicateMember},
			{"duplicate nested", strings.Replace(base, `"go_name":"ErrorArtifacts"`, `"go_name":"private-contract-value","go_name":"ErrorArtifacts"`, 1), canonicaljson.ErrDuplicateMember},
			{"invalid UTF8", strings.Replace(base, "test registry", "\xff", 1), canonicaljson.ErrInvalidUnicode},
			{"invalid surrogate", strings.Replace(base, "test registry", `\ud800`, 1), canonicaljson.ErrInvalidUnicode},
			{"second value", base + ` {"private-contract-value":true}`, canonicaljson.ErrInvalidJSON},
			{"trailing invalid bytes", base + " private-contract-value", canonicaljson.ErrInvalidJSON},
			{"unknown member", `{"private-contract-value":true,` + base[1:], nil},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if err := os.WriteFile(filepath.Join(root, "contracts", "index.json"), []byte(tc.body), 0o600); err != nil {
					t.Fatal(err)
				}
				_, err := loadFamilies(root)
				if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) || strings.Contains(err.Error(), "private-contract-value") {
					t.Fatalf("family loader did not safely reject invalid bytes: %v", err)
				}
			})
		}
		valid := " \n" + strings.Replace(base, "test registry", "Unicode 😀", 1) + "\n\t "
		if err := os.WriteFile(filepath.Join(root, "contracts", "index.json"), []byte(valid), 0o600); err != nil {
			t.Fatal(err)
		}
		families, err := loadFamilies(root)
		if err != nil || len(families) != 1 || families[0].Dir != "errors" {
			t.Fatalf("valid Unicode/whitespace registry rejected: %v", err)
		}
	})
	t.Run("planned family requires activation dependency", func(t *testing.T) {
		root := t.TempDir()
		for _, dir := range []string{"contracts/openapi", "contracts/network-flow"} {
			if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
				t.Fatalf("create contract dir: %v", err)
			}
		}
		writeJSONFile(t, filepath.Join(root, "contracts", "index.json"), map[string]any{
			"$schema":     contractDraft202012Schema,
			"schema_id":   contractFamilyRegistrySchemaID,
			"registry_id": contractFamilyRegistryID,
			"note":        "test registry",
			"families": []any{
				validContractFamilyEntry("openapi", "contracts/openapi", "active", "OpenAPIArtifacts", 0, nil),
				validContractFamilyEntry("network-flow", "contracts/network-flow", "planned", "NetworkFlowArtifacts", 1, nil),
			},
		})

		_, err := loadFamilies(root)
		requireErrorContains(t, err, "activation_dependency_ids must not be empty for planned families")
	})

	t.Run("duplicate generated name is rejected", func(t *testing.T) {
		root := t.TempDir()
		for _, dir := range []string{"contracts/openapi", "contracts/ws"} {
			if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
				t.Fatalf("create contract dir: %v", err)
			}
		}
		writeJSONFile(t, filepath.Join(root, "contracts", "index.json"), map[string]any{
			"$schema":     contractDraft202012Schema,
			"schema_id":   contractFamilyRegistrySchemaID,
			"registry_id": contractFamilyRegistryID,
			"note":        "test registry",
			"families": []any{
				validContractFamilyEntry("openapi", "contracts/openapi", "active", "OpenAPIArtifacts", 0, nil),
				validContractFamilyEntry("ws", "contracts/ws", "active", "OpenAPIArtifacts", 1, nil),
			},
		})

		_, err := loadFamilies(root)
		requireErrorContains(t, err, "go_name duplicates family openapi")
	})

	t.Run("escaped contract root is rejected", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "contracts", "openapi"), 0o755); err != nil {
			t.Fatalf("create contract dir: %v", err)
		}
		writeJSONFile(t, filepath.Join(root, "contracts", "index.json"), map[string]any{
			"$schema":     contractDraft202012Schema,
			"schema_id":   contractFamilyRegistrySchemaID,
			"registry_id": contractFamilyRegistryID,
			"note":        "test registry",
			"families": []any{
				validContractFamilyEntry("openapi", "contracts/../openapi", "active", "OpenAPIArtifacts", 0, nil),
			},
		})

		_, err := loadFamilies(root)
		requireErrorContains(t, err, "contract_root escapes contracts/")
	})
}

func TestGenerationPlanRejectsUnsafeOrAmbiguousTypeScriptProjections(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "contracts", "errors"), 0o755); err != nil {
		t.Fatalf("create contract dir: %v", err)
	}

	tests := []struct {
		name       string
		mutate     func(*contractFamilyRegistry)
		wantDetail string
	}{
		{
			name: "artifact collections are unsupported",
			mutate: func(registry *contractFamilyRegistry) {
				registry.Families[0].TypeScriptProjections[0].ProjectionKind = "artifact_collection"
			},
			wantDetail: "projection_kind must be json_value",
		},
		{
			name: "projection output must be declared",
			mutate: func(registry *contractFamilyRegistry) {
				registry.Families[0].TypeScriptProjections[0].OutputPath = "packages/protocol-ts/src/generated/undeclared.ts"
			},
			wantDetail: "must be declared in generated_outputs",
		},
		{
			name: "selection cannot escape family root",
			mutate: func(registry *contractFamilyRegistry) {
				registry.Families[0].TypeScriptProjections[0].ArtifactPath = "contracts/ws/index.json"
			},
			wantDetail: "must stay within contracts/errors",
		},
		{
			name: "json value selection is exact",
			mutate: func(registry *contractFamilyRegistry) {
				registry.Families[0].TypeScriptProjections[0].ArtifactPath = "contracts/errors/"
			},
			wantDetail: "must select one exact artifact",
		},
		{
			name: "projection identifiers are globally unique",
			mutate: func(registry *contractFamilyRegistry) {
				registry.Families[0].GeneratedOutputs = append(registry.Families[0].GeneratedOutputs, "packages/protocol-ts/src/generated/second.ts")
				registry.Families[0].TypeScriptProjections = append(registry.Families[0].TypeScriptProjections, typeScriptProjectionEntry{
					ProjectionKind: jsonValueProjection,
					OutputPath:     "packages/protocol-ts/src/generated/second.ts",
					Identifier:     "errorRegistry",
					ArtifactPath:   "contracts/errors/index.json",
				})
			},
			wantDetail: "duplicates projection identifier",
		},
		{
			name: "projection outputs are globally unique",
			mutate: func(registry *contractFamilyRegistry) {
				registry.Families[0].TypeScriptProjections = append(registry.Families[0].TypeScriptProjections, typeScriptProjectionEntry{
					ProjectionKind: jsonValueProjection,
					OutputPath:     "packages/protocol-ts/src/generated/error-registry.ts",
					Identifier:     "secondRegistry",
					ArtifactPath:   "contracts/errors/index.json",
				})
			},
			wantDetail: "duplicates projection owned by family errors",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			registry := validProjectionRegistry()
			tc.mutate(&registry)
			_, err := generationPlanFromRegistry(root, registry)
			requireErrorContains(t, err, tc.wantDetail)
		})
	}
}

func TestTypeScriptProjectionSourcesAreExactAndDeeplyReadonly(t *testing.T) {
	current := family{
		Dir:          "errors",
		ContractRoot: "contracts/errors",
		Artifacts: []artifact{
			{Path: "contracts/errors/index.json", JSON: `{"schema_id":"test.errors.v1","values":["one"]}`, SHA256: "abc"},
			{Path: "contracts/errors/index.json.backup", JSON: `{"schema_id":"wrong.v1"}`, SHA256: "def"},
		},
	}
	projection := typeScriptProjection{
		Kind:         jsonValueProjection,
		OutputPath:   "packages/protocol-ts/src/generated/error-registry.ts",
		Identifier:   "errorRegistry",
		ArtifactPath: "contracts/errors/index.json",
	}
	source, err := jsonValueSource(current, projection)
	if err != nil {
		t.Fatalf("generate json_value source: %v", err)
	}
	text := string(source)
	for _, required := range []string{"function deepFreeze", `"test.errors.v1"`, "as const", "export const errorRegistry = deepFreeze(value)"} {
		if !strings.Contains(text, required) {
			t.Fatalf("json_value source missing %q:\n%s", required, text)
		}
	}
	if strings.Contains(text, "wrong.v1") {
		t.Fatalf("json_value source widened exact selection:\n%s", text)
	}
}

func validProjectionRegistry() contractFamilyRegistry {
	return contractFamilyRegistry{
		Schema:     contractDraft202012Schema,
		SchemaID:   contractFamilyRegistrySchemaID,
		RegistryID: contractFamilyRegistryID,
		Note:       "test registry",
		Families: []contractFamilyEntry{
			{
				FamilyID:         "errors",
				ContractRoot:     "contracts/errors",
				GenerationStatus: "active",
				GoName:           "ErrorArtifacts",
				OutputOrder:      0,
				GeneratedOutputs: []string{
					"internal/gen/contracterrors/artifacts_gen.go",
					"packages/protocol-ts/src/generated/error-registry.ts",
				},
				TypeScriptProjections: []typeScriptProjectionEntry{
					{
						ProjectionKind: jsonValueProjection,
						OutputPath:     "packages/protocol-ts/src/generated/error-registry.ts",
						Identifier:     "errorRegistry",
						ArtifactPath:   "contracts/errors/index.json",
					},
				},
				Description: "test family",
			},
		},
	}
}

func TestValidateViewSchemaRejectsInvalidFieldReferences(t *testing.T) {
	schema := validViewSchema("cartulary.view.test.v1")
	schema["sort_fields"] = []any{"missing_field"}

	err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
	requireErrorContains(t, err, "sort_fields references unknown field missing_field")
}

func TestValidateViewSchemaRejectsMismatchedEnumMetadata(t *testing.T) {
	t.Run("enum values require enum read kind", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		field := validViewField("name")
		field["read_kind"] = "text"
		field["enum_values"] = []any{"open", "closed"}
		schema["fields"] = []any{field}

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "enum_values requires read_kind=enum")
	})

	t.Run("enum read kind requires values", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		field := validViewField("name")
		field["read_kind"] = "enum"
		field["enum_values"] = nil
		schema["fields"] = []any{field}

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "read_kind=enum requires enum_values")
	})
}

// TestValidateViewSchemaBindsUserReadKind checks Core 01 REQ-01-725 (AC-707):
// a field that holds a user identifier, by its key or by its reference
// contract, reads as a user, and no other field does.
func TestValidateViewSchemaBindsUserReadKind(t *testing.T) {
	for name, tc := range map[string]struct {
		key, readKind string
		contract      any
		wantError     string
	}{
		"user key read as a user":            {"item.owner_user_id", "user", nil, ""},
		"user key read as text":              {"item.owner_user_id", "text", nil, "item.owner_user_id holds a user identifier and requires read_kind=user"},
		"member reference read as a user":    {"item.assessor", "user", "incident_member_user_ref_v1", ""},
		"member reference read as text":      {"item.assessor", "text", "incident_member_user_ref_v1", "item.assessor holds a user identifier and requires read_kind=user"},
		"another field read as a user":       {"item.title", "user", nil, "item.title holds no user identifier and may not use read_kind=user"},
		"another reference read as a user":   {"item.party_id", "user", "same_incident_party_ref_v1", "item.party_id holds no user identifier and may not use read_kind=user"},
		"another field read as text":         {"item.title", "text", nil, ""},
		"a key that only resembles the name": {"item.owner_user_identity", "text", nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			field := validViewField(tc.key)
			field["read_kind"] = tc.readKind
			field["direct_reference_contract_id"] = tc.contract
			_, err := validateViewSchemaField(field, "field")
			if tc.wantError == "" {
				if err != nil {
					t.Fatalf("validate %s: %v", tc.key, err)
				}
				return
			}
			requireErrorContains(t, err, tc.wantError)
		})
	}
}

func TestValidateViewSchemaAcceptsCanonicalArtifactSourceFilter(t *testing.T) {
	schema := validViewSchema("cartulary.view.test.v1")
	schema["base_projection"] = "artifact_grid_projection"
	schema["canonical_source_filter"] = map[string]any{
		"kind":  "artifact_type",
		"field": "artifact_type",
		"value": "test_artifact",
	}

	if err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json"); err != nil {
		t.Fatalf("expected canonical artifact source filter to validate: %v", err)
	}
}

func TestValidateViewSchemaRejectsInvalidCanonicalSourceFilter(t *testing.T) {
	tests := []struct {
		name       string
		filter     any
		wantDetail string
	}{
		{
			name:       "not object",
			filter:     "artifact_type=test",
			wantDetail: "canonical_source_filter must be an object",
		},
		{
			name: "unknown key",
			filter: map[string]any{
				"kind":   "artifact_type",
				"field":  "artifact_type",
				"value":  "test_artifact",
				"legacy": true,
			},
			wantDetail: "unknown key legacy",
		},
		{
			name: "unsupported kind",
			filter: map[string]any{
				"kind":  "record_type",
				"field": "artifact_type",
				"value": "test_artifact",
			},
			wantDetail: "kind must be one of artifact_type",
		},
		{
			name: "unsupported field",
			filter: map[string]any{
				"kind":  "artifact_type",
				"field": "kind",
				"value": "test_artifact",
			},
			wantDetail: "field must be one of artifact_type",
		},
		{
			name: "missing value",
			filter: map[string]any{
				"kind":  "artifact_type",
				"field": "artifact_type",
			},
			wantDetail: "value is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			schema := validViewSchema("cartulary.view.test.v1")
			schema["canonical_source_filter"] = tc.filter

			err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
			requireErrorContains(t, err, tc.wantDetail)
		})
	}
}

// TestValidateViewSchemaSyntheticPredicateRules checks the declared shape of
// the related-record, text and record-ID predicates (Core 01 REQ-01-709,
// REQ-01-719, REQ-01-720): each is named for the schema's field-key prefix, is
// filter-only, and declares exactly its one operator.
func TestValidateViewSchemaSyntheticPredicateRules(t *testing.T) {
	schemaWith := func(predicates ...any) map[string]any {
		schema := validViewSchema("cartulary.view.test.v1")
		schema["default_visible_fields"] = []any{"test.name"}
		schema["sort_fields"] = []any{"test.name"}
		schema["filter_fields"] = []any{"test.name"}
		schema["fields"] = []any{validViewField("test.name")}
		schema["synthetic_filter_predicates"] = predicates
		return schema
	}
	predicate := func(fieldKey string, ops ...any) map[string]any {
		return map[string]any{"field_key": fieldKey, "label": "Predicate", "filter_ops": ops}
	}

	if err := validateViewSchemaDefinitionShape(schemaWith(
		predicate("test.related_record", "eq"),
		predicate("test.full_text", "full_text"),
		predicate("test.record_id", "eq"),
	), "cartulary.view.test.v1.json"); err != nil {
		t.Fatalf("expected the three predicates to validate: %v", err)
	}

	for name, tc := range map[string]struct {
		predicate map[string]any
		want      string
	}{
		"related record under another prefix":  {predicate("other.related_record", "eq"), "must use the schema field-key prefix"},
		"text under another prefix":            {predicate("other.full_text", "full_text"), "must use the schema field-key prefix"},
		"record ID under another prefix":       {predicate("other.record_id", "eq"), "must use the schema field-key prefix"},
		"related record with another operator": {predicate("test.related_record", "contains_any"), "filter_ops must be exactly [eq] for a related-record predicate"},
		"text with eq":                         {predicate("test.full_text", "eq"), "filter_ops must be exactly [full_text] for a text predicate"},
		"text with a second operator":          {predicate("test.full_text", "full_text", "prefix"), "filter_ops must be exactly [full_text] for a text predicate"},
		"record ID with full_text":             {predicate("test.record_id", "full_text"), "filter_ops must be exactly [eq] for a record-ID predicate"},
		"record ID with a second operator":     {predicate("test.record_id", "eq", "contains_any"), "filter_ops must be exactly [eq] for a record-ID predicate"},
	} {
		t.Run(name, func(t *testing.T) {
			err := validateViewSchemaDefinitionShape(schemaWith(tc.predicate), "cartulary.view.test.v1.json")
			requireErrorContains(t, err, tc.want)
		})
	}

	for _, rule := range syntheticPredicateRules {
		t.Run(rule.name+" predicate that is also a field", func(t *testing.T) {
			fieldKey := "test" + rule.suffix
			schema := schemaWith(predicate(fieldKey, rule.op))
			schema["fields"] = append(schema["fields"].([]any), validViewField(fieldKey))
			err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
			requireErrorContains(t, err, "must be filter-only and not a declared field")
		})
	}
}

func TestValidateComposedViewSchemaRejectsInvalidInspectorConfig(t *testing.T) {
	t.Run("definition carries no config", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		schema["inspector_config"] = validInspectorConfig("cartulary.view.test.v1")

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "unknown key inspector_config")
	})

	t.Run("definition identifier", func(t *testing.T) {
		schema := validViewSchema("cartulary.view.test.v1")
		schema["schema_id"] = composedViewSchemaSchemaID

		err := validateViewSchemaDefinitionShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "schema_id must be cartulary.view_schema_definition.v1")
	})

	t.Run("missing config", func(t *testing.T) {
		schema := validComposedViewSchema("cartulary.view.test.v1")
		delete(schema, "inspector_config")

		err := validateComposedViewSchemaShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "inspector_config must be an object")
	})

	t.Run("mismatched view schema", func(t *testing.T) {
		schema := validComposedViewSchema("cartulary.view.test.v1")
		config := schema["inspector_config"].(map[string]any)
		config["view_schema_id"] = "cartulary.view.other.v1"

		err := validateComposedViewSchemaShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "view_schema_id must match containing view_schema_id")
	})

	t.Run("duplicate panel", func(t *testing.T) {
		schema := validComposedViewSchema("cartulary.view.test.v1")
		config := schema["inspector_config"].(map[string]any)
		config["panels"] = []any{
			map[string]any{"panel_id": "details", "label": "Details"},
			map[string]any{"panel_id": "details", "label": "Details Again"},
		}

		err := validateComposedViewSchemaShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "duplicate panel_id details")
	})

	t.Run("duplicate feature key", func(t *testing.T) {
		schema := validComposedViewSchema("cartulary.view.test.v1")
		config := schema["inspector_config"].(map[string]any)
		config["feature_groups"] = []any{validInspectorFeatureGroup("details.read"), validInspectorFeatureGroup("details.read")}

		err := validateComposedViewSchemaShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "duplicate feature_group_key details.read")
	})

	t.Run("feature group bound", func(t *testing.T) {
		schema := validComposedViewSchema("cartulary.view.test.v1")
		config := schema["inspector_config"].(map[string]any)
		groups := make([]any, 0, 65)
		for index := 0; index < 65; index++ {
			groups = append(groups, validInspectorFeatureGroup("details.read_"+string(rune('a'+index%26))+"_"+string(rune('a'+index/26))))
		}
		config["feature_groups"] = groups

		err := validateComposedViewSchemaShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "feature_groups must contain at most 64 entries")
	})

	t.Run("invalid feature key grammar", func(t *testing.T) {
		schema := validComposedViewSchema("cartulary.view.test.v1")
		group := schema["inspector_config"].(map[string]any)["feature_groups"].([]any)[0].(map[string]any)
		group["feature_group_key"] = "Details Read"

		err := validateComposedViewSchemaShape(schema, "cartulary.view.test.v1.json")
		requireErrorContains(t, err, "feature_group_key must be ASCII lower snake or dotted key")
	})
}

// TestComposeInspectorConfigFromRegistry proves the Core 01 §7.4.1A
// projection: the registry is the only authored source of membership, order,
// labels and panels.
func TestComposeInspectorConfigFromRegistry(t *testing.T) {
	registry := loadTestViewInspectorRegistry(t)
	present := map[string]struct{}{}
	for _, feature := range registry.Features {
		for _, binding := range feature.Bindings {
			for _, viewSchemaID := range binding.ViewSchemaIDs {
				present[viewSchemaID] = struct{}{}
			}
		}
	}
	position := map[string]int{}
	labels := map[string]string{}
	for index, feature := range registry.Features {
		position[feature.FeatureGroupKey] = index
		labels[feature.FeatureGroupKey] = feature.Label
	}

	for _, viewSchemaID := range sortedKeys(present) {
		config, groups, panelIDs := composeInspectorConfig(registry, viewSchemaID, present)
		if err := validateInspectorConfig(config, viewSchemaID, viewSchemaID+".inspector_config"); err != nil {
			t.Fatalf("%s: composed configuration is invalid: %v", viewSchemaID, err)
		}
		used := map[string]struct{}{}
		for index, group := range groups {
			key := group["feature_group_key"].(string)
			if index > 0 && position[groups[index-1]["feature_group_key"].(string)] >= position[key] {
				t.Fatalf("%s: %s is out of key-table order", viewSchemaID, key)
			}
			if group["label"] != labels[key] {
				t.Fatalf("%s: %s carries label %v, want the registry label %q", viewSchemaID, key, group["label"], labels[key])
			}
			used[group["panel_id"].(string)] = struct{}{}
		}
		want := []string{}
		for _, panel := range registry.Vocabularies.Panels {
			if _, ok := used[panel.PanelID]; ok {
				want = append(want, panel.PanelID)
			}
		}
		if strings.Join(panelIDs, ",") != strings.Join(want, ",") {
			t.Fatalf("%s: panels %v, want the used panels in panel order %v", viewSchemaID, panelIDs, want)
		}
	}
}

// TestComposeViewSchemasOmitsAnUnimplementedOptionalSurface is the generator
// fixture of AC-638: a distribution whose index omits Findings generates, no
// emitted configuration targets Findings or carries `create_related.finding`,
// and with Findings implemented that command seeds `finding.supporting_refs`.
func TestComposeViewSchemasOmitsAnUnimplementedOptionalSurface(t *testing.T) {
	const (
		findings = "cartulary.view.findings.v1"
		finding  = "create_related.finding"
	)
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	registry := loadTestViewInspectorRegistry(t)
	if !containsString(registry.OptionalViewSchemaIDs, findings) {
		t.Fatalf("%s must be a standardized optional surface", findings)
	}
	_, definitions, err := readViewSchemaDefinitions(root)
	if err != nil {
		t.Fatal(err)
	}
	present := map[string]struct{}{}
	facts := map[string]inspectorViewFacts{}
	for path, definition := range definitions {
		viewSchemaID := definition["view_schema_id"].(string)
		if viewSchemaID == findings {
			delete(definitions, path)
			continue
		}
		present[viewSchemaID] = struct{}{}
		facts[viewSchemaID] = collectInspectorViewFacts(definition)
	}

	composed, err := composeViewSchemas(registry, definitions, present, facts)
	if err != nil {
		t.Fatalf("a distribution without %s must generate: %v", findings, err)
	}
	for path, schema := range composed {
		encoded, err := json.Marshal(schema["inspector_config"])
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), findings) || strings.Contains(string(encoded), finding) {
			t.Fatalf("%s offers a group that targets the omitted %s", path, findings)
		}
	}
	closure, err := loadRecordContextClosure(root, facts)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateRecordContextEntryClosure(registry, closure); err != nil {
		t.Fatalf("record-context entries must close without %s: %v", findings, err)
	}

	present[findings] = struct{}{}
	for _, viewSchemaID := range []string{
		"cartulary.view.timeline.v2", "cartulary.view.evidence.v1", "cartulary.view.indicators.v1",
		"cartulary.view.assessments.v1", "cartulary.view.investigative_queries.v1",
	} {
		_, groups, _ := composeInspectorConfig(registry, viewSchemaID, present)
		var group map[string]any
		for _, candidate := range groups {
			if candidate["feature_group_key"] == finding {
				group = candidate
			}
		}
		if group == nil {
			t.Fatalf("%s: an implemented optional surface keeps the create groups that target it", viewSchemaID)
		}
		encoded, err := json.Marshal(group["seed_bindings"])
		if err != nil {
			t.Fatal(err)
		}
		if string(encoded) != `[{"source":{"kind":"selected_record_id"},"target_field_key":"finding.supporting_refs"}]` {
			t.Fatalf("%s: %s seeds %s, want finding.supporting_refs from the selected record", viewSchemaID, finding, encoded)
		}
	}

	t.Run("other groups keep their target", func(t *testing.T) {
		pivot := registry
		pivot.Features = append([]viewInspectorFeature(nil), registry.Features...)
		var last *viewInspectorFeature
		for index := range pivot.Features {
			if pivot.Features[index].FeatureGroupKey == finding {
				last = &pivot.Features[index]
			}
		}
		last.Bindings = []viewInspectorBinding{{
			ViewSchemaIDs: last.Bindings[0].ViewSchemaIDs,
			RouteBinding: map[string]any{
				"kind": "surface_pivot", "owner": "view_query_route",
				"target_view_schema_id": findings, "action_key": last.FeatureGroupKey,
			},
			SeedBindings: []any{map[string]any{"target_field_key": "finding.supporting_refs", "source": map[string]any{"kind": "selected_record_id"}}},
		}}
		delete(present, findings)
		_, err := composeViewSchemas(pivot, definitions, present, facts)
		requireErrorContains(t, err, "cartulary.view.findings.v1 is not a discovered view schema")
	})

	t.Run("a required surface cannot be omitted", func(t *testing.T) {
		withoutTimeline := map[string]struct{}{}
		for viewSchemaID := range present {
			if viewSchemaID != "cartulary.view.timeline.v2" {
				withoutTimeline[viewSchemaID] = struct{}{}
			}
		}
		err := validateRegistrySurfaces(registry, withoutTimeline)
		requireErrorContains(t, err, "names cartulary.view.timeline.v2, which is not a discovered view schema")
	})
}

// TestComposedCreateRelatedCountsFollowTheMembershipTable pins the number of
// create related commands Core 01 Table 7.4.1A-M requires on each surface,
// with every standardized optional surface implemented.
func TestComposedCreateRelatedCountsFollowTheMembershipTable(t *testing.T) {
	want := map[string]int{
		"cartulary.view.timeline.v2":              9,
		"cartulary.view.hosts.v1":                 5,
		"cartulary.view.identities.v1":            5,
		"cartulary.view.evidence.v1":              4,
		"cartulary.view.notes.v1":                 2,
		"cartulary.view.indicators.v1":            3,
		"cartulary.view.assessments.v1":           4,
		"cartulary.view.task_requests.v1":         5,
		"cartulary.view.decisions.v1":             3,
		"cartulary.view.parties.v1":               0,
		"cartulary.view.comm_log.v1":              3,
		"cartulary.view.handoff.v1":               3,
		"cartulary.view.status_review.v1":         3,
		"cartulary.view.lesson.v1":                1,
		"cartulary.view.findings.v1":              2,
		"cartulary.view.investigative_queries.v1": 2,
		"cartulary.view.forensic_keywords.v1":     1,
	}
	registry := loadTestViewInspectorRegistry(t)
	present := map[string]struct{}{}
	for viewSchemaID := range want {
		present[viewSchemaID] = struct{}{}
	}
	if err := validateRegistrySurfaces(registry, present); err != nil {
		t.Fatalf("the table names every registry surface: %v", err)
	}
	for _, viewSchemaID := range sortedKeys(present) {
		_, groups, _ := composeInspectorConfig(registry, viewSchemaID, present)
		got := 0
		for _, group := range groups {
			if strings.HasPrefix(group["feature_group_key"].(string), "create_related.") {
				got++
			}
		}
		if got != want[viewSchemaID] {
			t.Errorf("%s composes %d create related commands, want %d", viewSchemaID, got, want[viewSchemaID])
		}
	}
}

// TestComposedConfigurationsOfferNoClosedCapability proves the first half of
// AC-640 and the repair clause of AC-639: no emitted configuration offers a
// normalization, bulk-mention, custody, MITRE or Evidence repair command
// (Core 03 REQ-03-323, REQ-03-327), and no registry vocabulary holds a route
// or condition for one. A command's identity is its key, its route kind,
// owner and action, and its disabled conditions; a field a seed reads is not
// a command.
func TestComposedConfigurationsOfferNoClosedCapability(t *testing.T) {
	closed := []string{"normaliz", "canonical", "bulk", "custody", "mitre", "repair"}
	named := func(text string) string {
		lower := strings.ToLower(text)
		for _, term := range closed {
			if strings.Contains(lower, term) {
				return term
			}
		}
		return ""
	}
	registry := loadTestViewInspectorRegistry(t)
	present := map[string]struct{}{}
	for _, feature := range registry.Features {
		for _, binding := range feature.Bindings {
			for _, viewSchemaID := range binding.ViewSchemaIDs {
				present[viewSchemaID] = struct{}{}
			}
		}
	}
	for _, viewSchemaID := range sortedKeys(present) {
		_, groups, _ := composeInspectorConfig(registry, viewSchemaID, present)
		for _, group := range groups {
			route := group["route_binding"].(map[string]any)
			identity, err := json.Marshal([]any{group["feature_group_key"], route["kind"], route["owner"], route["action_key"], group["disabled_when"]})
			if err != nil {
				t.Fatal(err)
			}
			if term := named(string(identity)); term != "" {
				t.Errorf("%s offers %s, which names the closed capability %q", viewSchemaID, group["feature_group_key"], term)
			}
		}
	}
	vocabularies := registry.Vocabularies
	for _, values := range [][]string{vocabularies.RouteKinds, vocabularies.RouteOwners, vocabularies.DisabledConditions, vocabularies.FeatureKeyPrefixes} {
		for _, value := range values {
			if term := named(value); term != "" {
				t.Errorf("the registry vocabulary holds %s, which names the closed capability %q", value, term)
			}
		}
	}
}

func TestInspectorOpenAPIVocabulariesMatchRegistry(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateInspectorOpenAPIVocabularies(root, loadTestViewInspectorRegistry(t)); err != nil {
		t.Fatalf("the published vocabularies must equal the registry: %v", err)
	}
	for name, tc := range map[string]struct {
		mutate func(*viewInspectorRegistry)
		want   string
	}{
		"registry gains an owner": {func(registry *viewInspectorRegistry) {
			registry.Vocabularies.RouteOwners = append(registry.Vocabularies.RouteOwners, "fixture_route")
		}, "differs from the Inspector registry vocabulary route_owners: missing [fixture_route]"},
		"registry loses a kind": {func(registry *viewInspectorRegistry) {
			registry.Vocabularies.RouteKinds = registry.Vocabularies.RouteKinds[1:]
		}, "differs from the Inspector registry vocabulary route_kinds: missing [], not in the registry [panel_read]"},
		"registry loses a panel": {func(registry *viewInspectorRegistry) {
			registry.Vocabularies.Panels = registry.Vocabularies.Panels[:4]
		}, "vocabulary panels: missing [], not in the registry [workflow]"},
		"fixed member differs": {func(registry *viewInspectorRegistry) {
			registry.InspectorConfigDefaults.NoRowState = "fixture_state"
		}, "no_row_state/const must be fixture_state"},
	} {
		t.Run(name, func(t *testing.T) {
			registry := loadTestViewInspectorRegistry(t)
			tc.mutate(&registry)
			requireErrorContains(t, validateInspectorOpenAPIVocabularies(root, registry), tc.want)
		})
	}
}

func TestValidateViewInspectorRegistryRules(t *testing.T) {
	feature := func(key, panel, kind, owner string, views ...string) viewInspectorFeature {
		route := map[string]any{"kind": kind, "owner": owner}
		if kind != "panel_read" {
			route["action_key"] = key
		}
		if kind == "view_row_create" || kind == "surface_pivot" {
			route["target_view_schema_id"] = "cartulary.view.other.v1"
		}
		label := "Test label"
		if strings.HasPrefix(key, "create_related.") {
			label = "New test record"
		}
		return viewInspectorFeature{
			FeatureGroupKey:       key,
			Label:                 label,
			PanelID:               panel,
			DisabledWhen:          []string{"no_row_selected"},
			SuccessResultBehavior: "preserve_selected_row",
			FailureResultBehavior: "show_same_shell_error_preserve_selection",
			Bindings: []viewInspectorBinding{{
				ViewSchemaIDs: views,
				RouteBinding:  route,
				SeedBindings:  []any{},
			}},
		}
	}
	registry := func(features ...viewInspectorFeature) viewInspectorRegistry {
		return viewInspectorRegistry{
			Schema:     contractDraft202012Schema,
			SchemaID:   viewInspectorRegistrySchemaID,
			RegistryID: viewInspectorRegistryID,
			Note:       "test registry",
			InspectorConfigDefaults: inspectorConfigDefaults{
				InspectorConfigSchemaID:    "cartulary.inspector_config.v1",
				SubjectBinding:             inspectorSubjectBinding{Kind: "selected_record"},
				NoRowState:                 "no_row_selected",
				UnsupportedFeatureBehavior: "omit_feature",
			},
			Vocabularies: viewInspectorVocabularies{
				Panels: []viewInspectorPanel{
					{PanelID: "details", Label: "Details"},
					{PanelID: "relationships", Label: "Relationships"},
					{PanelID: "workflow", Label: "Workflow"},
				},
				RouteKinds:              []string{"panel_read", "record_patch", "view_row_create", "surface_pivot", "record_location", "note_associations"},
				RouteOwners:             []string{"current_row_projection", "record_patch_route", "view_row_create_route", "view_query_route", "view_locate_route", "note_associations_route"},
				IncidentRoles:           []string{"viewer", "editor"},
				DisabledConditions:      []string{"no_row_selected"},
				SuccessResultBehaviors:  []string{"preserve_selected_row"},
				FailureResultBehaviors:  []string{"show_same_shell_error_preserve_selection"},
				SeedSourceKinds:         []string{"selected_record_id", "selected_field_value", "literal"},
				FeatureKeyPrefixes:      []string{"details", "relationships", "surface_pivot", "create_related"},
				RecordContextControls:   []string{"committed_sources"},
				RecordContextSeedFields: []string{"indicator.normalized_value"},
				RecordContextWorkspaceTargets: []viewInspectorWorkspaceTarget{
					{ProfileID: "network_flow_activity", WorkspaceKey: "network_analysis", EntryTarget: "network_flow.endpoint_ip"},
				},
			},
			Features: features,
		}
	}
	const view = "cartulary.view.test.v1"
	seed := func(kind string) any {
		return map[string]any{"target_field_key": "other.related_record", "source": map[string]any{"kind": kind}}
	}
	readRow := func() viewInspectorFeature {
		return feature("details.read", "details", "panel_read", "current_row_projection", view)
	}
	cases := []struct {
		name   string
		mutate func() viewInspectorRegistry
		want   string
	}{
		{"valid", func() viewInspectorRegistry {
			return registry(readRow())
		}, ""},
		{"duplicate key", func() viewInspectorRegistry {
			return registry(readRow(), readRow())
		}, "every key has exactly one row"},
		{"missing label", func() viewInspectorRegistry {
			row := readRow()
			row.Label = ""
			return registry(row)
		}, "label is required"},
		{"padded label", func() viewInspectorRegistry {
			row := readRow()
			row.Label = " Show details"
			return registry(row)
		}, "label is required and carries no surrounding space"},
		{"padded panel label", func() viewInspectorRegistry {
			reg := registry(readRow())
			reg.Vocabularies.Panels[0].Label = "Details "
			return reg
		}, "panels[1].label is required and carries no surrounding space"},
		{"fixed member", func() viewInspectorRegistry {
			reg := registry(readRow())
			reg.InspectorConfigDefaults.DefaultOpen = true
			return reg
		}, "inspector_config_defaults.default_open must be false"},
		{"invalid optional surface", func() viewInspectorRegistry {
			reg := registry(readRow())
			reg.OptionalViewSchemaIDs = []string{"findings"}
			return reg
		}, "optional_view_schema_ids contains invalid view_schema_id findings"},
		{"create label names the commit", func() viewInspectorRegistry {
			row := feature("create_related.other", "workflow", "view_row_create", "view_row_create_route", view)
			row.Label = "Create other"
			return registry(row)
		}, `label must begin with "New " for create_related.other`},
		{"undeclared prefix", func() viewInspectorRegistry {
			return registry(feature("legacy.read", "details", "panel_read", "current_row_projection", view))
		}, "uses an undeclared owner prefix"},
		{"unknown panel", func() viewInspectorRegistry {
			return registry(feature("details.read", "legacy", "panel_read", "current_row_projection", view))
		}, "panel_id references unknown panel legacy"},
		{"unknown route kind", func() viewInspectorRegistry {
			return registry(feature("details.read", "details", "legacy_route", "current_row_projection", view))
		}, "route_binding.kind references unknown kind legacy_route"},
		{"unknown route owner", func() viewInspectorRegistry {
			return registry(feature("details.read", "details", "panel_read", "legacy_owner", view))
		}, "route_binding.owner references unknown owner legacy_owner"},
		{"unknown disabled condition", func() viewInspectorRegistry {
			row := readRow()
			row.DisabledWhen = []string{"stale_legacy_state"}
			return registry(row)
		}, "disabled_when references unknown field stale_legacy_state"},
		{"unknown success behavior", func() viewInspectorRegistry {
			row := readRow()
			row.SuccessResultBehavior = "legacy_result"
			return registry(row)
		}, "success_result_behavior references unknown behavior legacy_result"},
		{"unknown failure behavior", func() viewInspectorRegistry {
			row := readRow()
			row.FailureResultBehavior = "legacy_result"
			return registry(row)
		}, "failure_result_behavior references unknown behavior legacy_result"},
		{"overlapping surface sets", func() viewInspectorRegistry {
			row := readRow()
			row.Bindings = append(row.Bindings, row.Bindings[0])
			return registry(row)
		}, "the surface sets of one key are disjoint"},
		{"read binding in workflow", func() viewInspectorRegistry {
			return registry(feature("details.read", "workflow", "panel_read", "current_row_projection", view))
		}, "workflow carries commands only"},
		{"action key differs from key", func() viewInspectorRegistry {
			row := feature("details.update", "details", "record_patch", "record_patch_route", view)
			row.Bindings[0].RouteBinding["action_key"] = "details.other"
			return registry(row)
		}, "action_key must equal the feature key details.update"},
		{"read binding with action key", func() viewInspectorRegistry {
			row := readRow()
			row.Bindings[0].RouteBinding["action_key"] = "details.read"
			return registry(row)
		}, "action_key must be omitted for panel_read"},
		{"create without target", func() viewInspectorRegistry {
			row := feature("create_related.other", "workflow", "view_row_create", "view_row_create_route", view)
			delete(row.Bindings[0].RouteBinding, "target_view_schema_id")
			return registry(row)
		}, "target_view_schema_id is required for view_row_create"},
		{"patch with target", func() viewInspectorRegistry {
			row := feature("details.update", "details", "record_patch", "record_patch_route", view)
			row.Bindings[0].RouteBinding["target_view_schema_id"] = "cartulary.view.other.v1"
			return registry(row)
		}, "target_view_schema_id must be omitted for record_patch"},
		{"pivot without seed", func() viewInspectorRegistry {
			return registry(feature("surface_pivot.other", "workflow", "surface_pivot", "view_query_route", view))
		}, "must contain exactly one seed for surface_pivot"},
		{"pivot with literal seed", func() viewInspectorRegistry {
			row := feature("surface_pivot.other", "workflow", "surface_pivot", "view_query_route", view)
			row.Bindings[0].SeedBindings = []any{seed("literal")}
			return registry(row)
		}, "must be selected_record_id or selected_field_value for surface_pivot"},
		{"valid pivot", func() viewInspectorRegistry {
			row := feature("surface_pivot.other", "workflow", "surface_pivot", "view_query_route", view)
			row.Bindings[0].SeedBindings = []any{seed("selected_record_id")}
			return registry(row)
		}, ""},
		{"record location with seed", func() viewInspectorRegistry {
			row := feature("relationships.open_record", "relationships", "record_location", "view_locate_route", view)
			row.Bindings[0].SeedBindings = []any{seed("selected_record_id")}
			return registry(row)
		}, "seed_bindings must be empty for record_location"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := validateViewInspectorRegistry(tc.mutate(), "registry")
			if tc.want == "" {
				if err != nil {
					t.Fatalf("expected a valid registry, got %v", err)
				}
				return
			}
			requireErrorContains(t, err, tc.want)
		})
	}

	// One case per REQ-01-711 failure class (AC-641), plus the shape rules the
	// registry answers alone.
	t.Run("record-context entries", func(t *testing.T) {
		const (
			importFamily      = "/api/v1/incidents/{incident_id}/committed-sources"
			networkFlowFamily = "/api/v1/incidents/{incident_id}/network-flow"
			optionalView      = "cartulary.view.optional.v1"
		)
		controlEntry := func() viewInspectorRecordContextEntry {
			return viewInspectorRecordContextEntry{
				ProfileID:           "import",
				EntryKey:            "committed_sources_for_record",
				RouteFamily:         importFamily,
				SourceViewSchemaIDs: []string{view},
				Label:               "Open import source",
				Seed:                recordContextSeed{Kind: "selected_record_id"},
				Eligibility:         recordContextEligibility{Kind: "always"},
				Destination:         recordContextDestination{Kind: "incident_control", ControlKey: "committed_sources"},
				MinimumIncidentRole: "editor",
				ClosedIncident:      "available",
			}
		}
		workspaceEntry := func() viewInspectorRecordContextEntry {
			return viewInspectorRecordContextEntry{
				ProfileID:           "network_flow_activity",
				EntryKey:            "flows_for_ip_indicator",
				RouteFamily:         networkFlowFamily,
				SourceViewSchemaIDs: []string{view},
				Label:               "Show flows",
				Seed:                recordContextSeed{Kind: "selected_field_value", FieldKey: "indicator.normalized_value"},
				Eligibility: recordContextEligibility{
					Kind: "field_in", FieldKey: "indicator.indicator_type", Values: []string{"ipv4_addr", "ipv6_addr"},
				},
				Destination: recordContextDestination{
					Kind: "extension_workspace", WorkspaceKey: "network_analysis", EntryTarget: "network_flow.endpoint_ip",
				},
				MinimumIncidentRole: "viewer",
				ClosedIncident:      "available",
			}
		}
		with := func(rows ...viewInspectorRecordContextEntry) viewInspectorRegistry {
			reg := registry(readRow())
			reg.OptionalViewSchemaIDs = []string{optionalView}
			reg.RecordContextEntries = rows
			return reg
		}
		closure := func() recordContextClosure {
			return recordContextClosure{
				views: map[string]inspectorViewFacts{view: {
					readKinds: map[string]string{
						"indicator.normalized_value": "text",
						"indicator.indicator_type":   "text",
						"indicator.lifecycle_state":  "enum",
					},
					enumValues: map[string][]string{"indicator.lifecycle_state": {"active", "retired"}},
				}},
				routeFamilies: map[string]map[string]struct{}{
					"import":                {importFamily: {}},
					"network_flow_activity": {networkFlowFamily: {}},
				},
				workspaces:      map[string]map[string]struct{}{"network_flow_activity": {"network_analysis": {}}},
				entryTargets:    map[string]map[string]map[string]struct{}{"network_flow_activity": {"network_analysis": {"network_flow.endpoint_ip": {}}}},
				importTargets:   map[string]struct{}{view: {}},
				closedTokenSets: map[string][]string{"indicator.indicator_type": {"ipv4_addr", "ipv6_addr", "domain_name"}},
			}
		}
		valid := with(controlEntry(), workspaceEntry())
		if err := validateViewInspectorRegistry(valid, "registry"); err != nil {
			t.Fatalf("expected valid entries, got %v", err)
		}
		if err := validateRecordContextEntryClosure(valid, closure()); err != nil {
			t.Fatalf("expected closed entries, got %v", err)
		}

		for name, tc := range map[string]struct {
			entry  func() viewInspectorRecordContextEntry
			mutate func(*viewInspectorRecordContextEntry)
			want   string
		}{
			"seed kind outside the table":            {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Seed.Kind = "selected_row" }, `seed.kind "selected_row" is outside the member table`},
			"eligibility kind outside the table":     {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Eligibility.Kind = "sometimes" }, `eligibility.kind "sometimes" is outside the member table`},
			"destination kind outside the table":     {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Destination.Kind = "dialog" }, `destination.kind "dialog" is outside the member table`},
			"seed field outside the seed field keys": {workspaceEntry, func(e *viewInspectorRecordContextEntry) { e.Seed.FieldKey = "indicator.value" }, `seed.field_key "indicator.value" is outside the seed field keys`},
			"record identifier to a workspace":       {workspaceEntry, func(e *viewInspectorRecordContextEntry) { e.Seed = recordContextSeed{Kind: "selected_record_id"} }, "admits no Core record identifier"},
			"field value to a control": {controlEntry, func(e *viewInspectorRecordContextEntry) {
				e.Seed = recordContextSeed{Kind: "selected_field_value", FieldKey: "indicator.normalized_value"}
			}, "an incident control receives a record identifier"},
			"workspace target outside the vocabulary": {workspaceEntry, func(e *viewInspectorRecordContextEntry) { e.Destination.EntryTarget = "network_flow.endpoint_port" }, "is outside the workspace target vocabulary"},
			"undeclared control":                      {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Destination.ControlKey = "release_builder" }, "is not a declared control"},
			"control with workspace members":          {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Destination.WorkspaceKey = "network_analysis" }, "admits only kind and control_key"},
			"always with members":                     {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Eligibility.FieldKey = "indicator.indicator_type" }, "admits only kind for always"},
			"eligibility value bound": {workspaceEntry, func(e *viewInspectorRecordContextEntry) {
				e.Eligibility.Values = nil
				for index := 0; index < 17; index++ {
					e.Eligibility.Values = append(e.Eligibility.Values, "type_"+string(rune('a'+index)))
				}
			}, "values must hold 1 to 16 tokens"},
			"no source surface":   {controlEntry, func(e *viewInspectorRecordContextEntry) { e.SourceViewSchemaIDs = nil }, "source_view_schema_ids must not be empty"},
			"non-route family":    {controlEntry, func(e *viewInspectorRecordContextEntry) { e.RouteFamily = "committed-sources" }, "route_family must be a public route family"},
			"unknown role":        {controlEntry, func(e *viewInspectorRecordContextEntry) { e.MinimumIncidentRole = "owner" }, "minimum_incident_role references unknown role owner"},
			"closed incident":     {controlEntry, func(e *viewInspectorRecordContextEntry) { e.ClosedIncident = "sometimes" }, "closed_incident must be available or unavailable"},
			"dotted entry key":    {controlEntry, func(e *viewInspectorRecordContextEntry) { e.EntryKey = "sources.for_record" }, "entry_key must be a lower-snake token"},
			"missing entry label": {controlEntry, func(e *viewInspectorRecordContextEntry) { e.Label = " " }, "label is required"},
		} {
			t.Run(name, func(t *testing.T) {
				row := tc.entry()
				tc.mutate(&row)
				requireErrorContains(t, validateViewInspectorRegistry(with(row), "registry"), tc.want)
			})
		}
		requireErrorContains(t, validateViewInspectorRegistry(with(controlEntry(), controlEntry()), "registry"), "duplicates entry committed_sources_for_record of profile import")

		for name, tc := range map[string]struct {
			entries []viewInspectorRecordContextEntry
			mutate  func(*recordContextClosure)
			want    string
		}{
			"undeclared route family": {[]viewInspectorRecordContextEntry{controlEntry()}, func(c *recordContextClosure) {
				c.routeFamilies["import"] = map[string]struct{}{"/api/v1/import-sessions": {}}
			}, "which profile import does not declare"},
			"undiscovered surface": {[]viewInspectorRecordContextEntry{controlEntry()}, func(c *recordContextClosure) {
				c.views = map[string]inspectorViewFacts{}
			}, "is not a discovered view schema"},
			"import applies to every target": {[]viewInspectorRecordContextEntry{controlEntry()}, func(c *recordContextClosure) {
				c.views["cartulary.view.other.v1"] = inspectorViewFacts{}
				c.importTargets["cartulary.view.other.v1"] = struct{}{}
			}, "must apply to exactly the 2 Import view targets"},
			"import names a non-target": {[]viewInspectorRecordContextEntry{controlEntry()}, func(c *recordContextClosure) {
				c.views["cartulary.view.other.v1"] = inspectorViewFacts{}
				c.importTargets = map[string]struct{}{"cartulary.view.other.v1": {}}
			}, "is not an Import view target"},
			"seed field not a scalar string": {[]viewInspectorRecordContextEntry{workspaceEntry()}, func(c *recordContextClosure) {
				c.views[view].readKinds["indicator.normalized_value"] = "collection"
			}, "seed.field_key indicator.normalized_value is not a scalar string field of cartulary.view.test.v1"},
			"eligibility field without a closed set": {[]viewInspectorRecordContextEntry{workspaceEntry()}, func(c *recordContextClosure) {
				c.closedTokenSets = map[string][]string{}
			}, "whose values Core limits to a closed token set"},
			"eligibility value outside the set": {[]viewInspectorRecordContextEntry{func() viewInspectorRecordContextEntry {
				row := workspaceEntry()
				row.Eligibility.Values = []string{"ipv4_addr", "mac_addr"}
				return row
			}()}, func(*recordContextClosure) {}, "names mac_addr, which is outside the closed token set of indicator.indicator_type"},
			"undeclared workspace": {[]viewInspectorRecordContextEntry{workspaceEntry()}, func(c *recordContextClosure) {
				c.workspaces = map[string]map[string]struct{}{}
			}, "is not declared by an incident_workspace contribution of profile network_flow_activity"},
			"owner publishes no declaration": {[]viewInspectorRecordContextEntry{workspaceEntry()}, func(c *recordContextClosure) {
				c.entryTargets = map[string]map[string]map[string]struct{}{}
			}, "profile network_flow_activity publishes none"},
			"entry target absent from the declaration": {[]viewInspectorRecordContextEntry{workspaceEntry()}, func(c *recordContextClosure) {
				c.entryTargets["network_flow_activity"]["network_analysis"] = map[string]struct{}{"network_flow.other": {}}
			}, "is absent from the typed entry-target declaration of profile network_flow_activity"},
		} {
			t.Run(name, func(t *testing.T) {
				facts := closure()
				tc.mutate(&facts)
				requireErrorContains(t, validateRecordContextEntryClosure(with(tc.entries...), facts), tc.want)
			})
		}

		enumEntry := workspaceEntry()
		enumEntry.Eligibility = recordContextEligibility{Kind: "field_in", FieldKey: "indicator.lifecycle_state", Values: []string{"active"}}
		if err := validateRecordContextEntryClosure(with(enumEntry), closure()); err != nil {
			t.Fatalf("an enum field is a closed token set: %v", err)
		}
		omitted := controlEntry()
		omitted.SourceViewSchemaIDs = []string{view, optionalView}
		if err := validateRecordContextEntryClosure(with(omitted), closure()); err != nil {
			t.Fatalf("an omitted optional surface leaves the entry closed: %v", err)
		}
	})

	t.Run("structure", func(t *testing.T) {
		const other = "cartulary.view.other.v1"
		pivot := feature("surface_pivot.other", "workflow", "surface_pivot", "view_query_route", view)
		pivot.Bindings[0].SeedBindings = []any{seed("selected_record_id")}
		groups := expectedInspectorGroups(registry(readRow(), pivot), view)
		facts := map[string]inspectorViewFacts{
			view:  {},
			other: {filterable: map[string]struct{}{"other.related_record": {}}},
		}
		err := validateInspectorConfigStructure(groups, []string{"details", "relationships", "workflow"}, view, facts)
		requireErrorContains(t, err, "declares panel relationships without its relationships.read feature group")

		panels := []string{"details", "workflow"}
		if err := validateInspectorConfigStructure(groups, panels, view, facts); err != nil {
			t.Fatalf("expected a valid structure, got %v", err)
		}

		facts[view] = inspectorViewFacts{hasWritable: true}
		err = validateInspectorConfigStructure(groups, panels, view, facts)
		requireErrorContains(t, err, "must carry details.update because the schema declares an existing-row writable field")
		facts[view] = inspectorViewFacts{}

		update := expectedInspectorGroups(registry(readRow(), feature("details.update", "details", "record_patch", "record_patch_route", view)), view)
		err = validateInspectorConfigStructure(update, []string{"details"}, view, facts)
		requireErrorContains(t, err, "must not carry details.update because the schema declares no existing-row writable field")

		facts[other] = inspectorViewFacts{}
		err = validateInspectorConfigStructure(groups, panels, view, facts)
		requireErrorContains(t, err, "other.related_record is not filterable on the pivot target")

		facts[other] = inspectorViewFacts{
			filterable: map[string]struct{}{"other.related_record": {}},
			technical:  map[string]struct{}{"other.related_record": {}},
		}
		err = validateInspectorConfigStructure(groups, panels, view, facts)
		requireErrorContains(t, err, "is a technical field and cannot seed a pivot")

		delete(facts, other)
		err = validateInspectorConfigStructure(groups, panels, view, facts)
		requireErrorContains(t, err, "cartulary.view.other.v1 is not a discovered view schema")
	})
}

func loadTestViewInspectorRegistry(t *testing.T) viewInspectorRegistry {
	t.Helper()
	root, err := repoRoot()
	if err != nil {
		t.Fatalf("find repository root: %v", err)
	}
	registry, err := loadViewInspectorRegistry(root)
	if err != nil {
		t.Fatalf("load view Inspector registry: %v", err)
	}
	return registry
}

func validViewSchema(id string) map[string]any {
	return map[string]any{
		"$schema":                      contractDraft202012Schema,
		"schema_id":                    viewSchemaDefinitionSchemaID,
		"view_schema_id":               id,
		"title":                        "Test View",
		"surface_kind":                 "built_in_sheet",
		"source_record_types":          []any{"note"},
		"technical_fields":             []any{"record_id"},
		"required_reference_pack_keys": []any{},
		"default_visible_fields":       []any{"name"},
		"default_hidden_fields":        []any{"record_id"},
		"default_sort": []any{
			map[string]any{
				"field_key": "record_id",
				"direction": "asc",
			},
		},
		"sort_fields":                 []any{"name"},
		"sort_null_order":             "last",
		"filter_fields":               []any{"name"},
		"synthetic_filter_predicates": []any{},
		"grouping_fields":             []any{},
		"create_capable":              true,
		"create_inputs":               []any{},
		"inline_create":               map[string]any{"permits_zero_field_create": false},
		"fields":                      []any{validViewField("name")},
	}
}

// validComposedViewSchema is validViewSchema as the generator emits it.
func validComposedViewSchema(id string) map[string]any {
	schema := validViewSchema(id)
	schema["schema_id"] = composedViewSchemaSchemaID
	schema["inspector_config"] = validInspectorConfig(id)
	return schema
}

func validInspectorConfig(id string) map[string]any {
	return map[string]any{
		"inspector_config_schema_id":   "cartulary.inspector_config.v1",
		"view_schema_id":               id,
		"default_open":                 false,
		"subject_binding":              map[string]any{"kind": "selected_record"},
		"no_row_state":                 "no_row_selected",
		"unsupported_feature_behavior": "omit_feature",
		"panels": []any{
			map[string]any{"panel_id": "details", "label": "Details"},
		},
		"feature_groups": []any{validInspectorFeatureGroup("details.read")},
	}
}

func validInspectorFeatureGroup(key string) map[string]any {
	return map[string]any{
		"feature_group_key":       key,
		"panel_id":                "details",
		"label":                   "Details panel",
		"minimum_incident_role":   nil,
		"mutates":                 false,
		"requires_confirmation":   false,
		"route_binding":           map[string]any{"kind": "panel_read", "owner": "current_row_projection"},
		"seed_bindings":           []any{},
		"disabled_when":           []any{"no_row_selected"},
		"success_result_behavior": "preserve_selected_row",
		"failure_result_behavior": "show_same_shell_error_preserve_selection",
	}
}

func validViewField(key string) map[string]any {
	return map[string]any{
		"field_key":                    key,
		"label":                        "Name",
		"default_hidden":               false,
		"sortable":                     true,
		"header_sort_field_key":        nil,
		"filter_ops":                   []any{"eq"},
		"groupable":                    true,
		"read_kind":                    "scalar",
		"write_kind":                   "direct_value",
		"grid_editable":                true,
		"conflict_resolution_class":    nil,
		"entity_binding_mode":          nil,
		"string_contract_id":           nil,
		"direct_scalar_contract_id":    nil,
		"direct_reference_contract_id": nil,
		"clearable":                    true,
		"writable":                     true,
		"read_model":                   "record",
		"write_target":                 key,
	}
}

func validErrorRegistry() map[string]any {
	return map[string]any{
		"$schema":     contractDraft202012Schema,
		"registry_id": "cartulary.errors.v1",
		"note":        "test registry",
		"errors": []any{
			validErrorEntry("cartulary.test.conflict", "409"),
		},
	}
}

func validReasonRegistry(errorCode string, reasonCodes ...string) map[string]any {
	entries := make([]any, 0, len(reasonCodes))
	for _, reasonCode := range reasonCodes {
		entries = append(entries, validReasonCode(reasonCode))
	}
	return map[string]any{
		"error_code":   errorCode,
		"reason_codes": entries,
	}
}

func validReasonCode(code string) map[string]any {
	return map[string]any{
		"code":    code,
		"summary": "test reason",
	}
}

func validContractFamilyEntry(familyID, root, status, goName string, order int, activationDependencyIDs []any) map[string]any {
	if activationDependencyIDs == nil {
		activationDependencyIDs = []any{}
	}
	return map[string]any{
		"family_id":                 familyID,
		"contract_root":             root,
		"generation_status":         status,
		"go_name":                   goName,
		"output_order":              order,
		"generated_outputs":         []any{"internal/gen/contracts/" + familyID + "_gen.go"},
		"typescript_projections":    []any{},
		"activation_dependency_ids": activationDependencyIDs,
		"description":               "test family",
	}
}

func validErrorEntry(code string, status string) map[string]any {
	return map[string]any{
		"code":        code,
		"http_status": json.Number(status),
		"summary":     "test error",
	}
}

func writeJSONFile(t *testing.T, file string, value any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatalf("create fixture dir: %v", err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	if err := os.WriteFile(file, append(data, '\n'), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

func requireErrorContains(t *testing.T, err error, substring string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error containing %q", substring)
	}
	if !strings.Contains(err.Error(), substring) {
		t.Fatalf("expected error containing %q, got %q", substring, err.Error())
	}
}

func checkExtensionImportReferences(t *testing.T, root string) {
	for _, kind := range []string{"schema", "algorithm", "retired harness"} {
		t.Run(kind, func(t *testing.T) {
			directory := extensionInputFixture(t, root, func(_ string, object map[string]any) {
				if object["schema_id"] != "cartulary.extension_dependency_declaration_set.v3" {
					return
				}
				for _, raw := range object["dependencies"].([]any) {
					row := raw.(map[string]any)
					if row["dependency_id"] != "testing_harness" {
						continue
					}
					field, id := "imported_schema_ids", "cartulary.unimplemented.v1"
					if kind == "algorithm" {
						field, id = "imported_algorithm_ids", "unimplemented_v1"
					}
					if kind == "retired harness" {
						id = "cartulary.harness_row_result.v5"
					}
					row[field] = []any{id}
				}
			})
			if _, err := deriveExtensionArtifacts(directory); err == nil {
				t.Fatal("generated unresolved dependency import")
			}
		})
	}
}
