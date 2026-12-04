package workbook_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
)

func TestWorkbookPreferenceResponseContracts(t *testing.T) {
	document := loadWorkbookOpenAPIContract(t)
	for _, suffix := range []string{"me", "default"} {
		for _, method := range []string{"get", "put"} {
			responses := workbookObjectAt(t, document, "paths", "/api/v1/incidents/{incident_id}/workbook-preferences/"+suffix, method, "responses")
			statuses := []string{"200", "400", "401", "404", "500"}
			if method == "put" {
				statuses = append(statuses, "403")
			}
			for _, status := range statuses {
				if _, exists := responses[status]; !exists {
					t.Errorf("%s %s omits existing response %s", method, suffix, status)
				}
			}
		}
	}
}

func TestWorkbookOpenAPIRecordMutationContracts(t *testing.T) {
	document := loadWorkbookOpenAPIContract(t)
	schemas := workbookObjectAt(t, document, "components", "schemas")

	info := workbookObjectAt(t, document, "info")
	title := workbookStringAt(t, info, "title")
	if strings.Contains(title, "Timeline") || strings.Contains(title, "Timeline Mutation") {
		t.Fatalf("OpenAPI title still advertises stale Timeline Timeline-only scope: %q", title)
	}
	version := workbookStringAt(t, info, "version")
	if strings.Contains(version, "timeline_mutation") {
		t.Fatalf("OpenAPI version still advertises Timeline scope: %q", version)
	}

	assertWorkbookQueryContract(t, document, schemas)
	assertViewRowCreateContract(t, document)
	assertCoordinationCreateContract(t, schemas)
	assertEvidenceAnchorContract(t, schemas)
	assertAssessmentCreateSupportContract(t, schemas)

	patch := workbookObjectAt(t, document, "paths", "/api/v1/records/{record_id}", "patch")
	if got := workbookStringAt(t, patch, "operationId"); got != "patchRecord" {
		t.Fatalf("record patch operationId = %q, want patchRecord", got)
	}
	tags := workbookStringArrayAt(t, patch, "tags")
	if slices.Contains(tags, "timeline") {
		t.Fatalf("record patch tags should not advertise timeline-only ownership: %v", tags)
	}

	linkedNote := workbookObjectAt(t, document, "paths", "/api/v1/records/{record_id}/linked-notes", "post")
	if got := workbookStringAt(t, linkedNote, "operationId"); got != "createRecordLinkedNote" {
		t.Fatalf("linked-note operationId = %q, want createRecordLinkedNote", got)
	}
	requestSchema := workbookObjectAt(t, linkedNote, "requestBody", "content", "application/json", "schema")
	if got := workbookStringAt(t, requestSchema, "$ref"); got != "#/components/schemas/LinkedNoteCreateRequest" {
		t.Fatalf("linked-note request schema = %q, want LinkedNoteCreateRequest", got)
	}
	for _, status := range []string{"200", "201"} {
		responseSchema := workbookObjectAt(t, linkedNote, "responses", status, "content", "application/json", "schema")
		if got := workbookStringAt(t, responseSchema, "$ref"); got != "#/components/schemas/LinkedNoteMutationEnvelope" {
			t.Fatalf("linked-note response %s schema = %q, want LinkedNoteMutationEnvelope", status, got)
		}
	}

	assertRecordPatchChangeContract(t, schemas)
	assertCollectionActionsContract(t, schemas)

	request := workbookObjectAt(t, schemas, "LinkedNoteCreateRequest")
	required := workbookStringArrayAt(t, request, "required")
	for _, field := range []string{"client_txn_id"} {
		if !slices.Contains(required, field) {
			t.Fatalf("LinkedNoteCreateRequest missing required field %q; got %v", field, required)
		}
	}
}

