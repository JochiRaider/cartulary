package viewquery

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"unicode"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"

	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

const timelineViewSchemaID = "cartulary.view.timeline.v2"

func TestDecode_DefaultsToSchemaMeta(t *testing.T) {
	query, err := decodeBody(strings.NewReader(`{}`), timelineViewSchemaID)
	if err != nil {
		t.Fatalf("decode default query: %+v", err)
	}

	schema, ok := viewschema.Lookup(timelineViewSchemaID)
	if !ok {
		t.Fatalf("timeline schema not registered")
	}
	if len(query.Meta.Filters) != 0 {
		t.Fatalf("expected no filters, got %#v", query.Meta.Filters)
	}
	if query.Meta.GroupBy != nil {
		t.Fatalf("expected omitted group_by, got %#v", query.Meta.GroupBy)
	}
	if !reflect.DeepEqual(query.Meta.Sort, schema.DefaultSort()) {
		t.Fatalf("expected schema default sort %#v, got %#v", schema.DefaultSort(), query.Meta.Sort)
	}
	if query.Pagination.Limit != nil || query.Pagination.CursorToken != nil {
		t.Fatalf("expected no explicit pagination members, got %#v", query.Pagination)
	}
}

func TestDecode_NormalizesFiltersSortAndGrouping(t *testing.T) {
	for _, raw := range []string{"\tpriority", "priority\u0085"} {
		for _, op := range []string{"contains_all", "contains_any"} {
			member, _ := json.Marshal(raw)
			input := fmt.Sprintf(`{"filters":[{"field_key":"timeline.tags","op":%q,"arg":{"values":[%s]}}]}`, op, member)
			if _, err := NormalizePersisted([]byte(input), timelineViewSchemaID); err == nil || err.ReasonCode != "invalid_filter_operand" {
				t.Errorf("accepted boundary control for %s: %q (%v)", op, raw, err)
			}
		}
	}
	input := fmt.Sprintf("{\"filters\":[{\"field_key\":\"timeline.tags\",\"op\":\"contains_all\",\"arg\":{\"values\":[%q]}}]}", strings.Repeat("ß", 64))
	stored, invalid := NormalizePersisted([]byte(input), timelineViewSchemaID)
	if invalid != nil {
		t.Fatal(invalid)
	}
	reloaded, invalid := NormalizePersisted(stored, timelineViewSchemaID)
	if invalid != nil || string(reloaded) != string(stored) {
		t.Fatalf("expanded tag key changed on reload: %s %+v", reloaded, invalid)
	}
	t.Run("folding must not expose a new composition boundary on replay", func(t *testing.T) {
		for _, test := range []struct{ schema, key, op, arg string }{
			{"cartulary.view.hosts.v1", "host.location", "eq", `{"value":"ß\u0301"}`},
			{"cartulary.view.hosts.v1", "host.location", "eq", `{"values":["ß\u0301","ẞ\u0301","t"]}`},
			{"cartulary.view.hosts.v1", "host.location", "prefix", `{"value":"ß\u0301"}`},
			{timelineViewSchemaID, "timeline.tags", "contains_any", `{"values":["ẞ\u0301","t","ß\u0301"]}`},
			{timelineViewSchemaID, "timeline.tags", "contains_all", `{"values":["ß\u0301","ẞ\u0301","t"]}`},
		} {
			input := fmt.Sprintf(`{"filters":[{"field_key":%q,"op":%q,"arg":%s}]}`, test.key, test.op, test.arg)
			stored, invalid := NormalizePersisted([]byte(input), test.schema)
			if invalid != nil {
				t.Fatal(invalid)
			}
			replay, invalid := NormalizePersisted(stored, test.schema)
			if invalid != nil || string(replay) != string(stored) || !strings.Contains(string(stored), "ß\u0301") {
				t.Errorf("%s: %s -> %s (%v)", test.op, stored, replay, invalid)
			}
			if strings.Contains(test.arg, "values") && !strings.Contains(string(stored), "[\"ß\u0301\",\"t\"]") {
				t.Errorf("expected unique members ordered by key, got %s", stored)
			}
		}
	})
	if _, err := normalizeScalarSet(FieldKindBool, []json.RawMessage{json.RawMessage("null")}); err == nil {
		t.Fatal("a null member must not become false")
	}
	// Independent of discovery's own read-kind classification.
	for key, tokens := range map[string][]string{
		"indicator.indicator_type":    {"ipv4_addr", "ipv6_addr", "domain_name", "url", "sha256", "email_addr", "registry_key", "process_name", "text"},
		"indicator.value_kind":        {"atomic", "pattern", "reference"},
		"indicator.lifecycle_summary": {"active", "benign", "false_positive", "retired"},
	} {
		field, ok := viewschema.LookupField("cartulary.view.indicators.v1", key)
		if !ok || field.ReadKind != "enum" || !reflect.DeepEqual(field.EnumValues, tokens) || !reflect.DeepEqual(field.FilterOps, []string{"eq"}) || !field.Groupable || !field.Sortable {
			t.Errorf("wrong Indicator contract for %s: %#v", key, field)
		}
	}
	for _, resource := range viewschema.ListPublicResources() {
		for _, field := range resource.Fields {
			if field.ReadKind != "enum" || len(field.FilterOps) == 0 {
				continue
			}
			if len(field.FilterOps) != 1 || field.FilterOps[0] != "eq" {
				t.Errorf("%s advertises %v", field.FieldKey, field.FilterOps)
			}
			_, bad := decodeBody(strings.NewReader(fmt.Sprintf(`{"filters":[{"field_key":%q,"op":"prefix","arg":{"value":"a"}}]}`, field.FieldKey)), resource.ViewSchemaID)
			if bad == nil || bad.ReasonCode != "operator_not_allowed" {
				t.Errorf("%s prefix: %+v", field.FieldKey, bad)
			}
		}
	}
	exact, bad := decodeBody(strings.NewReader(`{"filters":[{"field_key":"timeline.capture_state","op":"eq","arg":{"value":"Rough"}}]}`), timelineViewSchemaID)
	if bad != nil || exact.Meta.Filters[0].Arg["value"] != "Rough" {
		t.Fatalf("enum operand was folded: %+v %+v", exact, bad)
	}

	query, err := decodeBody(strings.NewReader(`{
  "sort": [{"field_key": "timeline.activity_synopsis_text", "direction": "asc"}],
  "filters": [
    {"field_key": "timeline.tags", "op": "contains_any", "arg": {"values": ["Beta", "alpha", "ALPHA"]}},
    {"field_key": "timeline.capture_state", "op": "eq", "arg": {"value": "rough"}}
  ],
  "group_by": "timeline.capture_state"
}`), timelineViewSchemaID)
	if err != nil {
		t.Fatalf("decode normalized query: %+v", err)
	}

	if got := query.Meta.Sort[0]; got.FieldKey != "timeline.activity_synopsis_text" || got.Direction != "asc" {
		t.Fatalf("unexpected primary sort: %#v", query.Meta.Sort)
	}
	if got := query.Meta.Sort[1]; got.FieldKey != "timeline.activity_sort_ts" || got.Direction != "asc" {
		t.Fatalf("expected default tail sort_ts asc, got %#v", query.Meta.Sort)
	}
	if got := query.Meta.Sort[2]; got.FieldKey != "record_id" || got.Direction != "asc" {
		t.Fatalf("expected record_id asc tie-break, got %#v", query.Meta.Sort)
	}
	if query.Meta.GroupBy == nil || *query.Meta.GroupBy != "timeline.capture_state" {
		t.Fatalf("unexpected group_by: %#v", query.Meta.GroupBy)
	}
	if len(query.Meta.Filters) != 2 {
		t.Fatalf("expected two normalized filters, got %#v", query.Meta.Filters)
	}
	if query.Meta.Filters[0].FieldKey != "timeline.capture_state" {
		t.Fatalf("expected filters sorted by field_key, got %#v", query.Meta.Filters)
	}
	values, ok := query.Meta.Filters[1].Arg["values"].([]any)
	if !ok {
		t.Fatalf("expected canonical values array, got %#v", query.Meta.Filters[1].Arg)
	}
	if len(values) != 2 || values[0] != "alpha" || values[1] != "beta" {
		t.Fatalf("expected canonical deduped tag values, got %#v", values)
	}
}

