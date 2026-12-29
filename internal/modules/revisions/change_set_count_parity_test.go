package revisions

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// reversibleByRule is Core 02 REQ-02-275 as a table: whether rollback
// reverses one mutation, by the dispatch class of its target kind and by its
// operation kind, with a retained before value and without one. A kind no
// rollback provider owns is never reversed. An entry that a rollback request
// appended carries the operation rollback or row_restore; the delete and the
// restore of a record append a row mutation of operation soft_delete or
// restore. A non-row owner's own operation of either name is not theirs.
var reversibleByRule = map[rollbackcontract.DispatchClass]map[string][2]bool{
	rollbackcontract.DispatchRow: {
		"create":      {true, false},
		"patch":       {true, false},
		"delete":      {true, false},
		"resolve":     {true, false},
		"rollback":    {false, false},
		"row_restore": {false, false},
		"soft_delete": {false, false},
		"restore":     {false, false},
	},
	rollbackcontract.DispatchNonRow: {
		"create":      {true, true},
		"patch":       {true, true},
		"delete":      {true, true},
		"resolve":     {true, true},
		"rollback":    {false, false},
		"row_restore": {false, false},
		"soft_delete": {true, true},
		"restore":     {true, true},
	},
}

// TestChangeSetCountMatchesStoredReversibility_Integration proves that every
// user of the reversibility rule gives the answer of the table, for every
// registered target kind and one that is not registered, each operation kind
// of the table, and a before value that is an object, absent or JSON null:
// the ceiling's count, as the Appender and bundle preparation hand it a
// mutation; the stored form that history reads with one statement; and the
// planner's check of a rollback target. The first and the last use the rule's
// Go form and the second its SQL form.
func TestChangeSetCountMatchesStoredReversibility_Integration(t *testing.T) {
	fixture := newHistoryRepositoryFixture(t)
	ctx := t.Context()
	tx, err := fixture.database.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	catalog := validTargetSemanticsCatalog(t, validProviderContributions())
	planner := rollbackPlanner{targetSemantics: catalog}
	record := fixture.record.RecordID
	type mutation struct {
		targetKind string
		operation  string
		before     []byte
	}
	object := []byte(`{"record_id":"x"}`)
	// verdicts returns each computation's answer for one change set.
	verdicts := func(name string, mutations []mutation) map[string]bool {
		changeSetID := uuid.New()
		if _, err := tx.Exec(ctx, `INSERT INTO change_sets(change_set_id,incident_id,actor_user_id,source,created_at) VALUES($1,$2,$3,'count.parity',$4)`,
			changeSetID, fixture.record.IncidentID, fixture.actorID, fixture.now); err != nil {
			t.Fatal(err)
		}
		count := &changeSetCount{affected: make(map[uuid.UUID]struct{})}
		planned := true
		for index, m := range mutations {
			var before any
			if m.before != nil {
				before = json.RawMessage(m.before)
			}
			if _, err := tx.Exec(ctx, `INSERT INTO change_set_mutations(change_set_id,sequence_no,target_kind,target_id,operation_kind,before_value,after_value,history_record_ids,history_entry_record_ids)
VALUES($1,$2,$3,'parity',$4,$5::jsonb,'{}'::jsonb,$6::uuid[],'{}'::uuid[])`, changeSetID, index+1, m.targetKind, m.operation, before, []uuid.UUID{record}); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			var stored any
			if m.before != nil {
				stored = m.before
			}
			count.countMutation(catalog.reversesMutation(m.targetKind, m.operation, storedJSONAbsent(stored)), []uuid.UUID{record})
			decoded, err := decodeRollbackValue(m.before)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			if planner.validateRollbackTarget(rollbackMutationTarget{TargetKind: m.targetKind, OperationKind: m.operation, BeforeValue: decoded}) != nil {
				planned = false
			}
		}
		stored, err := changeSetReversibleTx(ctx, tx, catalog, changeSetID)
		if err != nil {
			t.Fatal(err)
		}
		return map[string]bool{"the count": !count.irreversible, "storage": stored, "the planner": planned}
	}
	check := func(name string, want bool, mutations []mutation) {
		got := verdicts(name, mutations)
		if got["the count"] != want || got["storage"] != want || got["the planner"] != want {
			t.Errorf("%s: reversible is %v by the count, %v by storage and %v by the planner; the rule says %v",
				name, got["the count"], got["storage"], got["the planner"], want)
		}
	}

	targetKinds := append(catalog.targetKinds(), "unregistered_target")
	if len(targetKinds) != 15 {
		t.Fatalf("target kinds = %v, want the fourteen registered kinds and one more", targetKinds)
	}
	operations := []string{"create", "patch", "delete", "resolve", "rollback", "row_restore", "soft_delete", "restore"}
	befores := []struct {
		name    string
		value   []byte
		present int
	}{{"an object", object, 0}, {"no", nil, 1}, {"a JSON null", []byte("null"), 1}}
	for _, targetKind := range targetKinds {
		dispatch, registered := catalog.reversibleTargetKind(targetKind)
		for _, operation := range operations {
			rule, listed := reversibleByRule[dispatch][operation]
			if registered && !listed {
				t.Fatalf("the rule has no row for %s %s", dispatch, operation)
			}
			for _, before := range befores {
				name := fmt.Sprintf("%s %s with %s before value", targetKind, operation, before.name)
				check(name, registered && rule[before.present], []mutation{{targetKind, operation, before.value}})
			}
		}
	}
	rowKinds, nonRowKinds := catalog.reversibleTargetKinds()
	if !slices.Contains(rowKinds, "record") || !slices.Contains(nonRowKinds, "record_tag") {
		t.Fatalf("row kinds %v and non-row kinds %v lack the kinds of the mixed cases", rowKinds, nonRowKinds)
	}
	patch, creation := mutation{"record", "patch", object}, mutation{"record", "create", nil}
	for name, mutations := range map[string][]mutation{
		"a patch, then a creation":                      {patch, creation},
		"a creation, then a patch":                      {creation, patch},
		"a patch, then the inverse a rollback wrote":    {patch, {"record_tag", "rollback", object}},
		"a patch, then the restore of the record":       {patch, {"record", "restore", object}},
		"a whole-row restore, then a patch":             {{"record", "row_restore", object}, patch},
		"the delete of the record, then a tag creation": {{"record", "soft_delete", object}, {"record_tag", "create", nil}},
	} {
		check(name, false, mutations)
	}
	check("a patch, then a tag creation and an observation restore", true,
		[]mutation{patch, {"record_tag", "create", nil}, {"indicator_observation", "restore", object}})
}
