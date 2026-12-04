package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// relatedRecordPredicateSuffix ends the key of the Core 01 REQ-01-709
// related-record predicate.
const relatedRecordPredicateSuffix = ".related_record"

const (
	viewInspectorRegistrySchemaID = "cartulary.view_inspector_registry.v3"
	viewInspectorRegistryID       = "cartulary.view_inspector.base.v3"
)

// viewInspectorRegistry is the typed projection of the Core 01 feature-group
// key table: one complete row per key, with the surfaces that carry it. It is
// the only authored source of every emitted inspector_config_v1.
type viewInspectorRegistry struct {
	Schema     string `json:"$schema"`
	SchemaID   string `json:"schema_id"`
	RegistryID string `json:"registry_id"`
	Note       string `json:"note"`
	// InspectorConfigDefaults holds the members every inspector_config_v1
	// carries unchanged.
	InspectorConfigDefaults inspectorConfigDefaults `json:"inspector_config_defaults"`
	// OptionalViewSchemaIDs are the standardized optional workbook surfaces of
	// Core 01 REQ-01-579. A distribution implements one exactly when its view
	// schema index lists it.
	OptionalViewSchemaIDs []string                  `json:"optional_view_schema_ids"`
	Vocabularies          viewInspectorVocabularies `json:"vocabularies"`
	Features              []viewInspectorFeature    `json:"features"`
	// RecordContextEntries is the Core-owned hand-off registry of Core 01
	// REQ-01-711.
	RecordContextEntries []viewInspectorRecordContextEntry `json:"record_context_entries"`
}

type inspectorConfigDefaults struct {
	InspectorConfigSchemaID    string                  `json:"inspector_config_schema_id"`
	DefaultOpen                bool                    `json:"default_open"`
	SubjectBinding             inspectorSubjectBinding `json:"subject_binding"`
	NoRowState                 string                  `json:"no_row_state"`
	UnsupportedFeatureBehavior string                  `json:"unsupported_feature_behavior"`
}

type inspectorSubjectBinding struct {
	Kind string `json:"kind"`
}

// viewInspectorRecordContextEntry is one record_context_entry_v2: a hand-off
// from one selected record to an entry that a claimed profile owns.
type viewInspectorRecordContextEntry struct {
	ProfileID           string                   `json:"profile_id"`
	EntryKey            string                   `json:"entry_key"`
	RouteFamily         string                   `json:"route_family"`
	SourceViewSchemaIDs []string                 `json:"source_view_schema_ids"`
	Label               string                   `json:"label"`
	Seed                recordContextSeed        `json:"seed"`
	Eligibility         recordContextEligibility `json:"eligibility"`
	Destination         recordContextDestination `json:"destination"`
	MinimumIncidentRole string                   `json:"minimum_incident_role"`
	ClosedIncident      string                   `json:"closed_incident"`
}

// The kinds of the REQ-01-711 member table. Each kind admits exactly the
// members its struct field comments name.
const (
	recordContextSeedRecordID         = "selected_record_id"
	recordContextSeedFieldValue       = "selected_field_value"
	recordContextEligibilityAlways    = "always"
	recordContextEligibilityFieldIn   = "field_in"
	recordContextDestinationControl   = "incident_control"
	recordContextDestinationWorkspace = "extension_workspace"
	recordContextMaxEligibilityValues = 16
)

type recordContextSeed struct {
	Kind string `json:"kind"`
	// FieldKey is present exactly for selected_field_value.
	FieldKey string `json:"field_key,omitempty"`
}

type recordContextEligibility struct {
	Kind string `json:"kind"`
	// FieldKey and Values are present exactly for field_in.
	FieldKey string   `json:"field_key,omitempty"`
	Values   []string `json:"values,omitempty"`
}

type recordContextDestination struct {
	Kind string `json:"kind"`
	// ControlKey is present exactly for incident_control.
	ControlKey string `json:"control_key,omitempty"`
	// WorkspaceKey and EntryTarget are present exactly for extension_workspace.
	WorkspaceKey string `json:"workspace_key,omitempty"`
	EntryTarget  string `json:"entry_target,omitempty"`
}

type viewInspectorVocabularies struct {
	Panels                        []viewInspectorPanel           `json:"panels"`
	RouteKinds                    []string                       `json:"route_kinds"`
	RouteOwners                   []string                       `json:"route_owners"`
	IncidentRoles                 []string                       `json:"incident_roles"`
	DisabledConditions            []string                       `json:"disabled_conditions"`
	SuccessResultBehaviors        []string                       `json:"success_result_behaviors"`
	FailureResultBehaviors        []string                       `json:"failure_result_behaviors"`
	SeedSourceKinds               []string                       `json:"seed_source_kinds"`
	FeatureKeyPrefixes            []string                       `json:"feature_key_prefixes"`
	RecordContextControls         []string                       `json:"record_context_control_keys"`
	RecordContextSeedFields       []string                       `json:"record_context_seed_field_keys"`
	RecordContextWorkspaceTargets []viewInspectorWorkspaceTarget `json:"record_context_workspace_targets"`
}

// viewInspectorPanel is one panel in Core 01 panel order with its label.
type viewInspectorPanel struct {
	PanelID string `json:"panel_id"`
	Label   string `json:"label"`
}

// viewInspectorWorkspaceTarget is one member of the Core-owned closed
// (profile_id, workspace_key, entry_target) vocabulary of REQ-01-711.
type viewInspectorWorkspaceTarget struct {
	ProfileID    string `json:"profile_id"`
	WorkspaceKey string `json:"workspace_key"`
	EntryTarget  string `json:"entry_target"`
}

func (vocabularies viewInspectorVocabularies) panelIDs() []string {
	ids := make([]string, 0, len(vocabularies.Panels))
	for _, panel := range vocabularies.Panels {
		ids = append(ids, panel.PanelID)
	}
	return ids
}

type viewInspectorFeature struct {
	FeatureGroupKey string `json:"feature_group_key"`
	// Label is the one authored label of the key on every surface.
	Label                 string                 `json:"label"`
	PanelID               string                 `json:"panel_id"`
	MinimumIncidentRole   *string                `json:"minimum_incident_role"`
	Mutates               bool                   `json:"mutates"`
	RequiresConfirmation  bool                   `json:"requires_confirmation"`
	DisabledWhen          []string               `json:"disabled_when"`
	SuccessResultBehavior string                 `json:"success_result_behavior"`
	FailureResultBehavior string                 `json:"failure_result_behavior"`
	Bindings              []viewInspectorBinding `json:"bindings"`
}

