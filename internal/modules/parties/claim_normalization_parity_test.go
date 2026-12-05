package parties_test

import (
	"context"
	"testing"
	"time"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestPartyClaimNormalizationMatchesDatabase_Integration holds the Go claim
// value equal to the value the database derives for the stored field. The
// claim key is the final integrity boundary (REQ-02-271), so a lookup or lock
// computed from a different value cannot serialize or find the stored claim.
func TestPartyClaimNormalizationMatchesDatabase_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "parties-claim-normalization-parity")

	cases := []struct {
		name     string
		fieldKey string
		keyKind  string
		input    string
	}{
		{name: "ascii email case", fieldKey: "party.primary_email", keyKind: "primary_email", input: " Analyst@Example.COM "},
		{name: "non-ascii capital email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "\u00c9VE@Example.Test"},
		{name: "non-ascii lowercase email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "\u00e9ve@example.test"},
		{name: "kelvin sign NFC singleton email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "\u212aevin@Example.Test"},
		{name: "dotted capital i email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "\u0130nfo@Example.Test"},
		{name: "decomposed email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "Jose\u0301@Example.Test"},
		{name: "unicode space trimmed email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "\u3000Spaced@Example.Test\u00a0"},
		{name: "format character email", fieldKey: "party.primary_email", keyKind: "primary_email", input: "zero\u200bwidth@Example.Test"},
		{name: "external ref case", fieldKey: "party.external_ref", keyKind: "external_ref", input: " Directory/AbC-123 "},
		{name: "external ref non-ascii", fieldKey: "party.external_ref", keyKind: "external_ref", input: "\u00c4BC/Jose\u0301"},
		{name: "external ref format character", fieldKey: "party.external_ref", keyKind: "external_ref", input: "EXT\u200d42"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw := tc.input
			admitted, admissionErr := policy.Admit(tc.fieldKey, &raw)
			if admissionErr != nil {
				t.Fatalf("Go admission rejected %q with %s; the database claim contract admits it", tc.input, admissionErr.ReasonCode)
			}
			stored, present := admitted.StoredValue()
			if !present {
				t.Fatalf("Go admission cleared %q", tc.input)
			}
			goClaim, present := admitted.ExactMatchClaimValue()
			if !present {
				t.Fatalf("Go admission produced no claim for %q", tc.input)
			}
			var databaseClaim *string
			if err := harness.DB.QueryRow(ctx,
				`SELECT public.parties_normalize_active_key_v1($1, $2)`,
				tc.keyKind, stored,
			).Scan(&databaseClaim); err != nil {
				t.Fatalf("derive database claim: %v", err)
			}
			if databaseClaim == nil {
				t.Fatalf("database rejected the Go-admitted stored value %q", stored)
			}
			if *databaseClaim != goClaim {
				t.Fatalf("claim for %q: Go=%q database=%q", tc.input, goClaim, *databaseClaim)
			}
		})
	}

	owner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "claim-parity@example.test", DisplayName: "Claim Parity"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-party-claim-parity-incident", "IR-CLAIM-PARITY", "Party claim parity")
	at := time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC)
	create := func(clientTxnID string, displayName string, email string) parties.MutationResult {
		t.Helper()
		result, err := createPartyRow(ctx, owner, actor, incident.ID, partyCreateRequest{
			ViewSchemaID: parties.ViewSchemaID,
			ClientTxnID:  clientTxnID,
			Values: map[string]partyFieldValue{
				"party.display_name":  textChange(displayName),
				"party.party_kind":    textChange("person"),
				"party.primary_email": textChange(email),
			},
		}, "req-"+clientTxnID, at)
		if err != nil {
			t.Fatalf("create %s: %v", clientTxnID, err)
		}
		at = at.Add(time.Second)
		return result
	}

	original := create("txn-party-claim-parity-eve", "Eve", "\u00c9VE@Example.Test")
	if original.Outcome != parties.MutationCreated {
		t.Fatalf("first non-ASCII email create outcome = %s", original.Outcome)
	}
	resubmitted := create("txn-party-claim-parity-eve-again", "Eve Again", "\u00c9VE@Example.Test")
	if resubmitted.Outcome != parties.MutationReused || resubmitted.RecordID != original.RecordID {
		t.Fatalf("identical non-ASCII email must reuse its Party: original=%s resubmitted=%s/%s",
			original.RecordID, resubmitted.Outcome, resubmitted.RecordID)
	}
	asciiFolded := create("txn-party-claim-parity-eve-ascii", "Eve ASCII", "\u00c9vE@example.test")
	if asciiFolded.Outcome != parties.MutationReused || asciiFolded.RecordID != original.RecordID {
		t.Fatalf("ASCII case variant must reuse its Party: %s/%s", asciiFolded.Outcome, asciiFolded.RecordID)
	}
	lowercaseAccent := create("txn-party-claim-parity-eve-lower", "Eve Lower", "\u00e9ve@example.test")
	if lowercaseAccent.Outcome != parties.MutationCreated || lowercaseAccent.RecordID == original.RecordID {
		t.Fatalf("non-ASCII case variant is a distinct claim: %s/%s", lowercaseAccent.Outcome, lowercaseAccent.RecordID)
	}

	info := create("txn-party-claim-parity-info", "Info", "info@example.test")
	dottedCapital := create("txn-party-claim-parity-dotted-capital", "Dotted Capital", "\u0130nfo@example.test")
	if dottedCapital.Outcome != parties.MutationCreated || dottedCapital.RecordID == info.RecordID {
		t.Fatalf("LATIN CAPITAL I WITH DOT ABOVE must not reuse the ASCII Party: %s/%s", dottedCapital.Outcome, dottedCapital.RecordID)
	}

}
