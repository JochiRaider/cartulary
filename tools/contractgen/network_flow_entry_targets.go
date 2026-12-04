package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	networkFlowEntryTargetsFile     = "workspace-entry-targets.v1.json"
	networkFlowEntryTargetsPath     = "contracts/network-flow/" + networkFlowEntryTargetsFile
	networkFlowEntryTargetsSchemaID = "cartulary.network_flow.workspace_entry_targets.v1"
	networkFlowProfileID            = "network_flow_activity"
	networkFlowOwnerID              = "module.networkflow"
	networkFlowContractIndexPath    = "contracts/network-flow/index.json"
)

var (
	networkFlowEntryTargetsKeys    = stringSet("$schema", "schema_id", "profile_id", "owner_id", "note", "entry_targets")
	networkFlowEntryTargetItemKeys = stringSet("workspace_key", "entry_target", "field_key", "op")
)

// networkFlowEntryTarget is one Network Analysis entry target (NF-REQ-054g):
// the token a Core record-context entry hands to the workspace, and the
// filter field and operator the workspace applies to the seed value.
type networkFlowEntryTarget struct {
	WorkspaceKey string
	EntryTarget  string
	FieldKey     string
	Op           string
}

// networkFlowEntryTargets is the Network Flow owner's typed entry-target
// declaration. It is a build-time fact outside the contract index and the
// Extensions owner fragment, so it changes no descriptor or binding digest.
type networkFlowEntryTargets struct {
	ProfileID string
	Targets   []networkFlowEntryTarget
}

func validateNetworkFlowContractInput(relativePath string, value any) error {
	if relativePath != networkFlowEntryTargetsFile {
		// The other Network Flow artifacts keep their own owners' checks.
		return nil
	}
	_, err := parseNetworkFlowEntryTargets(value)
	return err
}

func parseNetworkFlowEntryTargets(value any) (networkFlowEntryTargets, error) {
	const label = networkFlowEntryTargetsPath
	object, err := asObject(value, label)
	if err != nil {
		return networkFlowEntryTargets{}, err
	}
	if err := requireAllowedKeys(object, networkFlowEntryTargetsKeys, label); err != nil {
		return networkFlowEntryTargets{}, err
	}
	if err := requireDraftSchema(object, label); err != nil {
		return networkFlowEntryTargets{}, err
	}
	for key, want := range map[string]string{
		"schema_id":  networkFlowEntryTargetsSchemaID,
		"profile_id": networkFlowProfileID,
		"owner_id":   networkFlowOwnerID,
	} {
		got, err := requiredString(object, key, label)
		if err != nil {
			return networkFlowEntryTargets{}, err
		}
		if got != want {
			return networkFlowEntryTargets{}, fmt.Errorf("%s.%s must be %s", label, key, want)
		}
	}
	if _, err := requiredString(object, "note", label); err != nil {
		return networkFlowEntryTargets{}, err
	}
	rows, err := objectArray(object["entry_targets"], label+".entry_targets")
	if err != nil {
		return networkFlowEntryTargets{}, err
	}
	declaration := networkFlowEntryTargets{ProfileID: networkFlowProfileID}
	seen := map[[2]string]struct{}{}
	for index, row := range rows {
		itemLabel := fmt.Sprintf("%s.entry_targets[%d]", label, index+1)
		if err := requireAllowedKeys(row, networkFlowEntryTargetItemKeys, itemLabel); err != nil {
			return networkFlowEntryTargets{}, err
		}
		var target networkFlowEntryTarget
		for _, member := range []struct {
			key    string
			into   *string
			dotted bool
		}{
			{"workspace_key", &target.WorkspaceKey, false},
			{"entry_target", &target.EntryTarget, true},
			{"field_key", &target.FieldKey, true},
			{"op", &target.Op, false},
		} {
			value, err := requiredString(row, member.key, itemLabel)
			if err != nil {
				return networkFlowEntryTargets{}, err
			}
			if !isInspectorFeatureKey(value) || (!member.dotted && strings.Contains(value, ".")) {
				return networkFlowEntryTargets{}, fmt.Errorf("%s.%s %q is not a valid token", itemLabel, member.key, value)
			}
			*member.into = value
		}
		identity := [2]string{target.WorkspaceKey, target.EntryTarget}
		if _, duplicate := seen[identity]; duplicate {
			return networkFlowEntryTargets{}, fmt.Errorf("%s repeats entry target %s of workspace %s", itemLabel, target.EntryTarget, target.WorkspaceKey)
		}
		seen[identity] = struct{}{}
		declaration.Targets = append(declaration.Targets, target)
	}
	return declaration, nil
}

func loadNetworkFlowEntryTargets(root string) (networkFlowEntryTargets, error) {
	//cartulary:reads contracts/network-flow/workspace-entry-targets.v1.json
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(networkFlowEntryTargetsPath)))
	if err != nil {
		return networkFlowEntryTargets{}, fmt.Errorf("read Network Flow entry targets: %w", err)
	}
	value, err := decodeContract(raw)
	if err != nil {
		return networkFlowEntryTargets{}, fmt.Errorf("decode %s: %w", networkFlowEntryTargetsPath, err)
	}
	return parseNetworkFlowEntryTargets(value)
}