// viewInspectorBinding is one variant of a key. A key's variants differ only
// in the two members held here.
type viewInspectorBinding struct {
	ViewSchemaIDs []string       `json:"view_schema_ids"`
	RouteBinding  map[string]any `json:"route_binding"`
	SeedBindings  []any          `json:"seed_bindings"`
}

const (
	inspectorCreateRelatedPrefix = "create_related."
	inspectorCreateLabelPrefix   = "New "
)

var (
	viewInspectorRegistryKeys = stringSet(
		"$schema", "schema_id", "registry_id", "note", "inspector_config_defaults", "optional_view_schema_ids",
		"vocabularies", "features", "record_context_entries",
	)
	viewInspectorEntryKeys      = stringSet("profile_id", "entry_key", "route_family", "source_view_schema_ids", "label", "seed", "eligibility", "destination", "minimum_incident_role", "closed_incident")
	viewInspectorVocabularyKeys = stringSet(
		"panels", "route_kinds", "route_owners", "incident_roles", "disabled_conditions",
		"success_result_behaviors", "failure_result_behaviors", "seed_source_kinds", "feature_key_prefixes",
		"record_context_control_keys", "record_context_seed_field_keys", "record_context_workspace_targets",
	)
	viewInspectorFeatureKeys = stringSet(
		"feature_group_key", "label", "panel_id", "minimum_incident_role", "mutates", "requires_confirmation",
		"disabled_when", "success_result_behavior", "failure_result_behavior", "bindings",
	)
	viewInspectorBindingKeys         = stringSet("view_schema_ids", "route_binding", "seed_bindings")
	viewInspectorDefaultsKeys        = stringSet("inspector_config_schema_id", "default_open", "subject_binding", "no_row_state", "unsupported_feature_behavior")
	viewInspectorWorkspaceTargetKeys = stringSet("profile_id", "workspace_key", "entry_target")
	// The union of the members any kind admits; validateRecordContextEntries
	// then holds each kind to its own members.
	recordContextEntryMemberKeys = map[string]map[string]struct{}{
		"seed":        stringSet("kind", "field_key"),
		"eligibility": stringSet("kind", "field_key", "values"),
		"destination": stringSet("kind", "control_key", "workspace_key", "entry_target"),
	}
)

func validateViewInspectorRegistryShape(value any, relativePath string) error {
	object, err := asObject(value, relativePath)
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(object, viewInspectorRegistryKeys, relativePath); err != nil {
		return err
	}
	vocabularies, err := asObject(object["vocabularies"], relativePath+".vocabularies")
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(vocabularies, viewInspectorVocabularyKeys, relativePath+".vocabularies"); err != nil {
		return err
	}
	for _, member := range []struct {
		name string
		keys map[string]struct{}
	}{{"panels", inspectorPanelKeys}, {"record_context_workspace_targets", viewInspectorWorkspaceTargetKeys}} {
		rows, err := objectArray(vocabularies[member.name], relativePath+".vocabularies."+member.name)
		if err != nil {
			return err
		}
		for index, row := range rows {
			if err := requireAllowedKeys(row, member.keys, fmt.Sprintf("%s.vocabularies.%s[%d]", relativePath, member.name, index+1)); err != nil {
				return err
			}
		}
	}
	defaults, err := asObject(object["inspector_config_defaults"], relativePath+".inspector_config_defaults")
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(defaults, viewInspectorDefaultsKeys, relativePath+".inspector_config_defaults"); err != nil {
		return err
	}
	subject, err := asObject(defaults["subject_binding"], relativePath+".inspector_config_defaults.subject_binding")
	if err != nil {
		return err
	}
	if err := requireAllowedKeys(subject, inspectorSubjectKeys, relativePath+".inspector_config_defaults.subject_binding"); err != nil {
		return err
	}
	if _, err := stringArray(object["optional_view_schema_ids"], relativePath+".optional_view_schema_ids", false); err != nil {
		return err
	}
	features, err := objectArray(object["features"], relativePath+".features")
	if err != nil {
		return err
	}
	for index, feature := range features {
		featureLabel := fmt.Sprintf("%s.features[%d]", relativePath, index+1)
		if err := requireAllowedKeys(feature, viewInspectorFeatureKeys, featureLabel); err != nil {
			return err
		}
		for key := range viewInspectorFeatureKeys {
			if _, ok := feature[key]; !ok {
				return fmt.Errorf("%s.%s is required", featureLabel, key)
			}
		}
		bindings, err := objectArray(feature["bindings"], featureLabel+".bindings")
		if err != nil {
			return err
		}
		for bindingIndex, binding := range bindings {
			bindingLabel := fmt.Sprintf("%s.bindings[%d]", featureLabel, bindingIndex+1)
			if err := requireAllowedKeys(binding, viewInspectorBindingKeys, bindingLabel); err != nil {
				return err
			}
			route, err := asObject(binding["route_binding"], bindingLabel+".route_binding")
			if err != nil {
				return err
			}
			if err := validateInspectorRouteBinding(route, bindingLabel+".route_binding"); err != nil {
				return err
			}
			if err := validateInspectorSeedBindings(binding["seed_bindings"], bindingLabel+".seed_bindings"); err != nil {
				return err
			}
		}
	}
	entries, err := objectArrayAllowEmpty(object["record_context_entries"], relativePath+".record_context_entries")
	if err != nil {
		return err
	}
	for index, entry := range entries {
		entryLabel := fmt.Sprintf("%s.record_context_entries[%d]", relativePath, index+1)
		if err := requireAllowedKeys(entry, viewInspectorEntryKeys, entryLabel); err != nil {
			return err
		}
		for key := range viewInspectorEntryKeys {
			if _, ok := entry[key]; !ok {
				return fmt.Errorf("%s.%s is required", entryLabel, key)
			}
		}
		for _, name := range []string{"seed", "eligibility", "destination"} {
			nested, err := asObject(entry[name], entryLabel+"."+name)
			if err != nil {
				return err
			}
			if err := requireAllowedKeys(nested, recordContextEntryMemberKeys[name], entryLabel+"."+name); err != nil {
				return err
			}
		}
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode %s: %w", relativePath, err)
	}
	var registry viewInspectorRegistry
	if err := json.Unmarshal(encoded, &registry); err != nil {
		return fmt.Errorf("decode %s: %w", relativePath, err)
	}
	return validateViewInspectorRegistry(registry, relativePath)
}

