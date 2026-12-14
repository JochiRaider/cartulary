package revisions

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// TestChangeSetCountMatchesStoredReversibility_Integration proves the ceiling's
// count and changeSetReversibleByKindTx agree on which change sets are
// reversible, for the same stored rows and the same kind lists. The count sees
// a mutation as the Appender and bundle preparation hand it over: the stored
// before value and the described history record set.
func TestChangeSetCountMatchesStoredReversibility_Integration(t *testing.T) {
	fixture := newHistoryRepositoryFixture(t)
	ctx := t.Context()
	tx, err := fixture.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	rowKinds, nonRowKinds := []string{"record"}, []string{"record_tag"}
	kind := func(targetKind string) (rollbackcontract.DispatchClass, bool) {
		switch {
		case slices.Contains(rowKinds, targetKind):
			return rollbackcontract.DispatchRow, true
		case slices.Contains(nonRowKinds, targetKind):
			return rollbackcontract.DispatchNonRow, true
		default:
			return rollbackcontract.DispatchNonRow, false
		}
	}
	record := fixture.record.RecordID
	type mutation struct {
		targetKind string
		before     []byte
		history    []uuid.UUID
	}
	object := []byte(`{"record_id":"x"}`)
	reversibleRow := mutation{"record", object, []uuid.UUID{record}}
	for name, mutations := range map[string][]mutation{
		"a row mutation with a before value and a history record": {reversibleRow},
		"a row mutation without a before value":                   {{"record", nil, []uuid.UUID{record}}},
		"a row mutation whose before value is JSON null":          {{"record", []byte("null"), []uuid.UUID{record}}},
		"a row mutation with an empty history record set":         {{"record", object, []uuid.UUID{}}},
		"a non-row mutation without a before value or record":     {{"record_tag", nil, []uuid.UUID{}}},
		"a target kind rollback cannot dispatch":                  {{"unregistered_target", object, []uuid.UUID{record}}},
		"a reversible row mutation, then a creation":              {reversibleRow, {"record", nil, []uuid.UUID{record}}},
		"a creation, then a reversible row mutation":              {{"record", nil, []uuid.UUID{record}}, reversibleRow},
	} {
		changeSetID := uuid.New()
		if _, err := tx.Exec(ctx, `INSERT INTO change_sets(change_set_id,incident_id,actor_user_id,source,created_at) VALUES($1,$2,$3,'count.parity',$4)`,
			changeSetID, fixture.record.IncidentID, fixture.actorID, fixture.now); err != nil {
			t.Fatal(err)
		}
		count := &changeSetCount{affected: make(map[uuid.UUID]struct{})}
		for index, m := range mutations {
			var before any
			if m.before != nil {
				before = json.RawMessage(m.before)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO change_set_mutations(change_set_id,sequence_no,target_kind,target_id,operation_kind,before_value,after_value,history_record_ids,history_entry_record_ids)
VALUES($1,$2,$3,'parity','update',$4::jsonb,'{}'::jsonb,$5::uuid[],'{}'::uuid[])`, changeSetID, index+1, m.targetKind, before, m.history); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			dispatch, reversible := kind(m.targetKind)
			var stored any
			if m.before != nil {
				stored = m.before
			}
			count.countMutation(reversible, dispatch, stored, m.history)
		}
		stored, err := changeSetReversibleByKindTx(ctx, tx, changeSetID, rowKinds, nonRowKinds)
		if err != nil {
			t.Fatal(err)
		}
		if counted := !count.irreversible; counted != stored {
			t.Errorf("%s: the count says reversible=%v, storage says %v", name, counted, stored)
		}
	}
}
