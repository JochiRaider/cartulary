package revisions

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

func TestRollbackPlannerBuildsExplicitDeterministicPlan_Unit(t *testing.T) {
	left := uuid.MustParse("00000000-0000-4000-8000-000000000010")
	right := uuid.MustParse("00000000-0000-4000-8000-000000000002")
	changeSetID := uuid.MustParse("10000000-0000-4000-8000-000000000001")
	plan := rollbackPlan{
		Target:         rollbackMutationTarget{ChangeSetID: changeSetID, SequenceNo: 1, TargetKind: "host", TargetID: left.String(), BeforeValue: map[string]any{"cells": map[string]any{"host.name": "left-before"}}, AfterValue: map[string]any{"cells": map[string]any{"host.name": "left-after"}}},
		Targets:        []rollbackMutationTarget{{ChangeSetID: changeSetID, SequenceNo: 1, TargetKind: "host", TargetID: left.String(), BeforeValue: map[string]any{"cells": map[string]any{"host.name": "left-before"}}, AfterValue: map[string]any{"cells": map[string]any{"host.name": "left-after"}}}, {ChangeSetID: changeSetID, SequenceNo: 2, TargetKind: "host", TargetID: right.String(), BeforeValue: map[string]any{"cells": map[string]any{"host.name": "right-before"}}, AfterValue: map[string]any{"cells": map[string]any{"host.name": "right-after"}}}},
		TargetAffected: [][]uuid.UUID{{left}, {right}},
		Affected:       []uuid.UUID{left, right, left},
		Addressed:      left,
		RecordType:     "host",
		WholeSet:       true,
	}
	targetSemantics := validTargetSemanticsCatalog(t, validProviderContributions())
	finalized, err := (rollbackPlanner{targetSemantics: targetSemantics}).finalize(plan, map[uuid.UUID]rollbackRecordEnvelope{
		left:  {RecordID: left, RecordType: "host", RowVersion: 7},
		right: {RecordID: right, RecordType: "host", RowVersion: 11},
	})
	if err != nil {
		t.Fatalf("finalize rollback plan: %v", err)
	}
	if !reflect.DeepEqual(finalized.Affected, []uuid.UUID{right, left}) {
		t.Fatalf("canonical affected records = %v", finalized.Affected)
	}
	if finalized.ExpectedVersions[left] != 7 || finalized.ExpectedVersions[right] != 11 {
		t.Fatalf("expected versions = %#v", finalized.ExpectedVersions)
	}
	if len(finalized.ApplyOrder) != 2 || finalized.ApplyOrder[0].Target.TargetID != right.String() || finalized.ApplyOrder[1].Target.TargetID != left.String() {
		t.Fatalf("reverse mutation apply order = %#v", finalized.ApplyOrder)
	}
	for index, step := range finalized.ApplyOrder {
		if step.Order != index+1 || step.ProviderID != "row/host" || step.TargetIdentity == "" {
			t.Fatalf("explicit plan step %d = %#v", index, step)
		}
	}
	if got := describeRollbackRounds(finalized.ApplyRounds); !reflect.DeepEqual(got, []string{"row:0,1"}) {
		t.Fatalf("rounds of two row steps on distinct records = %v", got)
	}

	planner := rollbackPlanner{targetSemantics: targetSemantics}
	schedule := func(t *testing.T, steps []rollbackPlanStep) []string {
		t.Helper()
		rounds, err := planner.scheduleRollbackRounds(steps)
		if err != nil {
			t.Fatalf("schedule rollback rounds: %v", err)
		}
		return describeRollbackRounds(rounds)
	}
	step := func(kind string, targetID string, affected ...uuid.UUID) rollbackPlanStep {
		return rollbackPlanStep{Target: rollbackMutationTarget{TargetKind: kind, TargetID: targetID}, Affected: affected}
	}
	record := func(n int) uuid.UUID {
		return uuid.MustParse(fmt.Sprintf("00000000-0000-4000-8000-%012d", 100+n))
	}

	t.Run("the first mutation of a target decides its live references", func(t *testing.T) {
		// A whole change set reverses its latest mutation first, so the
		// inverse of a target's first mutation is the last one applied to it.
		// Here a link is created and then deleted, a mention is un-resolved
		// and then resolved elsewhere, and a second link is deleted once.
		host, other, event := record(1), record(2), record(3)
		mutation := func(sequence int, kind, id string) rollbackMutationTarget {
			return rollbackMutationTarget{SequenceNo: sequence, TargetKind: kind, TargetID: id}
		}
		leaves := func(records ...uuid.UUID) rollbackDescription {
			return rollbackDescription{descriptor: rollbackcontract.TargetDescriptor{LiveReferenceRecordIDs: records}}
		}
		mutations := []rollbackMutationTarget{
			mutation(1, "record_link", "created-then-deleted"), mutation(2, "entity_mention", "mention"),
			mutation(3, "record_link", "created-then-deleted"), mutation(4, "entity_mention", "mention"),
			mutation(5, "record_link", "deleted"), mutation(6, "host", host.String()),
		}
		descriptions := []rollbackDescription{
			leaves(), leaves(host),
			leaves(event, other), leaves(other),
			leaves(event, host), {},
		}
		if got := finalLiveReferences(mutations, descriptions); !reflect.DeepEqual(got, []uuid.UUID{host, event}) {
			t.Fatalf("live references of the whole rollback = %v, want %v", got, []uuid.UUID{host, event})
		}
		if got := finalLiveReferences(mutations[:1], descriptions[:1]); len(got) != 0 {
			t.Fatalf("live references of an inverse that leaves none = %v", got)
		}
		// A single entry is reversed with the companions its owner names.
		// Each companion's description is found by its place in the change
		// set, and a mutation that no owner described leaves nothing.
		companions := []rollbackMutationTarget{mutations[4], mutation(9, "host", other.String()), mutations[1]}
		described := descriptionsOf(companions, mutations, descriptions)
		if got := finalLiveReferences(append([]rollbackMutationTarget{mutations[2]}, companions...), append([]rollbackDescription{descriptions[2]}, described...)); !reflect.DeepEqual(got, []uuid.UUID{host, other, event}) {
			t.Fatalf("live references of an entry and its companions = %v, want %v", got, []uuid.UUID{host, other, event})
		}
	})

	t.Run("interleaved rows and collection steps share rounds", func(t *testing.T) {
		// A paste appends each row's mutation and then its collection
		// mutations; rollback reverses that interleaved order.
		host := record(0)
		var steps []rollbackPlanStep
		for n := 3; n >= 1; n-- {
			row := record(n)
			steps = append(steps,
				step("record_link", fmt.Sprintf("link-%d", n), row, host),
				step("entity_mention", fmt.Sprintf("mention-%d", n), row),
				step("record_tag", fmt.Sprintf("tag-%d", n), row),
				step("timeline_record", row.String(), row),
			)
		}
		want := []string{"nonrow/record_link:0,4,8 nonrow/entity_mention:1,5,9", "nonrow/record_tag:2,6,10", "row:3,7,11"}
		if got := schedule(t, steps); !reflect.DeepEqual(got, want) {
			t.Fatalf("rounds = %v, want %v", got, want)
		}
	})

	t.Run("conflicting steps keep their apply order", func(t *testing.T) {
		row, host, other, tagged := record(1), record(2), record(3), record(4)
		steps := []rollbackPlanStep{
			step("record_link", "link-a", row, host),
			step("timeline_record", row.String(), row),
			step("record_link", "link-b", row, other),
			step("record_tag", "tag-a", tagged),
			step("record_tag", "tag-a", tagged),
			step("record", row.String(), row),
		}
		want := []string{"nonrow/record_link:0 nonrow/record_tag:3", "row:1 nonrow/record_tag:4", "nonrow/record_link:2", "row:5"}
		if got := schedule(t, steps); !reflect.DeepEqual(got, want) {
			t.Fatalf("rounds = %v, want %v", got, want)
		}
	})

	t.Run("one kind's steps on a common record never move ahead", func(t *testing.T) {
		// Reversing a replaced supersedes link: the tombstone waits for its
		// source's row, and the restore of the link it replaced, which names
		// the same destination, must not run before it.
		source, replaced, destination := record(1), record(2), record(3)
		steps := []rollbackPlanStep{
			step("timeline_record", source.String(), source),
			step("record_link", "link-new", source, destination),
			step("record_link", "link-old", replaced, destination),
		}
		want := []string{"row:0", "nonrow/record_link:1,2"}
		if got := schedule(t, steps); !reflect.DeepEqual(got, want) {
			t.Fatalf("rounds = %v, want %v", got, want)
		}
	})

	t.Run("only one owner's kinds on a common record are ordered", func(t *testing.T) {
		host, second, row := record(1), record(2), record(3)
		steps := []rollbackPlanStep{
			step("entity_alias", "alias-a", host),
			step("entity_preserved_identifier", "identifier-a", host),
			step("entity_alias", "alias-b", second),
			step("record_link", "link-a", row, host),
			step("entity_mention", "mention-a", row),
		}
		want := []string{"nonrow/entity_alias:0,2 nonrow/record_link:3 nonrow/entity_mention:4", "nonrow/entity_preserved_identifier:1"}
		if got := schedule(t, steps); !reflect.DeepEqual(got, want) {
			t.Fatalf("rounds = %v, want %v", got, want)
		}
	})
}

// describeRollbackRounds renders rounds as one string each: the round's
// batches, each its dispatch, kind and step indexes.
func describeRollbackRounds(rounds []rollbackApplyRound) []string {
	described := make([]string, len(rounds))
	for index, round := range rounds {
		batches := make([]string, len(round))
		for position, batch := range round {
			steps := make([]string, len(batch.steps))
			for n, step := range batch.steps {
				steps[n] = strconv.Itoa(step)
			}
			name := string(batch.dispatch)
			if batch.dispatch == rollbackcontract.DispatchNonRow {
				name = "nonrow/" + batch.targetKind
			}
			batches[position] = name + ":" + strings.Join(steps, ",")
		}
		described[index] = strings.Join(batches, " ")
	}
	return described
}

func TestRollbackRecordLockerCanonicalizesOrder_Unit(t *testing.T) {
	first := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	second := uuid.MustParse("00000000-0000-4000-8000-000000000002")
	got := (rollbackRecordLocker{}).orderedRecordIDs([]uuid.UUID{second, uuid.Nil, first, second})
	if !reflect.DeepEqual(got, []uuid.UUID{first, second}) {
		t.Fatalf("ordered rollback locks = %v", got)
	}
}
