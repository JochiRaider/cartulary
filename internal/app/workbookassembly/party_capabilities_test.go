package workbookassembly

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// TestPartyReceiptStoreKeepsReceiptsUnchanged_Integration holds the store to
// what Parties gives it: a receipt comes back with its request hash, status
// and JSON body unchanged, a miss is distinct, and a second receipt for the
// same key is a client transaction conflict. Parties owns the codec, so the
// store is given a body it does not interpret.
func TestPartyReceiptStoreKeepsReceiptsUnchanged_Integration(t *testing.T) {
	ctx := context.Background()
	db := pgtest.Start(t).BeginRollbackDBT(t, "parties-receipt-store")
	actor := authstoretest.SeedActor(t, db, authstoretest.ActorAttributes{Email: "parties-receipts@example.test", DisplayName: "Parties Receipts"})
	store := partyReceipts{store: authn.NewStore(db)}
	key := func(routeKey, clientTxnID string) parties.IdempotencyKey {
		return parties.IdempotencyKey{RouteKey: routeKey, ActorUserID: actor.ID, ScopeKey: uuid.NewString(), ClientTxnID: clientTxnID}
	}
	put := func(t testing.TB, key parties.IdempotencyKey, receipt parties.StoredReceipt) error {
		t.Helper()
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin receipt transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if err := store.PutTx(ctx, tx, key, receipt); err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit receipt: %v", err)
		}
		return nil
	}

	for _, tc := range []struct {
		name    string
		key     parties.IdempotencyKey
		receipt parties.StoredReceipt
	}{
		{"create", key(workbookCreateOperation, "txn-parties-receipt-create"), parties.StoredReceipt{
			RequestHash: []byte("create-hash"), Status: 201, Body: []byte(`{"opaque":{"version":1,"text":"<&>"}}`),
		}},
		{"patch", key(workbookPatchOperation, "txn-parties-receipt-patch"), parties.StoredReceipt{
			RequestHash: []byte("patch-hash"), Status: 200, Body: []byte(`{"opaque":[1,2.5,null]}`),
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := put(t, tc.key, tc.receipt); err != nil {
				t.Fatalf("store receipt: %v", err)
			}
			got, found, err := store.Get(ctx, tc.key)
			if err != nil || !found {
				t.Fatalf("load receipt = found %t, err %v", found, err)
			}
			if string(got.RequestHash) != string(tc.receipt.RequestHash) || got.Status != tc.receipt.Status || !sameJSON(t, got.Body, tc.receipt.Body) {
				t.Fatalf("loaded receipt = (%s, %d, %s), want (%s, %d, %s)",
					got.RequestHash, got.Status, got.Body, tc.receipt.RequestHash, tc.receipt.Status, tc.receipt.Body)
			}
			if err := put(t, tc.key, tc.receipt); !errors.Is(err, parties.ErrClientTxnConflict) {
				t.Fatalf("duplicate receipt error = %v", err)
			}
		})
	}

	t.Run("miss is distinct", func(t *testing.T) {
		if _, found, err := store.Get(ctx, key(workbookCreateOperation, "txn-parties-receipt-missing")); err != nil || found {
			t.Fatalf("missing lookup = found %t, err %v", found, err)
		}
	})
}

func sameJSON(t *testing.T, left, right []byte) bool {
	t.Helper()
	var leftValue, rightValue any
	if err := json.Unmarshal(left, &leftValue); err != nil {
		t.Fatalf("decode %s: %v", left, err)
	}
	if err := json.Unmarshal(right, &rightValue); err != nil {
		t.Fatalf("decode %s: %v", right, err)
	}
	return reflect.DeepEqual(leftValue, rightValue)
}
