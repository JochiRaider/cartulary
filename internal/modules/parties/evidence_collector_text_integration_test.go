package parties_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestEvidenceCollectorTextCreatesNoParty_Integration holds that free text
// never becomes a Party: Evidence keeps its collector text as written, with
// no Party link, even when the text names an active Party's email or looks
// like a phone number, and the incident's Parties are unchanged.
func TestEvidenceCollectorTextCreatesNoParty_Integration(t *testing.T) {
	s := startPartyStore(t, "party-collector-text")
	evidenceOwner := workbooksupport.NewEvidenceMutationOwner(s.harness.DB, conflicttest.NewCodec("workbook"))
	s.mustCreate("txn-party-collector-vendor", map[string]string{
		"party.display_name": "IR Vendor", "party.party_kind": "organization", "party.primary_email": "vendor@example.test",
	}, parties.MutationCreated)

	for index, text := range []string{"IR Vendor <vendor@example.test>", "+1 555 0100"} {
		clientTxnID := fmt.Sprintf("txn-party-collector-evidence-%d", index)
		admission, admissionErr := evidence.AdmitCreateJSON(strings.NewReader(fmt.Sprintf(
			`{"client_txn_id":%q,"evidence.title":%q,"evidence.collector_party_text":%q}`,
			clientTxnID, "Collector source text", text,
		)))
		if admissionErr != nil {
			t.Fatalf("admit Evidence with collector text %q: %v", text, admissionErr)
		}
		result, err := evidenceOwner.Create(context.Background(), evidence.CreateCommand{
			ActorUserID: s.actor.ID, IncidentID: s.incidentID, Admission: admission,
			RequestID: "req-" + clientTxnID, Now: s.tick(),
		})
		if err != nil {
			t.Fatalf("create Evidence with collector text %q: %v", text, err)
		}
		cells := result.Row["cells"].(map[string]any)
		if got := cells["evidence.collector_party_text"].(map[string]any)["value"]; got != text {
			t.Fatalf("collector text = %#v, want %q", got, text)
		}
		if got := cells["evidence.collector_party_id"].(map[string]any)["value"]; got != nil {
			t.Fatalf("collector text %q linked Party %#v", text, got)
		}
	}
	s.requireActiveCount("true", 1)
}