func loadViewInspectorRegistry(root string) (viewInspectorRegistry, error) {
	path := filepath.Join(root, "contracts", "view-inspector", "index.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return viewInspectorRegistry{}, fmt.Errorf("read view Inspector registry: %w", err)
	}
	value, err := decodeContract(raw)
	if err != nil {
		return viewInspectorRegistry{}, fmt.Errorf("decode view Inspector registry: %w", err)
	}
	if err := validateViewInspectorRegistryShape(value, "contracts/view-inspector/index.json"); err != nil {
		return viewInspectorRegistry{}, err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return viewInspectorRegistry{}, fmt.Errorf("encode view Inspector registry: %w", err)
	}
	var registry viewInspectorRegistry
	if err := json.Unmarshal(encoded, &registry); err != nil {
		return viewInspectorRegistry{}, fmt.Errorf("materialize view Inspector registry: %w", err)
	}
	return registry, nil
}

func validateViewInspectorRegistry(registry viewInspectorRegistry, label string) error {
	if registry.Schema != contractDraft202012Schema {
		return fmt.Errorf("%s.$schema must be %s", label, contractDraft202012Schema)
	}
	if registry.SchemaID != viewInspectorRegistrySchemaID {
		return fmt.Errorf("%s.schema_id must be %s", label, viewInspectorRegistrySchemaID)
	}
	if registry.RegistryID != viewInspectorRegistryID {
		return fmt.Errorf("%s.registry_id must be %s", label, viewInspectorRegistryID)
	}
	if strings.TrimSpace(registry.Note) == "" {
		return fmt.Errorf("%s.note is required", label)
	}
	if err := validateInspectorConfigDefaults(registry.InspectorConfigDefaults, label+".inspector_config_defaults"); err != nil {
		return err
	}
	for index, panel := range registry.Vocabularies.Panels {
		if panel.Label == "" || strings.TrimSpace(panel.Label) != panel.Label {
			return fmt.Errorf("%s.vocabularies.panels[%d].label is required and carries no surrounding space", label, index+1)
		}
	}
	vocabularies := []struct {
		name   string
		values []string
	}{
		{"panels", registry.Vocabularies.panelIDs()},
		{"route_kinds", registry.Vocabularies.RouteKinds},
		{"route_owners", registry.Vocabularies.RouteOwners},
		{"incident_roles", registry.Vocabularies.IncidentRoles},
		{"disabled_conditions", registry.Vocabularies.DisabledConditions},
		{"success_result_behaviors", registry.Vocabularies.SuccessResultBehaviors},
		{"failure_result_behaviors", registry.Vocabularies.FailureResultBehaviors},
		{"seed_source_kinds", registry.Vocabularies.SeedSourceKinds},
		{"feature_key_prefixes", registry.Vocabularies.FeatureKeyPrefixes},
		{"record_context_control_keys", registry.Vocabularies.RecordContextControls},
	}
	for _, vocabulary := range vocabularies {
		if err := validateInspectorTokenList(vocabulary.values, label+".vocabularies."+vocabulary.name, false); err != nil {
			return err
		}
	}
	if err := validateInspectorTokenList(registry.Vocabularies.RecordContextSeedFields, label+".vocabularies.record_context_seed_field_keys", true); err != nil {
		return err
	}
	if err := validateWorkspaceTargetVocabulary(registry.Vocabularies.RecordContextWorkspaceTargets, label+".vocabularies.record_context_workspace_targets"); err != nil {
		return err
	}
	if duplicate := firstDuplicate(registry.OptionalViewSchemaIDs); duplicate != "" {
		return fmt.Errorf("%s.optional_view_schema_ids names %s twice", label, duplicate)
	}
	for _, viewSchemaID := range registry.OptionalViewSchemaIDs {
		if !isViewSchemaID(viewSchemaID) {
			return fmt.Errorf("%s.optional_view_schema_ids contains invalid view_schema_id %s", label, viewSchemaID)
		}
	}
	if len(registry.Features) == 0 {
		return fmt.Errorf("%s.features must not be empty", label)
	}
	panels := stringSet(registry.Vocabularies.panelIDs()...)
	roles := stringSet(registry.Vocabularies.IncidentRoles...)
	disabled := stringSet(registry.Vocabularies.DisabledConditions...)
	success := stringSet(registry.Vocabularies.SuccessResultBehaviors...)
	failure := stringSet(registry.Vocabularies.FailureResultBehaviors...)
	prefixes := stringSet(registry.Vocabularies.FeatureKeyPrefixes...)
	seenKeys := map[string]struct{}{}
	for index, feature := range registry.Features {
		featureLabel := fmt.Sprintf("%s.features[%d]", label, index+1)
		key := feature.FeatureGroupKey
		if !isInspectorFeatureKey(key) || !strings.Contains(key, ".") {
			return fmt.Errorf("%s.feature_group_key must be a dotted lower-snake key, got %q", featureLabel, key)
		}
		if _, duplicate := seenKeys[key]; duplicate {
			return fmt.Errorf("%s duplicates feature key %s; every key has exactly one row", featureLabel, key)
		}
		seenKeys[key] = struct{}{}
		if _, ok := prefixes[strings.SplitN(key, ".", 2)[0]]; !ok {
			return fmt.Errorf("%s.feature_group_key %s uses an undeclared owner prefix", featureLabel, key)
		}
		if feature.Label == "" || strings.TrimSpace(feature.Label) != feature.Label {
			return fmt.Errorf("%s.label is required and carries no surrounding space", featureLabel)
		}
		// A command that creates a related record names the opening; the form
		// it opens derives its commit text from the same label.
		if strings.HasPrefix(key, inspectorCreateRelatedPrefix) && !strings.HasPrefix(feature.Label, inspectorCreateLabelPrefix) {
			return fmt.Errorf("%s.label must begin with %q for %s, got %q", featureLabel, inspectorCreateLabelPrefix, key, feature.Label)
		}
		if _, ok := panels[feature.PanelID]; !ok {
			return fmt.Errorf("%s.panel_id references unknown panel %s", featureLabel, feature.PanelID)
		}
		if feature.MinimumIncidentRole != nil {
			if _, ok := roles[*feature.MinimumIncidentRole]; !ok {
				return fmt.Errorf("%s.minimum_incident_role references unknown role %s", featureLabel, *feature.MinimumIncidentRole)
			}
		}
		if err := requireKnownStrings(feature.DisabledWhen, disabled, featureLabel+".disabled_when"); err != nil {
			return err
		}
		if duplicate := firstDuplicate(feature.DisabledWhen); duplicate != "" {
			return fmt.Errorf("%s.disabled_when contains duplicate token %s", featureLabel, duplicate)
		}
		if _, ok := success[feature.SuccessResultBehavior]; !ok {
			return fmt.Errorf("%s.success_result_behavior references unknown behavior %s", featureLabel, feature.SuccessResultBehavior)
		}
		if _, ok := failure[feature.FailureResultBehavior]; !ok {
			return fmt.Errorf("%s.failure_result_behavior references unknown behavior %s", featureLabel, feature.FailureResultBehavior)
		}
		if len(feature.Bindings) == 0 {
			return fmt.Errorf("%s.bindings must not be empty", featureLabel)
		}
		seenViews := map[string]struct{}{}
		for bindingIndex, binding := range feature.Bindings {
			bindingLabel := fmt.Sprintf("%s.bindings[%d]", featureLabel, bindingIndex+1)
			if len(binding.ViewSchemaIDs) == 0 {
				return fmt.Errorf("%s.view_schema_ids must not be empty", bindingLabel)
			}
			for _, viewSchemaID := range binding.ViewSchemaIDs {
				if !isViewSchemaID(viewSchemaID) {
					return fmt.Errorf("%s.view_schema_ids contains invalid view_schema_id %s", bindingLabel, viewSchemaID)
				}
				if _, duplicate := seenViews[viewSchemaID]; duplicate {
					return fmt.Errorf("%s names %s twice for %s; the surface sets of one key are disjoint", bindingLabel, viewSchemaID, key)
				}
				seenViews[viewSchemaID] = struct{}{}
			}
			if err := validateInspectorRegistryBinding(feature, binding, bindingLabel, registry); err != nil {
				return err
			}
		}
	}
	return validateRecordContextEntries(registry, label)
}

