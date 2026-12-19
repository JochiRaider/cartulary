package viewschema

import (
	"slices"
	"testing"
)

// TestFullTextPredicateSources holds the source table of the Core 01
// REQ-01-719 text predicates against the registry: every declared text
// predicate has sources, every source is a field of its own schema, and no
// key that no schema declares has sources.
func TestFullTextPredicateSources(t *testing.T) {
	declared := map[string]struct{}{}
	for _, resource := range ListPublicResources() {
		schema, ok := Lookup(resource.ViewSchemaID)
		if !ok {
			t.Fatalf("%s is listed but not registered", resource.ViewSchemaID)
		}
		for _, predicate := range resource.SyntheticFilterPredicates {
			if !IsFullTextPredicate(predicate.FieldKey) {
				continue
			}
			declared[predicate.FieldKey] = struct{}{}
			sources, ok := FullTextSources(predicate.FieldKey)
			if !ok || len(sources) == 0 {
				t.Fatalf("%s declares %s without source fields", resource.ViewSchemaID, predicate.FieldKey)
			}
			for index, source := range sources {
				if _, ok := schema.fields[source]; !ok {
					t.Fatalf("%s source %s is not a field of %s", predicate.FieldKey, source, resource.ViewSchemaID)
				}
				if slices.Contains(sources[:index], source) {
					t.Fatalf("%s names source %s twice", predicate.FieldKey, source)
				}
			}
		}
	}
	if len(declared) == 0 {
		t.Fatal("no view schema declares a text predicate")
	}
	for fieldKey := range fullTextSources {
		if _, ok := declared[fieldKey]; !ok {
			t.Fatalf("%s has source fields, but no view schema declares it", fieldKey)
		}
	}
	if _, ok := FullTextSources("task.full_text"); ok {
		t.Fatal("an undeclared text predicate must have no sources")
	}
}
