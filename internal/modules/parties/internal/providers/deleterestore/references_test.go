package deleterestore

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	contractviewreferences "github.com/JochiRaider/cartulary/internal/gen/contractviewreferences"
)

// directPartyReference ties a direct field to the column predicate that
// activeIncomingPartyReferenceSQL evaluates for it.
type directPartyReference struct {
	fieldKey string
	column   string
}

// directPartyReferences are the delete guard's direct references, each a
// column on the referencing source row.
var directPartyReferences = []directPartyReference{
	{fieldKey: "evidence.collector_party_id", column: "e.collector_party_id"},
	{fieldKey: "evidence.source_party_id", column: "e.source_party_id"},
	{fieldKey: "task.requester_party_id", column: "t.requester_party_id"},
}

// TestDeleteGuardMembershipFollowsViewReferenceRegistry holds REQ-02-231
// against registry drift: the guard must check every field the view-references
// registry declares with target_domain party, with the same kind, and nothing
// else. Each direct field must also be evaluated by the guard statement.
func TestDeleteGuardMembershipFollowsViewReferenceRegistry(t *testing.T) {
	artifact, ok := contractviewreferences.Index["contracts/view-references/index.json"]
	if !ok {
		t.Fatal("view-references registry artifact is missing")
	}
	var registry struct {
		Fields []struct {
			FieldKey     string `json:"field_key"`
			Kind         string `json:"kind"`
			TargetDomain string `json:"target_domain"`
		} `json:"fields"`
	}
	if err := json.Unmarshal([]byte(artifact.JSON), &registry); err != nil {
		t.Fatalf("decode view-references registry: %v", err)
	}
	want := map[string]string{}
	for _, field := range registry.Fields {
		if field.TargetDomain == "party" {
			want[field.FieldKey] = field.Kind
		}
	}
	if len(want) == 0 {
		t.Fatal("view-references registry declares no Party-domain fields")
	}

	got := map[string]string{}
	for _, reference := range directPartyReferences {
		if _, duplicate := got[reference.fieldKey]; duplicate {
			t.Fatalf("delete guard declares %s twice", reference.fieldKey)
		}
		got[reference.fieldKey] = "direct"
	}
	for _, fieldKey := range collectionPartyReferences {
		if _, duplicate := got[fieldKey]; duplicate {
			t.Fatalf("delete guard declares %s twice", fieldKey)
		}
		got[fieldKey] = "collection"
	}
	if !maps.Equal(got, want) {
		t.Fatalf("delete guard membership differs from the registry:\n got %v\nwant %v", sortedMembership(got), sortedMembership(want))
	}

	for _, reference := range directPartyReferences {
		if !strings.Contains(activeIncomingPartyReferenceSQL, reference.column+" = $2") {
			t.Fatalf("delete guard statement does not evaluate %s through %s", reference.fieldKey, reference.column)
		}
	}
	if !slices.Equal(collectionPartyReferenceFieldKeys(), collectionPartyReferences) {
		t.Fatalf("bound collection keys %v differ from membership %v", collectionPartyReferenceFieldKeys(), collectionPartyReferences)
	}
}

func sortedMembership(membership map[string]string) []string {
	entries := make([]string, 0, len(membership))
	for fieldKey, kind := range membership {
		entries = append(entries, fieldKey+"="+kind)
	}
	slices.Sort(entries)
	return entries
}
