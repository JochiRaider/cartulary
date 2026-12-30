package viewschema

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
)

func TestViewSchemaDiscovery_Unit(t *testing.T) {
	resources := ListPublicResources()
	if len(resources) == 0 {
		t.Fatal("expected public view-schema resources")
	}
	for _, resource := range resources {
		internal, ok := Lookup(resource.ViewSchemaID)
		if !ok {
			t.Fatalf("%s missing internal schema", resource.ViewSchemaID)
		}
		if !internal.CreateCapable {
			t.Fatalf("%s must be create-capable in the current profile", resource.ViewSchemaID)
		}
		if !reflect.DeepEqual(resource.CreateInputs, internal.CreateInputs) {
			t.Fatalf("%s public create_inputs diverged from internal schema: public=%#v internal=%#v", resource.ViewSchemaID, resource.CreateInputs, internal.CreateInputs)
		}
		if resource.ViewSchemaID == "cartulary.view.evidence.v1" {
			// Core 01 REQ-01-328: exactly two optional descriptors.
			want := []CreateInputDescriptor{{
				InputKey:        "evidence.initial_object_blob_id",
				ValueContractID: "object_blob_id_v1",
				Required:        false,
				Nullable:        false,
			}, {
				InputKey:        "evidence.anchor_record_id",
				ValueContractID: "same_incident_record_ref_v1",
				Required:        false,
				Nullable:        true,
			}}
			if !reflect.DeepEqual(resource.CreateInputs, want) {
				t.Fatalf("Evidence create_inputs = %#v, want %#v", resource.CreateInputs, want)
			}
		} else if slices.Contains([]string{"cartulary.view.comm_log.v1", "cartulary.view.handoff.v1", "cartulary.view.status_review.v1", "cartulary.view.lesson.v1"}, resource.ViewSchemaID) {
			want := []CreateInputDescriptor{{InputKey: "coordination.source_record_id", ValueContractID: "same_incident_record_ref_v1", Nullable: true}}
			if !reflect.DeepEqual(resource.CreateInputs, want) {
				t.Fatalf("%s create inputs = %#v, want %#v", resource.ViewSchemaID, resource.CreateInputs, want)
			}
		} else if len(resource.CreateInputs) != 0 {
			t.Fatalf("%s create_inputs = %#v, want []", resource.ViewSchemaID, resource.CreateInputs)
		}
		if !reflect.DeepEqual(resource.TechnicalFields, []string{"record_id", "row_version"}) {
			t.Fatalf("%s has unexpected technical_fields: %#v", resource.ViewSchemaID, resource.TechnicalFields)
		}
		if slices.Contains(resource.SortFields, "record_id") {
			t.Fatalf("%s exposed record_id as client-sortable: %#v", resource.ViewSchemaID, resource.SortFields)
		}
		if slices.Contains(resource.SortFields, "row_version") {
			t.Fatalf("%s exposed row_version as client-sortable: %#v", resource.ViewSchemaID, resource.SortFields)
		}
		if resource.SortNullOrder != "last" {
			t.Fatalf("%s exposed unexpected sort_null_order: %q", resource.ViewSchemaID, resource.SortNullOrder)
		}
		if len(resource.DefaultSort) == 0 {
			t.Fatalf("%s must expose deterministic default_sort", resource.ViewSchemaID)
		}
		tail := resource.DefaultSort[len(resource.DefaultSort)-1]
		if tail.FieldKey != "record_id" || tail.Direction != "asc" {
			t.Fatalf("%s default_sort must end with record_id asc, got %#v", resource.ViewSchemaID, resource.DefaultSort)
		}
		for _, field := range resource.Fields {
			if field.Sortable {
				sortFieldKey := field.FieldKey
				if field.HeaderSortFieldKey != nil {
					sortFieldKey = *field.HeaderSortFieldKey
				}
				if !slices.Contains(resource.SortFields, sortFieldKey) {
					t.Fatalf("%s sortable field %s is not backed by sort_fields key %s", resource.ViewSchemaID, field.FieldKey, sortFieldKey)
				}
			}
		}
		for _, groupingKey := range resource.GroupingFields {
			field, ok := viewFieldByKey(resource, groupingKey)
			if !ok {
				t.Fatalf("%s grouping key %s is not a declared field", resource.ViewSchemaID, groupingKey)
			}
			if !field.Groupable {
				t.Fatalf("%s grouping key %s must have groupable=true", resource.ViewSchemaID, groupingKey)
			}
		}
	}

	timeline, ok := LookupPublicResource("cartulary.view.timeline.v2")
	if !ok {
		t.Fatal("timeline view schema missing")
	}
	if !reflect.DeepEqual(timeline.SortFields, []string{
		"timeline.activity_sort_ts",
		"timeline.date_entered_sort_day",
		"timeline.activity_synopsis_text",
		"timeline.analyst_text",
		"timeline.mitre_stage_text",
		"timeline.device_object_text",
		"timeline.ip_address_text",
		"timeline.data_source_text",
		"timeline.edited_at",
		"timeline.capture_state",
		"timeline.evidence_count",
		"timeline.has_evidence",
		"timeline.has_unresolved_mentions",
	}) {
		t.Fatalf("timeline sort_fields changed:\ngot  %#v", timeline.SortFields)
	}
	if !reflect.DeepEqual(timeline.GroupingFields, []string{
		"timeline.date_entered_sort_day",
		"timeline.activity_time_pair_state",
		"timeline.capture_state",
		"timeline.has_evidence",
		"timeline.has_unresolved_mentions",
	}) {
		t.Fatalf("timeline grouping_fields changed:\ngot  %#v", timeline.GroupingFields)
	}
	occurredAt, ok := viewFieldByKey(timeline, "timeline.activity_utc_text")
	if !ok {
		t.Fatal("timeline.activity_utc_text missing")
	}
	if occurredAt.HeaderSortFieldKey == nil || *occurredAt.HeaderSortFieldKey != "timeline.activity_sort_ts" {
		t.Fatalf("timeline.activity_utc_text must sort through timeline.activity_sort_ts, got %#v", occurredAt.HeaderSortFieldKey)
	}
	tags, ok := viewFieldByKey(timeline, "timeline.tags")
	if !ok {
		t.Fatal("timeline.tags missing")
	}
	if tags.Sortable || tags.HeaderSortFieldKey != nil || slices.Contains(timeline.SortFields, "timeline.tags") {
		t.Fatalf("collection field timeline.tags must not synthesize client sort, got %#v", tags)
	}
}

