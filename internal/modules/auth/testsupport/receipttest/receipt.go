// Package receipttest writes the stored receipts of idempotent routes for
// tests: a receipt of an earlier build, one that a competing request left, or
// one that no longer decodes. It admits no request.
package receipttest

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Receipt is one stored receipt.
type Receipt struct {
	RouteKey    string
	ScopeKey    string
	ClientTxnID string
	ActorID     uuid.UUID
	RequestHash []byte
	StatusCode  int
	Response    []byte
}

// Key names one stored receipt. Only ClientTxnID is required: a test names the
// other members where its transaction identifier alone is not unique.
type Key struct {
	ClientTxnID string
	RouteKey    string
	ScopeKey    string
	ActorID     uuid.UUID
}

// InsertReceipt inserts one receipt.
func InsertReceipt(t testing.TB, db any, receipt Receipt) {
	t.Helper()
	fixturesql.Change(t, db, "insert receipt", sqlshape.Command(`
INSERT INTO route_idempotency (
    route_key, scope_key, client_txn_id, actor_user_id, request_hash, status_code, response_json
)
VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)
`), receipt.RouteKey, receipt.ScopeKey, receipt.ClientTxnID, receipt.ActorID,
		receipt.RequestHash, receipt.StatusCode, string(receipt.Response))
}

// CopyReceipt stores the receipt of one transaction for another transaction of
// the same route, scope and actor. A nil requestHash keeps the source's.
func CopyReceipt(t testing.TB, db any, source Key, clientTxnID string, requestHash []byte) {
	t.Helper()
	changeReceipt(t, db, "copy receipt", sqlshape.Command(`
INSERT INTO route_idempotency (
    route_key, scope_key, client_txn_id, actor_user_id, request_hash, status_code, response_json
)
SELECT route_key, scope_key, $5, actor_user_id, COALESCE($6::bytea, request_hash), status_code, response_json
  FROM route_idempotency
 WHERE client_txn_id = $1
   AND ($2 = '' OR route_key = $2)
   AND ($3 = '' OR scope_key = $3)
   AND ($4::uuid IS NULL OR actor_user_id = $4)
`), source, clientTxnID, requestHash)
}

// SetResponse replaces the stored response.
func SetResponse(t testing.TB, db any, key Key, response []byte) {
	t.Helper()
	changeReceipt(t, db, "set receipt response", sqlshape.Command(`
UPDATE route_idempotency
   SET response_json = $5::jsonb
 WHERE client_txn_id = $1
   AND ($2 = '' OR route_key = $2)
   AND ($3 = '' OR scope_key = $3)
   AND ($4::uuid IS NULL OR actor_user_id = $4)
`), key, string(response))
}

// SetResponseMember adds or replaces one member of the stored response.
func SetResponseMember(t testing.TB, db any, key Key, member string, value any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode receipt response member %s: %v", member, err)
	}
	changeReceipt(t, db, "set receipt response member", sqlshape.Command(`
UPDATE route_idempotency
   SET response_json = response_json || jsonb_build_object($5::text, $6::jsonb)
 WHERE client_txn_id = $1
   AND ($2 = '' OR route_key = $2)
   AND ($3 = '' OR scope_key = $3)
   AND ($4::uuid IS NULL OR actor_user_id = $4)
`), key, member, string(encoded))
}

// RemoveResponseMember removes one member of the stored response.
func RemoveResponseMember(t testing.TB, db any, key Key, member string) {
	t.Helper()
	changeReceipt(t, db, "remove receipt response member", sqlshape.Command(`
UPDATE route_idempotency
   SET response_json = response_json - $5::text
 WHERE client_txn_id = $1
   AND ($2 = '' OR route_key = $2)
   AND ($3 = '' OR scope_key = $3)
   AND ($4::uuid IS NULL OR actor_user_id = $4)
   AND response_json ? $5::text
`), key, member)
}

// SetRequestHash replaces the stored request hash.
func SetRequestHash(t testing.TB, db any, key Key, requestHash []byte) {
	t.Helper()
	changeReceipt(t, db, "set receipt request hash", sqlshape.Command(`
UPDATE route_idempotency
   SET request_hash = $5
 WHERE client_txn_id = $1
   AND ($2 = '' OR route_key = $2)
   AND ($3 = '' OR scope_key = $3)
   AND ($4::uuid IS NULL OR actor_user_id = $4)
`), key, requestHash)
}

// changeReceipt runs a statement whose first four arguments are the key, and
// requires that the key named exactly one receipt.
func changeReceipt(t testing.TB, db any, what string, statement sqlshape.Statement, key Key, args ...any) {
	t.Helper()
	var actorID any
	if key.ActorID != uuid.Nil {
		actorID = key.ActorID
	}
	count, err := fixturesql.Exec(db, statement, append([]any{key.ClientTxnID, key.RouteKey, key.ScopeKey, actorID}, args...)...)
	if err != nil {
		t.Fatalf("%s %+v: %v", what, key, err)
	}
	if count != 1 {
		t.Fatalf("%s %+v: changed %d receipts, want 1", what, key, count)
	}
}
