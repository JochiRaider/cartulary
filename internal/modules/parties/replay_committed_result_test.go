package parties_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestPartyReplayReturnsOriginalCommittedResult_Integration holds REQ-01-669
// through the production replay reader: an identical retry of any committed
// Party mutation returns that mutation's original result, whatever happened to
// the record afterwards, and a retry with a different request hash conflicts.
// Replayed changed-field keys are not asserted: a replay publishes nothing.
func TestPartyReplayReturnsOriginalCommittedResult_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "parties-replay-committed")
	owner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "party-replay@example.test", DisplayName: "Party Replay"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-party-replay-incident", "IR-PARTY-REPLAY", "Party replay")
	at := func(second int) time.Time { return time.Date(2026, 12, 5, 9, 0, second, 0, time.UTC) }

	createAdmission := mustAdmitPartyCreate(t, partyCreateRequest{
		ViewSchemaID: parties.ViewSchemaID,
		ClientTxnID:  "txn-party-replay-create",
		Values: map[string]partyFieldValue{
			"party.display_name":  textChange("Replay Subject"),
			"party.party_kind":    textChange("person"),
			"party.primary_email": textChange("replay@example.test"),
		},
	})
	create := func(admission parties.CreateAdmission, requestID string, now time.Time) (parties.MutationResult, error) {
		return owner.Create(ctx, parties.CreateCommand{
			ActorUserID: actor.ID, IncidentID: incident.ID, Admission: admission, RequestID: requestID, Now: now,
		})
	}
	created, err := create(createAdmission, "req-party-replay-create", at(0))
	if err != nil || created.Outcome != parties.MutationCreated {
		t.Fatalf("create Party = %s, %v; want created", created.Outcome, err)
	}
	recordID := created.RecordID

	reuseAdmission := mustAdmitPartyCreate(t, partyCreateRequest{
		ViewSchemaID: parties.ViewSchemaID,
		ClientTxnID:  "txn-party-replay-reuse",
		Values: map[string]partyFieldValue{
			"party.display_name":  textChange("Replay Subject Again"),
			"party.party_kind":    textChange("person"),
			"party.primary_email": textChange("REPLAY@example.test"),
		},
	})
	reused, err := create(reuseAdmission, "req-party-replay-reuse", at(1))
	if err != nil || reused.Outcome != parties.MutationReused || reused.RecordID != recordID {
		t.Fatalf("reuse Party = %s record %s, %v; want reused %s", reused.Outcome, reused.RecordID, err, recordID)
	}

	patch := func(admission parties.PatchAdmission, requestID string, now time.Time) (parties.MutationResult, error) {
		return owner.Patch(ctx, parties.PatchCommand{
			ActorUserID: actor.ID, RecordID: recordID, Admission: admission, RequestID: requestID, Now: now,
		})
	}
	patchAAdmission := mustAdmitPartyPatch(t, created.RowVersion, "txn-party-replay-patch-a", "party.role_title", "Analyst")
	patchedA, err := patch(patchAAdmission, "req-party-replay-patch-a", at(2))
	if err != nil || patchedA.Outcome != parties.MutationUpdated || patchedA.RowVersion != 2 {
		t.Fatalf("patch A = %s version %d, %v; want updated version 2", patchedA.Outcome, patchedA.RowVersion, err)
	}
	patchedB, err := patch(mustAdmitPartyPatch(t, patchedA.RowVersion, "txn-party-replay-patch-b", "party.role_title", "Lead"), "req-party-replay-patch-b", at(3))
	if err != nil || patchedB.Outcome != parties.MutationUpdated || patchedB.RowVersion != 3 {
		t.Fatalf("patch B = %s version %d, %v; want updated version 3", patchedB.Outcome, patchedB.RowVersion, err)
	}

	divergent := mustAdmitPartyPatch(t, patchedA.RowVersion, "txn-party-replay-patch-a", "party.role_title", "Analyst II")
	if _, err := patch(divergent, "req-party-replay-patch-a-divergent", at(4)); !errors.Is(err, parties.ErrClientTxnConflict) {
		t.Fatalf("divergent retry of patch A error = %v, want %v", err, parties.ErrClientTxnConflict)
	}

	resolve := func(admission parties.ConflictResolveAdmission, requestID string, now time.Time) (parties.MutationResult, error) {
		return owner.ResolveConflict(ctx, parties.ConflictCommand{
			ActorUserID: actor.ID, Admission: admission, RequestID: requestID, Now: now,
		})
	}
	useUnsavedAdmission := mustAdmitPartyConflict(t, recordID, patchedB.RowVersion, map[string]any{
		"resolution_kind": "use_unsaved", "client_txn_id": "txn-party-replay-use-unsaved", "resolved_value": "Director",
	})
	usedUnsaved, err := resolve(useUnsavedAdmission, "req-party-replay-use-unsaved", at(5))
	if err != nil || usedUnsaved.Outcome != parties.MutationUpdated || usedUnsaved.RowVersion != 4 {
		t.Fatalf("use_unsaved resolution = %s version %d, %v; want updated version 4", usedUnsaved.Outcome, usedUnsaved.RowVersion, err)
	}
	keepSavedAdmission := mustAdmitPartyConflict(t, recordID, usedUnsaved.RowVersion, map[string]any{
		"resolution_kind": "keep_saved", "client_txn_id": "txn-party-replay-keep-saved",
	})
	keptSaved, err := resolve(keepSavedAdmission, "req-party-replay-keep-saved", at(6))
	if err != nil || keptSaved.Outcome != parties.MutationKeptSaved || keptSaved.RowVersion != 4 {
		t.Fatalf("keep_saved resolution = %s version %d, %v; want kept_saved version 4", keptSaved.Outcome, keptSaved.RowVersion, err)
	}

	replays := []struct {
		name     string
		original parties.MutationResult
		replay   func(time.Time) (parties.MutationResult, error)
	}{
		{"create", created, func(now time.Time) (parties.MutationResult, error) {
			return create(createAdmission, "req-party-replay-create-retry", now)
		}},
		{"reuse", reused, func(now time.Time) (parties.MutationResult, error) {
			return create(reuseAdmission, "req-party-replay-reuse-retry", now)
		}},
		{"superseded patch", patchedA, func(now time.Time) (parties.MutationResult, error) {
			return patch(patchAAdmission, "req-party-replay-patch-a-retry", now)
		}},
		{"use_unsaved resolution", usedUnsaved, func(now time.Time) (parties.MutationResult, error) {
			return resolve(useUnsavedAdmission, "req-party-replay-use-unsaved-retry", now)
		}},
		{"keep_saved resolution", keptSaved, func(now time.Time) (parties.MutationResult, error) {
			return resolve(keepSavedAdmission, "req-party-replay-keep-saved-retry", now)
		}},
	}
	assertReplays := func(phase string, now time.Time) {
		t.Helper()
		for _, replay := range replays {
			replayed, err := replay.replay(now)
			if err != nil {
				t.Fatalf("%s: replay %s: %v", phase, replay.name, err)
			}
			requireOriginalPartyResult(t, phase+": "+replay.name, replay.original, replayed, incident.ID)
		}
	}
	assertReplays("live record", at(7))

	softDeletePartyAtVersion(t, harness, actor, recordID, keptSaved.RowVersion, "txn-party-replay-delete", at(8))
	assertReplays("deleted record", at(9))
}