func TestDecode_AcceptsBodyPaginationMembers(t *testing.T) {
	query, err := decodeBody(strings.NewReader(`{"limit": 25, "cursor_token": "opaque-token"}`), timelineViewSchemaID)
	if err != nil {
		t.Fatalf("decode paginated query: %+v", err)
	}
	if query.Pagination.Limit == nil || *query.Pagination.Limit != 25 {
		t.Fatalf("expected limit 25, got %#v", query.Pagination.Limit)
	}
	if query.Pagination.CursorToken == nil || *query.Pagination.CursorToken != "opaque-token" {
		t.Fatalf("expected cursor token, got %#v", query.Pagination.CursorToken)
	}
}

func TestDecode_RejectsInvalidPaginationMembers(t *testing.T) {
	// The rejected 0 and 501 below sit outside the accepted 1..500.
	for _, limit := range []int{1, 500} {
		query, err := decodeBody(strings.NewReader(fmt.Sprintf(`{"limit": %d}`, limit)), timelineViewSchemaID)
		if err != nil || query.Pagination.Limit == nil || *query.Pagination.Limit != limit {
			t.Fatalf("limit %d must be accepted: %#v %+v", limit, query.Pagination.Limit, err)
		}
	}
	tests := []struct {
		name  string
		body  string
		field string
	}{
		{name: "zero limit", body: `{"limit": 0}`, field: "limit"},
		{name: "negative limit", body: `{"limit": -1}`, field: "limit"},
		{name: "over max limit", body: `{"limit": 501}`, field: "limit"},
		{name: "non integer limit", body: `{"limit": "10"}`, field: "limit"},
		{name: "page alias", body: `{"page": 2}`, field: "page"},
		{name: "offset alias", body: `{"offset": 10}`, field: "offset"},
		{name: "page size alias", body: `{"page_size": 10}`, field: "page_size"},
		{name: "block size alias", body: `{"block_size": 10}`, field: "block_size"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := decodeBody(strings.NewReader(test.body), timelineViewSchemaID)
			if err == nil {
				t.Fatal("expected pagination rejection")
			}
			if err.Field != test.field || err.ReasonCode != pagination.ReasonInvalidLimit {
				t.Fatalf("unexpected pagination error: %+v", err)
			}
		})
	}
}

