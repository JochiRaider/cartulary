package workbook

import (
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/google/uuid"
	"maps"
	"net/http/httptest"
	"testing"
)

func TestLocatorValidationPrecedence_Unit(t *testing.T) {
	const id = `"record_id":"10000000-0000-4000-8000-000000000001"`
	tests := []struct{ name, body, suffix, reason string }{
		{"unknown before missing id", `{"secret":true}`, "", "unknown_locator_member"},
		{"cursor forbidden", `{` + id + `,"cursor_token":"secret"}`, "", "unknown_locator_member"},
		{"url forbidden", `{` + id + `}`, "?limit=100", "unknown_locator_member"},
		{"missing id", `{}`, "", "invalid_record_id"},
		{"null id", `{"record_id":null}`, "", "invalid_record_id"},
		{"invalid id", `{"record_id":"secret","sort":null}`, "", "invalid_record_id"},
		{"null sort", `{` + id + `,"sort":null}`, "", "invalid_sort_entry"},
		{"sort before null filters", `{` + id + `,"sort":[{}],"filters":null}`, "", "invalid_sort_entry"},
		{"null filters", `{` + id + `,"filters":null}`, "", "invalid_filter_operand"},
		{"null grouping", `{` + id + `,"group_by":null}`, "", "invalid_group_by"},
		{"defaults", `{` + id + `}`, "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/locate"+tc.suffix, nil)
			_, query, err := decodeLocatorRequest(testMembers(tc.body), r.URL, viewschema.MustLookup("cartulary.view.timeline.v2"))
			if tc.reason == "" {
				if err != nil || len(query.Meta.Sort) == 0 {
					t.Fatalf("default admission: %#v %#v", query, err)
				}
				return
			}
			if err == nil || err.Code != "invalid_view_query" || err.Details["reason_code"] != tc.reason {
				t.Fatalf("want %s, got %#v", tc.reason, err)
			}
			if _, ok := err.Details["secret"]; ok {
				t.Fatal("submitted content disclosed")
			}
		})
	}
}

func TestWorkbookRejectsPreFoldCursor(t *testing.T) {
	scope, err := workbookQueryScope(uuid.New(), viewschema.MustLookup("cartulary.view.notes.v1"), viewschema.QueryMeta{})
	if err != nil {
		t.Fatal(err)
	}
	meta := viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "indicator.indicator_type", Direction: "asc"}}}
	indicator, err := workbookQueryScope(uuid.New(), viewschema.MustLookup("cartulary.view.indicators.v1"), meta)
	if err != nil || indicator["order:indicator.indicator_type"] == "" {
		t.Fatalf("cursor missing enum order: %v %v", indicator, err)
	}
	old := map[string]string{}
	for k, v := range scope {
		if k != "text_comparison" {
			old[k] = v
		}
	}
	codec := pagination.NewCodec([32]byte{1})
	previousOrder := maps.Clone(indicator)
	previousOrder["order:indicator.indicator_type"] = `["ipv6_addr","ipv4_addr","domain_name","url","sha256","email_addr","registry_key","process_name","text"]`
	previous, err := codec.Encode(pagination.Cursor{Mode: pagination.ModeKeyset, Route: "workbook.view-query", ActorUserID: "user-1", Limit: 2, Scope: previousOrder, Position: map[string]string{"record_id": uuid.NewString()}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, reason := codec.ResolveViewQuery(pagination.Query{CursorToken: &previous}, "workbook.view-query", "user-1", indicator); reason != "cursor_query_mismatch" {
		t.Fatalf("changed enum vocabulary: %q", reason)
	}
	// A user field orders by its user's name (REQ-01-725). A cursor of the
	// earlier order by identifier names no place in it.
	owners := viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "decision.owner_user_id", Direction: "asc"}}}
	named, err := workbookQueryScope(uuid.New(), viewschema.MustLookup("cartulary.view.decisions.v1"), owners)
	if err != nil {
		t.Fatal(err)
	}
	byIdentifier := maps.Clone(named)
	delete(byIdentifier, "order:decision.owner_user_id")
	previous, err = codec.Encode(pagination.Cursor{Mode: pagination.ModeKeyset, Route: "workbook.view-query", ActorUserID: "user-1", Limit: 2, Scope: byIdentifier, Position: map[string]string{"record_id": uuid.NewString()}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, reason := codec.ResolveViewQuery(pagination.Query{CursorToken: &previous}, "workbook.view-query", "user-1", named); reason != "cursor_query_mismatch" {
		t.Fatalf("cursor ordered by identifier: %q", reason)
	}
	token, err := codec.Encode(pagination.Cursor{Mode: pagination.ModeKeyset, Route: "workbook.view-query", ActorUserID: "user-1", Limit: 2, Scope: old, Position: map[string]string{"record_id": uuid.NewString()}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, reason := codec.ResolveViewQuery(pagination.Query{CursorToken: &token}, "workbook.view-query", "user-1", scope)
	if reason != "cursor_query_mismatch" || scope["text_comparison"] != "fold.v1" {
		t.Fatalf("pre-fold cursor: %q scope %v", reason, scope)
	}
}
