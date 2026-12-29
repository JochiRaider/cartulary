package revisions

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// TestChangeSetTransactionEnforcesTheCeiling_Unit covers the Core 02
// REQ-02-277 safety ceiling as BeginTx's transaction counts it: the bounds are
// exclusive, only a reversible change set is bounded (REQ-02-275), the verdict
// is taken at commit whatever order the mutations came in and for every change
// set the transaction opened, and a refused commit rolls the transaction back.
// No source is exempt: the count never sees one. Which mutation rollback
// reverses is the rule's answer, which the count is handed.
func TestChangeSetTransactionEnforcesTheCeiling_Unit(t *testing.T) {
	record := uuid.New()
	nonRow := func(count *changeSetCount, records ...uuid.UUID) {
		count.countMutation(true, records)
	}
	fresh := func() *changeSetCount {
		tx := &changeSetTx{changeSets: map[uuid.UUID]*changeSetCount{}}
		id := uuid.New()
		if err := tx.openChangeSet(id); err != nil {
			t.Fatal(err)
		}
		return tx.changeSets[id]
	}

	t.Run("mutations: the ceiling is the last admitted count", func(t *testing.T) {
		count := fresh()
		for range MaxReversibleChangeSetMutations {
			nonRow(count, record)
		}
		if count.exceedsCeiling() {
			t.Fatalf("%d mutations exceed the ceiling", count.mutations)
		}
		nonRow(count, record)
		if !count.exceedsCeiling() {
			t.Fatalf("%d mutations do not exceed the ceiling", count.mutations)
		}
	})
	t.Run("affected records are distinct records named by history", func(t *testing.T) {
		count := fresh()
		for range MaxReversibleChangeSetAffectedRecords - 1 {
			recordID := uuid.New()
			nonRow(count, recordID, recordID)
		}
		nonRow(count, record)
		nonRow(count, record)
		if count.exceedsCeiling() {
			t.Fatalf("%d records exceed the ceiling", len(count.affected))
		}
		// A mutation that names no record adds none.
		nonRow(count)
		if count.exceedsCeiling() {
			t.Fatal("a mutation naming no record exceeded the ceiling")
		}
		nonRow(count, uuid.New())
		if !count.exceedsCeiling() {
			t.Fatalf("%d records do not exceed the ceiling", len(count.affected))
		}
		for range 100 {
			nonRow(count, uuid.New())
		}
		if len(count.affected) > MaxReversibleChangeSetAffectedRecords+1 {
			t.Fatalf("the record set kept growing past the ceiling: %d", len(count.affected))
		}
	})
	t.Run("one mutation that rollback does not reverse lifts the ceiling", func(t *testing.T) {
		count := fresh()
		for range MaxReversibleChangeSetMutations + 1 {
			nonRow(count, uuid.New())
		}
		if !count.exceedsCeiling() {
			t.Fatal("the reversible prefix does not exceed the ceiling")
		}
		count.countMutation(false, []uuid.UUID{record})
		if count.exceedsCeiling() {
			t.Fatal("an irreversible change set is bounded")
		}
		if count.affected != nil {
			t.Fatal("an irreversible change set still holds its record set")
		}
		nonRow(count, uuid.New())
		if !count.irreversible || count.affected != nil {
			t.Fatal("a later reversible mutation made the change set reversible again")
		}
	})
	t.Run("a stored before value is absent when it is SQL NULL or JSON null", func(t *testing.T) {
		for name, stored := range map[string]any{"nil": nil, "a nil payload": []byte(nil), "JSON null": []byte("null"), "padded JSON null": []byte(" null\n")} {
			if !storedJSONAbsent(stored) {
				t.Errorf("%s is not absent", name)
			}
		}
		if storedJSONAbsent([]byte(`{"record_id":"x"}`)) {
			t.Error("an object is absent")
		}
	})
	commitCase := func(t *testing.T, over bool) (*recordingTx, error) {
		inner := &recordingTx{}
		tx := &changeSetTx{Tx: inner, changeSets: map[uuid.UUID]*changeSetCount{}}
		for range 2 {
			id := uuid.New()
			if err := tx.openChangeSet(id); err != nil {
				t.Fatal(err)
			}
			count, err := tx.changeSet(id)
			if err != nil {
				t.Fatal(err)
			}
			mutations := MaxReversibleChangeSetMutations
			if over {
				mutations++
			}
			for range mutations {
				nonRow(count, record)
			}
		}
		return inner, tx.Commit(context.Background())
	}
	t.Run("commit refuses a change set above the ceiling and rolls back", func(t *testing.T) {
		inner, err := commitCase(t, true)
		if !errors.Is(err, ErrReversibleChangeSetLimitExceeded) || inner.committed || !inner.rolledBack {
			t.Fatalf("commit = %v, committed %v, rolled back %v", err, inner.committed, inner.rolledBack)
		}
	})
	t.Run("commit at the ceiling commits", func(t *testing.T) {
		inner, err := commitCase(t, false)
		if err != nil || !inner.committed || inner.rolledBack {
			t.Fatalf("commit = %v, committed %v, rolled back %v", err, inner.committed, inner.rolledBack)
		}
	})
	t.Run("change sets are written only in a BeginTx transaction", func(t *testing.T) {
		// recordingTx panics on any statement, so the refusal comes first.
		if _, err := (&Appender{}).AppendChangeSetTx(context.Background(), &recordingTx{}, AppendChangeSetParams{}); !errors.Is(err, errNotChangeSetTransaction) {
			t.Fatalf("open in a raw transaction = %v", err)
		}
		if err := (&Appender{}).appendMutationRowsTx(context.Background(), &recordingTx{}, nil); !errors.Is(err, errNotChangeSetTransaction) {
			t.Fatalf("append in a raw transaction = %v", err)
		}
		tx := &changeSetTx{Tx: &recordingTx{}, changeSets: map[uuid.UUID]*changeSetCount{}}
		if _, err := tx.changeSet(uuid.New()); err == nil {
			t.Fatal("a change set not opened in the transaction was accepted")
		}
		id := uuid.New()
		if err := tx.openChangeSet(id); err != nil {
			t.Fatal(err)
		}
		if err := tx.openChangeSet(id); err == nil {
			t.Fatal("a change set was opened twice")
		}
		if _, err := tx.Begin(context.Background()); err == nil {
			t.Fatal("a change-set transaction took a savepoint")
		}
	})
}

// recordingTx records Commit and Rollback. Any other call reaches the nil
// embedded transaction and panics.
type recordingTx struct {
	pgx.Tx
	committed, rolledBack bool
}

func (tx *recordingTx) Commit(context.Context) error {
	tx.committed = true
	return nil
}

func (tx *recordingTx) Rollback(context.Context) error {
	tx.rolledBack = true
	return nil
}
