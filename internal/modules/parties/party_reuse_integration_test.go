package parties_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestPartyCreateReusesNormalizedEmailMatch_Integration holds exact-match
// reuse by email: a create whose email normalizes to an active Party's email
// reuses that Party whatever its other fields say, and a retry of the reuse
// replays it.
func TestPartyCreateReusesNormalizedEmailMatch_Integration(t *testing.T) {
	s := startPartyStore(t, "party-email-reuse")
	created := s.mustCreate("txn-party-email", map[string]string{
		"party.display_name": "IR Vendor", "party.party_kind": "organization", "party.primary_email": "Vendor@Example.Test",
	}, parties.MutationCreated)
	reuse := map[string]string{
		"party.display_name": "Another label", "party.party_kind": "person", "party.primary_email": " vendor@example.test ",
	}
	reused := s.mustCreate("txn-party-email-reuse", reuse, parties.MutationReused)
	if reused.RecordID != created.RecordID {
		t.Fatalf("email reuse chose %s, want %s", reused.RecordID, created.RecordID)
	}
	replayed := s.mustCreate("txn-party-email-reuse", reuse, parties.MutationReplayed)
	if replayed.IncidentID != s.incidentID || replayed.RecordID != created.RecordID ||
		replayed.ChangeSetID == nil || replayed.RowVersion != 1 || len(replayed.ChangedFieldKeys) != 0 {
		t.Fatalf("incomplete Party reuse replay: %#v", replayed)
	}
	s.requireActiveCount("lower(primary_email) = 'vendor@example.test'", 1)
}

// TestPartyEqualityNoOpPatchChangesNothing_Integration holds the whole-patch
// no-op: a patch whose value equals the stored one under the field's
// equality is refused as no_effective_change, keeps the stored spelling and
// row version, and keeps no receipt, so its client transaction ID stays free.
func TestPartyEqualityNoOpPatchChangesNothing_Integration(t *testing.T) {
	s := startPartyStore(t, "party-equality-noop")
	created := s.mustCreate("txn-party-noop-create", map[string]string{
		"party.display_name": "IR Vendor", "party.party_kind": "organization", "party.primary_email": "Vendor@Example.Test",
	}, parties.MutationCreated)

	_, err := s.patch(created.RecordID, 1, "txn-party-noop", partyPatchChange{
		FieldKey: "party.primary_email", Value: fieldValuePointer(textChange("vendor@example.test")),
	})
	var noEffect *parties.ValidationError
	if !errors.As(err, &noEffect) || noEffect.ReasonCode != mutationreason.NoEffectiveChange {
		t.Fatalf("email equality no-op error = %v, want no_effective_change", err)
	}
	var storedEmail string
	if err := s.harness.DB.QueryRow(context.Background(), `SELECT primary_email FROM parties WHERE record_id = $1`, created.RecordID).Scan(&storedEmail); err != nil {
		t.Fatalf("load Party after email equality no-op: %v", err)
	}
	if storedEmail != "Vendor@Example.Test" {
		t.Fatalf("email equality no-op stored %q", storedEmail)
	}

	updated, err := s.patch(created.RecordID, 1, "txn-party-noop", partyPatchChange{
		FieldKey: "party.display_name", Value: fieldValuePointer(textChange("IR Vendor Renamed")),
	})
	if err != nil || updated.Outcome != parties.MutationUpdated || updated.RowVersion != 2 {
		t.Fatalf("patch after the refused no-op = %#v, %v; want updated at version 2", updated, err)
	}
}

