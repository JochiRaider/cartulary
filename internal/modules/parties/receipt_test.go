package parties

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// TestPartyReceiptCodec_Unit holds the receipt as the only replay authority:
// the route and stored status give the outcome, the stored body keeps its
// bytes, and the request hash is compared before the body is read.
func TestPartyReceiptCodec_Unit(t *testing.T) {
	t.Parallel()
	recordID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	changeSetID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	row := func(rowVersion int64) map[string]any {
		return map[string]any{
			"record_id": recordID.String(), "row_version": rowVersion,
			"party.display_name": "Ada <Lovelace> & Co", "party.notes": nil, "party.email": "ada@example.test",
		}
	}
	hash := []byte("request-hash")

	t.Run("bodies and statuses keep their stored bytes", func(t *testing.T) {
		t.Parallel()
		// The body bytes predate the codec's move into Parties: receipts stored
		// before it must replay unchanged.
		const golden = `{"change_set_id":"22222222-2222-4222-8222-222222222222","row":{"party.display_name":"Ada \u003cLovelace\u003e \u0026 Co","party.email":"ada@example.test","party.notes":null,"record_id":"11111111-1111-4111-8111-111111111111","row_version":1},"view_schema_id":"cartulary.view.parties.v1"}`
		for _, tc := range []struct {
			route   string
			outcome MutationOutcome
			status  int
		}{
			{workbookCreateOperation, MutationCreated, http.StatusCreated},
			{workbookCreateOperation, MutationReused, http.StatusOK},
			{workbookPatchOperation, MutationUpdated, http.StatusOK},
			{workbookConflictResolveOperation, MutationUpdated, http.StatusOK},
		} {
			stored, err := encodeReceipt(tc.route, hash, tc.outcome, changeSetID, row(1))
			if err != nil {
				t.Fatalf("%s %s: encode: %v", tc.route, tc.outcome, err)
			}
			if stored.Status != tc.status || string(stored.Body) != golden || string(stored.RequestHash) != string(hash) {
				t.Fatalf("%s %s: stored (%d, %s), want (%d, %s)", tc.route, tc.outcome, stored.Status, stored.Body, tc.status, golden)
			}
			opened, err := openReceipt(tc.route, hash, stored)
			if err != nil {
				t.Fatalf("%s %s: open: %v", tc.route, tc.outcome, err)
			}
			if outcome, ok := receiptOutcome(tc.route, stored.Status, opened.rowVersion); !ok || outcome != tc.outcome {
				t.Fatalf("%s %s: stored status records %q (%t)", tc.route, tc.outcome, outcome, ok)
			}
			if opened.recordID != recordID || opened.changeSetID != changeSetID ||
				opened.rowVersion != 1 || fmt.Sprint(opened.row) != fmt.Sprint(row(1)) {
				t.Fatalf("%s %s: opened %#v", tc.route, tc.outcome, opened)
			}
		}
	})

	t.Run("a route stores only its own outcomes", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			route   string
			outcome MutationOutcome
		}{
			{workbookCreateOperation, MutationUpdated},
			{workbookPatchOperation, MutationCreated},
			{workbookConflictResolveOperation, MutationReused},
			{"workbook.rows.delete", MutationUpdated},
		} {
			if _, err := encodeReceipt(tc.route, hash, tc.outcome, changeSetID, row(1)); !errors.Is(err, ErrInvalidStoredReceipt) {
				t.Fatalf("%s %s: encode error = %v", tc.route, tc.outcome, err)
			}
		}
	})

	t.Run("receipts outside the closed outcome set are rejected", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name       string
			route      string
			status     int
			rowVersion int64
		}{
			{"created receipt past version one", workbookCreateOperation, http.StatusCreated, 2},
			{"create receipt with an unknown status", workbookCreateOperation, http.StatusAccepted, 1},
			{"patch receipt with a created status", workbookPatchOperation, http.StatusCreated, 2},
			{"receipt on another route", "workbook.rows.delete", http.StatusOK, 2},
		} {
			stored, err := encodeReceipt(workbookPatchOperation, hash, MutationUpdated, changeSetID, row(tc.rowVersion))
			if err != nil {
				t.Fatalf("%s: encode: %v", tc.name, err)
			}
			stored.Status = tc.status
			if _, err := openReceipt(tc.route, hash, stored); !errors.Is(err, ErrInvalidStoredReceipt) {
				t.Fatalf("%s: open error = %v", tc.name, err)
			}
		}
	})

	t.Run("malformed bodies are rejected", func(t *testing.T) {
		t.Parallel()
		body := func(changeSet, rowJSON string) string {
			return fmt.Sprintf(`{"view_schema_id":%q,"change_set_id":%q,"row":%s}`, ViewSchemaID, changeSet, rowJSON)
		}
		valid := fmt.Sprintf(`{"record_id":%q,"row_version":2}`, recordID)
		for name, data := range map[string]string{
			"another view":       strings.Replace(body(changeSetID.String(), valid), ViewSchemaID, "cartulary.view.tasks.v1", 1),
			"nil change set":     body(uuid.Nil.String(), valid),
			"missing row":        fmt.Sprintf(`{"view_schema_id":%q,"change_set_id":%q}`, ViewSchemaID, changeSetID),
			"nil record":         body(changeSetID.String(), fmt.Sprintf(`{"record_id":%q,"row_version":2}`, uuid.Nil)),
			"fractional version": body(changeSetID.String(), fmt.Sprintf(`{"record_id":%q,"row_version":2.5}`, recordID)),
			"zero version":       body(changeSetID.String(), fmt.Sprintf(`{"record_id":%q,"row_version":0}`, recordID)),
			"string version":     body(changeSetID.String(), fmt.Sprintf(`{"record_id":%q,"row_version":"2"}`, recordID)),
			"trailing content":   body(changeSetID.String(), valid) + `{}`,
			"not an object":      `[]`,
			"non-string view":    `{"view_schema_id":42}`,
			"case-variant keys": fmt.Sprintf(`{"VIEW_SCHEMA_ID":%q,"Change_Set_ID":%q,"ROW":%s}`,
				ViewSchemaID, changeSetID, valid),
		} {
			stored := StoredReceipt{RequestHash: hash, Status: http.StatusOK, Body: []byte(data)}
			_, err := openReceipt(workbookPatchOperation, hash, stored)
			if !errors.Is(err, ErrInvalidStoredReceipt) || !strings.Contains(err.Error(), "decode Parties stored mutation result") {
				t.Fatalf("%s: open error = %v", name, err)
			}
		}
	})

	t.Run("request hash conflict precedes stored body decoding", func(t *testing.T) {
		t.Parallel()
		stored := StoredReceipt{RequestHash: []byte("stored-request-hash"), Status: http.StatusCreated, Body: []byte(`{"view_schema_id":42}`)}
		if _, err := openReceipt(workbookCreateOperation, []byte("changed-request-hash"), stored); !errors.Is(err, ErrClientTxnConflict) {
			t.Fatalf("changed-hash open error = %v", err)
		}
		if _, err := openReceipt(workbookCreateOperation, stored.RequestHash, stored); !errors.Is(err, ErrInvalidStoredReceipt) {
			t.Fatalf("exact-hash open error = %v", err)
		}
	})
}