func assertAssessmentCreateSupportContract(t *testing.T, schemas map[string]any) {
	t.Helper()

	request := workbookSchema(t, schemas, "AssessmentCreateRequest")
	properties := workbookObjectAt(t, request, "properties")
	supportRefs := workbookObjectAt(t, properties, "assessment.support_refs")
	if got := workbookStringAt(t, supportRefs, "$ref"); got != "#/components/schemas/AssessmentSupportRefCreateActionsV1" {
		t.Fatalf("assessment.support_refs schema = %q, want assessment-specific create actions", got)
	}

	actionsEnvelope := workbookSchema(t, schemas, "AssessmentSupportRefCreateActionsV1")
	if got := workbookStringAt(t, workbookObjectAt(t, actionsEnvelope, "properties", "kind"), "const"); got != "collection_actions_v1" {
		t.Fatalf("assessment support kind = %q, want collection_actions_v1", got)
	}
	actions := workbookObjectAt(t, actionsEnvelope, "properties", "actions")
	if got := workbookIntAt(t, actions, "minItems"); got != 1 {
		t.Fatalf("assessment support minItems = %d, want 1", got)
	}
	if got := workbookIntAt(t, actions, "maxItems"); got != 64 {
		t.Fatalf("assessment support maxItems = %d, want 64", got)
	}
	if got := workbookStringAt(t, workbookObjectAt(t, actions, "items"), "$ref"); got != "#/components/schemas/AssessmentSupportRefAddAction" {
		t.Fatalf("assessment support action schema = %q, want add-only action", got)
	}

	addAction := workbookSchema(t, schemas, "AssessmentSupportRefAddAction")
	if additional, ok := addAction["additionalProperties"].(bool); !ok || additional {
		t.Fatalf("assessment support add action must be closed: %#v", addAction["additionalProperties"])
	}
	addProperties := workbookObjectAt(t, addAction, "properties")
	if got := workbookStringAt(t, workbookObjectAt(t, addProperties, "op"), "const"); got != "add_record_ref" {
		t.Fatalf("assessment support op = %q, want add_record_ref", got)
	}
	if got := workbookStringAt(t, workbookObjectAt(t, addProperties, "linked_record_id"), "format"); got != "uuid" {
		t.Fatalf("assessment support linked_record_id format = %q, want uuid", got)
	}
	if got := workbookStringArrayAt(t, addAction, "required"); !slices.Equal(got, []string{"op", "linked_record_id"}) {
		t.Fatalf("assessment support add action required fields = %v", got)
	}
}

func assertWorkbookQueryContract(t *testing.T, document map[string]any, schemas map[string]any) {
	t.Helper()

	post := workbookObjectAt(t, document, "paths", "/api/v1/incidents/{incident_id}/views/{view_schema_id}/query", "post")
	if got := workbookStringAt(t, post, "operationId"); got != "queryWorkbookView" {
		t.Fatalf("unexpected workbook query operationId: %q", got)
	}

	requestSchema := workbookObjectAt(t, post, "requestBody", "content", "application/json", "schema")
	if got := workbookStringAt(t, requestSchema, "$ref"); got != "#/components/schemas/WorkbookQueryRequest" {
		t.Fatalf("workbook query request should use WorkbookQueryRequest, got %q", got)
	}
	responseSchema := workbookObjectAt(t, post, "responses", "200", "content", "application/json", "schema")
	if got := workbookStringAt(t, responseSchema, "$ref"); got != "#/components/schemas/WorkbookQueryEnvelope" {
		t.Fatalf("workbook query response should use WorkbookQueryEnvelope, got %q", got)
	}

	queryData := workbookSchema(t, schemas, "WorkbookQueryData")
	viewSchemaID := workbookObjectAt(t, queryData, "properties", "view_schema_id")
	if _, ok := viewSchemaID["const"]; ok {
		t.Fatal("WorkbookQueryData.view_schema_id must not be constrained to the Timeline schema")
	}
	if got := workbookStringAt(t, viewSchemaID, "type"); got != "string" {
		t.Fatalf("WorkbookQueryData.view_schema_id type = %q, want string", got)
	}

	for _, staleSchema := range []string{"TimelineQueryRequest", "TimelineQueryData", "TimelineQueryEnvelope"} {
		if _, ok := schemas[staleSchema]; ok {
			t.Fatalf("stale Timeline-only query schema %q should not be present", staleSchema)
		}
	}
}

func assertViewRowCreateContract(t *testing.T, document map[string]any) {
	t.Helper()

	post := workbookObjectAt(t, document, "paths", "/api/v1/incidents/{incident_id}/views/{view_schema_id}/rows", "post")
	if got := workbookStringAt(t, post, "operationId"); got != "createViewRow" {
		t.Fatalf("unexpected row-create operationId: %q", got)
	}

	requestSchema := workbookObjectAt(t, post, "requestBody", "content", "application/json", "schema")
	refs := workbookRefsFromOneOf(t, requestSchema)
	for _, ref := range []string{
		"#/components/schemas/TimelineCreateRequest",
		"#/components/schemas/HostCreateRequest",
		"#/components/schemas/IdentityCreateRequest",
		"#/components/schemas/IndicatorCreateRequest",
		"#/components/schemas/AssessmentCreateRequest",
		"#/components/schemas/EvidenceCreateRequest",
		"#/components/schemas/NoteCreateRequest",
		"#/components/schemas/TaskRequestCreateRequest",
		"#/components/schemas/DecisionCreateRequest",
		"#/components/schemas/PartyCreateRequest",
		"#/components/schemas/CommLogCreateRequest",
		"#/components/schemas/HandoffCreateRequest",
		"#/components/schemas/StatusReviewCreateRequest",
		"#/components/schemas/LessonCreateRequest",
	} {
		if !slices.Contains(refs, ref) {
			t.Fatalf("row-create request schema missing %s; got %v", ref, refs)
		}
	}

	for _, status := range []string{"200", "201"} {
		responseSchema := workbookObjectAt(t, post, "responses", status, "content", "application/json", "schema")
		if got := workbookStringAt(t, responseSchema, "$ref"); got != "#/components/schemas/ViewRowCreateMutationEnvelope" {
			t.Fatalf("row-create response %s should admit ordinary, source-linked and anchored receipts, got %q", status, got)
		}
	}
}