func isViewSchemaID(value string) bool {
	return strings.HasPrefix(value, "cartulary.view.") && isInspectorFeatureKey(value)
}

// validateInspectorConfigDefaults holds the registry's fixed members to the
// values inspector_config_v1 admits.
func validateInspectorConfigDefaults(defaults inspectorConfigDefaults, label string) error {
	switch {
	case defaults.InspectorConfigSchemaID != "cartulary.inspector_config.v1":
		return fmt.Errorf("%s.inspector_config_schema_id must be cartulary.inspector_config.v1", label)
	case defaults.DefaultOpen:
		return fmt.Errorf("%s.default_open must be false", label)
	case defaults.SubjectBinding.Kind != "selected_record":
		return fmt.Errorf("%s.subject_binding.kind must be selected_record", label)
	case defaults.NoRowState != "no_row_selected":
		return fmt.Errorf("%s.no_row_state must be no_row_selected", label)
	case defaults.UnsupportedFeatureBehavior != "omit_feature":
		return fmt.Errorf("%s.unsupported_feature_behavior must be omit_feature", label)
	}
	return nil
}

func validateWorkspaceTargetVocabulary(targets []viewInspectorWorkspaceTarget, label string) error {
	if len(targets) == 0 {
		return fmt.Errorf("%s must not be empty", label)
	}
	seen := map[viewInspectorWorkspaceTarget]struct{}{}
	for index, target := range targets {
		rowLabel := fmt.Sprintf("%s[%d]", label, index+1)
		for _, token := range []string{target.ProfileID, target.WorkspaceKey} {
			if !isInspectorFeatureKey(token) || strings.Contains(token, ".") {
				return fmt.Errorf("%s contains invalid token %q", rowLabel, token)
			}
		}
		if !isInspectorFeatureKey(target.EntryTarget) {
			return fmt.Errorf("%s.entry_target must be a stable key, got %q", rowLabel, target.EntryTarget)
		}
		if _, duplicate := seen[target]; duplicate {
			return fmt.Errorf("%s repeats a workspace target", rowLabel)
		}
		seen[target] = struct{}{}
	}
	return nil
}

// validateRecordContextEntries applies the Core 01 REQ-01-711 rules that the
// registry can answer alone. The rules that need view schemas, profile route
// families, workspace contributions and owner declarations run in
// validateRecordContextEntryClosure.
func validateRecordContextEntries(registry viewInspectorRegistry, label string) error {
	roles := stringSet(registry.Vocabularies.IncidentRoles...)
	seen := map[string]struct{}{}
	for index, entry := range registry.RecordContextEntries {
		entryLabel := fmt.Sprintf("%s.record_context_entries[%d]", label, index+1)
		if !isInspectorFeatureKey(entry.ProfileID) || strings.Contains(entry.ProfileID, ".") {
			return fmt.Errorf("%s.profile_id must be a profile token, got %q", entryLabel, entry.ProfileID)
		}
		if !isInspectorFeatureKey(entry.EntryKey) || strings.Contains(entry.EntryKey, ".") {
			return fmt.Errorf("%s.entry_key must be a lower-snake token, got %q", entryLabel, entry.EntryKey)
		}
		identity := entry.ProfileID + "\x00" + entry.EntryKey
		if _, duplicate := seen[identity]; duplicate {
			return fmt.Errorf("%s duplicates entry %s of profile %s", entryLabel, entry.EntryKey, entry.ProfileID)
		}
		seen[identity] = struct{}{}
		if !strings.HasPrefix(entry.RouteFamily, "/api/v1/") {
			return fmt.Errorf("%s.route_family must be a public route family", entryLabel)
		}
		if len(entry.SourceViewSchemaIDs) == 0 {
			return fmt.Errorf("%s.source_view_schema_ids must not be empty", entryLabel)
		}
		if duplicate := firstDuplicate(entry.SourceViewSchemaIDs); duplicate != "" {
			return fmt.Errorf("%s.source_view_schema_ids names %s twice", entryLabel, duplicate)
		}
		if strings.TrimSpace(entry.Label) == "" {
			return fmt.Errorf("%s.label is required", entryLabel)
		}
		if err := validateRecordContextSeed(entry.Seed, registry.Vocabularies, entryLabel+".seed"); err != nil {
			return err
		}
		if err := validateRecordContextEligibility(entry.Eligibility, entryLabel+".eligibility"); err != nil {
			return err
		}
		if err := validateRecordContextDestination(entry, registry.Vocabularies, entryLabel+".destination"); err != nil {
			return err
		}
		if _, ok := roles[entry.MinimumIncidentRole]; !ok {
			return fmt.Errorf("%s.minimum_incident_role references unknown role %s", entryLabel, entry.MinimumIncidentRole)
		}
		if entry.ClosedIncident != "available" && entry.ClosedIncident != "unavailable" {
			return fmt.Errorf("%s.closed_incident must be available or unavailable", entryLabel)
		}
	}
	return nil
}

