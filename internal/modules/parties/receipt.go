package parties

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// IdempotencyKey scopes one stored receipt: the route, the actor, the scope
// (incident and view for a create, the record for a patch or conflict
// resolution) and the client transaction ID.
type IdempotencyKey struct {
	RouteKey    string
	ActorUserID uuid.UUID
	ScopeKey    string
	ClientTxnID string
}

// StoredReceipt is a receipt as its store keeps it: the hash of the request it
// answers, a status and a JSON body. Parties encodes and decodes the status and
// body; the store keeps them unchanged.
type StoredReceipt struct {
	RequestHash []byte
	Status      int
	Body        []byte
}

// ReceiptStore keeps the receipts of Workbook Party mutations. Get reports
// false when the key has no receipt. PutTx stores a receipt in the mutation's
// transaction, and fails with ErrClientTxnConflict when the key already has
// one.
type ReceiptStore interface {
	Get(context.Context, IdempotencyKey) (StoredReceipt, bool, error)
	PutTx(context.Context, pgx.Tx, IdempotencyKey, StoredReceipt) error
}

// receipt is the committed result of one Workbook create or patch. It is the
// only replay authority (REQ-01-669): the stored status must be one its route
// stores, the incident comes from the immutable Records envelope, and a replay
// publishes nothing, so it carries no changed-field keys. A replay always
// reports MutationReplayed, whatever outcome the receipt recorded.
type receipt struct {
	recordID    uuid.UUID
	changeSetID uuid.UUID
	rowVersion  int64
	row         map[string]any
}

// receiptBody is the stored JSON body as encodeReceipt writes it. Its fields
// are in key order, so the encoding matches that of the same keys in a map.
// decodeReceiptBody reads the exact keys, not this struct, because struct
// decoding matches member names without regard to case.
type receiptBody struct {
	ChangeSetID  string         `json:"change_set_id"`
	Row          map[string]any `json:"row"`
	ViewSchemaID string         `json:"view_schema_id"`
}

// receiptStatus is the status a route stores for an outcome. A create stores
// 201 for a new Party and 200 for a reused one; a patch or a value-changing
// conflict resolution stores 200.
func receiptStatus(routeKey string, outcome MutationOutcome) (int, bool) {
	switch {
	case routeKey == workbookCreateOperation && outcome == MutationCreated:
		return http.StatusCreated, true
	case routeKey == workbookCreateOperation && outcome == MutationReused:
		return http.StatusOK, true
	case isPatchRoute(routeKey) && outcome == MutationUpdated:
		return http.StatusOK, true
	default:
		return 0, false
	}
}

// receiptOutcome is the outcome a stored status records on its route, and
// false for a status the route cannot store. A created Party is always at row
// version 1. openReceipt uses it to validate a receipt.
func receiptOutcome(routeKey string, status int, rowVersion int64) (MutationOutcome, bool) {
	switch {
	case routeKey == workbookCreateOperation && status == http.StatusCreated && rowVersion == 1:
		return MutationCreated, true
	case routeKey == workbookCreateOperation && status == http.StatusOK:
		return MutationReused, true
	case isPatchRoute(routeKey) && status == http.StatusOK:
		return MutationUpdated, true
	default:
		return "", false
	}
}

func isPatchRoute(routeKey string) bool {
	return routeKey == workbookPatchOperation || routeKey == workbookConflictResolveOperation
}

// encodeReceipt stores the committed result of a request on routeKey. The
// outcome must be one the route can store.
func encodeReceipt(routeKey string, requestHash []byte, outcome MutationOutcome, changeSetID uuid.UUID, row map[string]any) (StoredReceipt, error) {
	status, ok := receiptStatus(routeKey, outcome)
	if !ok {
		return StoredReceipt{}, ErrInvalidStoredReceipt
	}
	body, err := json.Marshal(receiptBody{ChangeSetID: changeSetID.String(), Row: row, ViewSchemaID: ViewSchemaID})
	if err != nil {
		return StoredReceipt{}, fmt.Errorf("encode Parties receipt: %w", err)
	}
	return StoredReceipt{RequestHash: requestHash, Status: status, Body: body}, nil
}

// openReceipt returns the committed result stored for a request on routeKey.
// A receipt stored for another request hash fails with ErrClientTxnConflict
// before its body is read. A receipt that does not decode, or whose status the
// route cannot store, fails with ErrInvalidStoredReceipt.
func openReceipt(routeKey string, requestHash []byte, stored StoredReceipt) (receipt, error) {
	if !bytes.Equal(stored.RequestHash, requestHash) {
		return receipt{}, ErrClientTxnConflict
	}
	committed, err := decodeReceiptBody(stored.Body)
	if err != nil {
		return receipt{}, fmt.Errorf("%w: decode Parties stored mutation result: %v", ErrInvalidStoredReceipt, err)
	}
	if _, ok := receiptOutcome(routeKey, stored.Status, committed.rowVersion); !ok {
		return receipt{}, ErrInvalidStoredReceipt
	}
	return committed, nil
}

// decodeReceiptBody reads a stored body by its exact member names. The row
// keeps its JSON numbers, except row_version, which becomes the int64 a fresh
// result carries.
func decodeReceiptBody(data []byte) (receipt, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var members map[string]json.RawMessage
	if err := decoder.Decode(&members); err != nil {
		return receipt{}, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return receipt{}, errors.New("stored body has trailing content")
	}
	var viewSchemaID string
	if err := json.Unmarshal(members["view_schema_id"], &viewSchemaID); err != nil || viewSchemaID != ViewSchemaID {
		return receipt{}, errors.New("view_schema_id is invalid")
	}
	var rawChangeSetID string
	if err := json.Unmarshal(members["change_set_id"], &rawChangeSetID); err != nil {
		return receipt{}, errors.New("change_set_id is not a string")
	}
	changeSetID, err := receiptUUID(rawChangeSetID, "change_set_id")
	if err != nil {
		return receipt{}, err
	}
	var row map[string]any
	if rawRow, present := members["row"]; present {
		rowDecoder := json.NewDecoder(bytes.NewReader(rawRow))
		rowDecoder.UseNumber()
		if err := rowDecoder.Decode(&row); err != nil {
			return receipt{}, fmt.Errorf("row is invalid: %w", err)
		}
	}
	if row == nil {
		return receipt{}, errors.New("row is missing")
	}
	rawRecordID, _ := row["record_id"].(string)
	recordID, err := receiptUUID(rawRecordID, "record_id")
	if err != nil {
		return receipt{}, err
	}
	rawRowVersion, ok := row["row_version"].(json.Number)
	if !ok {
		return receipt{}, errors.New("row_version is missing or is not an integer")
	}
	rowVersion, err := rawRowVersion.Int64()
	if err != nil || rowVersion < 1 {
		return receipt{}, errors.New("row_version is invalid")
	}
	row["row_version"] = rowVersion
	return receipt{recordID: recordID, changeSetID: changeSetID, rowVersion: rowVersion, row: row}, nil
}

func receiptUUID(value, field string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s is invalid: %w", field, err)
	}
	if parsed == uuid.Nil {
		return uuid.Nil, fmt.Errorf("%s is nil", field)
	}
	return parsed, nil
}
