package rollbackprovider

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// An identifier that the retained source holds as null is restored as null:
// the restore writes the member, and does not keep the stored identifier.
func TestIdentitySourceForRollbackValuePreservesNullableIdentifiers(t *testing.T) {
	t.Parallel()
	c := identityRowCase()
	recordID := uuid.New()
	value := c.retained(recordID, func(source map[string]any) { source["aad_object_id"], source["privilege_level"] = nil, "admin" })
	source, err := c.admit.RetainedSource(value)
	if err != nil {
		t.Fatalf("retained source: %v", err)
	}
	if raw, present := source["aad_object_id"]; !present || raw != nil || source["privilege_level"] != "admin" {
		t.Fatalf("identity source = %#v, want a null aad_object_id and the retained privilege level", source)
	}
	tx := &entityRowTx{}
	if err := NewIdentityProvider(c.admit).RestoreRowsTx(context.Background(), tx, []rollbackcontract.RestoreRequest{{RecordID: recordID, RetainedValue: value}}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	// Parameter 1 is the record; the text members follow in statement order.
	for index, member := range c.textMembers {
		want := any("retained " + member)
		switch member {
		case "aad_object_id":
			want = nil
		case "privilege_level":
			want = "admin"
		case "identity_state":
			want = "canonical"
		}
		if got := tx.writes[0][index+1].([]any)[0]; got != want {
			t.Errorf("restored %s = %#v, want %#v", member, got, want)
		}
	}
}

func TestIdentityProviderRejectsMalformedStateAndMergeID(t *testing.T) {
	t.Parallel()
	assertEntityRowProvider(t, identityRowCase())
}