func requireOriginalPartyResult(t testing.TB, label string, original, replayed parties.MutationResult, incidentID uuid.UUID) {
	t.Helper()
	if replayed.Outcome != parties.MutationReplayed {
		t.Fatalf("%s outcome = %s, want replayed", label, replayed.Outcome)
	}
	if replayed.IncidentID != incidentID || replayed.RecordID != original.RecordID || replayed.RowVersion != original.RowVersion {
		t.Fatalf("%s identity = (incident %s, record %s, version %d), want (%s, %s, %d)",
			label, replayed.IncidentID, replayed.RecordID, replayed.RowVersion, incidentID, original.RecordID, original.RowVersion)
	}
	if (original.ChangeSetID == nil) != (replayed.ChangeSetID == nil) ||
		(original.ChangeSetID != nil && *original.ChangeSetID != *replayed.ChangeSetID) {
		t.Fatalf("%s change set = %v, want %v", label, replayed.ChangeSetID, original.ChangeSetID)
	}
	originalRow, err := json.Marshal(original.Row)
	if err != nil {
		t.Fatalf("%s: encode original row: %v", label, err)
	}
	replayedRow, err := json.Marshal(replayed.Row)
	if err != nil {
		t.Fatalf("%s: encode replayed row: %v", label, err)
	}
	if !bytes.Equal(originalRow, replayedRow) {
		t.Fatalf("%s row = %s, want %s", label, replayedRow, originalRow)
	}
}

func mustAdmitPartyCreate(t testing.TB, request partyCreateRequest) parties.CreateAdmission {
	t.Helper()
	admission, err := admitPartyCreateRequest(request)
	if err != nil {
		t.Fatalf("admit Party create %s: %v", request.ClientTxnID, err)
	}
	return admission
}

func mustAdmitPartyPatch(t testing.TB, baseRowVersion int64, clientTxnID, fieldKey, value string) parties.PatchAdmission {
	t.Helper()
	admission, err := admitPartyPatchRequest(partyPatchRequest{
		ViewSchemaID: parties.ViewSchemaID, BaseRowVersion: baseRowVersion, ClientTxnID: clientTxnID,
		Changes: []partyPatchChange{{FieldKey: fieldKey, Value: fieldValuePointer(textChange(value))}},
	})
	if err != nil {
		t.Fatalf("admit Party patch %s: %v", clientTxnID, err)
	}
	return admission
}

func mustAdmitPartyConflict(t testing.TB, recordID uuid.UUID, currentRowVersion int64, members map[string]any) parties.ConflictResolveAdmission {
	t.Helper()
	const token = "party-replay-conflict-token"
	members["conflict_token"] = token
	encoded, err := json.Marshal(members)
	if err != nil {
		t.Fatalf("encode Party conflict resolution: %v", err)
	}
	admission, admissionErr := parties.AdmitConflictResolveJSON(strings.NewReader(string(encoded)), token, parties.ConflictClaims{
		RecordID: recordID, ViewSchemaID: parties.ViewSchemaID, FieldKey: "party.role_title", CurrentRowVersion: currentRowVersion,
	})
	if admissionErr != nil {
		t.Fatalf("admit Party conflict resolution: %s %s", admissionErr.Field, admissionErr.ReasonCode)
	}
	return admission
}
