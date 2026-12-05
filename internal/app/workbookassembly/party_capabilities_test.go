package workbookassembly

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// TestPartyIdempotencyAdapterPreservesSemanticResultsAndReplayOrder_Integration
// holds the receipt as the only replay authority: route kind and stored status
// give the outcome, the stored body is returned unchanged, and the request
// hash is compared before the body is decoded.
func TestPartyIdempotencyAdapterPreservesSemanticResultsAndReplayOrder_Integration(t *testing.T) {
	ctx := context.Background()
	db := pgtest.Start(t).BeginRollbackDBT(t, "parties-idempotency-adapter")
	actor := authstoretest.SeedActor(t, db, authstoretest.ActorAttributes{Email: "parties-idempotency@example.test", DisplayName: "Parties Idempotency"})
	adapter := partyIdempotency{store: authn.NewStore(db)}
	incidentID := uuid.New()
	recordID := uuid.New()
	createKey := func(clientTxnID string) parties.IdempotencyKey {
		return parties.IdempotencyKey{
			RouteKey: workbookCreateOperation, ActorUserID: actor.ID,
			ScopeKey: incidentID.String() + ":" + parties.ViewSchemaID, ClientTxnID: clientTxnID,
		}
	}
	patchKey := func(routeKey, clientTxnID string) parties.IdempotencyKey {
		return parties.IdempotencyKey{
			RouteKey: routeKey, ActorUserID: actor.ID, ScopeKey: recordID.String(), ClientTxnID: clientTxnID,
		}
	}
	storedRow := func(outcome parties.MutationOutcome, rowVersion int64) parties.StoredRowMutationResult {
		return parties.StoredRowMutationResult{
			Outcome: outcome, ViewSchemaID: parties.ViewSchemaID,
			RecordID: recordID, ChangeSetID: uuid.New(), RowVersion: rowVersion,
			Row: map[string]any{"record_id": recordID.String(), "row_version": rowVersion},
		}
	}

	t.Run("operation mismatch", func(t *testing.T) {
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin mismatch transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		patchResult := parties.NewStoredPatchResult(storedRow(parties.MutationUpdated, 2))
		if err := adapter.PutTx(ctx, tx, createKey("txn-parties-operation-mismatch"), []byte("hash"), patchResult); !errors.Is(err, parties.ErrStoredMutationKindMismatch) {
			t.Fatalf("operation mismatch error = %v", err)
		}
	})

	cases := []struct {
		name       string
		key        parties.IdempotencyKey
		result     parties.StoredMutationResult
		wantStatus int
		wantKind   parties.StoredMutationKind
		want       parties.StoredRowMutationResult
	}{
		{
			name: "created", key: createKey("txn-parties-created"),
			want: storedRow(parties.MutationCreated, 1), wantStatus: 201, wantKind: parties.StoredMutationCreate,
		},
		{
			name: "reused", key: createKey("txn-parties-reused"),
			want: storedRow(parties.MutationReused, 3), wantStatus: 200, wantKind: parties.StoredMutationCreate,
		},
		{
			name: "updated", key: patchKey(workbookPatchOperation, "txn-parties-updated"),
			want: storedRow(parties.MutationUpdated, 4), wantStatus: 200, wantKind: parties.StoredMutationPatch,
		},
		{
			name: "value-changing resolution", key: patchKey(workbookConflictResolveOperation, "txn-parties-resolved"),
			want: storedRow(parties.MutationUpdated, 5), wantStatus: 200, wantKind: parties.StoredMutationPatch,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := parties.NewStoredCreateResult(tc.want)
			if tc.wantKind == parties.StoredMutationPatch {
				result = parties.NewStoredPatchResult(tc.want)
			}
			putPartyReceipt(t, db, adapter, tc.key, []byte("hash"), result)
			statusBefore, bodyBefore := loadPartyReceipt(t, db, tc.key)
			if statusBefore != tc.wantStatus {
				t.Fatalf("stored status = %d, want %d", statusBefore, tc.wantStatus)
			}

			stored, found, err := adapter.Get(ctx, tc.key, []byte("hash"))
			if err != nil || !found {
				t.Fatalf("exact replay = found %t, err %v", found, err)
			}
			row, ok := stored.RowMutationResult()
			if !ok || stored.Kind() != tc.wantKind || row.Outcome != tc.want.Outcome || row.ViewSchemaID != parties.ViewSchemaID ||
				row.RecordID != tc.want.RecordID || row.ChangeSetID != tc.want.ChangeSetID || row.RowVersion != tc.want.RowVersion ||
				fmt.Sprint(row.Row) != fmt.Sprint(tc.want.Row) {
				t.Fatalf("replayed receipt = %#v, want %#v", row, tc.want)
			}
			statusAfter, bodyAfter := loadPartyReceipt(t, db, tc.key)
			if statusAfter != statusBefore || !bytes.Equal(bodyAfter, bodyBefore) {
				t.Fatalf("replay changed the receipt: before=(%d,%s) after=(%d,%s)", statusBefore, bodyBefore, statusAfter, bodyAfter)
			}
		})
	}

	t.Run("receipts outside the closed outcome set are rejected", func(t *testing.T) {
		for _, receipt := range []struct {
			name   string
			key    parties.IdempotencyKey
			status int
			body   string
		}{
			{"created receipt past version one", createKey("txn-parties-created-v2"), 201, partyReceiptBody(recordID, 2)},
			{"create receipt with an unknown status", createKey("txn-parties-create-202"), 202, partyReceiptBody(recordID, 1)},
			{"patch receipt with a created status", patchKey(workbookPatchOperation, "txn-parties-patch-201"), 201, partyReceiptBody(recordID, 2)},
		} {
			seedPartyReceipt(t, db, receipt.key, []byte("hash"), receipt.status, []byte(receipt.body))
			if _, found, err := adapter.Get(ctx, receipt.key, []byte("hash")); !errors.Is(err, parties.ErrStoredMutationKindMismatch) || found {
				t.Fatalf("%s: lookup = found %t, err %v", receipt.name, found, err)
			}
		}
	})

	t.Run("miss is distinct", func(t *testing.T) {
		_, found, err := adapter.Get(ctx, createKey("txn-parties-missing"), []byte("hash"))
		if err != nil || found {
			t.Fatalf("missing lookup = found %t, err %v", found, err)
		}
	})

	t.Run("platform uniqueness conflict", func(t *testing.T) {
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin duplicate transaction: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		duplicate := parties.NewStoredCreateResult(storedRow(parties.MutationCreated, 1))
		if err := adapter.PutTx(ctx, tx, createKey("txn-parties-created"), []byte("hash"), duplicate); !errors.Is(err, parties.ErrClientTxnConflict) {
			t.Fatalf("duplicate write error = %v", err)
		}
	})

	t.Run("request hash conflict precedes stored payload decoding", func(t *testing.T) {
		malformedKey := createKey("txn-parties-malformed-replay")
		storedHash := []byte("stored-request-hash")
		seedPartyReceipt(t, db, malformedKey, storedHash, 201, []byte(`{"view_schema_id":42}`))

		_, found, err := adapter.Get(ctx, malformedKey, []byte("changed-request-hash"))
		if !errors.Is(err, parties.ErrClientTxnConflict) || found {
			t.Fatalf("changed-hash lookup = found %t, err %v", found, err)
		}
		_, found, err = adapter.Get(ctx, malformedKey, storedHash)
		if err == nil || !strings.Contains(err.Error(), "decode Parties stored mutation result") {
			t.Fatalf("exact replay malformed-payload = found %t, err %v", found, err)
		}
	})
}

