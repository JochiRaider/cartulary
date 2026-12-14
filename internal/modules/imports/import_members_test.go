package imports

import (
	"encoding/json"
	"testing"
)

// importMembers stands in for platform body admission (Core 01 REQ-01-715),
// which hands the decoders one duplicate-free JSON object; malformed bodies
// are covered by the AC-671 matrix.
func importMembers[T string | []byte](t testing.TB, body T) map[string]json.RawMessage {
	t.Helper()
	var members map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &members); err != nil || members == nil {
		t.Fatalf("fixture body is not one JSON object: %v", err)
	}
	return members
}
