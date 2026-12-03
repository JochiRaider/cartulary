package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// relatedRecordPredicateSuffix ends the key of the Core 01 REQ-01-709
// related-record predicate.
const relatedRecordPredicateSuffix = ".related_record"

const (
	viewInspectorRegistrySchemaID = "cartulary.view_inspector_registry.v2"
	viewInspectorRegistryID       = "cartulary.view_inspector.base.v2"
)

// viewInspectorRegistry is the typed projection of the Core 01 feature-group
// key table: one complete row per key, with the surfaces that carry it.
type viewInspectorRegistry struct {
	Schema       string                    `json:"$schema"`
	SchemaID     string                    `json:"schema_id"`
	RegistryID   string                    `json:"registry_id"`
	Note         string                    `json:"note"`
	Vocabularies viewInspectorVocabularies `json:"vocabularies"`
	Features     []viewInspectorFeature    `json:"features"`
	// RecordContextEntries is the Core-owned hand-off registry of Core 01
	// REQ-01-711.
	RecordContextEntries []viewInspectorRecordContextEntry `json:"record_context_entries"`
}

// viewInspectorRecordContextEntry hands one selected record to a route family
// that a claimed profile already owns.
type viewInspectorRecordContextEntry struct {
	ProfileID           string            `json:"profile_id"`
	EntryKey            string            `json:"entry_key"`
	RouteFamily         string            `json:"route_family"`
	SourceViewSchemaIDs []string          `json:"source_view_schema_ids"`
	Label               string            `json:"label"`
	Seed                map[string]string `json:"seed"`
	Destination         map[string]string `json:"destination"`
	MinimumIncidentRole string            `json:"minimum_incident_role"`
	ClosedIncident      string            `json:"closed_incident"`
}

