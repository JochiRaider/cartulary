package httpapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	platformhttpapi "github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// REQ-01-488 and REQ-01-496: delete, restore and rollback reasons that
// normalize to empty are absent, while a reason holding a rejected control
// (also at a trimmed boundary) or exceeding 4096 scalars fails the request
// instead of being dropped.
func TestOptionalReasonFollowsReasonNoteV1_Unit(t *testing.T) {
	decoders := map[string]struct {
		code   string
		decode func(reason string) (*string, *platformhttpapi.APIError)
	}{
		"delete or restore": {"invalid_mutation_payload", func(reason string) (*string, *platformhttpapi.APIError) {
			body, _ := json.Marshal(map[string]any{"base_row_version": 1, "client_txn_id": "txn-delete", "reason": reason})
			request, apiErr := decodeDeleteRestoreRequest(admittedMembers(t, body))
			return request.Reason, apiErr
		}},
		"rollback": {"invalid_rollback_request", func(reason string) (*string, *platformhttpapi.APIError) {
			body, _ := json.Marshal(map[string]any{"base_row_version": 1, "client_txn_id": "txn-rollback", "reason": reason, "target": map[string]any{"kind": "change_set", "change_set_id": uuid.NewString()}})
			request, apiErr := decodeRollbackRequest(admittedMembers(t, body))
			return request.Reason, apiErr
		}},
	}
	for name, decoder := range decoders {
		t.Run(name, func(t *testing.T) {
			reason, apiErr := decoder.decode(" \u2003Cafe\u0301\r\nZoe\u200Cy\tline\u2003 ")
			if apiErr != nil || reason == nil || *reason != "Café\nZoe\u200Cy\tline" {
				t.Fatalf("valid reason: reason=%v err=%v", reason, apiErr)
			}
			if reason, apiErr := decoder.decode(" \r\n\t "); apiErr != nil || reason != nil {
				t.Fatalf("blank reason must be absent: reason=%v err=%v", reason, apiErr)
			}
			for _, invalid := range []string{"Ana\u0007Lyst", "Ana\u0085Lyst", "\u000BReason", "Reason\u0085", strings.Repeat("a", 4097)} {
				_, apiErr := decoder.decode(invalid)
				if apiErr == nil || apiErr.Code != decoder.code || apiErr.Details["field"] != "reason" || apiErr.Details["reason_code"] != "invalid_value" {
					t.Fatalf("invalid reason %q: err=%#v", invalid, apiErr)
				}
			}
		})
	}
}

// admittedMembers stands in for platform body admission (REQ-01-715), which
// hands the decoders the members of one valid JSON object.
func admittedMembers(t *testing.T, body []byte) map[string]json.RawMessage {
	t.Helper()
	var members map[string]json.RawMessage
	if err := json.Unmarshal(body, &members); err != nil {
		t.Fatalf("fixture body: %v", err)
	}
	return members
}
