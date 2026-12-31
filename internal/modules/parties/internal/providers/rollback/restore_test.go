package rollback

import (
	"context"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// restoreTx answers the restore statement with a fixed command tag and keeps
// its parameters. Every other pgx.Tx method is left nil, so a restore that
// issues anything else panics.
type restoreTx struct {
	pgx.Tx
	tag    string
	writes [][]any
}

func (tx *restoreTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	tx.writes = append(tx.writes, args)
	return pgconn.NewCommandTag(tx.tag), nil
}

// TestPartyRestoreRequiresTheSourceRow holds that a rollback restore either
// rewrites exactly the requested Party source rows, every field of each, or
// fails; a missing row is never a silent success, and one refused value
// refuses the call before anything is written.
func TestPartyRestoreRequiresTheSourceRow(t *testing.T) {
	t.Parallel()
	first, second := uuid.New(), uuid.New()
	restore := func(tag string, requests ...rollbackcontract.RestoreRequest) (*restoreTx, error) {
		tx := &restoreTx{tag: tag}
		return tx, NewProvider(admitPartySource).RestoreRowsTx(context.Background(), tx, requests)
	}
	one := rollbackcontract.RestoreRequest{RecordID: first, RetainedValue: retainedParty(first, nil)}
	cleared := rollbackcontract.RestoreRequest{RecordID: second, RetainedValue: retainedParty(second, func(source map[string]any) { source["notes"], source["primary_email"] = nil, nil })}
	if _, err := restore("UPDATE 1", one); err != nil {
		t.Fatalf("restore of one source row: %v", err)
	}
	if _, err := restore("UPDATE 0", one); err == nil {
		t.Fatal("restore with no source row succeeded")
	}
	if _, err := restore("UPDATE 1", one, cleared); err == nil {
		t.Fatal("restore of two records that rewrote one source row succeeded")
	}
	tx, err := restore("UPDATE 2", one, cleared)
	if err != nil {
		t.Fatalf("restore of two source rows: %v", err)
	}
	// One parameter per column: the record, then each field in registry
	// order. Nothing says which fields to keep, because none is kept.
	want := []any{[]any{first, second}}
	for _, column := range policy.SourceColumns() {
		want = append(want, []any{one.RetainedValue["source"].(map[string]any)[column], cleared.RetainedValue["source"].(map[string]any)[column]})
	}
	if len(tx.writes) != 1 || !reflect.DeepEqual(tx.writes[0], want) {
		t.Fatalf("restore bound %#v, want one write of %#v", tx.writes, want)
	}
	for what, refused := range map[string]rollbackcontract.RestoreRequest{
		"a source without a field":     {RecordID: second, RetainedValue: retainedParty(second, func(source map[string]any) { delete(source, "notes") })},
		"the source of another record": {RecordID: second, RetainedValue: retainedParty(first, nil)},
	} {
		tx, err := restore("UPDATE 2", one, refused)
		requireNotReversible(t, what, err)
		if len(tx.writes) != 0 {
			t.Fatalf("%s: the call wrote %d times", what, len(tx.writes))
		}
	}
}