// TestPartyExternalRefReuseIsCaseSensitive_Integration holds exact-match
// reuse by external reference: surrounding space is trimmed, and case is
// significant.
func TestPartyExternalRefReuseIsCaseSensitive_Integration(t *testing.T) {
	s := startPartyStore(t, "party-ref-reuse")
	created := s.mustCreate("txn-party-ref", map[string]string{
		"party.display_name": "Outside Counsel", "party.party_kind": "organization", "party.external_ref": "EXT-42",
	}, parties.MutationCreated)
	reused := s.mustCreate("txn-party-ref-reuse", map[string]string{
		"party.display_name": "Outside Counsel Alias", "party.party_kind": "organization", "party.external_ref": " EXT-42 ",
	}, parties.MutationReused)
	if reused.RecordID != created.RecordID {
		t.Fatalf("external_ref reuse chose %s, want %s", reused.RecordID, created.RecordID)
	}
	variant := s.mustCreate("txn-party-ref-case-variant", map[string]string{
		"party.display_name": "Outside Counsel Case Variant", "party.party_kind": "organization", "party.external_ref": "ext-42",
	}, parties.MutationCreated)
	if variant.RecordID == created.RecordID {
		t.Fatal("an external_ref case variant reused the Party")
	}
	s.requireActiveCount("external_ref = 'EXT-42'", 1)
}

// TestPartyPatchClaimConflictAndRelease_Integration holds claims under patch:
// a patch to a value another active Party claims is refused without naming
// the value and leaves the row unchanged, and clearing a value releases its
// claim for the next create.
func TestPartyPatchClaimConflictAndRelease_Integration(t *testing.T) {
	s := startPartyStore(t, "party-claim-patch")
	s.mustCreate("txn-party-claim-owner", map[string]string{
		"party.display_name": "Outside Counsel", "party.party_kind": "organization", "party.external_ref": "EXT-42",
	}, parties.MutationCreated)
	variant := s.mustCreate("txn-party-claim-variant", map[string]string{
		"party.display_name": "Outside Counsel Case Variant", "party.party_kind": "organization", "party.external_ref": "ext-42",
	}, parties.MutationCreated)

	_, err := s.patch(variant.RecordID, 1, "txn-party-claim-conflict", partyPatchChange{
		FieldKey: "party.external_ref", Value: fieldValuePointer(textChange("EXT-42")),
	})
	var keyClaimed *parties.PartyMatchConflictError
	if !errors.As(err, &keyClaimed) || keyClaimed.ReasonCode != "exact_match_key_claimed" || strings.Join(keyClaimed.ConflictingFieldKeys, ",") != "party.external_ref" {
		t.Fatalf("claimed external_ref patch error = %v, want a value-free exact_match_key_claimed", err)
	}
	s.requireActiveCount("p.record_id = '"+variant.RecordID.String()+"' AND external_ref = 'ext-42'", 1)

	if _, err := s.patch(variant.RecordID, 1, "txn-party-claim-clear", partyPatchChange{
		FieldKey: "party.external_ref", Value: &partyFieldValue{},
	}); err != nil {
		t.Fatalf("clear Party external_ref: %v", err)
	}
	replacement := s.mustCreate("txn-party-claim-reacquire", map[string]string{
		"party.display_name": "Outside Counsel Replacement", "party.party_kind": "organization", "party.external_ref": "ext-42",
	}, parties.MutationCreated)
	if replacement.RecordID == variant.RecordID {
		t.Fatal("a create reused the Party whose external_ref was cleared")
	}
}

// TestPartyNonKeyFieldsNeverDriveReuse_Integration holds that only the
// email and external reference are match keys: Parties that agree on every
// other field stay distinct, even when the text looks like a phone number.
func TestPartyNonKeyFieldsNeverDriveReuse_Integration(t *testing.T) {
	s := startPartyStore(t, "party-non-key")
	for _, test := range []struct {
		name, clientTxnID, text string
	}{
		{"display organization and role", "txn-party-non-key-display", "Duplicate Display"},
		{"phone-like text", "txn-party-non-key-phone", "+1 555 0100"},
	} {
		values := map[string]string{
			"party.display_name": test.text, "party.party_kind": "person",
			"party.organization_name": test.text, "party.role_title": test.text,
		}
		first := s.mustCreate(test.clientTxnID+"-first", values, parties.MutationCreated)
		second := s.mustCreate(test.clientTxnID+"-second", values, parties.MutationCreated)
		if second.RecordID == first.RecordID {
			t.Fatalf("%s drove reuse", test.name)
		}
		s.requireActiveCount("display_name = '"+test.text+"'", 2)
	}
}

