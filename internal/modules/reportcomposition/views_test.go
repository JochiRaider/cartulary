package reportcomposition

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestCompositionViewsFollowTheirTables_Unit holds each route view to its
// NLSpec table, transcribed here, and to the byte order a replayed receipt is
// written in.
func TestCompositionViewsFollowTheirTables_Unit(t *testing.T) {
	tableG := []string{
		"composition_id", "incident_id", "title", "draft_version", "document", "document_sha256",
		"created_at", "updated_at", "updated_by_user_id", "retired_at",
	}
	tables := []struct {
		name    string
		view    any
		members []string
	}{
		{"Table 6-G resource view", resourceView{}, tableG},
		{"REQ-RC-034a list page", listView{}, []string{"composition_resources"}},
		{"REQ-RC-034a list item", listItemView{}, slices.DeleteFunc(slices.Clone(tableG), func(name string) bool { return name == "document" })},
	}
	for _, table := range tables {
		viewType := reflect.TypeOf(table.view)
		declared := make([]string, 0, viewType.NumField())
		for i := range viewType.NumField() {
			tag := viewType.Field(i).Tag.Get("json")
			// No option: every member is written, null included.
			if tag == "" || strings.Contains(tag, ",") {
				t.Errorf("%s: field %s has tag %q", table.name, viewType.Field(i).Name, tag)
			}
			declared = append(declared, tag)
		}
		if !slices.IsSorted(declared) {
			t.Errorf("%s: members are not declared in byte order: %v", table.name, declared)
		}
		if want := slices.Sorted(slices.Values(table.members)); !slices.Equal(declared, want) {
			t.Errorf("%s: members = %v, want %v", table.name, declared, want)
		}
	}

	// The stored document is the view's document, and the view's timestamps
	// carry the six digits PostgreSQL stores.
	document := mustAdmitDocument(t, testDeckWith(textBlockJSON("b1", 0, "Line one \t<tag> & \"quoted\"")))
	created := time.Date(2026, 12, 15, 1, 2, 3, 4000, time.UTC)
	retired := created.Add(time.Hour)
	record := resourceRecord{
		CompositionID: uuid.New(), IncidentID: uuid.New(), Title: "Briefing <one>", DraftVersion: 9007199254740991,
		UpdatedByUserID: uuid.New(), CreatedAt: created, UpdatedAt: retired, RetiredAt: &retired, Document: document,
	}
	resource, err := newResourceView(record)
	if err != nil {
		t.Fatal(err)
	}
	if resource.CreatedAt != "2026-12-15T01:02:03.000004Z" || resource.RetiredAt == nil || *resource.RetiredAt != "2026-12-15T02:02:03.000004Z" {
		t.Fatalf("timestamps = %q, %v", resource.CreatedAt, resource.RetiredAt)
	}
	if again, err := canonicalJSONOf(resource.Document); err != nil || !bytes.Equal(again, document.canonical) {
		t.Fatalf("view document re-encodes as %s, %v; stored %s", again, err, document.canonical)
	}
	active := record
	active.RetiredAt = nil
	item := newListItemView(active)
	if item.RetiredAt != nil || item.DocumentSHA256 != document.sha256 || item.Title != record.Title {
		t.Fatalf("list item = %#v", item)
	}
	// Stored bytes that are not one JSON value have no view.
	for _, stored := range []string{``, `{"schema_id":`, `{"a":1,"a":2}`, `{"a":1} {}`} {
		unreadable := record
		unreadable.Document.canonical = []byte(stored)
		if _, err := newResourceView(unreadable); err == nil {
			t.Errorf("stored bytes %q have a view", stored)
		}
	}

	// A view written fresh and the same view decoded from its receipt and
	// written again are the same bytes.
	for _, view := range []any{resource, listView{CompositionResources: []listItemView{item}}} {
		fresh := routeEncoded(t, view)
		decoder := json.NewDecoder(bytes.NewReader(fresh))
		decoder.UseNumber()
		var receipt any
		if err := decoder.Decode(&receipt); err != nil {
			t.Fatal(err)
		}
		if replayed := routeEncoded(t, receipt); !bytes.Equal(fresh, replayed) {
			t.Errorf("%T replays differently:\n%s\n%s", view, fresh, replayed)
		}
	}
}

// routeEncoded writes value as the route encoder does.
func routeEncoded(t *testing.T, value any) []byte {
	t.Helper()
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}
