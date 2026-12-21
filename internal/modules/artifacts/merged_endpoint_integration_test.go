package artifacts_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/workbookassembly"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

// TestNoteLinksRefuseMergedEntities proves Core 02 REQ-02-273 for the two
// Notes writes that add a fresh link to a Host or Identity: a Note association
// to a merged counterpart and a linked Note created from a merged source. Each
// fails with exactly the error of a soft-deleted endpoint and writes nothing;
// a survivor stays linkable.
func TestNoteLinksRefuseMergedEntities(t *testing.T) {
	ctx := context.Background()
	h := storesupport.StartStore(t, "note-merged-endpoint")
	actor := authstoretest.SeedActor(t, h.DB, authstoretest.ActorAttributes{Email: "note-merged@example.test", DisplayName: "Merged Notes"})
	incident := storesupport.CreateIncidentInStore(t, h.DB, actor, "note-merged-incident", "IR-NOTE-MERGED", "Merged Note endpoints")
	f, err := workbookassembly.NewArtifactMutationContribution(h.DB, conflicttest.NewCodec("note-merged"), revisionsupport.MustAppender(t), revisionsupport.MustConflictFieldResolver(t), workbooksupport.ArtifactProjectionRows(h.DB), workbooksupport.LinkProjectionRows(h.DB), collaborationsupport.NewRecordChangedAppender())
	if err != nil {
		t.Fatal(err)
	}
	linkStore, err := links.NewStore(hostidentity.NewSourceFacts())
	if err != nil {
		t.Fatal(err)
	}
	o, err := artifacts.NewNoteAssociations(f, admission.NewChecker(h.DB), linkStore, associationTestRows{workbooksupport.EvidenceProjectionRows(h.DB)})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	survivorHost, mergedHost, deletedHost := uuid.New(), uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{survivorHost, mergedHost, deletedHost} {
		entitytest.SeedHostRecord(t, h.DB, incident.ID, actor.ID, id, "Host "+id.String(), id.String(), "", "")
	}
	survivorIdentity, mergedIdentity := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{survivorIdentity, mergedIdentity} {
		entitytest.SeedIdentityRecord(t, h.DB, incident.ID, actor.ID, id, "Identity "+id.String(), id.String()+"@example.test", "", "")
	}
	if _, err := h.DB.Exec(ctx, `UPDATE hosts SET host_state = 'merged', merged_into_record_id = $1 WHERE record_id = $2`, survivorHost, mergedHost); err != nil {
		t.Fatal(err)
	}
	if _, err := h.DB.Exec(ctx, `UPDATE identities SET identity_state = 'merged', merged_into_record_id = $1 WHERE record_id = $2`, survivorIdentity, mergedIdentity); err != nil {
		t.Fatal(err)
	}
	envelopetest.SoftDeleteRecord(t, h.DB, envelopetest.Tombstone{RecordID: deletedHost, DeletedBy: actor.ID})

	count := func(query string, args ...any) int {
		t.Helper()
		var n int
		if err := h.DB.QueryRow(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	durable := func() [2]int {
		return [2]int{
			count(`SELECT count(*) FROM artifacts WHERE incident_id = $1`, incident.ID),
			count(`SELECT count(*) FROM record_links WHERE incident_id = $1`, incident.ID),
		}
	}
	createLinkedNote := func(source uuid.UUID, txn string) (artifacts.MutationResult, error) {
		return f.CreateContextualNote(ctx, artifacts.ContextualNoteCreateCommand{ActorUserID: actor.ID, SourceRecordID: source, Admission: mustArtifactContextualNoteAdmission(t, txn, map[string]any{"note.title": "Note " + txn}, nil), RequestID: txn, Now: now})
	}

	t.Run("linked note source", func(t *testing.T) {
		before := durable()
		_, deletedErr := createLinkedNote(deletedHost, "linked-deleted")
		if !errors.Is(deletedErr, records.ErrTargetDeleted) {
			t.Fatalf("soft-deleted source: %v", deletedErr)
		}
		for _, source := range []uuid.UUID{mergedHost, mergedIdentity} {
			_, err := createLinkedNote(source, "linked-merged-"+source.String())
			if !errors.Is(err, records.ErrTargetDeleted) || err.Error() != deletedErr.Error() {
				t.Fatalf("merged source %s: %v, want the soft-deleted error %v", source, err, deletedErr)
			}
		}
		if after := durable(); after != before {
			t.Fatalf("rejected linked Notes wrote %v, had %v", after, before)
		}
	})

	t.Run("note association counterpart", func(t *testing.T) {
		note, err := createLinkedNote(survivorHost, "association-note")
		if err != nil {
			t.Fatal(err)
		}
		apply := func(counterpart uuid.UUID, txn string) error {
			data, err := json.Marshal(map[string]any{"kind": artifacts.NoteAssociationSource, "base_row_version": note.RowVersion, "client_txn_id": txn, "actions": []map[string]any{{"op": "add", "counterpart_record_id": counterpart.String()}}})
			if err != nil {
				t.Fatal(err)
			}
			admitted, admissionErr := artifacts.AdmitNoteAssociations(testMembers(string(data)))
			if admissionErr != nil {
				t.Fatal(admissionErr)
			}
			_, err = o.Apply(ctx, artifacts.NoteAssociationCommand{ActorUserID: actor.ID, IncidentID: incident.ID, NoteID: note.RecordID, Admission: admitted, RequestID: txn, Now: now.Add(time.Minute)})
			return err
		}
		before := durable()
		deletedErr := apply(deletedHost, "association-deleted")
		var validation *artifacts.ValidationError
		if !errors.As(deletedErr, &validation) {
			t.Fatalf("soft-deleted counterpart: %v", deletedErr)
		}
		for _, counterpart := range []uuid.UUID{mergedHost, mergedIdentity} {
			if err := apply(counterpart, "association-merged-"+counterpart.String()); !reflect.DeepEqual(err, deletedErr) {
				t.Fatalf("merged counterpart %s: %v, want the soft-deleted error %v", counterpart, err, deletedErr)
			}
		}
		if after := durable(); after != before {
			t.Fatalf("rejected associations wrote %v, had %v", after, before)
		}
		if err := apply(survivorIdentity, "association-survivor"); err != nil {
			t.Fatalf("survivor counterpart: %v", err)
		}
		if got := count(`SELECT count(*) FROM record_links WHERE incident_id = $1 AND src_record_id = $2 AND dst_record_id = $3 AND deleted_at IS NULL`, incident.ID, survivorIdentity, note.RecordID); got != 1 {
			t.Fatalf("survivor association links = %d", got)
		}
	})
}