// TestPartyCrossKeyMatchCreatesNothing_Integration holds the cross-key
// conflict: a create whose email and external reference match two different
// Parties is refused with both field keys and creates nothing.
func TestPartyCrossKeyMatchCreatesNothing_Integration(t *testing.T) {
	s := startPartyStore(t, "party-cross-key")
	s.mustCreate("txn-party-cross-email", map[string]string{
		"party.display_name": "Email Owner", "party.party_kind": "organization", "party.primary_email": "Vendor@Example.Test",
	}, parties.MutationCreated)
	s.mustCreate("txn-party-cross-ref", map[string]string{
		"party.display_name": "Reference Owner", "party.party_kind": "organization", "party.external_ref": "EXT-42",
	}, parties.MutationCreated)

	_, err := s.create(s.incidentID, "txn-party-cross-key", map[string]string{
		"party.display_name": "Cross-Key Candidate", "party.party_kind": "organization",
		"party.primary_email": "vendor@example.test", "party.external_ref": "EXT-42",
	})
	var matchConflict *parties.PartyMatchConflictError
	if !errors.As(err, &matchConflict) || matchConflict.ReasonCode != "cross_key_exact_match" {
		t.Fatalf("cross-key create error = %v, want cross_key_exact_match", err)
	}
	if got := strings.Join(matchConflict.ConflictingFieldKeys, ","); got != "party.external_ref,party.primary_email" {
		t.Fatalf("cross-key fields = %q", got)
	}
	s.requireActiveCount("true", 2)
}

// TestPartyReuseStaysWithinIncident_Integration holds that match keys are
// scoped to one incident.
func TestPartyReuseStaysWithinIncident_Integration(t *testing.T) {
	s := startPartyStore(t, "party-incident-scope")
	values := map[string]string{
		"party.display_name": "IR Vendor", "party.party_kind": "organization", "party.primary_email": "vendor@example.test",
	}
	first := s.mustCreate("txn-party-scope-first", values, parties.MutationCreated)
	otherIncidentID := s.newIncident("IR-PARTY-SCOPE-OTHER")
	other := s.mustCreateIn(otherIncidentID, "txn-party-scope-other", values, parties.MutationCreated)
	if other.RecordID == first.RecordID {
		t.Fatal("Party reuse crossed incidents")
	}
}

// TestPartyDeletedMatchNeitherReusesNorRestores_Integration holds that a
// deleted Party gives up its claims: a create with its key makes a new Party,
// and the deleted Party cannot be restored while that Party holds the key.
func TestPartyDeletedMatchNeitherReusesNorRestores_Integration(t *testing.T) {
	s := startPartyStore(t, "party-deleted-match")
	for _, test := range []struct {
		name, fieldKey, value, replacement, predicate string
	}{
		{"primary email", "party.primary_email", "Deleted@Example.Test", " deleted@example.test ", "lower(primary_email) = 'deleted@example.test'"},
		{"external ref", "party.external_ref", "DELETED-EXT-42", " DELETED-EXT-42 ", "external_ref = 'DELETED-EXT-42'"},
	} {
		txn := "txn-party-deleted-" + strings.ReplaceAll(test.name, " ", "-")
		deleted := s.mustCreate(txn, map[string]string{
			"party.display_name": "Deleted " + test.name, "party.party_kind": "organization", test.fieldKey: test.value,
		}, parties.MutationCreated)
		softDeletePartyAtVersion(t, s.harness, s.actor, deleted.RecordID, 1, txn+"-delete", s.tick())
		replacement := s.mustCreate(txn+"-replacement", map[string]string{
			"party.display_name": "Replacement " + test.name, "party.party_kind": "organization", test.fieldKey: test.replacement,
		}, parties.MutationCreated)
		if replacement.RecordID == deleted.RecordID {
			t.Fatalf("a deleted Party's %s drove reuse", test.name)
		}

		restoreErr := restorePartyAtVersion(t, s.harness, s.actor, deleted.RecordID, 2, txn+"-restore", s.tick())
		var restoreBlocked *revisions.RecordRestoreBlockedError
		if !errors.As(restoreErr, &restoreBlocked) || restoreBlocked.Block.ReasonCode != "exact_match_key_claimed" ||
			strings.Join(restoreBlocked.Block.ConflictingFieldKeys, ",") != test.fieldKey {
			t.Fatalf("restore of a Party whose key is claimed = %v, want exact_match_key_claimed on %s", restoreErr, test.fieldKey)
		}
		s.requireActiveCount(test.predicate, 1)
	}
}

