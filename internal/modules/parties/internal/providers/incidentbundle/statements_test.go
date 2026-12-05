package incidentbundle

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// TestPartyPortableStatementsFollowRegistry pins each bundle statement's Party
// column list to the registry, in registry order wherever the statement binds
// or emits by position.
func TestPartyPortableStatementsFollowRegistry(t *testing.T) {
	t.Parallel()
	members := append([]string{"record_id", "incident_id"}, policy.SourceColumns()...)
	if !slices.Equal(partyIncidentBundleMembers, members) {
		t.Fatalf("bundle members %v, want %v", partyIncidentBundleMembers, members)
	}
	exported := make([]string, 0, len(members))
	placeholders := make([]string, 0, len(members))
	validated := make([]string, 0, len(members))
	for index, member := range members {
		exported = append(exported, fmt.Sprintf("'%s', %s", member, member))
		placeholders = append(placeholders, fmt.Sprintf("$%d", index+1))
		validated = append(validated, "party."+member)
	}
	lifecycle := []string{}
	enumArgument := 2
	for _, field := range policy.Fields() {
		column := field.SourceColumn
		if field.Required {
			lifecycle = append(lifecycle, fmt.Sprintf("%s IS NULL OR %s = ''", column, column))
		}
		if len(field.EnumValues) > 0 {
			lifecycle = append(lifecycle, fmt.Sprintf("NOT (%s = ANY ($%d::text[]))", column, enumArgument))
			enumArgument++
		}
	}

	statements := []struct {
		name, sql string
		want      []string
	}{
		{"export", partyPortableExportSQL, []string{"SELECT jsonb_build_object( " + strings.Join(exported, ", ") + " ) FROM parties"}},
		{"insert", partyPortableInsertSQL, []string{"INSERT INTO parties ( " + strings.Join(members, ", ") + " ) VALUES (" + strings.Join(placeholders, ", ") + ")"}},
		{"validation", partyPortableValidationSQL, []string{"SELECT " + strings.Join(validated, ", ") + ", record.deleted_at IS NULL FROM parties party"}},
		{"lifecycle", partyPortableLifecycleSQL, lifecycle},
	}
	for _, statement := range statements {
		got := strings.Join(strings.Fields(statement.sql), " ")
		for _, want := range statement.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s statement does not follow the registry:\n got %s\nwant %s", statement.name, got, want)
			}
		}
	}
	if got, want := strings.Count(partyPortableLifecycleSQL, "::text[]"), enumArgument-2; got != want {
		t.Errorf("lifecycle statement binds %d enum arrays for %d registry enum fields", got, want)
	}
}

// TestPartyPortableMembersFollowContract holds the registry-derived bundle
// members to the published row contract: the same members in the same order,
// null admitted exactly for optional fields, and each enum field's values.
func TestPartyPortableMembersFollowContract(t *testing.T) {
	t.Parallel()
	//cartulary:reads contracts/incident-bundles/parties.row.v1.schema.json
	path := checkout.Path(t, "contracts", "incident-bundles", "parties.row.v1.schema.json")
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var contract struct {
		Required   []string                   `json:"required"`
		Properties map[string]json.RawMessage `json:"properties"`
		Defs       map[string]json.RawMessage `json:"$defs"`
	}
	if err := json.Unmarshal(payload, &contract); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	if !slices.Equal(contract.Required, partyIncidentBundleMembers) {
		t.Fatalf("contract requires %v, bundle members are %v", contract.Required, partyIncidentBundleMembers)
	}
	if len(contract.Properties) != len(partyIncidentBundleMembers) {
		t.Fatalf("contract declares %d properties for %d bundle members", len(contract.Properties), len(partyIncidentBundleMembers))
	}
	for _, field := range policy.Fields() {
		property, ok := contract.Properties[field.SourceColumn]
		if !ok {
			t.Fatalf("contract omits member %s", field.SourceColumn)
		}
		if nullable := contractAdmitsNull(t, property, contract.Defs); nullable == field.Required {
			t.Errorf("contract member %s admits null = %t, registry requires it = %t", field.SourceColumn, nullable, field.Required)
		}
		if len(field.EnumValues) > 0 {
			var enum struct {
				Values []string `json:"enum"`
			}
			if err := json.Unmarshal(property, &enum); err != nil || !slices.Equal(enum.Values, field.EnumValues) {
				t.Errorf("contract member %s enum %v, registry %v", field.SourceColumn, enum.Values, field.EnumValues)
			}
		}
	}
}

func contractAdmitsNull(t *testing.T, schema json.RawMessage, defs map[string]json.RawMessage) bool {
	t.Helper()
	var node struct {
		Ref   string            `json:"$ref"`
		Type  string            `json:"type"`
		Enum  []any             `json:"enum"`
		OneOf []json.RawMessage `json:"oneOf"`
	}
	if err := json.Unmarshal(schema, &node); err != nil {
		t.Fatalf("decode contract schema node %s: %v", schema, err)
	}
	if node.Ref != "" {
		name, ok := strings.CutPrefix(node.Ref, "#/$defs/")
		if !ok || defs[name] == nil {
			t.Fatalf("contract reference %s is not a local definition", node.Ref)
		}
		return contractAdmitsNull(t, defs[name], defs)
	}
	if node.Type == "null" || slices.Contains(node.Enum, nil) {
		return true
	}
	for _, branch := range node.OneOf {
		if contractAdmitsNull(t, branch, defs) {
			return true
		}
	}
	return false
}