func TestOpenAPIViewSchemaPublicProjectionContract_Unit(t *testing.T) {
	document := contracttest.OpenAPIDocument(t)
	components := requireObject(t, document["components"], "components")
	schemas := requireObject(t, components["schemas"], "components.schemas")
	viewFieldEntry := requireObject(t, schemas["ViewFieldEntry"], "ViewFieldEntry")
	properties := requireObject(t, viewFieldEntry["properties"], "ViewFieldEntry.properties")
	gridEditable := requireObject(t, properties["grid_editable"], "ViewFieldEntry.properties.grid_editable")
	if gridEditable["type"] != "boolean" {
		t.Fatalf("grid_editable must have type boolean, got %#v", gridEditable["type"])
	}
	createWritable := requireObject(t, properties["create_writable"], "ViewFieldEntry.properties.create_writable")
	if createWritable["type"] != "boolean" {
		t.Fatalf("create_writable must have type boolean, got %#v", createWritable["type"])
	}
	required := requireArray(t, viewFieldEntry["required"], "ViewFieldEntry.required")
	if !slices.Contains(required, "grid_editable") {
		t.Fatalf("ViewFieldEntry.required omits grid_editable: %#v", required)
	}
	if !slices.Contains(required, "create_writable") {
		t.Fatalf("ViewFieldEntry.required omits create_writable: %#v", required)
	}
	viewSchemaResource := requireObject(t, schemas["ViewSchemaResource"], "ViewSchemaResource")
	resourceProperties := requireObject(t, viewSchemaResource["properties"], "ViewSchemaResource.properties")
	createCapable := requireObject(t, resourceProperties["create_capable"], "ViewSchemaResource.properties.create_capable")
	if createCapable["type"] != "boolean" {
		t.Fatalf("create_capable must have type boolean, got %#v", createCapable["type"])
	}
	if !slices.Contains(requireArray(t, viewSchemaResource["required"], "ViewSchemaResource.required"), "create_capable") {
		t.Fatal("ViewSchemaResource.required omits create_capable")
	}
	createInputs := requireObject(t, resourceProperties["create_inputs"], "ViewSchemaResource.properties.create_inputs")
	if createInputs["type"] != "array" || createInputs["nullable"] == true {
		t.Fatalf("create_inputs must be a non-null array, got %#v", createInputs)
	}
	if !slices.Contains(requireArray(t, viewSchemaResource["required"], "ViewSchemaResource.required"), "create_inputs") {
		t.Fatal("ViewSchemaResource.required omits create_inputs")
	}

	for _, resource := range ListPublicResources() {
		content, err := json.Marshal(resource)
		if err != nil {
			t.Fatalf("marshal %s: %v", resource.ViewSchemaID, err)
		}
		var public map[string]any
		if err := json.Unmarshal(content, &public); err != nil {
			t.Fatalf("decode %s: %v", resource.ViewSchemaID, err)
		}
		if _, ok := public["create_inputs"].([]any); !ok {
			t.Fatalf("list %s create_inputs must serialize as an array, got %#v", resource.ViewSchemaID, public["create_inputs"])
		}
		lookup, ok := LookupPublicResource(resource.ViewSchemaID)
		if !ok {
			t.Fatalf("lookup %s missing", resource.ViewSchemaID)
		}
		lookupContent, err := json.Marshal(lookup)
		if err != nil {
			t.Fatalf("marshal lookup %s: %v", resource.ViewSchemaID, err)
		}
		var lookupPublic map[string]any
		if err := json.Unmarshal(lookupContent, &lookupPublic); err != nil {
			t.Fatalf("decode lookup %s: %v", resource.ViewSchemaID, err)
		}
		if _, ok := lookupPublic["create_inputs"].([]any); !ok {
			t.Fatalf("lookup %s create_inputs must serialize as an array, got %#v", resource.ViewSchemaID, lookupPublic["create_inputs"])
		}
		if !reflect.DeepEqual(lookupPublic["create_inputs"], public["create_inputs"]) {
			t.Fatalf("%s list/lookup create_inputs contents or order differ", resource.ViewSchemaID)
		}
		if _, ok := public["create_capable"].(bool); !ok {
			t.Fatalf("%s create_capable must be present and boolean, got %#v", resource.ViewSchemaID, public["create_capable"])
		}
		fields, ok := public["fields"].([]any)
		if !ok {
			t.Fatalf("%s fields must be an array, got %T", resource.ViewSchemaID, public["fields"])
		}
		for index, rawField := range fields {
			field := requireObject(t, rawField, resource.ViewSchemaID+" field")
			if _, ok := field["grid_editable"].(bool); !ok {
				t.Fatalf("%s fields[%d].grid_editable must be present and boolean, got %#v", resource.ViewSchemaID, index, field["grid_editable"])
			}
			if _, ok := field["create_writable"].(bool); !ok {
				t.Fatalf("%s fields[%d].create_writable must be present and boolean, got %#v", resource.ViewSchemaID, index, field["create_writable"])
			}
		}
	}
	verifyOpenAPIViewSchemaInlineCreateProjection(t, document)
	verifyOpenAPIViewSchemaPathParameter(t, document)
	verifyOpenAPIViewSchemaBodyMember(t, document)
}