func assertCoordinationCreateContract(t *testing.T, schemas map[string]any) {
	t.Helper()

	for _, name := range []string{"CommLogCreateRequest", "HandoffCreateRequest", "StatusReviewCreateRequest", "LessonCreateRequest"} {
		request := workbookSchema(t, schemas, name)
		source := workbookObjectAt(t, request, "properties", "coordination.source_record_id")
		if got := workbookStringArrayAt(t, source, "type"); !slices.Equal(got, []string{"string", "null"}) {
			t.Fatalf("%s source input must retain explicit null: %v", name, got)
		}
		if workbookStringAt(t, source, "format") != "uuid" || slices.Contains(workbookStringArrayAt(t, request, "required"), "coordination.source_record_id") {
			t.Fatalf("%s source must be an optional exact record identifier", name)
		}
	}
	for _, name := range []string{"TimelineCreateRequest", "TaskRequestCreateRequest", "DecisionCreateRequest", "NoteCreateRequest", "LinkedNoteCreateRequest"} {
		if _, exists := workbookObjectAt(t, workbookSchema(t, schemas, name), "properties")["coordination.source_record_id"]; exists {
			t.Fatalf("coordination source leaked into %s", name)
		}
	}

	envelope := workbookSchema(t, schemas, "ViewRowCreateMutationEnvelope")
	if got := workbookRefsFromOneOf(t, workbookObjectAt(t, envelope, "properties", "data")); !slices.Equal(got, []string{"#/components/schemas/ViewMutationData", "#/components/schemas/CoordinationLinkedMutationData", "#/components/schemas/EvidenceAnchoredMutationData"}) {
		t.Fatalf("create receipts must retain ordinary data, the source-linked and the anchored variants: %v", got)
	}
	if workbookStringAt(t, workbookObjectAt(t, envelope, "properties", "meta"), "$ref") != "#/components/schemas/EnvelopeMeta" || !slices.Equal(workbookStringArrayAt(t, envelope, "required"), []string{"data", "meta"}) {
		t.Fatal("create receipts must require full data and correlated request metadata")
	}
	linked := workbookSchema(t, schemas, "CoordinationLinkedMutationData")
	bases, ok := linked["allOf"].([]any)
	if !ok || len(bases) != 1 {
		t.Fatal("linked receipt must extend the complete ordinary mutation data")
	}
	base, ok := bases[0].(map[string]any)
	if !ok || workbookStringAt(t, base, "$ref") != "#/components/schemas/ViewMutationDataFields" {
		t.Fatal("linked receipt lost ordinary mutation fields")
	}
	if got := workbookStringArrayAt(t, workbookSchema(t, schemas, "ViewMutationDataFields"), "required"); !slices.Equal(got, []string{"view_schema_id", "change_set_id", "row"}) {
		t.Fatalf("ordinary mutation fields must remain required: %v", got)
	}
	if got := workbookStringArrayAt(t, linked, "required"); !slices.Equal(got, []string{"source_record_id", "link_type"}) {
		t.Fatalf("linked receipt must require both association facts: %v", got)
	}
	if closed, ok := linked["unevaluatedProperties"].(bool); !ok || closed {
		t.Fatal("linked receipt must reject unknown association properties")
	}
	if workbookStringAt(t, workbookObjectAt(t, linked, "properties", "source_record_id"), "format") != "uuid" || workbookStringAt(t, workbookObjectAt(t, linked, "properties", "link_type"), "const") != "references_artifact" {
		t.Fatal("linked receipt must identify the exact source and references_artifact relationship")
	}
	if got := workbookStringArrayAt(t, workbookObjectAt(t, linked, "properties", "view_schema_id"), "enum"); !slices.Equal(got, []string{"cartulary.view.comm_log.v1", "cartulary.view.handoff.v1", "cartulary.view.status_review.v1", "cartulary.view.lesson.v1"}) {
		t.Fatalf("linked ordinary receipt must be restricted to the four coordination targets: %v", got)
	}
}