func validateRecordContextSeed(seed recordContextSeed, vocabularies viewInspectorVocabularies, label string) error {
	switch seed.Kind {
	case recordContextSeedRecordID:
		if seed.FieldKey != "" {
			return fmt.Errorf("%s.field_key must be omitted for %s", label, seed.Kind)
		}
	case recordContextSeedFieldValue:
		if !containsString(vocabularies.RecordContextSeedFields, seed.FieldKey) {
			return fmt.Errorf("%s.field_key %q is outside the seed field keys", label, seed.FieldKey)
		}
	default:
		return fmt.Errorf("%s.kind %q is outside the member table", label, seed.Kind)
	}
	return nil
}

func validateRecordContextEligibility(eligibility recordContextEligibility, label string) error {
	switch eligibility.Kind {
	case recordContextEligibilityAlways:
		if eligibility.FieldKey != "" || eligibility.Values != nil {
			return fmt.Errorf("%s admits only kind for %s", label, eligibility.Kind)
		}
	case recordContextEligibilityFieldIn:
		if !isInspectorFeatureKey(eligibility.FieldKey) {
			return fmt.Errorf("%s.field_key must be a field key, got %q", label, eligibility.FieldKey)
		}
		if len(eligibility.Values) == 0 || len(eligibility.Values) > recordContextMaxEligibilityValues {
			return fmt.Errorf("%s.values must hold 1 to %d tokens", label, recordContextMaxEligibilityValues)
		}
		if err := validateInspectorTokenList(eligibility.Values, label+".values", false); err != nil {
			return err
		}
	default:
		return fmt.Errorf("%s.kind %q is outside the member table", label, eligibility.Kind)
	}
	return nil
}

// validateRecordContextDestination checks the destination members and the
// seed it receives: an incident control receives { record_id }, an extension
// workspace receives { entry_target, value }.
func validateRecordContextDestination(entry viewInspectorRecordContextEntry, vocabularies viewInspectorVocabularies, label string) error {
	destination := entry.Destination
	switch destination.Kind {
	case recordContextDestinationControl:
		if destination.WorkspaceKey != "" || destination.EntryTarget != "" {
			return fmt.Errorf("%s admits only kind and control_key for %s", label, destination.Kind)
		}
		if !containsString(vocabularies.RecordContextControls, destination.ControlKey) {
			return fmt.Errorf("%s.control_key %q is not a declared control", label, destination.ControlKey)
		}
		if entry.Seed.Kind != recordContextSeedRecordID {
			return fmt.Errorf("%s: an incident control receives a record identifier, so the seed must be %s", label, recordContextSeedRecordID)
		}
	case recordContextDestinationWorkspace:
		if destination.ControlKey != "" {
			return fmt.Errorf("%s admits only kind, workspace_key and entry_target for %s", label, destination.Kind)
		}
		target := viewInspectorWorkspaceTarget{ProfileID: entry.ProfileID, WorkspaceKey: destination.WorkspaceKey, EntryTarget: destination.EntryTarget}
		known := false
		for _, declared := range vocabularies.RecordContextWorkspaceTargets {
			known = known || declared == target
		}
		if !known {
			return fmt.Errorf("%s (%s, %s, %s) is outside the workspace target vocabulary", label, target.ProfileID, target.WorkspaceKey, target.EntryTarget)
		}
		if entry.Seed.Kind == recordContextSeedRecordID {
			return fmt.Errorf("%s: a %s seed names a destination whose owner contract admits no Core record identifier", label, recordContextSeedRecordID)
		}
	default:
		return fmt.Errorf("%s.kind %q is outside the member table", label, destination.Kind)
	}
	return nil
}

// recordContextClosure holds the facts outside the registry that Core 01
// REQ-01-711 checks an entry against.
type recordContextClosure struct {
	// views holds the facts of every present view schema.
	views map[string]inspectorViewFacts
	// routeFamilies and workspaces hold what each profile's owner fragment
	// declares.
	routeFamilies map[string]map[string]struct{}
	workspaces    map[string]map[string]struct{}
	// entryTargets holds each profile owner's typed entry-target declaration
	// by workspace key. A profile absent here publishes none.
	entryTargets map[string]map[string]map[string]struct{}
	// importTargets holds the view schemas the Import profile targets.
	importTargets map[string]struct{}
	// closedTokenSets holds, by field key, the closed token sets that an owner
	// declares as a typed vocabulary rather than as view-field enum values.
	closedTokenSets map[string][]string
}