type viewInspectorVocabularies struct {
	Panels                 []string `json:"panels"`
	RouteKinds             []string `json:"route_kinds"`
	RouteOwners            []string `json:"route_owners"`
	IncidentRoles          []string `json:"incident_roles"`
	DisabledConditions     []string `json:"disabled_conditions"`
	SuccessResultBehaviors []string `json:"success_result_behaviors"`
	FailureResultBehaviors []string `json:"failure_result_behaviors"`
	SeedSourceKinds        []string `json:"seed_source_kinds"`
	FeatureKeyPrefixes     []string `json:"feature_key_prefixes"`
	RecordContextControls  []string `json:"record_context_control_keys"`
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
	viewInspectorRegistryKeys   = stringSet("$schema", "schema_id", "registry_id", "note", "vocabularies", "features", "record_context_entries")
	viewInspectorEntryKeys      = stringSet("profile_id", "entry_key", "route_family", "source_view_schema_ids", "label", "seed", "destination", "minimum_incident_role", "closed_incident")
	viewInspectorVocabularyKeys = stringSet(
		"panels", "route_kinds", "route_owners", "incident_roles", "disabled_conditions",
		"success_result_behaviors", "failure_result_behaviors", "seed_source_kinds", "feature_key_prefixes",
		"record_context_control_keys",
	)
	viewInspectorFeatureKeys = stringSet(
		"feature_group_key", "label", "panel_id", "minimum_incident_role", "mutates", "requires_confirmation",
		"disabled_when", "success_result_behavior", "failure_result_behavior", "bindings",
	)
	viewInspectorBindingKeys = stringSet("view_schema_ids", "route_binding", "seed_bindings")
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
		for _, member := range []struct {
			name string
			keys map[string]struct{}
		}{{"seed", stringSet("kind")}, {"destination", stringSet("kind", "control_key")}} {
			nested, err := asObject(entry[member.name], entryLabel+"."+member.name)
			if err != nil {
				return err
			}
			if err := requireAllowedKeys(nested, member.keys, entryLabel+"."+member.name); err != nil {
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
	vocabularies := []struct {
		name   string
		values []string
	}{
		{"panels", registry.Vocabularies.Panels},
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
	if len(registry.Features) == 0 {
		return fmt.Errorf("%s.features must not be empty", label)
	}
	panels := stringSet(registry.Vocabularies.Panels...)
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
				if !strings.HasPrefix(viewSchemaID, "cartulary.view.") || !isInspectorFeatureKey(viewSchemaID) {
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

// validateRecordContextEntries applies the Core 01 REQ-01-711 shape rules that
// the registry can answer alone. The cross-checks against profile route
// families and view schemas run with the contract family.
func validateRecordContextEntries(registry viewInspectorRegistry, label string) error {
	roles := stringSet(registry.Vocabularies.IncidentRoles...)
	controls := stringSet(registry.Vocabularies.RecordContextControls...)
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
		if len(entry.Seed) != 1 || entry.Seed["kind"] != "selected_record_id" {
			return fmt.Errorf("%s.seed must be exactly the selected record id", entryLabel)
		}
		if len(entry.Destination) != 2 || entry.Destination["kind"] != "incident_control" {
			return fmt.Errorf("%s.destination must be an incident control", entryLabel)
		}
		if _, ok := controls[entry.Destination["control_key"]]; !ok {
			return fmt.Errorf("%s.destination.control_key %q is not a declared control", entryLabel, entry.Destination["control_key"])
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

// validateRecordContextEntryClosure ties each entry to a route family its
// profile declares and to view schemas that exist. An Import entry applies to
// exactly the Import view targets.
func validateRecordContextEntryClosure(
	registry viewInspectorRegistry,
	discovered map[string]struct{},
	routeFamilies map[string]map[string]struct{},
	importTargets map[string]struct{},
) error {
	for _, entry := range registry.RecordContextEntries {
		label := fmt.Sprintf("record-context entry %s/%s", entry.ProfileID, entry.EntryKey)
		if _, ok := routeFamilies[entry.ProfileID][entry.RouteFamily]; !ok {
			return fmt.Errorf("%s names route family %s, which profile %s does not declare", label, entry.RouteFamily, entry.ProfileID)
		}
		for _, viewSchemaID := range entry.SourceViewSchemaIDs {
			if _, ok := discovered[viewSchemaID]; !ok {
				return fmt.Errorf("%s names %s, which is not a discovered view schema", label, viewSchemaID)
			}
		}
		if entry.ProfileID == "import" {
			if len(entry.SourceViewSchemaIDs) != len(importTargets) {
				return fmt.Errorf("%s must apply to exactly the %d Import view targets, got %d", label, len(importTargets), len(entry.SourceViewSchemaIDs))
			}
			for _, viewSchemaID := range entry.SourceViewSchemaIDs {
				if _, ok := importTargets[viewSchemaID]; !ok {
					return fmt.Errorf("%s names %s, which is not an Import view target", label, viewSchemaID)
				}
			}
		}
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
}

func collectInspectorViewFacts(schema map[string]any) inspectorViewFacts {
	facts := inspectorViewFacts{
		fields:     map[string]struct{}{},
		filterable: map[string]struct{}{},
		technical:  map[string]struct{}{},
		inputs:     map[string]struct{}{},
	}
	fields, _ := objectArrayAllowEmpty(schema["fields"], "fields")
	for _, field := range fields {
		if key, ok := field["field_key"].(string); ok {
			facts.fields[key] = struct{}{}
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

func validateViewSchemasAgainstInspectorRegistry(
	discovered map[string]map[string]any,
	registry viewInspectorRegistry,
) error {
	byID := map[string]map[string]any{}
	facts := map[string]inspectorViewFacts{}
	for path, schema := range discovered {
		viewSchemaID, _ := requiredString(schema, "view_schema_id", path)
		byID[viewSchemaID] = schema
		facts[viewSchemaID] = collectInspectorViewFacts(schema)
	}
	registered := map[string]struct{}{}
	for _, feature := range registry.Features {
		for _, binding := range feature.Bindings {
			for _, viewSchemaID := range binding.ViewSchemaIDs {
				registered[viewSchemaID] = struct{}{}
			}
		}
	}
	registeredIDs := make([]string, 0, len(registered))
	for viewSchemaID := range registered {
		registeredIDs = append(registeredIDs, viewSchemaID)
	}
	sort.Strings(registeredIDs)
	for _, viewSchemaID := range registeredIDs {
		if _, ok := byID[viewSchemaID]; !ok {
			return fmt.Errorf("view Inspector registry names %s, which is not a discovered view schema", viewSchemaID)
		}
	}
	viewIDs := make([]string, 0, len(byID))
	for viewSchemaID := range byID {
		viewIDs = append(viewIDs, viewSchemaID)
	}
	sort.Strings(viewIDs)
	for _, viewSchemaID := range viewIDs {
		if _, ok := registered[viewSchemaID]; !ok {
			return fmt.Errorf("view Inspector registry missing %s", viewSchemaID)
		}
		config, _ := asObject(byID[viewSchemaID]["inspector_config"], viewSchemaID+".inspector_config")
		if err := validateInspectorConfigAgainstRegistry(config, viewSchemaID, registry, facts); err != nil {
			return err
		}
	}
	return nil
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

var inspectorGroupComparedMembers = []string{
	"label", "panel_id", "minimum_incident_role", "mutates", "requires_confirmation", "route_binding",
	"seed_bindings", "disabled_when", "success_result_behavior", "failure_result_behavior",
}

func validateInspectorConfigAgainstRegistry(
	config map[string]any,
	viewSchemaID string,
	registry viewInspectorRegistry,
	facts map[string]inspectorViewFacts,
) error {
	label := viewSchemaID + ".inspector_config"
	panels := stringSet(registry.Vocabularies.Panels...)
	panelRows, _ := objectArray(config["panels"], label+".panels")
	declaredPanels := make([]string, 0, len(panelRows))
	for index, panel := range panelRows {
		panelID, _ := requiredString(panel, "panel_id", fmt.Sprintf("%s.panels[%d]", label, index+1))
		if _, ok := panels[panelID]; !ok {
			return fmt.Errorf("%s.panels[%d].panel_id references unknown panel %s", label, index+1, panelID)
		}
		declaredPanels = append(declaredPanels, panelID)
	}
	groups, _ := objectArrayAllowEmpty(config["feature_groups"], label+".feature_groups")
	for index, group := range groups {
		if err := validateInspectorGroupVocabulary(group, fmt.Sprintf("%s.feature_groups[%d]", label, index+1), registry); err != nil {
			return err
		}
	}
	expected := expectedInspectorGroups(registry, viewSchemaID)
	registryKeys := map[string]struct{}{}
	for _, feature := range registry.Features {
		registryKeys[feature.FeatureGroupKey] = struct{}{}
	}
	expectedKeys := map[string]struct{}{}
	for _, group := range expected {
		expectedKeys[group["feature_group_key"].(string)] = struct{}{}
	}
	for index, group := range groups {
		groupLabel := fmt.Sprintf("%s.feature_groups[%d]", label, index+1)
		featureKey, _ := requiredString(group, "feature_group_key", groupLabel)
		if _, ok := registryKeys[featureKey]; !ok {
			return fmt.Errorf("%s.feature_group_key %s has no row in the Inspector registry", groupLabel, featureKey)
		}
		if _, ok := expectedKeys[featureKey]; !ok {
			return fmt.Errorf("%s.feature_group_key %s is not declared for %s by the Inspector registry", groupLabel, featureKey, viewSchemaID)
		}
	}
	if len(groups) != len(expected) {
		return fmt.Errorf("%s.feature_groups must contain exactly %d ordered feature groups, got %d", label, len(expected), len(groups))
	}
	for index, group := range groups {
		groupLabel := fmt.Sprintf("%s.feature_groups[%d]", label, index+1)
		featureKey, _ := requiredString(group, "feature_group_key", groupLabel)
		want := expected[index]
		if featureKey != want["feature_group_key"] {
			return fmt.Errorf("%s.feature_group_key must be %s, got %s; groups follow key-table order", groupLabel, want["feature_group_key"], featureKey)
		}
		for _, member := range inspectorGroupComparedMembers {
			if !sameCanonicalJSON(group[member], want[member]) {
				return fmt.Errorf("%s.%s does not match the Inspector registry row for %s", groupLabel, member, featureKey)
			}
		}
	}
	return validateInspectorConfigStructure(groups, declaredPanels, viewSchemaID, facts)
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

func validateInspectorGroupVocabulary(group map[string]any, label string, registry viewInspectorRegistry) error {
	panelID, _ := requiredString(group, "panel_id", label)
	if _, ok := stringSet(registry.Vocabularies.Panels...)[panelID]; !ok {
		return fmt.Errorf("%s.panel_id references unknown panel %s", label, panelID)
	}
	if role := group["minimum_incident_role"]; role != nil {
		roleText, _ := role.(string)
		if _, ok := stringSet(registry.Vocabularies.IncidentRoles...)[roleText]; !ok {
			return fmt.Errorf("%s.minimum_incident_role references unknown role %s", label, roleText)
		}
	}
	route, _ := asObject(group["route_binding"], label+".route_binding")
	kind, _ := requiredString(route, "kind", label+".route_binding")
	if _, ok := stringSet(registry.Vocabularies.RouteKinds...)[kind]; !ok {
		return fmt.Errorf("%s.route_binding.kind references unknown kind %s", label, kind)
	}
	owner, _ := requiredString(route, "owner", label+".route_binding")
	if _, ok := stringSet(registry.Vocabularies.RouteOwners...)[owner]; !ok {
		return fmt.Errorf("%s.route_binding.owner references unknown owner %s", label, owner)
	}
	conditions, _ := stringArray(group["disabled_when"], label+".disabled_when", false)
	if err := requireKnownStrings(conditions, stringSet(registry.Vocabularies.DisabledConditions...), label+".disabled_when"); err != nil {
		return err
	}
	success, _ := requiredString(group, "success_result_behavior", label)
	if _, ok := stringSet(registry.Vocabularies.SuccessResultBehaviors...)[success]; !ok {
		return fmt.Errorf("%s.success_result_behavior references unknown behavior %s", label, success)
	}
	failure, _ := requiredString(group, "failure_result_behavior", label)
	if _, ok := stringSet(registry.Vocabularies.FailureResultBehaviors...)[failure]; !ok {
		return fmt.Errorf("%s.failure_result_behavior references unknown behavior %s", label, failure)
	}
	bindings, _ := objectArrayAllowEmpty(group["seed_bindings"], label+".seed_bindings")
	for index, binding := range bindings {
		source, _ := asObject(binding["source"], fmt.Sprintf("%s.seed_bindings[%d].source", label, index+1))
		kind, _ := requiredString(source, "kind", label)
		if _, ok := stringSet(registry.Vocabularies.SeedSourceKinds...)[kind]; !ok {
			return fmt.Errorf("%s.seed_bindings[%d].source.kind references unknown kind %s", label, index+1, kind)
		}
	}
	return nil
}

func sameCanonicalJSON(left, right any) bool {
	leftBytes, leftErr := json.Marshal(left)
	rightBytes, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && string(leftBytes) == string(rightBytes)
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
