package viewquery

import (
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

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
	query, err := decodeBody(strings.NewReader(`{
  "sort": [{"field_key": "timeline.activity_synopsis_text", "direction": "asc"}],
  "filters": [
    {"field_key": "timeline.tags", "op": "contains_any", "arg": {"values": ["beta", "alpha", "alpha"]}},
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

// decodeBody stands in for platform body admission (Core 01 REQ-01-715) before
// Decode; fixture bodies are JSON objects.
func decodeBody(reader io.Reader, viewSchemaID string) (Query, *ValidationError) {
	raw, err := strictjson.DecodeObject(reader)
	if err != nil {
		panic("fixture body: " + err.Error())
	}
	return Decode(raw, viewSchemaID)
}