// validateRecordContextEntryClosure ties each entry to a route family its
// profile declares, to present view schemas, to the fields its seed and
// eligibility read, and to the owner declarations its destination names. An
// Import entry applies to exactly the present Import view targets.
func validateRecordContextEntryClosure(registry viewInspectorRegistry, closure recordContextClosure) error {
	optional := stringSet(registry.OptionalViewSchemaIDs...)
	for _, entry := range registry.RecordContextEntries {
		label := fmt.Sprintf("record-context entry %s/%s", entry.ProfileID, entry.EntryKey)
		if _, ok := closure.routeFamilies[entry.ProfileID][entry.RouteFamily]; !ok {
			return fmt.Errorf("%s names route family %s, which profile %s does not declare", label, entry.RouteFamily, entry.ProfileID)
		}
		sources := make([]string, 0, len(entry.SourceViewSchemaIDs))
		for _, viewSchemaID := range entry.SourceViewSchemaIDs {
			if _, ok := closure.views[viewSchemaID]; ok {
				sources = append(sources, viewSchemaID)
				continue
			}
			if _, ok := optional[viewSchemaID]; !ok {
				return fmt.Errorf("%s names %s, which is not a discovered view schema", label, viewSchemaID)
			}
		}
		if entry.ProfileID == "import" {
			presentTargets := map[string]struct{}{}
			for viewSchemaID := range closure.importTargets {
				if _, ok := closure.views[viewSchemaID]; ok {
					presentTargets[viewSchemaID] = struct{}{}
				}
			}
			if len(sources) != len(presentTargets) {
				return fmt.Errorf("%s must apply to exactly the %d Import view targets, got %d", label, len(presentTargets), len(sources))
			}
			for _, viewSchemaID := range sources {
				if _, ok := presentTargets[viewSchemaID]; !ok {
					return fmt.Errorf("%s names %s, which is not an Import view target", label, viewSchemaID)
				}
			}
		}
		if entry.Seed.Kind == recordContextSeedFieldValue {
			for _, viewSchemaID := range sources {
				if closure.views[viewSchemaID].readKinds[entry.Seed.FieldKey] != "text" {
					return fmt.Errorf("%s.seed.field_key %s is not a scalar string field of %s", label, entry.Seed.FieldKey, viewSchemaID)
				}
			}
		}
		if entry.Eligibility.Kind == recordContextEligibilityFieldIn {
			fieldKey := entry.Eligibility.FieldKey
			for _, viewSchemaID := range sources {
				tokens := closure.closedTokenSet(viewSchemaID, fieldKey)
				if tokens == nil {
					return fmt.Errorf("%s.eligibility.field_key %s is not a field of %s whose values Core limits to a closed token set", label, fieldKey, viewSchemaID)
				}
				for _, value := range entry.Eligibility.Values {
					if _, ok := tokens[value]; !ok {
						return fmt.Errorf("%s.eligibility.values names %s, which is outside the closed token set of %s on %s", label, value, fieldKey, viewSchemaID)
					}
				}
			}
		}
		if entry.Destination.Kind == recordContextDestinationWorkspace {
			destination := entry.Destination
			if _, ok := closure.workspaces[entry.ProfileID][destination.WorkspaceKey]; !ok {
				return fmt.Errorf("%s.destination.workspace_key %s is not declared by an incident_workspace contribution of profile %s", label, destination.WorkspaceKey, entry.ProfileID)
			}
			declared, publishes := closure.entryTargets[entry.ProfileID]
			if !publishes {
				return fmt.Errorf("%s.destination.entry_target %s has no typed entry-target declaration: profile %s publishes none", label, destination.EntryTarget, entry.ProfileID)
			}
			if _, ok := declared[destination.WorkspaceKey][destination.EntryTarget]; !ok {
				return fmt.Errorf("%s.destination.entry_target %s is absent from the typed entry-target declaration of profile %s", label, destination.EntryTarget, entry.ProfileID)
			}
		}
	}
	return nil
}

// closedTokenSet returns the closed token set of one field of one present
// view schema: its enum values, or the typed owner vocabulary for the field.
// It returns nil when the field has no closed token set.
func (closure recordContextClosure) closedTokenSet(viewSchemaID, fieldKey string) map[string]struct{} {
	facts := closure.views[viewSchemaID]
	if _, declared := facts.readKinds[fieldKey]; !declared {
		return nil
	}
	if values := facts.enumValues[fieldKey]; len(values) > 0 {
		return stringSet(values...)
	}
	if values := closure.closedTokenSets[fieldKey]; len(values) > 0 {
		return stringSet(values...)
	}
	return nil
}

func validateInspectorRegistryBinding(
	feature viewInspectorFeature,
	binding viewInspectorBinding,
	label string,
	registry viewInspectorRegistry,
) error {
	route := binding.RouteBinding
	kind, _ := route["kind"].(string)
	owner, _ := route["owner"].(string)
	if _, ok := stringSet(registry.Vocabularies.RouteKinds...)[kind]; !ok {
		return fmt.Errorf("%s.route_binding.kind references unknown kind %s", label, kind)
	}
	if _, ok := stringSet(registry.Vocabularies.RouteOwners...)[owner]; !ok {
		return fmt.Errorf("%s.route_binding.owner references unknown owner %s", label, owner)
	}
	actionKey, hasActionKey := route["action_key"].(string)
	switch kind {
	case "panel_read":
		if hasActionKey {
			return fmt.Errorf("%s.route_binding.action_key must be omitted for panel_read", label)
		}
		if feature.PanelID == "workflow" {
			return fmt.Errorf("%s places a panel_read binding in the workflow panel; workflow carries commands only", label)
		}
	case "note_associations":
		if !hasActionKey {
			return fmt.Errorf("%s.route_binding.action_key is required for note_associations", label)
		}
	default:
		if !hasActionKey || actionKey != feature.FeatureGroupKey {
			return fmt.Errorf("%s.route_binding.action_key must equal the feature key %s", label, feature.FeatureGroupKey)
		}
	}
	_, hasTarget := route["target_view_schema_id"]
	needsTarget := kind == "view_row_create" || kind == "surface_pivot"
	if needsTarget && !hasTarget {
		return fmt.Errorf("%s.route_binding.target_view_schema_id is required for %s", label, kind)
	}
	if !needsTarget && hasTarget {
		return fmt.Errorf("%s.route_binding.target_view_schema_id must be omitted for %s", label, kind)
	}
	seeds, err := objectArrayAllowEmpty(binding.SeedBindings, label+".seed_bindings")
	if err != nil {
		return err
	}
	sourceKinds := stringSet(registry.Vocabularies.SeedSourceKinds...)
	for index, seed := range seeds {
		source, _ := asObject(seed["source"], fmt.Sprintf("%s.seed_bindings[%d].source", label, index+1))
		sourceKind, _ := source["kind"].(string)
		if _, ok := sourceKinds[sourceKind]; !ok {
			return fmt.Errorf("%s.seed_bindings[%d].source.kind references unknown kind %s", label, index+1, sourceKind)
		}
	}
	switch kind {
	case "surface_pivot":
		if len(seeds) != 1 {
			return fmt.Errorf("%s.seed_bindings must contain exactly one seed for surface_pivot", label)
		}
		if _, ok := seeds[0]["target_field_key"]; !ok {
			return fmt.Errorf("%s.seed_bindings[1] must name a target_field_key for surface_pivot", label)
		}
		source, _ := asObject(seeds[0]["source"], label+".seed_bindings[1].source")
		if sourceKind, _ := source["kind"].(string); sourceKind != "selected_record_id" && sourceKind != "selected_field_value" {
			return fmt.Errorf("%s.seed_bindings[1].source.kind must be selected_record_id or selected_field_value for surface_pivot", label)
		}
	case "record_location":
		if len(seeds) != 0 {
			return fmt.Errorf("%s.seed_bindings must be empty for record_location", label)
		}
	}
	return nil
}