// partyStore is one actor and incident in a store that rolls back, with a
// clock that advances a second per mutation.
type partyStore struct {
	t          *testing.T
	harness    *storesupport.StoreHarness
	owner      *parties.MutationFacade
	actor      authn.UserRecord
	incidentID uuid.UUID
	now        time.Time
}

func startPartyStore(t *testing.T, name string) *partyStore {
	t.Helper()
	harness := storesupport.StartStore(t, name)
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: name + "@example.test", DisplayName: "Parties " + name})
	s := &partyStore{
		t:       t,
		harness: harness,
		owner:   workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook")),
		actor:   actor,
		now:     time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC),
	}
	s.incidentID = s.newIncident(strings.ToUpper("IR-" + name))
	return s
}

func (s *partyStore) newIncident(incidentKey string) uuid.UUID {
	s.t.Helper()
	clientTxnID := "txn-" + strings.ToLower(incidentKey)
	return storesupport.CreateIncidentInStore(s.t, s.harness.DB, s.actor, clientTxnID, incidentKey, "Parties "+incidentKey).ID
}

func (s *partyStore) tick() time.Time {
	s.now = s.now.Add(time.Second)
	return s.now
}

func (s *partyStore) create(incidentID uuid.UUID, clientTxnID string, values map[string]string) (parties.MutationResult, error) {
	request := partyCreateRequest{ViewSchemaID: parties.ViewSchemaID, ClientTxnID: clientTxnID, Values: map[string]partyFieldValue{}}
	for fieldKey, value := range values {
		request.Values[fieldKey] = textChange(value)
	}
	return createPartyRow(context.Background(), s.owner, s.actor, incidentID, request, "req-"+clientTxnID, s.tick())
}

func (s *partyStore) mustCreate(clientTxnID string, values map[string]string, want parties.MutationOutcome) parties.MutationResult {
	s.t.Helper()
	return s.mustCreateIn(s.incidentID, clientTxnID, values, want)
}

func (s *partyStore) mustCreateIn(incidentID uuid.UUID, clientTxnID string, values map[string]string, want parties.MutationOutcome) parties.MutationResult {
	s.t.Helper()
	result, err := s.create(incidentID, clientTxnID, values)
	if err != nil {
		s.t.Fatalf("create Party %s: %v", clientTxnID, err)
	}
	if result.Outcome != want {
		s.t.Fatalf("create Party %s outcome = %s, want %s", clientTxnID, result.Outcome, want)
	}
	return result
}

func (s *partyStore) patch(recordID uuid.UUID, baseRowVersion int64, clientTxnID string, changes ...partyPatchChange) (parties.MutationResult, error) {
	s.t.Helper()
	admission, err := admitPartyPatchRequest(partyPatchRequest{
		ViewSchemaID: parties.ViewSchemaID, BaseRowVersion: baseRowVersion, ClientTxnID: clientTxnID, Changes: changes,
	})
	if err != nil {
		s.t.Fatalf("admit Party patch %s: %v", clientTxnID, err)
	}
	return s.owner.Patch(context.Background(), parties.PatchCommand{
		ActorUserID: s.actor.ID, RecordID: recordID, Admission: admission, RequestID: "req-" + clientTxnID, Now: s.tick(),
	})
}

// requireActiveCount counts the incident's active Parties that match a SQL
// predicate over the parties row p.
func (s *partyStore) requireActiveCount(predicate string, want int) {
	s.t.Helper()
	var got int
	query := "SELECT count(*) FROM parties p JOIN records r ON r.incident_id = p.incident_id AND r.record_id = p.record_id WHERE p.incident_id = $1 AND r.deleted_at IS NULL AND " + predicate
	if err := s.harness.DB.QueryRow(context.Background(), query, s.incidentID).Scan(&got); err != nil {
		s.t.Fatalf("count Parties: %v", err)
	}
	if got != want {
		s.t.Fatalf("active Parties where %s = %d, want %d", predicate, got, want)
	}
}