func TestDecode_RejectsDuplicateFilterField(t *testing.T) {
	_, err := decodeBody(strings.NewReader(`{
  "filters": [
    {"field_key": "timeline.capture_state", "op": "eq", "arg": {"value": "rough"}},
    {"field_key": "timeline.capture_state", "op": "eq", "arg": {"value": "enriched"}}
  ]
}`), timelineViewSchemaID)
	if err == nil {
		t.Fatal("expected duplicate filter field rejection")
	}
	if err.ReasonCode != "duplicate_filter_field" {
		t.Fatalf("unexpected reason_code: %+v", err)
	}
	if err.FilterIndex == nil || *err.FilterIndex != 1 {
		t.Fatalf("expected duplicate rejection at second filter, got %+v", err)
	}
}

func TestDecode_RejectsOversizeSortAndInvalidGroupBy(t *testing.T) {
	_, sortErr := decodeBody(strings.NewReader(`{
  "sort": [
    {"field_key": "timeline.activity_synopsis_text", "direction": "asc"},
    {"field_key": "timeline.activity_sort_ts", "direction": "asc"},
    {"field_key": "timeline.evidence_count", "direction": "asc"},
    {"field_key": "timeline.edited_at", "direction": "asc"},
    {"field_key": "timeline.capture_state", "direction": "asc"},
    {"field_key": "timeline.date_entered_sort_day", "direction": "asc"},
    {"field_key": "timeline.date_entered_sort_day", "direction": "asc"},
    {"field_key": "timeline.has_evidence", "direction": "asc"},
    {"field_key": "timeline.has_unresolved_mentions", "direction": "asc"}
  ]
}`), timelineViewSchemaID)
	if sortErr == nil || sortErr.ReasonCode != "sort_count_exceeded" {
		t.Fatalf("expected sort_count_exceeded, got %+v", sortErr)
	}

	_, groupErr := decodeBody(strings.NewReader(`{"group_by": null}`), timelineViewSchemaID)
	if groupErr == nil || groupErr.ReasonCode != "invalid_group_by" {
		t.Fatalf("expected invalid_group_by, got %+v", groupErr)
	}
}

