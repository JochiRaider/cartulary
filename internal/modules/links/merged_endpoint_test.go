package links_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestFreshLinkAdditionRefusesMergedEntities proves Core 02 REQ-02-273 at the
// Links boundary. Every fresh addition (a link command, a collection
// validation and a collection addition) refuses a Host or Identity in state
// merged, in either endpoint role, exactly as it refuses a soft-deleted
// endpoint. The survivors stay linkable, and a coordinator store, which holds
// no merged facts, fails closed on any addition.
func TestFreshLinkAdditionRefusesMergedEntities(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "merged-link-endpoint")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "merged-endpoint@example.test", DisplayName: "Merged Endpoint"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-merged-endpoint-incident", "IR-MERGED-ENDPOINT", "Merged link endpoints")
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	source := uuid.New()
	envelopetest.SeedRecordEnvelope(t, harness.DB, incident.ID, actor.ID, source, "timeline_event")
	survivorHost, mergedHost, deletedHost := uuid.New(), uuid.New(), uuid.New()
	for index, id := range []uuid.UUID{survivorHost, mergedHost, deletedHost} {
		name := []string{"survivor-host", "merged-host", "deleted-host"}[index]
		entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, id, name, name, "", "")
	}
	survivorIdentity, mergedIdentity := uuid.New(), uuid.New()
	entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, survivorIdentity, "Survivor identity", "survivor@example.test", "survivor@example.test", "SURVIVOR")
	entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, mergedIdentity, "Merged identity", "merged@example.test", "merged@example.test", "MERGED")
	for _, merge := range []struct {
		statement        string
		survivor, merged uuid.UUID
	}{
		{`UPDATE hosts SET host_state = 'merged', merged_into_record_id = $1 WHERE record_id = $2`, survivorHost, mergedHost},
		{`UPDATE identities SET identity_state = 'merged', merged_into_record_id = $1 WHERE record_id = $2`, survivorIdentity, mergedIdentity},
	} {
		if _, err := harness.DB.Exec(ctx, merge.statement, merge.survivor, merge.merged); err != nil {
			t.Fatalf("mark %s merged: %v", merge.merged, err)
		}
	}
	envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: deletedHost, DeletedBy: actor.ID})

	store := links.NewStore(hostidentity.NewSourceFacts())
	attempt := func(fn func(pgx.Tx) error) error {
		t.Helper()
		tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		return fn(tx)
	}
	link := func(s *links.Store, src, dst uuid.UUID) error {
		return attempt(func(tx pgx.Tx) error {
			_, err := s.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{IncidentID: incident.ID, SrcRecordID: src, DstRecordID: dst, LinkType: links.LinkTypeReferencesRecord, Provenance: links.LinkProvenanceManual, OwnerUserID: actor.ID, Now: now})
			return err
		})
	}
	const field = "timeline.related_record_ids"
	validate := func(target uuid.UUID) error {
		return attempt(func(tx pgx.Tx) error {
			return store.ValidateRecordRefCollectionTx(ctx, tx, links.RecordRefCollectionValidation{IncidentID: incident.ID, FieldKey: field, LinkType: links.LinkTypeReferencesRecord, AddRecordIDs: []uuid.UUID{target}})
		})
	}
	add := func(target uuid.UUID) error {
		return attempt(func(tx pgx.Tx) error {
			_, err := store.ApplyRecordRefCollectionWithMutationValuesTx(ctx, tx, links.RecordRefCollectionCommand{IncidentID: incident.ID, SourceRecordID: source, ActorUserID: actor.ID, FieldKey: field, LinkType: links.LinkTypeReferencesRecord, AddRecordIDs: []uuid.UUID{target}, Now: now})
			return err
		})
	}

	requireUnavailable := func(err error, role links.EndpointRole, id uuid.UUID) {
		t.Helper()
		var unavailable *links.EndpointUnavailableError
		if !errors.As(err, &unavailable) || unavailable.Role != role || unavailable.RecordID != id {
			t.Fatalf("%s endpoint %s: want an unavailable endpoint, got %v", role, id, err)
		}
	}
	deletedValidation, deletedAddition := validate(deletedHost), add(deletedHost)
	var collection *links.CollectionValidationError
	if !errors.As(deletedValidation, &collection) || collection.Field != field || collection.ReasonCode != "invalid_value" {
		t.Fatalf("soft-deleted collection target: %v", deletedValidation)
	}
	for _, endpoint := range []uuid.UUID{mergedHost, mergedIdentity, deletedHost} {
		requireUnavailable(link(store, source, endpoint), links.EndpointDestination, endpoint)
		requireUnavailable(link(store, endpoint, source), links.EndpointSource, endpoint)
		if err := validate(endpoint); !reflect.DeepEqual(err, deletedValidation) {
			t.Fatalf("collection validation of %s: %v, want the soft-deleted error %v", endpoint, err, deletedValidation)
		}
		if err := add(endpoint); !reflect.DeepEqual(err, deletedAddition) {
			t.Fatalf("collection addition of %s: %v, want the soft-deleted error %v", endpoint, err, deletedAddition)
		}
	}
	for _, survivor := range []uuid.UUID{survivorHost, survivorIdentity} {
		if err := link(store, source, survivor); err != nil {
			t.Fatalf("link to survivor %s: %v", survivor, err)
		}
		if err := add(survivor); err != nil {
			t.Fatalf("collection addition of survivor %s: %v", survivor, err)
		}
	}

	if err := attempt(func(tx pgx.Tx) error {
		for id, want := range map[uuid.UUID]bool{mergedHost: true, mergedIdentity: true, survivorHost: false, survivorIdentity: false, deletedHost: false, source: false} {
			merged, err := store.IsMergedEndpointTx(ctx, tx, incident.ID, id)
			if err != nil || merged != want {
				t.Fatalf("merged endpoint %s: %v, %v; want %v", id, merged, err, want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	coordinator := links.NewCoordinatorStore()
	err := link(coordinator, source, survivorHost)
	var unavailable *links.EndpointUnavailableError
	if err == nil || errors.As(err, &unavailable) {
		t.Fatalf("coordinator store added a link: %v", err)
	}
}
