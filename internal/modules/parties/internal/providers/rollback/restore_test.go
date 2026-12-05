package rollback

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// restoreTx answers the restore statement with a fixed command tag. Every
// other pgx.Tx method is left nil, so a restore that issues anything else
// panics.
type restoreTx struct {
	pgx.Tx
	tag pgconn.CommandTag
}

func (tx restoreTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return tx.tag, nil
}

// TestPartyRestoreRequiresTheSourceRow holds that a rollback restore either
// rewrites exactly one Party source row or fails; a missing row is never a
// silent success.
func TestPartyRestoreRequiresTheSourceRow(t *testing.T) {
	t.Parallel()
	request := rollbackcontract.RestoreRequest{
		RecordID:      uuid.MustParse("55555555-5555-4555-8555-555555555555"),
		RetainedValue: map[string]any{"source": map[string]any{"display_name": "Incident Lead"}},
	}
	if err := NewProvider().RestoreTx(context.Background(), restoreTx{tag: pgconn.NewCommandTag("UPDATE 1")}, request); err != nil {
		t.Fatalf("restore of one source row: %v", err)
	}
	if err := NewProvider().RestoreTx(context.Background(), restoreTx{tag: pgconn.NewCommandTag("UPDATE 0")}, request); err == nil {
		t.Fatal("restore with no source row succeeded")
	}
}