// verifyOpenAPIViewSchemaPathParameter covers Core 01 REQ-01-707 for the
// view_schema_id path parameter: every operation whose path carries it
// declares, as the parameter's format, the closed list of the registered view
// schemas in registry order, and view_schema_not_found as its not-found code.
func verifyOpenAPIViewSchemaPathParameter(t *testing.T, document map[string]any) {
	t.Helper()
	registered := registeredViewSchemaIDs()
	components := requireObject(t, document["components"], "components")
	componentParameters := requireObject(t, components["parameters"], "components.parameters")
	carried := 0
	for path, rawPathItem := range requireObject(t, document["paths"], "paths") {
		if !strings.Contains(path, "{view_schema_id}") {
			continue
		}
		pathItem := requireObject(t, rawPathItem, path)
		for method, rawOperation := range pathItem {
			if !slices.Contains([]string{"delete", "get", "patch", "post", "put"}, method) {
				continue
			}
			label := method + " " + path
			var declared map[string]any
			for _, container := range []map[string]any{pathItem, requireObject(t, rawOperation, label)} {
				parameters, _ := container["parameters"].([]any)
				for _, rawParameter := range parameters {
					parameter := requireObject(t, rawParameter, label+" parameter")
					if ref, referenced := parameter["$ref"].(string); referenced {
						parameter = requireObject(t, componentParameters[strings.TrimPrefix(ref, "#/components/parameters/")], ref)
					}
					if parameter["name"] == "view_schema_id" && parameter["in"] == "path" {
						declared = parameter
					}
				}
			}
			if declared == nil {
				t.Fatalf("%s declares no view_schema_id path parameter", label)
			}
			schema := requireObject(t, declared["schema"], label+" view_schema_id schema")
			if listed := requireArray(t, schema["enum"], label+" view_schema_id enum"); !slices.Equal(listed, registered) {
				t.Fatalf("%s view_schema_id lists %v, registry holds %v", label, listed, registered)
			}
			if declared["x-cartulary-not-found-code"] != "view_schema_not_found" {
				t.Fatalf("%s view_schema_id not-found code = %v, want view_schema_not_found", label, declared["x-cartulary-not-found-code"])
			}
			carried++
		}
	}
	if carried == 0 {
		t.Fatal("no operation carries a view_schema_id path parameter")
	}
}

