package revisions

import (
	"reflect"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

func TestPublicCellDeltaKeysNameEveryServedCellChange(t *testing.T) {
	t.Run("every changed and added cell", func(t *testing.T) {
		before := map[string]any{
			"cells": map[string]any{
				"timeline.activity_synopsis_text": map[string]any{"value": "same"},
				"timeline.raw_activity_text":      map[string]any{"value": "before"},
				"timeline.capture_state":          map[string]any{"value": "rough"},
			},
		}
		after := map[string]any{
			"cells": map[string]any{
				"timeline.activity_synopsis_text":   map[string]any{"value": "same"},
				"timeline.raw_activity_text":        map[string]any{"value": "after"},
				"timeline.capture_state":            map[string]any{"value": "reviewed"},
				"timeline.has_unresolved_mentions":  map[string]any{"value": true},
				"timeline.activity_time_pair_state": map[string]any{"value": "paired_user_preserved"},
				"timeline.date_entered_sort_day":    map[string]any{"value": "2026-01-02"},
				"timeline.attached_evidence_ids":    map[string]any{"value": map[string]any{"items": []any{"evidence-1"}}},
			},
		}
		want := []string{
			"timeline.activity_time_pair_state",
			"timeline.attached_evidence_ids",
			"timeline.capture_state",
			"timeline.date_entered_sort_day",
			"timeline.has_unresolved_mentions",
			"timeline.raw_activity_text",
		}
		if got := publicCellDeltaKeys(before, after); !slices.Equal(got, want) {
			t.Fatalf("served cell delta = %v, want %v", got, want)
		}
	})
	t.Run("a label change is a served cell change", func(t *testing.T) {
		before := map[string]any{"cells": map[string]any{"note.owner": map[string]any{"value": "u1", "display_text": "Old"}}}
		after := map[string]any{"cells": map[string]any{"note.owner": map[string]any{"value": "u1", "display_text": "New"}}}
		if got := publicCellDeltaKeys(before, after); !slices.Equal(got, []string{"note.owner"}) {
			t.Fatalf("label-only delta = %v", got)
		}
	})
	t.Run("an absent cell differs from a null cell", func(t *testing.T) {
		before := map[string]any{"cells": map[string]any{"note.summary": nil}}
		after := map[string]any{"cells": map[string]any{}}
		if got := publicCellDeltaKeys(before, after); !slices.Equal(got, []string{"note.summary"}) {
			t.Fatalf("presence delta = %v", got)
		}
	})
	t.Run("a record its view does not serve has no cells", func(t *testing.T) {
		served := map[string]any{"cells": map[string]any{"host.display_name": map[string]any{"value": "Host"}, "host.edited_at": map[string]any{"value": "t"}}}
		want := []string{"host.display_name", "host.edited_at"}
		if got := publicCellDeltaKeys(nil, served); !slices.Equal(got, want) {
			t.Fatalf("delta into the view = %v, want %v", got, want)
		}
		if got := publicCellDeltaKeys(served, nil); !slices.Equal(got, want) {
			t.Fatalf("delta out of the view = %v, want %v", got, want)
		}
		if got := publicCellDeltaKeys(nil, nil); got == nil || len(got) != 0 {
			t.Fatalf("no served rows = %#v, want an empty list", got)
		}
	})
}

func TestWritableValueFactsKeepOnlyWritableValueChanges(t *testing.T) {
	const view = "cartulary.view.notes.v1"
	catalog, err := conflicts.NewFieldResolverCatalog([]string{view}, conflicts.FieldResolverContribution{
		ProviderID: "notes", SourceOwnerID: "artifacts", ViewSchemaID: view,
		Fields: []conflicts.FieldDescriptor{
			{FieldKey: "note.title", ValueKind: "text", Writable: true, ConflictResolutionClass: "scalar"},
			{FieldKey: "note.body", ValueKind: "text", Writable: true, ConflictResolutionClass: "text"},
			{FieldKey: "note.owner", ValueKind: "user", Writable: true, ConflictResolutionClass: "scalar"},
			{FieldKey: "note.summary", ValueKind: "text", Writable: true, ConflictResolutionClass: "scalar"},
			{FieldKey: "note.tags", ValueKind: "text", Writable: true, ConflictResolutionClass: "scalar"},
			{FieldKey: "note.edited_at", ValueKind: "timestamp"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	fields, err := catalog.ResolveViewSchema(view)
	if err != nil {
		t.Fatal(err)
	}
	before := map[string]any{"cells": map[string]any{
		"note.title":     map[string]any{"value": "before"},
		"note.body":      map[string]any{"value": "same"},
		"note.owner":     map[string]any{"value": "u1", "display_text": "Old label", "view_schema_id": "cartulary.view.parties.v1"},
		"note.summary":   map[string]any{"value": nil},
		"note.edited_at": map[string]any{"value": "2026-01-01T00:00:00Z"},
	}}
	after := map[string]any{"cells": map[string]any{
		"note.title":     map[string]any{"value": "after"},
		"note.body":      map[string]any{"value": "same"},
		"note.owner":     map[string]any{"value": "u1", "display_text": "New label"},
		"note.tags":      map[string]any{"value": nil},
		"note.edited_at": map[string]any{"value": "2026-01-02T00:00:00Z"},
	}}
	want := []RevisionConflictFact{
		{FieldKey: "note.summary", BeforePresent: true, BeforeValue: map[string]any{"value": nil}},
		{FieldKey: "note.tags", AfterPresent: true, AfterValue: map[string]any{"value": nil}},
		{FieldKey: "note.title", BeforePresent: true, BeforeValue: map[string]any{"value": "before"}, AfterPresent: true, AfterValue: map[string]any{"value": "after"}},
	}
	if got := WritableValueFacts(fields, before, after); !reflect.DeepEqual(got, want) {
		t.Fatalf("conflict facts = %#v, want %#v", got, want)
	}
	stored := map[string]any{"value": "u2"}
	served := map[string]any{"cells": map[string]any{"note.owner": map[string]any{"value": "u2", "display_text": "Label"}, "note.edited_at": map[string]any{"value": "t"}}}
	if got := WritableValueFacts(fields, nil, served); !reflect.DeepEqual(got, []RevisionConflictFact{{FieldKey: "note.owner", AfterPresent: true, AfterValue: stored}}) {
		t.Fatalf("facts into the view = %#v, want only the stored writable value", got)
	}
	if got := WritableValueFacts(fields, served, served); got == nil || len(got) != 0 {
		t.Fatalf("unchanged row facts = %#v, want an empty list", got)
	}
}
