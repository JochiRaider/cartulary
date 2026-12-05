package parties

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

// TestWorkbookMutationsSettleRacesAndDeadlocks_Unit holds how a Workbook
// mutation settles a failed attempt: a deadlock victim reruns, a bounded number
// of times, and a conflict that lost a race to an identical request replays
// that request's stored receipt instead.
func TestWorkbookMutationsSettleRacesAndDeadlocks_Unit(t *testing.T) {
	t.Parallel()
	incidentID := uuid.MustParse("33333333-3333-4333-8333-333333333333")
	recordID := uuid.MustParse("44444444-4444-4444-8444-444444444444")
	changeSetID := uuid.MustParse("55555555-5555-4555-8555-555555555555")
	hash := []byte("request-hash")
	createKey := IdempotencyKey{RouteKey: workbookCreateOperation, ScopeKey: incidentID.String() + ":" + ViewSchemaID, ClientTxnID: "txn-race"}
	patchKey := IdempotencyKey{RouteKey: workbookPatchOperation, ScopeKey: recordID.String(), ClientTxnID: "txn-race"}
	deadlock := &pgconn.PgError{Code: "40P01"}
	committed := MutationResult{Outcome: MutationUpdated, RecordID: recordID, RowVersion: 2}

	type run struct {
		facade   *MutationFacade
		receipts *settleReceipts
		attempts int
	}
	newRun := func() *run {
		receipts := &settleReceipts{}
		return &run{receipts: receipts, facade: &MutationFacade{
			receipts:    receipts,
			recordStore: settleEnvelopes{envelope: recordenvelope.Envelope{RecordID: recordID, IncidentID: incidentID, RecordType: RecordType}},
		}}
	}
	// storeReceipt stands for the identical request that commits while this
	// attempt runs.
	storeReceipt := func(t *testing.T, r *run, routeKey string, outcome MutationOutcome, rowVersion int64, storedHash []byte) {
		t.Helper()
		stored, err := encodeReceipt(routeKey, storedHash, outcome, changeSetID, map[string]any{"record_id": recordID.String(), "row_version": rowVersion})
		if err != nil {
			t.Fatalf("encode receipt: %v", err)
		}
		r.receipts.stored = &stored
	}

	t.Run("a deadlock victim reruns", func(t *testing.T) {
		t.Parallel()
		r := newRun()
		result, err := r.facade.settle(context.Background(), patchKey, hash, recordID, uuid.Nil, func(context.Context) (MutationResult, error) {
			r.attempts++
			if r.attempts < maxDeadlockAttempts {
				return MutationResult{}, deadlock
			}
			return committed, nil
		})
		if err != nil || result.Outcome != MutationUpdated || r.attempts != maxDeadlockAttempts {
			t.Fatalf("settle = %#v, %v after %d attempts", result, err, r.attempts)
		}
	})

	t.Run("deadlock reruns are bounded", func(t *testing.T) {
		t.Parallel()
		r := newRun()
		_, err := r.facade.settle(context.Background(), patchKey, hash, recordID, uuid.Nil, func(context.Context) (MutationResult, error) {
			r.attempts++
			return MutationResult{}, deadlock
		})
		if !errors.Is(err, deadlock) || r.attempts != maxDeadlockAttempts {
			t.Fatalf("settle error = %v after %d attempts", err, r.attempts)
		}
	})

	t.Run("a create that lost the receipt race replays", func(t *testing.T) {
		t.Parallel()
		r := newRun()
		result, err := r.facade.settle(context.Background(), createKey, hash, uuid.Nil, incidentID, func(context.Context) (MutationResult, error) {
			r.attempts++
			storeReceipt(t, r, workbookCreateOperation, MutationCreated, 1, hash)
			return MutationResult{}, ErrClientTxnConflict
		})
		if err != nil || result.Outcome != MutationReplayed || result.RecordID != recordID || result.IncidentID != incidentID ||
			result.ChangeSetID == nil || *result.ChangeSetID != changeSetID || r.attempts != 1 {
			t.Fatalf("settle = %#v, %v after %d attempts", result, err, r.attempts)
		}
	})

	t.Run("a patch conflict that lost the race replays", func(t *testing.T) {
		t.Parallel()
		for _, conflict := range []error{&SameFieldConflictError{}, &RowVersionConflictError{RecordID: recordID}} {
			r := newRun()
			result, err := r.facade.settle(context.Background(), patchKey, hash, recordID, uuid.Nil, func(context.Context) (MutationResult, error) {
				storeReceipt(t, r, workbookPatchOperation, MutationUpdated, 2, hash)
				return MutationResult{}, conflict
			})
			if err != nil || result.Outcome != MutationReplayed || result.RowVersion != 2 {
				t.Fatalf("%T: settle = %#v, %v", conflict, result, err)
			}
		}
	})

	t.Run("a receipt for another request is a client transaction conflict", func(t *testing.T) {
		t.Parallel()
		r := newRun()
		_, err := r.facade.settle(context.Background(), patchKey, hash, recordID, uuid.Nil, func(context.Context) (MutationResult, error) {
			storeReceipt(t, r, workbookPatchOperation, MutationUpdated, 2, []byte("other-request-hash"))
			return MutationResult{}, &SameFieldConflictError{}
		})
		if !errors.Is(err, ErrClientTxnConflict) {
			t.Fatalf("settle error = %v, want ErrClientTxnConflict", err)
		}
	})

	t.Run("a conflict without a receipt stands", func(t *testing.T) {
		t.Parallel()
		r := newRun()
		conflict := &SameFieldConflictError{}
		_, err := r.facade.settle(context.Background(), patchKey, hash, recordID, uuid.Nil, func(context.Context) (MutationResult, error) {
			return MutationResult{}, conflict
		})
		var got *SameFieldConflictError
		if !errors.As(err, &got) || got != conflict {
			t.Fatalf("settle error = %v, want the attempt's conflict", err)
		}
	})
}

// settleReceipts holds at most one stored receipt.
type settleReceipts struct{ stored *StoredReceipt }

func (r *settleReceipts) Get(context.Context, IdempotencyKey) (StoredReceipt, bool, error) {
	if r.stored == nil {
		return StoredReceipt{}, false, nil
	}
	return *r.stored, true, nil
}

func (*settleReceipts) PutTx(context.Context, pgx.Tx, IdempotencyKey, StoredReceipt) error {
	return errors.New("settle never stores a receipt")
}

// settleEnvelopes answers replay's envelope load; settle uses nothing else.
type settleEnvelopes struct {
	RecordEnvelopeCapability
	envelope recordenvelope.Envelope
}

func (e settleEnvelopes) LoadEnvelope(context.Context, uuid.UUID) (recordenvelope.Envelope, error) {
	return e.envelope, nil
}
