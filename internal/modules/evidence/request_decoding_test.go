package evidence

import (
	"encoding/json"
	"testing"
)

func TestEvidenceHandleRequestRejectsUnknownMembers(t *testing.T) {
	body := admittedMembers(t, `{"client_txn_id":"forbidden"}`)
	if apiErr := decodeHandleIssueRequest(body); apiErr == nil || apiErr.Code != "invalid_evidence_handle_request" {
		t.Fatalf("expected invalid_evidence_handle_request for handle issuance client_txn_id, got %#v", apiErr)
	}
}

// admittedMembers stands in for platform body admission (REQ-01-715), which
// hands the decoders the members of one valid JSON object.
func admittedMembers(t testing.TB, body string) map[string]json.RawMessage {
	t.Helper()
	var members map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &members); err != nil {
		t.Fatalf("fixture body: %v", err)
	}
	return members
}