// verifyOpenAPIViewSchemaBodyMember holds the closed list of the
// view_schema_id member that every view mutation response carries equal to the
// registry, as the path parameter's list is. The member's list has an order of
// its own, so the two are compared as sets without a duplicate.
func verifyOpenAPIViewSchemaBodyMember(t *testing.T, document map[string]any) {
	t.Helper()
	components := requireObject(t, document["components"], "components")
	schemas := requireObject(t, components["schemas"], "components.schemas")
	fields := requireObject(t, schemas["ViewMutationDataFields"], "ViewMutationDataFields")
	properties := requireObject(t, fields["properties"], "ViewMutationDataFields.properties")
	member := requireObject(t, properties["view_schema_id"], "ViewMutationDataFields.view_schema_id")
	listed := slices.Clone(requireArray(t, member["enum"], "ViewMutationDataFields.view_schema_id enum"))
	slices.Sort(listed)
	if registered := registeredViewSchemaIDs(); !slices.Equal(listed, registered) {
		t.Fatalf("ViewMutationDataFields.view_schema_id lists %v, registry holds %v", listed, registered)
	}
}

func registeredViewSchemaIDs() []string {
	registered := make([]string, 0)
	for _, resource := range ListPublicResources() {
		registered = append(registered, resource.ViewSchemaID)
	}
	return registered
}

