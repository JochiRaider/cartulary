package artifacts_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// exerciseArtifactRefusalPrecedence sends Findings creates and patches in
// which more than one change is refused, and pins which refusal the request
// reports. Every refused change here is a reference check that runs before
// the first write, so a refused request leaves no record, link, tag, history
// entry, revision identifier or publication. A request checks its fields in
// field-key order, a patch's changes and a create's values and collections
// alike, so it reports the refused field whose key sorts first, whatever order
// the request lists them in (tracker F-047).
func exerciseArtifactRefusalPrecedence(t *testing.T, harness *storesupport.StoreHarness, facade *artifacts.MutationFacade, incidentID, actorID uuid.UUID, now time.Time) {
	ctx := context.Background()
	const owner, supporting, contradictory = "finding.owner_user_id", "finding.supporting_refs", "finding.contradictory_refs"
	stranger := uuid.New()
	values := artifactTextValues("finding.statement", "Refusal precedence")
	addMissing := func() map[string]any {
		return artifactCollectionPayload(map[string]any{"op": "add_record_ref", "linked_record_id": uuid.New().String()})
	}
	created, err := facade.Create(ctx, artifacts.CreateCommand{
		ActorUserID: actorID, IncidentID: incidentID,
		Admission: mustArtifactCreateAdmission(t, artifacts.FindingsViewSchemaID, "refusal-precedence-fixture", values, nil),
		RequestID: "req-refusal-precedence-fixture", Now: now,
	})
	if err != nil {
		t.Fatalf("create refusal-precedence fixture: %v", err)
	}
	requireMember := func(t *testing.T, err error) {
		t.Helper()
		var invalid *artifacts.ValidationError
		if !errors.As(err, &invalid) || invalid.Field != owner || invalid.ReasonCode != mutationreason.InvalidValue {
			t.Fatalf("refusal = %v, want the member reference of %s", err, owner)
		}
	}
	requireCollection := func(t *testing.T, err error, field string) {
		t.Helper()
		var invalid *links.CollectionValidationError
		if !errors.As(err, &invalid) || invalid.Field != field {
			t.Fatalf("refusal = %v, want a collection refusal of %s", err, field)
		}
	}
	for _, tc := range []struct {
		name    string
		changes []map[string]any
		require func(*testing.T, error)
	}{
		{"patch/member listed first", []map[string]any{artifactValueChange(owner, stranger.String()), {"field_key": supporting, "action_payload": addMissing()}}, requireMember},
		{"patch/collection listed first", []map[string]any{{"field_key": supporting, "action_payload": addMissing()}, artifactValueChange(owner, stranger.String())}, requireMember},
	} {
		t.Run(tc.name, func(t *testing.T) {
			txn := "refusal-precedence-" + tc.name
			before := snapshotArtifactRefusalState(t, harness, incidentID)
			_, err := facade.Patch(ctx, artifacts.PatchCommand{
				ActorUserID: actorID, RecordID: created.RecordID,
				Admission: mustArtifactPatchAdmission(t, artifacts.FindingsViewSchemaID, 1, txn, tc.changes),
				RequestID: "req-" + txn, Now: now.Add(time.Minute),
			})
			tc.require(t, err)
			if after := snapshotArtifactRefusalState(t, harness, incidentID); after != before {
				t.Fatal("refused patch left effects")
			}
		})
	}
	for _, tc := range []struct {
		name        string
		values      map[string]any
		collections map[string]any
		require     func(*testing.T, error)
	}{
		{"create/member and collection", artifactTextValues("finding.statement", "Refused create", owner, stranger.String()), map[string]any{supporting: addMissing()}, requireMember},
		{"create/two collections", values, map[string]any{supporting: addMissing(), contradictory: addMissing()}, func(t *testing.T, err error) { requireCollection(t, err, contradictory) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			txn := "refusal-precedence-" + tc.name
			before := snapshotArtifactRefusalState(t, harness, incidentID)
			_, err := facade.Create(ctx, artifacts.CreateCommand{
				ActorUserID: actorID, IncidentID: incidentID,
				Admission: mustArtifactCreateAdmission(t, artifacts.FindingsViewSchemaID, txn, tc.values, tc.collections),
				RequestID: "req-" + txn, Now: now.Add(time.Minute),
			})
			tc.require(t, err)
			if after := snapshotArtifactRefusalState(t, harness, incidentID); after != before {
				t.Fatal("refused create left effects")
			}
		})
	}
}

// snapshotArtifactRefusalState adds the revision identifier sequence, which a
// rolled-back write would still advance, to the ordered-action state.
func snapshotArtifactRefusalState(t *testing.T, harness *storesupport.StoreHarness, incidentID uuid.UUID) string {
	t.Helper()
	var last int64
	var called bool
	if err := harness.DB.QueryRow(context.Background(), `SELECT last_value, is_called FROM record_revisions_revision_id_seq`).Scan(&last, &called); err != nil {
		t.Fatalf("read revision identifier sequence: %v", err)
	}
	return fmt.Sprintf("%x %d %t", snapshotArtifactActionOrderState(t, harness, incidentID), last, called)
}