func validateInspectorTokenList(values []string, label string, dotted bool) error {
	if len(values) == 0 {
		return fmt.Errorf("%s must not be empty", label)
	}
	seen := map[string]struct{}{}
	for index, value := range values {
		valid := isInspectorFeatureKey(value)
		if !dotted {
			valid = valid && !strings.Contains(value, ".")
		}
		if !valid {
			return fmt.Errorf("%s[%d] contains invalid token %s", label, index+1, value)
		}
		if _, duplicate := seen[value]; duplicate {
			return fmt.Errorf("%s contains duplicate token %s", label, value)
		}
		seen[value] = struct{}{}
	}
	return nil
}

// inspectorViewFacts are the facts of one view schema that another schema's
// feature groups may refer to.
type inspectorViewFacts struct {
	fields      map[string]struct{}
	filterable  map[string]struct{}
	technical   map[string]struct{}
	inputs      map[string]struct{}
	hasWritable bool
	// readKinds and enumValues hold each field's read kind and declared enum
	// values, for the record-context field rules.
	readKinds  map[string]string
	enumValues map[string][]string
}

func collectInspectorViewFacts(schema map[string]any) inspectorViewFacts {
	facts := inspectorViewFacts{
		fields:     map[string]struct{}{},
		filterable: map[string]struct{}{},
		technical:  map[string]struct{}{},
		inputs:     map[string]struct{}{},
		readKinds:  map[string]string{},
		enumValues: map[string][]string{},
	}
	fields, _ := objectArrayAllowEmpty(schema["fields"], "fields")
	for _, field := range fields {
		if key, ok := field["field_key"].(string); ok {
			facts.fields[key] = struct{}{}
			facts.readKinds[key], _ = field["read_kind"].(string)
			if values, err := stringArray(field["enum_values"], key+".enum_values", false); err == nil {
				facts.enumValues[key] = values
			}
		}
		if writable, _ := field["writable"].(bool); writable {
			facts.hasWritable = true
		}
	}
	for _, member := range []string{"filter_fields", "technical_fields"} {
		values, _ := stringArray(schema[member], member, false)
		for _, value := range values {
			if member == "filter_fields" {
				facts.filterable[value] = struct{}{}
			} else {
				facts.technical[value] = struct{}{}
			}
		}
	}
	predicates, _ := objectArrayAllowEmpty(schema["synthetic_filter_predicates"], "synthetic_filter_predicates")
	for _, predicate := range predicates {
		if key, ok := predicate["field_key"].(string); ok {
			facts.filterable[key] = struct{}{}
		}
	}
	inputs, _ := objectArrayAllowEmpty(schema["create_inputs"], "create_inputs")
	for _, input := range inputs {
		if key, ok := input["input_key"].(string); ok {
			facts.inputs[key] = struct{}{}
		}
	}
	return facts
}

// expectedInspectorGroups materializes, in key-table order, the complete
// feature groups the registry declares for one view, each with the one label
// its key carries.
func expectedInspectorGroups(registry viewInspectorRegistry, viewSchemaID string) []map[string]any {
	groups := []map[string]any{}
	for _, feature := range registry.Features {
		for _, binding := range feature.Bindings {
			if !containsString(binding.ViewSchemaIDs, viewSchemaID) {
				continue
			}
			var role any
			if feature.MinimumIncidentRole != nil {
				role = *feature.MinimumIncidentRole
			}
			disabledWhen := make([]any, 0, len(feature.DisabledWhen))
			for _, condition := range feature.DisabledWhen {
				disabledWhen = append(disabledWhen, condition)
			}
			seedBindings := binding.SeedBindings
			if seedBindings == nil {
				seedBindings = []any{}
			}
			groups = append(groups, map[string]any{
				"feature_group_key":       feature.FeatureGroupKey,
				"label":                   feature.Label,
				"panel_id":                feature.PanelID,
				"minimum_incident_role":   role,
				"mutates":                 feature.Mutates,
				"requires_confirmation":   feature.RequiresConfirmation,
				"route_binding":           binding.RouteBinding,
				"seed_bindings":           seedBindings,
				"disabled_when":           disabledWhen,
				"success_result_behavior": feature.SuccessResultBehavior,
				"failure_result_behavior": feature.FailureResultBehavior,
			})
		}
	}
	return groups
}

// validateInspectorConfigStructure applies the Core 01 REQ-01-615 and
// REQ-01-615a rules that depend on the view schemas themselves.
func validateInspectorConfigStructure(
	groups []map[string]any,
	declaredPanels []string,
	viewSchemaID string,
	facts map[string]inspectorViewFacts,
) error {
	label := viewSchemaID + ".inspector_config"
	keys := map[string]struct{}{}
	for _, group := range groups {
		key, _ := group["feature_group_key"].(string)
		keys[key] = struct{}{}
	}
	for _, panelID := range declaredPanels {
		if panelID == "workflow" {
			continue
		}
		if _, ok := keys[panelID+".read"]; !ok {
			return fmt.Errorf("%s declares panel %s without its %s.read feature group", label, panelID, panelID)
		}
	}
	own := facts[viewSchemaID]
	_, hasUpdate := keys["details.update"]
	if own.hasWritable && !hasUpdate {
		return fmt.Errorf("%s must carry details.update because the schema declares an existing-row writable field", label)
	}
	if !own.hasWritable && hasUpdate {
		return fmt.Errorf("%s must not carry details.update because the schema declares no existing-row writable field", label)
	}
	for index, group := range groups {
		groupLabel := fmt.Sprintf("%s.feature_groups[%d]", label, index+1)
		route, _ := asObject(group["route_binding"], groupLabel+".route_binding")
		kind, _ := route["kind"].(string)
		seeds, _ := objectArrayAllowEmpty(group["seed_bindings"], groupLabel+".seed_bindings")
		var target inspectorViewFacts
		if targetID, ok := route["target_view_schema_id"].(string); ok {
			found, known := facts[targetID]
			if !known {
				return fmt.Errorf("%s.route_binding.target_view_schema_id %s is not a discovered view schema", groupLabel, targetID)
			}
			target = found
		}
		for seedIndex, seed := range seeds {
			seedLabel := fmt.Sprintf("%s.seed_bindings[%d]", groupLabel, seedIndex+1)
			source, _ := asObject(seed["source"], seedLabel+".source")
			if sourceField, ok := source["source_field_key"].(string); ok {
				if _, declared := own.fields[sourceField]; !declared {
					return fmt.Errorf("%s.source.source_field_key %s is not a field of %s", seedLabel, sourceField, viewSchemaID)
				}
			}
			if inputKey, ok := seed["target_input_key"].(string); ok {
				if _, declared := target.inputs[inputKey]; !declared {
					return fmt.Errorf("%s.target_input_key %s is not a create input of the target schema", seedLabel, inputKey)
				}
				continue
			}
			fieldKey, _ := seed["target_field_key"].(string)
			if kind == "surface_pivot" {
				if _, technical := target.technical[fieldKey]; technical {
					return fmt.Errorf("%s.target_field_key %s is a technical field and cannot seed a pivot", seedLabel, fieldKey)
				}
				if _, filterable := target.filterable[fieldKey]; !filterable {
					return fmt.Errorf("%s.target_field_key %s is not filterable on the pivot target", seedLabel, fieldKey)
				}
				continue
			}
			if _, declared := target.fields[fieldKey]; !declared {
				return fmt.Errorf("%s.target_field_key %s is not a field of the target schema", seedLabel, fieldKey)
			}
		}
	}
	return nil
}