// assertEvidenceAnchorContract checks the create-only Evidence anchor input
// and its anchored receipt (Core 01 REQ-01-713).
func assertEvidenceAnchorContract(t *testing.T, schemas map[string]any) {
	t.Helper()

	request := workbookSchema(t, schemas, "EvidenceCreateRequest")
	anchor := workbookObjectAt(t, request, "properties", "evidence.anchor_record_id")
	if got := workbookStringArrayAt(t, anchor, "type"); !slices.Equal(got, []string{"string", "null"}) || workbookStringAt(t, anchor, "format") != "uuid" {
		t.Fatalf("Evidence anchor must be an exact record identifier or explicit null: %v", anchor)
	}
	if slices.Contains(workbookStringArrayAt(t, request, "required"), "evidence.anchor_record_id") {
		t.Fatal("Evidence anchor must stay optional")
	}
	for _, name := range []string{"TimelineCreateRequest", "HostCreateRequest", "TaskRequestCreateRequest", "NoteCreateRequest"} {
		if _, exists := workbookObjectAt(t, workbookSchema(t, schemas, name), "properties")["evidence.anchor_record_id"]; exists {
			t.Fatalf("Evidence anchor leaked into %s", name)
		}
	}

	anchored := workbookSchema(t, schemas, "EvidenceAnchoredMutationData")
	bases, ok := anchored["allOf"].([]any)
	if !ok || len(bases) != 1 {
		t.Fatal("anchored receipt must extend the complete ordinary mutation data")
	}
	if base, ok := bases[0].(map[string]any); !ok || workbookStringAt(t, base, "$ref") != "#/components/schemas/ViewMutationDataFields" {
		t.Fatal("anchored receipt lost ordinary mutation fields")
	}
	if got := workbookStringArrayAt(t, anchored, "required"); !slices.Equal(got, []string{"anchor_record_id", "link_type", "field_key"}) {
		t.Fatalf("anchored receipt must require the committed association facts: %v", got)
	}
	if closed, ok := anchored["unevaluatedProperties"].(bool); !ok || closed {
		t.Fatal("anchored receipt must reject unknown association properties")
	}
	properties := workbookObjectAt(t, anchored, "properties")
	if workbookStringAt(t, workbookObjectAt(t, properties, "view_schema_id"), "const") != "cartulary.view.evidence.v1" ||
		workbookStringAt(t, workbookObjectAt(t, properties, "anchor_record_id"), "format") != "uuid" ||
		workbookStringAt(t, workbookObjectAt(t, properties, "link_type"), "const") != "attached_evidence" {
		t.Fatal("anchored receipt must name the Evidence surface, the exact anchor and attached_evidence")
	}
	fieldKey := workbookObjectAt(t, properties, "field_key")
	if got := workbookStringArrayAt(t, fieldKey, "type"); !slices.Equal(got, []string{"string", "null"}) {
		t.Fatalf("anchored receipt field_key must be nullable: %v", got)
	}
	if got, ok := fieldKey["enum"].([]any); !ok || !slices.Equal(got, []any{"timeline.attached_evidence_ids", nil}) {
		t.Fatalf("anchored receipt field_key must be the Timeline collection or null: %v", fieldKey["enum"])
	}
}

func assertRecordPatchChangeContract(t *testing.T, schemas map[string]any) {
	t.Helper()

	change := workbookSchema(t, schemas, "RecordPatchChange")
	properties := workbookObjectAt(t, change, "properties")
	if _, ok := properties["action_payload"]; !ok {
		t.Fatal("RecordPatchChange must expose action_payload")
	}
	if got := workbookStringAt(t, workbookObjectAt(t, properties, "action_payload"), "$ref"); got != "#/components/schemas/CollectionActionsV1" {
		t.Fatalf("RecordPatchChange action_payload should use CollectionActionsV1, got %q", got)
	}
	required := workbookStringArrayAt(t, change, "required")
	if !slices.Equal(required, []string{"field_key"}) {
		t.Fatalf("RecordPatchChange should require only field_key before exactly-one validation, got %v", required)
	}
	if _, ok := change["oneOf"].([]any); !ok {
		t.Fatal("RecordPatchChange must enforce exactly one of value or action_payload with oneOf")
	}
}