func verifyOpenAPIViewSchemaInlineCreateProjection(t *testing.T, document map[string]any) {
	t.Helper()
	components := requireObject(t, document["components"], "components")
	schemas := requireObject(t, components["schemas"], "components.schemas")
	viewSchemaResource := requireObject(t, schemas["ViewSchemaResource"], "ViewSchemaResource")
	properties := requireObject(t, viewSchemaResource["properties"], "ViewSchemaResource.properties")
	inlineCreate := requireObject(t, properties["inline_create"], "ViewSchemaResource.properties.inline_create")
	if inlineCreate["type"] != "object" || inlineCreate["additionalProperties"] != false {
		t.Fatalf("inline_create must be a closed object, got %#v", inlineCreate)
	}
	required := requireArray(t, inlineCreate["required"], "inline_create.required")
	if !slices.Equal(required, []string{"minimum_create_field_sets", "permits_zero_field_create"}) {
		t.Fatalf("inline_create.required changed: %#v", required)
	}
	if !slices.Contains(requireArray(t, viewSchemaResource["required"], "ViewSchemaResource.required"), "inline_create") {
		t.Fatal("ViewSchemaResource.required omits inline_create")
	}
	inlineProperties := requireObject(t, inlineCreate["properties"], "inline_create.properties")
	if len(inlineProperties) != 2 {
		t.Fatalf("inline_create must have exactly two properties, got %#v", inlineProperties)
	}
	minimumSets := requireObject(t, inlineProperties["minimum_create_field_sets"], "inline_create.minimum_create_field_sets")
	setItems := requireObject(t, minimumSets["items"], "inline_create.minimum_create_field_sets.items")
	fieldItems := requireObject(t, setItems["items"], "inline_create.minimum_create_field_sets.items.items")
	if minimumSets["type"] != "array" || setItems["type"] != "array" || fieldItems["type"] != "string" {
		t.Fatalf("minimum_create_field_sets must be an array of string arrays, got %#v", minimumSets)
	}
	permitsZero := requireObject(t, inlineProperties["permits_zero_field_create"], "inline_create.permits_zero_field_create")
	if permitsZero["type"] != "boolean" {
		t.Fatalf("permits_zero_field_create must be boolean, got %#v", permitsZero)
	}

	for _, resource := range ListPublicResources() {
		content, err := json.Marshal(resource)
		if err != nil {
			t.Fatalf("marshal %s: %v", resource.ViewSchemaID, err)
		}
		var public map[string]any
		if err := json.Unmarshal(content, &public); err != nil {
			t.Fatalf("decode %s: %v", resource.ViewSchemaID, err)
		}
		policy := requireObject(t, public["inline_create"], resource.ViewSchemaID+" inline_create")
		if len(policy) != 2 {
			t.Fatalf("%s inline_create must have exactly two members, got %#v", resource.ViewSchemaID, policy)
		}
		if _, ok := policy["minimum_create_field_sets"].([]any); !ok {
			t.Fatalf("%s minimum_create_field_sets must be an array, got %#v", resource.ViewSchemaID, policy["minimum_create_field_sets"])
		}
		if _, ok := policy["permits_zero_field_create"].(bool); !ok {
			t.Fatalf("%s permits_zero_field_create must be boolean, got %#v", resource.ViewSchemaID, policy["permits_zero_field_create"])
		}
	}
}

func viewFieldByKey(resource ViewSchemaResource, fieldKey string) (ViewFieldEntry, bool) {
	for _, field := range resource.Fields {
		if field.FieldKey == fieldKey {
			return field, true
		}
	}
	return ViewFieldEntry{}, false
}

func requireObject(t *testing.T, value any, label string) map[string]any {
	t.Helper()
	object, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("%s must be an object, got %T", label, value)
	}
	return object
}

func requireArray(t *testing.T, value any, label string) []string {
	t.Helper()
	raw, ok := value.([]any)
	if !ok {
		t.Fatalf("%s must be an array, got %T", label, value)
	}
	result := make([]string, len(raw))
	for index, item := range raw {
		text, ok := item.(string)
		if !ok {
			t.Fatalf("%s[%d] must be a string, got %T", label, index, item)
		}
		result[index] = text
	}
	return result
}