func firstDuplicate(values []string) string {
	seen := map[string]struct{}{}
	for _, value := range values {
		if _, duplicate := seen[value]; duplicate {
			return value
		}
		seen[value] = struct{}{}
	}
	return ""
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

// inspectorOpenAPISource is the OpenAPI owner source that publishes the
// inspector_config_v1 wire schema.
const inspectorOpenAPISource = "contracts/openapi-source/owners/platform.viewschema/openapi.json"

// validateInspectorOpenAPIVocabularies fails when an enum or constant of the
// published inspector_config_v1 wire schema differs from the registry. Enums
// compare as sets: the wire order carries no meaning.
func validateInspectorOpenAPIVocabularies(root string, registry viewInspectorRegistry) error {
	//cartulary:reads contracts/openapi-source/owners/platform.viewschema/openapi.json
	raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(inspectorOpenAPISource)))
	if err != nil {
		return fmt.Errorf("read inspector OpenAPI source: %w", err)
	}
	value, err := decodeContract(raw)
	if err != nil {
		return fmt.Errorf("decode %s: %w", inspectorOpenAPISource, err)
	}
	document, _ := value.(map[string]any)
	components, _ := document["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	member := func(schemaName string, path ...string) (map[string]any, string, error) {
		label := inspectorOpenAPISource + "#/components/schemas/" + schemaName
		node, _ := schemas[schemaName].(map[string]any)
		for _, step := range path {
			properties, _ := node["properties"].(map[string]any)
			if step == "items" {
				node, _ = node["items"].(map[string]any)
			} else {
				node, _ = properties[step].(map[string]any)
			}
			label += "/" + step
		}
		if node == nil {
			return nil, label, fmt.Errorf("%s is missing", label)
		}
		return node, label, nil
	}
	vocabularies := registry.Vocabularies
	for _, check := range []struct {
		vocabulary string
		values     []string
		schema     string
		path       []string
	}{
		{"panels", vocabularies.panelIDs(), "InspectorPanelV1", []string{"panel_id"}},
		{"panels", vocabularies.panelIDs(), "InspectorFeatureGroupV1", []string{"panel_id"}},
		{"route_kinds", vocabularies.RouteKinds, "InspectorRouteBindingV1", []string{"kind"}},
		{"route_owners", vocabularies.RouteOwners, "InspectorRouteBindingV1", []string{"owner"}},
		{"incident_roles", vocabularies.IncidentRoles, "InspectorFeatureGroupV1", []string{"minimum_incident_role"}},
		{"disabled_conditions", vocabularies.DisabledConditions, "InspectorFeatureGroupV1", []string{"disabled_when", "items"}},
		{"success_result_behaviors", vocabularies.SuccessResultBehaviors, "InspectorFeatureGroupV1", []string{"success_result_behavior"}},
		{"failure_result_behaviors", vocabularies.FailureResultBehaviors, "InspectorFeatureGroupV1", []string{"failure_result_behavior"}},
		{"seed_source_kinds", vocabularies.SeedSourceKinds, "InspectorSeedSourceV1", []string{"kind"}},
	} {
		node, label, err := member(check.schema, check.path...)
		if err != nil {
			return err
		}
		rawEnum, _ := node["enum"].([]any)
		published := map[string]struct{}{}
		for _, item := range rawEnum {
			if text, ok := item.(string); ok {
				published[text] = struct{}{}
			}
		}
		declared := stringSet(check.values...)
		var missing, extra []string
		for _, value := range check.values {
			if _, ok := published[value]; !ok {
				missing = append(missing, value)
			}
		}
		for _, value := range sortedKeys(published) {
			if _, ok := declared[value]; !ok {
				extra = append(extra, value)
			}
		}
		if len(missing) > 0 || len(extra) > 0 {
			return fmt.Errorf("%s/enum differs from the Inspector registry vocabulary %s: missing [%s], not in the registry [%s]",
				label, check.vocabulary, strings.Join(missing, ", "), strings.Join(extra, ", "))
		}
	}
	defaults := registry.InspectorConfigDefaults
	for _, check := range []struct {
		schema string
		path   []string
		want   any
	}{
		{"InspectorConfigV1", []string{"inspector_config_schema_id"}, defaults.InspectorConfigSchemaID},
		{"InspectorConfigV1", []string{"default_open"}, defaults.DefaultOpen},
		{"InspectorConfigV1", []string{"no_row_state"}, defaults.NoRowState},
		{"InspectorConfigV1", []string{"unsupported_feature_behavior"}, defaults.UnsupportedFeatureBehavior},
		{"InspectorSubjectBindingV1", []string{"kind"}, defaults.SubjectBinding.Kind},
	} {
		node, label, err := member(check.schema, check.path...)
		if err != nil {
			return err
		}
		if got, ok := node["const"]; !ok || got != check.want {
			return fmt.Errorf("%s/const must be %v, the Inspector registry's inspector_config_defaults value", label, check.want)
		}
	}
	return nil
}