// TestDecode_RelatedRecordPredicate checks the Core 01 REQ-01-709 operand:
// exactly one canonical record identifier.
func TestDecode_RelatedRecordPredicate(t *testing.T) {
	const recordID = "0f8fad5b-d9cb-469f-a165-70867728950e"
	decode := func(arg string) (Query, *ValidationError) {
		return decodeBody(strings.NewReader(`{"filters": [{"field_key": "timeline.related_record", "op": "eq", "arg": `+arg+`}]}`), timelineViewSchemaID)
	}

	query, err := decode(`{"value": "` + recordID + `"}`)
	if err != nil {
		t.Fatalf("decode related-record filter: %+v", err)
	}
	if len(query.Meta.Filters) != 1 || query.Meta.Filters[0].Op != "eq" || query.Meta.Filters[0].Arg["value"] != recordID {
		t.Fatalf("unexpected normalized filter: %#v", query.Meta.Filters)
	}

	for name, arg := range map[string]string{
		"set form":              `{"values": ["` + recordID + `"]}`,
		"null":                  `{"value": null}`,
		"uppercase":             `{"value": "` + strings.ToUpper(recordID) + `"}`,
		"braced":                `{"value": "{` + recordID + `}"}`,
		"unhyphenated":          `{"value": "` + strings.ReplaceAll(recordID, "-", "") + `"}`,
		"nil identifier":        `{"value": "00000000-0000-0000-0000-000000000000"}`,
		"surrounding space":     `{"value": " ` + recordID + ` "}`,
		"number":                `{"value": 7}`,
		"extra member":          `{"value": "` + recordID + `", "other": true}`,
		"both value and values": `{"value": "` + recordID + `", "values": ["` + recordID + `"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := decode(arg)
			if err == nil || err.ReasonCode != "invalid_filter_operand" {
				t.Fatalf("expected invalid_filter_operand, got %+v", err)
			}
		})
	}

	t.Run("other operators are not allowed", func(t *testing.T) {
		_, err := decodeBody(strings.NewReader(`{"filters": [{"field_key": "timeline.related_record", "op": "contains_any", "arg": {"values": ["`+recordID+`"]}}]}`), timelineViewSchemaID)
		if err == nil || err.ReasonCode != "operator_not_allowed" {
			t.Fatalf("expected operator_not_allowed, got %+v", err)
		}
	})
	t.Run("not sortable or groupable", func(t *testing.T) {
		if _, err := decodeBody(strings.NewReader(`{"sort": [{"field_key": "timeline.related_record", "direction": "asc"}]}`), timelineViewSchemaID); err == nil {
			t.Fatal("a related-record predicate must not sort")
		}
		if _, err := decodeBody(strings.NewReader(`{"group_by": "timeline.related_record"}`), timelineViewSchemaID); err == nil {
			t.Fatal("a related-record predicate must not group")
		}
	})
	t.Run("absent on a surface that does not declare it", func(t *testing.T) {
		_, err := decodeBody(strings.NewReader(`{"filters": [{"field_key": "note.related_record", "op": "eq", "arg": {"value": "`+recordID+`"}}]}`), "cartulary.view.notes.v1")
		if err == nil {
			t.Fatal("Notes declares no related-record predicate")
		}
	})
}

// TestDecode_RecordIDPredicate checks the Core 01 REQ-01-720 operand: a set of
// one to 100 canonical record identifiers after duplicates coalesce, stored
// sorted ascending.
func TestDecode_RecordIDPredicate(t *testing.T) {
	const (
		first  = "0f8fad5b-d9cb-469f-a165-70867728950e"
		second = "7c9e6679-7425-40de-944b-e07fc1f90ae7"
	)
	decode := func(arg string) (Query, *ValidationError) {
		return decodeBody(strings.NewReader(`{"filters": [{"field_key": "timeline.record_id", "op": "eq", "arg": `+arg+`}]}`), timelineViewSchemaID)
	}
	identifiers := func(count int) []string {
		values := make([]string, count)
		for index := range values {
			values[index] = fmt.Sprintf("00000000-0000-4000-8000-%012d", index+1)
		}
		return values
	}
	set := func(values []string) string {
		return `{"values": ["` + strings.Join(values, `", "`) + `"]}`
	}

	query, err := decode(set([]string{second, first, second}))
	if err != nil {
		t.Fatalf("decode record-ID filter: %+v", err)
	}
	if len(query.Meta.Filters) != 1 || query.Meta.Filters[0].Op != "eq" || !reflect.DeepEqual(query.Meta.Filters[0].Arg, map[string]any{"values": []any{first, second}}) {
		t.Fatalf("the operand must coalesce and sort its identifiers, got %#v", query.Meta.Filters)
	}
	for name, values := range map[string][]string{
		"one identifier":                   identifiers(1),
		"100 identifiers":                  identifiers(100),
		"101 members that coalesce to 100": append(identifiers(100), identifiers(1)...),
	} {
		t.Run(name, func(t *testing.T) {
			query, err := decode(set(values))
			if err != nil {
				t.Fatalf("decode record-ID filter: %+v", err)
			}
			got, _ := query.Meta.Filters[0].Arg["values"].([]any)
			if len(got) != min(len(values), viewschema.RecordIDPredicateMaxValues) {
				t.Fatalf("decoded %d identifiers from %d members", len(got), len(values))
			}
		})
	}

	for name, arg := range map[string]string{
		"single value":          `{"value": "` + first + `"}`,
		"null":                  `{"value": null}`,
		"null set":              `{"values": null}`,
		"empty set":             `{"values": []}`,
		"null member":           `{"values": ["` + first + `", null]}`,
		"101 identifiers":       set(identifiers(101)),
		"set not an array":      `{"values": "` + first + `"}`,
		"uppercase":             set([]string{strings.ToUpper(first)}),
		"braced":                set([]string{"{" + first + "}"}),
		"unhyphenated":          set([]string{strings.ReplaceAll(first, "-", "")}),
		"nil identifier":        set([]string{"00000000-0000-0000-0000-000000000000"}),
		"surrounding space":     set([]string{" " + first + " "}),
		"one malformed member":  set([]string{first, "not-a-record"}),
		"number member":         `{"values": [7]}`,
		"extra member":          `{"values": ["` + first + `"], "other": true}`,
		"both value and values": `{"value": "` + first + `", "values": ["` + first + `"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := decode(arg)
			if err == nil || err.ReasonCode != "invalid_filter_operand" || err.FieldKey != "timeline.record_id" || err.FilterIndex == nil || *err.FilterIndex != 0 {
				t.Fatalf("expected invalid_filter_operand at filter 0, got %+v", err)
			}
		})
	}

	t.Run("other operators are not allowed", func(t *testing.T) {
		_, err := decodeBody(strings.NewReader(`{"filters": [{"field_key": "timeline.record_id", "op": "contains_any", "arg": {"values": ["`+first+`"]}}]}`), timelineViewSchemaID)
		if err == nil || err.ReasonCode != "operator_not_allowed" {
			t.Fatalf("expected operator_not_allowed, got %+v", err)
		}
	})
	t.Run("not sortable or groupable", func(t *testing.T) {
		if _, err := decodeBody(strings.NewReader(`{"sort": [{"field_key": "timeline.record_id", "direction": "asc"}]}`), timelineViewSchemaID); err == nil {
			t.Fatal("a record-ID predicate must not sort")
		}
		if _, err := decodeBody(strings.NewReader(`{"group_by": "timeline.record_id"}`), timelineViewSchemaID); err == nil {
			t.Fatal("a record-ID predicate must not group")
		}
	})
	t.Run("absent on a surface that does not declare it", func(t *testing.T) {
		_, err := decodeBody(strings.NewReader(`{"filters": [{"field_key": "task.record_id", "op": "eq", "arg": {"values": ["`+first+`"]}}]}`), "cartulary.view.task_requests.v1")
		if err == nil || err.ReasonCode != "unknown_filter_field" {
			t.Fatalf("Task Requests declares no record-ID predicate, got %+v", err)
		}
	})
}