func putPartyReceipt(t testing.TB, db dbport.DB, adapter partyIdempotency, key parties.IdempotencyKey, requestHash []byte, result parties.StoredMutationResult) {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin receipt transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := adapter.PutTx(ctx, tx, key, requestHash, result); err != nil {
		t.Fatalf("write Party receipt: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit Party receipt: %v", err)
	}
}

func seedPartyReceipt(t testing.TB, db dbport.DB, key parties.IdempotencyKey, requestHash []byte, status int, body []byte) {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin seeded receipt transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := authn.InsertRouteIdempotency(ctx, tx, authn.RouteIdempotencyKey{
		RouteKey: key.RouteKey, ActorUserID: key.ActorUserID, ScopeKey: key.ScopeKey, ClientTxnID: key.ClientTxnID,
	}, nil, requestHash, status, body); err != nil {
		t.Fatalf("seed Party receipt: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit seeded Party receipt: %v", err)
	}
}

func loadPartyReceipt(t testing.TB, db dbport.DB, key parties.IdempotencyKey) (int, []byte) {
	t.Helper()
	var status int
	var body []byte
	if err := db.QueryRow(context.Background(), `SELECT status_code, response_json FROM route_idempotency WHERE route_key = $1 AND actor_user_id = $2 AND scope_key = $3 AND client_txn_id = $4`, key.RouteKey, key.ActorUserID, key.ScopeKey, key.ClientTxnID).Scan(&status, &body); err != nil {
		t.Fatalf("load Party receipt: %v", err)
	}
	return status, body
}

func partyReceiptBody(recordID uuid.UUID, rowVersion int64) string {
	return fmt.Sprintf(`{"view_schema_id":%q,"change_set_id":%q,"row":{"record_id":%q,"row_version":%d}}`,
		parties.ViewSchemaID, uuid.New(), recordID, rowVersion)
}