// entryTargetsByWorkspace returns the declaration in the shape the
// record-context closure checks: profile, then workspace key, then target.
func (declaration networkFlowEntryTargets) entryTargetsByWorkspace() map[string]map[string]map[string]struct{} {
	byWorkspace := map[string]map[string]struct{}{}
	for _, target := range declaration.Targets {
		if byWorkspace[target.WorkspaceKey] == nil {
			byWorkspace[target.WorkspaceKey] = map[string]struct{}{}
		}
		byWorkspace[target.WorkspaceKey][target.EntryTarget] = struct{}{}
	}
	return map[string]map[string]map[string]struct{}{declaration.ProfileID: byWorkspace}
}

// validateNetworkFlowContractFamily proves that every entry target applies a
// filter field and operator that the Network Flow filter grammar admits with
// one scalar value, so a seed value is exactly one filter operand.
func validateNetworkFlowContractFamily(root string) error {
	declaration, err := loadNetworkFlowEntryTargets(root)
	if err != nil {
		return err
	}
	scalar, err := loadNetworkFlowScalarFilterOperators(root)
	if err != nil {
		return err
	}
	return checkNetworkFlowEntryTargetOperators(declaration, scalar)
}

// checkNetworkFlowEntryTargetOperators fails when an entry target applies a
// field and operator outside the scalar filter pairs.
func checkNetworkFlowEntryTargetOperators(declaration networkFlowEntryTargets, scalar map[[2]string]struct{}) error {
	for index, target := range declaration.Targets {
		if _, ok := scalar[[2]string{target.FieldKey, target.Op}]; !ok {
			return fmt.Errorf("%s.entry_targets[%d] applies %s %s, which the Network Flow filter grammar does not admit with one scalar value", networkFlowEntryTargetsPath, index+1, target.FieldKey, target.Op)
		}
	}
	return nil
}

// loadNetworkFlowScalarFilterOperators reads the (field key, operator) pairs
// whose filter variant in the indexed schema bundle takes one scalar value.
func loadNetworkFlowScalarFilterOperators(root string) (map[[2]string]struct{}, error) {
	//cartulary:reads contracts/network-flow/index.json
	read := func(path string) (map[string]any, error) {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		value, err := decodeContract(raw)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		return asObject(value, path)
	}
	index, err := read(networkFlowContractIndexPath)
	if err != nil {
		return nil, err
	}
	files, err := asObject(index["contract_files"], networkFlowContractIndexPath+".contract_files")
	if err != nil {
		return nil, err
	}
	bundlePath, err := requiredString(files, "schemas", networkFlowContractIndexPath+".contract_files")
	if err != nil {
		return nil, err
	}
	bundle, err := read(bundlePath)
	if err != nil {
		return nil, err
	}
	definitions, err := asObject(bundle["$defs"], bundlePath+".$defs")
	if err != nil {
		return nil, err
	}
	filter, err := asObject(definitions["Filter"], bundlePath+".$defs.Filter")
	if err != nil {
		return nil, err
	}
	pairs := map[[2]string]struct{}{}
	var collect func(node map[string]any, label string) error
	collect = func(node map[string]any, label string) error {
		if ref, ok := node["$ref"].(string); ok {
			name, found := strings.CutPrefix(ref, "#/$defs/")
			if !found {
				return fmt.Errorf("%s names an external reference %s", label, ref)
			}
			target, err := asObject(definitions[name], bundlePath+".$defs."+name)
			if err != nil {
				return err
			}
			return collect(target, bundlePath+".$defs."+name)
		}
		if variants, ok := node["oneOf"].([]any); ok {
			for position, variant := range variants {
				object, err := asObject(variant, fmt.Sprintf("%s.oneOf[%d]", label, position+1))
				if err != nil {
					return err
				}
				if err := collect(object, fmt.Sprintf("%s.oneOf[%d]", label, position+1)); err != nil {
					return err
				}
			}
			return nil
		}
		properties, _ := node["properties"].(map[string]any)
		value, _ := properties["value"].(map[string]any)
		for depth := 0; value != nil && depth < 8; depth++ {
			ref, ok := value["$ref"].(string)
			if !ok {
				break
			}
			name, _ := strings.CutPrefix(ref, "#/$defs/")
			value, _ = definitions[name].(map[string]any)
		}
		if value == nil || value["type"] == "array" || value["type"] == "object" {
			return nil
		}
		fieldKey, _ := properties["field_key"].(map[string]any)
		op, _ := properties["op"].(map[string]any)
		fieldKeys, _ := fieldKey["enum"].([]any)
		ops, _ := op["enum"].([]any)
		for _, rawField := range fieldKeys {
			for _, rawOp := range ops {
				field, _ := rawField.(string)
				operator, _ := rawOp.(string)
				pairs[[2]string{field, operator}] = struct{}{}
			}
		}
		return nil
	}
	if err := collect(filter, bundlePath+".$defs.Filter"); err != nil {
		return nil, err
	}
	if len(pairs) == 0 {
		return nil, fmt.Errorf("%s.$defs.Filter admits no scalar filter", bundlePath)
	}
	return pairs, nil
}