// TestDecode_TextPredicates checks that every text predicate of Core 01
// REQ-01-719 binds to the full_text operator contract: the query is stored as
// its sorted unique folded tokens, and no other operator is accepted.
func TestDecode_TextPredicates(t *testing.T) {
	// A token must survive normalization a second time, including every
	// letter or number whose default fold contains a separator.
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !fieldnorm.IsTokenRune(r) {
			continue
		}
		key := fieldnorm.FoldCase(string(r))
		if strings.IndexFunc(key, func(ch rune) bool { return !fieldnorm.IsTokenRune(ch) }) < 0 {
			continue
		}
		wire := canonicalTokens("x" + string(r) + "y")
		again := canonicalTokens(strings.Join(wire, " "))
		if len(wire) != 1 || fieldnorm.FoldCase(wire[0]) != "x"+key+"y" || !reflect.DeepEqual(wire, again) {
			t.Errorf("U+%04X: %q -> %q", r, wire, again)
		}
	}
	if got := strings.Join(canonicalTokens("İSTANBUL beta zed İstanbul i\u0307stanbul"), " "); got != "beta i İstanbul stanbul zed" {
		t.Fatalf("token ordering or separator changed: %q", got)
	}
	declared := 0
	for _, resource := range viewschema.ListPublicResources() {
		for _, predicate := range resource.SyntheticFilterPredicates {
			if !viewschema.IsFullTextPredicate(predicate.FieldKey) {
				continue
			}
			declared++
			t.Run(predicate.FieldKey, func(t *testing.T) {
				query, err := decodeBody(strings.NewReader(`{"filters": [{"field_key": "`+predicate.FieldKey+`", "op": "full_text", "arg": {"query": " Beta alpha beta -- ALPHA "}}]}`), resource.ViewSchemaID)
				if err != nil {
					t.Fatalf("decode text filter: %+v", err)
				}
				if got := query.Meta.Filters[0].Arg["query"]; got != "alpha beta" {
					t.Fatalf("text query must store sorted unique folded tokens, got %#v", got)
				}
				_, err = decodeBody(strings.NewReader(`{"filters": [{"field_key": "`+predicate.FieldKey+`", "op": "eq", "arg": {"value": "alpha"}}]}`), resource.ViewSchemaID)
				if err == nil || err.ReasonCode != "operator_not_allowed" {
					t.Fatalf("expected operator_not_allowed, got %+v", err)
				}
			})
		}
	}
	if declared != 6 {
		t.Fatalf("the current profile declares six text predicates, got %d", declared)
	}
}

// decodeBody stands in for platform body admission (Core 01 REQ-01-715) before
// Decode; fixture bodies are JSON objects.
func decodeBody(reader io.Reader, viewSchemaID string) (Query, *ValidationError) {
	raw, err := strictjson.DecodeObject(reader)
	if err != nil {
		panic("fixture body: " + err.Error())
	}
	return Decode(raw, viewschema.MustLookup(viewSchemaID))
}
