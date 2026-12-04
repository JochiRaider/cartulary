package main

import (
	"encoding/json"
	"testing"
)

// TestNetworkFlowEntryTargetDeclarationClosesTheRecordContextRow proves G-N1
// (Core 01 REQ-01-711, NF-REQ-054g): the Network Flow owner's typed
// entry-target declaration admits the registry's Network Flow record-context
// row, and generation fails when the row's entry target leaves the
// declaration or the profile publishes no declaration.
func TestNetworkFlowEntryTargetDeclarationClosesTheRecordContextRow(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateNetworkFlowContractFamily(root); err != nil {
		t.Fatalf("the checked-in declaration must apply a scalar filter: %v", err)
	}
	declaration, err := loadNetworkFlowEntryTargets(root)
	if err != nil {
		t.Fatal(err)
	}
	registry := loadTestViewInspectorRegistry(t)
	_, definitions, err := readViewSchemaDefinitions(root)
	if err != nil {
		t.Fatal(err)
	}
	facts := map[string]inspectorViewFacts{}
	for _, definition := range definitions {
		facts[definition["view_schema_id"].(string)] = collectInspectorViewFacts(definition)
	}
	closure, err := loadRecordContextClosure(root, facts)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateRecordContextEntryClosure(registry, closure); err != nil {
		t.Fatalf("the checked-in registry must close over the declaration: %v", err)
	}

	var row *viewInspectorRecordContextEntry
	for index := range registry.RecordContextEntries {
		if registry.RecordContextEntries[index].Destination.Kind == recordContextDestinationWorkspace {
			row = &registry.RecordContextEntries[index]
		}
	}
	if row == nil {
		t.Fatal("the registry holds no extension_workspace record-context entry")
	}

	t.Run("entry target removed from the declaration", func(t *testing.T) {
		narrowed := networkFlowEntryTargets{ProfileID: declaration.ProfileID}
		for _, target := range declaration.Targets {
			if target.EntryTarget != row.Destination.EntryTarget {
				narrowed.Targets = append(narrowed.Targets, target)
			}
		}
		withoutTarget := closure
		withoutTarget.entryTargets = narrowed.entryTargetsByWorkspace()
		requireErrorContains(t, validateRecordContextEntryClosure(registry, withoutTarget),
			"entry_target "+row.Destination.EntryTarget+" is absent from the typed entry-target declaration of profile "+row.ProfileID)
	})

	t.Run("profile publishes no declaration", func(t *testing.T) {
		withoutDeclaration := closure
		withoutDeclaration.entryTargets = map[string]map[string]map[string]struct{}{}
		requireErrorContains(t, validateRecordContextEntryClosure(registry, withoutDeclaration), "profile "+row.ProfileID+" publishes none")
	})
}

// TestNetworkFlowEntryTargetDeclarationIsClosed proves the declaration's
// shape: closed members, the owner's identity, one item per target, and a
// field and operator that take exactly one scalar filter operand.
func TestNetworkFlowEntryTargetDeclarationIsClosed(t *testing.T) {
	valid := func() map[string]any {
		return map[string]any{
			"$schema":    contractDraft202012Schema,
			"schema_id":  networkFlowEntryTargetsSchemaID,
			"profile_id": networkFlowProfileID,
			"owner_id":   networkFlowOwnerID,
			"note":       "Fixture.",
			"entry_targets": []any{map[string]any{
				"workspace_key": "network_analysis", "entry_target": "network_flow.endpoint_ip",
				"field_key": "network_flow.endpoint_ip", "op": "eq",
			}},
		}
	}
	item := func(document map[string]any) map[string]any {
		return document["entry_targets"].([]any)[0].(map[string]any)
	}
	if _, err := parseNetworkFlowEntryTargets(valid()); err != nil {
		t.Fatalf("expected a valid declaration, got %v", err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(map[string]any)
		want   string
	}{
		{"unknown member", func(d map[string]any) { d["entry_point"] = "x" }, "entry_point"},
		{"other profile", func(d map[string]any) { d["profile_id"] = "import" }, "profile_id must be network_flow_activity"},
		{"other owner", func(d map[string]any) { d["owner_id"] = "module.extensions" }, "owner_id must be module.networkflow"},
		{"no targets", func(d map[string]any) { d["entry_targets"] = []any{} }, "entry_targets must be a non-empty array"},
		{"unknown item member", func(d map[string]any) { item(d)["value"] = "192.0.2.1" }, "value"},
		{"dotted workspace", func(d map[string]any) { item(d)["workspace_key"] = "network.analysis" }, "workspace_key \"network.analysis\" is not a valid token"},
		{"repeated target", func(d map[string]any) {
			d["entry_targets"] = append(d["entry_targets"].([]any), item(d))
		}, "repeats entry target network_flow.endpoint_ip of workspace network_analysis"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			document := valid()
			raw, _ := json.Marshal(document)
			var copied map[string]any
			_ = json.Unmarshal(raw, &copied)
			tc.mutate(copied)
			_, err := parseNetworkFlowEntryTargets(copied)
			requireErrorContains(t, err, tc.want)
		})
	}

	root, err := repoRoot()
	if err != nil {
		t.Fatal(err)
	}
	scalar, err := loadNetworkFlowScalarFilterOperators(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, fieldKey, op string }{
		{"array operand", "network_flow.endpoint_ip", "in"},
		{"range operand", "network_flow.endpoint_a_port", "range"},
		{"no operand", "network_flow.exporter_id", "is_null"},
		{"unfilterable field", "network_flow.direction", "eq"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			declaration := networkFlowEntryTargets{ProfileID: networkFlowProfileID, Targets: []networkFlowEntryTarget{{
				WorkspaceKey: "network_analysis", EntryTarget: "network_flow.endpoint_ip", FieldKey: tc.fieldKey, Op: tc.op,
			}}}
			requireErrorContains(t, checkNetworkFlowEntryTargetOperators(declaration, scalar), "applies "+tc.fieldKey+" "+tc.op+", which the Network Flow filter grammar does not admit with one scalar value")
		})
	}
}