func assertCollectionActionsContract(t *testing.T, schemas map[string]any) {
	t.Helper()

	collection := workbookSchema(t, schemas, "CollectionActionsV1")
	if got := workbookStringAt(t, workbookObjectAt(t, collection, "properties", "kind"), "const"); got != "collection_actions_v1" {
		t.Fatalf("CollectionActionsV1 kind const mismatch: %q", got)
	}
	actions := workbookObjectAt(t, collection, "properties", "actions")
	if got := workbookIntAt(t, actions, "minItems"); got != 1 {
		t.Fatalf("CollectionActionsV1 actions minItems = %d, want 1", got)
	}
	if got := workbookIntAt(t, actions, "maxItems"); got != 64 {
		t.Fatalf("CollectionActionsV1 actions maxItems = %d, want 64", got)
	}

	refs := workbookRefsFromOneOf(t, workbookObjectAt(t, actions, "items"))
	actionSchemas := map[string]string{
		"CollectionAddTokenAction":        "add_token",
		"CollectionAddAliasAction":        "add_alias",
		"CollectionRemoveAliasAction":     "remove_alias",
		"CollectionAddTagAction":          "add_tag",
		"CollectionRemoveTagAction":       "remove_tag",
		"CollectionAddRecordRefAction":    "add_record_ref",
		"CollectionRemoveRecordRefAction": "remove_record_ref",
		"CollectionAddPartyRefAction":     "add_party_ref",
		"CollectionRemovePartyRefAction":  "remove_party_ref",
		"CollectionAddRiskRefAction":      "add_risk_ref",
		"CollectionRemoveRiskRefAction":   "remove_risk_ref",
	}
	for name, op := range actionSchemas {
		ref := "#/components/schemas/" + name
		if !slices.Contains(refs, ref) {
			t.Fatalf("CollectionActionsV1 missing action schema %s; got %v", ref, refs)
		}
		action := workbookSchema(t, schemas, name)
		if got := workbookStringAt(t, workbookObjectAt(t, action, "properties", "op"), "const"); got != op {
			t.Fatalf("%s op const = %q, want %q", name, got, op)
		}
	}
}

func loadWorkbookOpenAPIContract(t *testing.T) map[string]any {
	t.Helper()

	return contracttest.OpenAPIDocument(t)
}

func workbookSchema(t *testing.T, schemas map[string]any, name string) map[string]any {
	t.Helper()

	raw, ok := schemas[name]
	if !ok {
		t.Fatalf("schema %q missing", name)
	}
	typed, ok := raw.(map[string]any)
	if !ok {
		t.Fatalf("schema %q is %T, want object", name, raw)
	}
	return typed
}

func workbookObjectAt(t *testing.T, root map[string]any, path ...string) map[string]any {
	t.Helper()

	current := any(root)
	for _, key := range path {
		object, ok := current.(map[string]any)
		if !ok {
			t.Fatalf("path %v: %q parent is %T, want object", path, key, current)
		}
		value, ok := object[key]
		if !ok {
			t.Fatalf("path %v missing key %q", path, key)
		}
		current = value
	}
	object, ok := current.(map[string]any)
	if !ok {
		t.Fatalf("path %v is %T, want object", path, current)
	}
	return object
}

func workbookStringAt(t *testing.T, root map[string]any, key string) string {
	t.Helper()

	value, ok := root[key].(string)
	if !ok {
		t.Fatalf("key %q is %T, want string", key, root[key])
	}
	return value
}

func workbookIntAt(t *testing.T, root map[string]any, key string) int {
	t.Helper()

	value, ok := root[key].(float64)
	if !ok {
		t.Fatalf("key %q is %T, want number", key, root[key])
	}
	return int(value)
}

func workbookStringArrayAt(t *testing.T, root map[string]any, key string) []string {
	t.Helper()

	raw, ok := root[key].([]any)
	if !ok {
		t.Fatalf("key %q is %T, want array", key, root[key])
	}
	values := make([]string, 0, len(raw))
	for _, item := range raw {
		value, ok := item.(string)
		if !ok {
			t.Fatalf("key %q item is %T, want string", key, item)
		}
		values = append(values, value)
	}
	return values
}

func workbookRefsFromOneOf(t *testing.T, root map[string]any) []string {
	t.Helper()

	raw, ok := root["oneOf"].([]any)
	if !ok {
		t.Fatalf("oneOf is %T, want array", root["oneOf"])
	}
	refs := make([]string, 0, len(raw))
	for _, item := range raw {
		object, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("oneOf item is %T, want object", item)
		}
		refs = append(refs, workbookStringAt(t, object, "$ref"))
	}
	return refs
}
