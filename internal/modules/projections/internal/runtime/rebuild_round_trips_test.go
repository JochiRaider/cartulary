package runtime_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	projectiontestsupport "github.com/JochiRaider/cartulary/internal/modules/projections/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

const (
	roundTripTimelineView = "cartulary.view.timeline.v2"
	roundTripEvidenceView = "cartulary.view.evidence.v1"
	roundTripPartyView    = "cartulary.view.parties.v1"
)

// TestIncidentRebuildRoundTripsAreBoundedByPages: an incident rebuild runs
// inside the import transaction (Core 01 REQ-01-641), so its round trips are
// set by provider pages, never by records. A set refresh of a view's records
// costs a fixed number of round trips too, skips records that are absent and
// writes exactly the rows the rebuild wrote.
func TestIncidentRebuildRoundTripsAreBoundedByPages(t *testing.T) {
	ctx := t.Context()
	harness := storesupport.StartStore(t, "projection-rebuild-round-trips")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "rebuild-round-trips@example.test", DisplayName: "Rebuild Round Trips"})
	runtime := projectiontestsupport.MustBuild(t, harness.DB)
	type roundTrips struct {
		rebuild int
		refresh map[string]int
	}
	measure := func(records int) roundTrips {
		t.Helper()
		incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, fmt.Sprintf("txn-rebuild-round-trips-%d", records), fmt.Sprintf("IR-ROUND-TRIPS-%d", records), "Rebuild round trips")
		seeded := seedRoundTripIncident(t, harness.DB, incident.ID, actor.ID, records)
		tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		counter := dbassert.CountRoundTrips(tx)
		if err := runtime.ImportRebuilder().RebuildImportedIncidentTx(ctx, counter, incident.ID); err != nil {
			t.Fatalf("rebuild %d-record incident: %v", records, err)
		}
		trips := roundTrips{rebuild: counter.RoundTrips(), refresh: map[string]int{}}
		for view, recordIDs := range seeded {
			rebuilt, err := runtime.RevisionLiveRecords().LoadRowsTx(ctx, tx, view, recordIDs)
			if err != nil || len(rebuilt) != len(recordIDs) {
				t.Fatalf("load rebuilt %s rows: %d of %d, %v", view, len(rebuilt), len(recordIDs), err)
			}
			viewCounter := dbassert.CountRoundTrips(tx)
			if err := runtime.RevisionRows().RefreshRowsTx(ctx, viewCounter, view, append(slices.Clone(recordIDs), uuid.New())); err != nil {
				t.Fatalf("refresh %s rows: %v", view, err)
			}
			trips.refresh[view] = viewCounter.RoundTrips()
			refreshed, err := runtime.RevisionLiveRecords().LoadRowsTx(ctx, tx, view, recordIDs)
			if err != nil {
				t.Fatalf("load refreshed %s rows: %v", view, err)
			}
			if !reflect.DeepEqual(rebuilt, refreshed) {
				t.Fatalf("%s rows: rebuilt %#v, refreshed %#v", view, rebuilt, refreshed)
			}
		}
		return trips
	}
	few, many := measure(2), measure(12)
	if few.rebuild != many.rebuild {
		t.Fatalf("incident rebuild round trips grow with records: %d for 2 records of each kind, %d for 12", few.rebuild, many.rebuild)
	}
	for _, view := range []string{roundTripTimelineView, roundTripEvidenceView, roundTripPartyView} {
		if few.refresh[view] == 0 || few.refresh[view] != many.refresh[view] {
			t.Fatalf("%s set refresh round trips grow with records: %d for 2 records, %d for 12", view, few.refresh[view], many.refresh[view])
		}
	}
}

// seedRoundTripIncident seeds records of each kind with every Timeline
// collection fact: an unresolved mention, a tag and attached Evidence.
func seedRoundTripIncident(t testing.TB, db dbport.DB, incidentID, actorID uuid.UUID, records int) map[string][]uuid.UUID {
	t.Helper()
	ctx := t.Context()
	seeded := map[string][]uuid.UUID{}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	for index := range records {
		timelineID, evidenceID, partyID := uuid.New(), uuid.New(), uuid.New()
		timelinetest.SeedTimelineRecordWithSourceText(t, db, incidentID, actorID, timelineID, fmt.Sprintf("round trip %d", index))
		envelopetest.SeedRecordEnvelope(t, db, incidentID, actorID, evidenceID, "evidence")
		exec(`INSERT INTO evidence (record_id, incident_id, title, lifecycle_state, upload_state) VALUES ($1, $2, $3, 'requested', 'pending')`,
			evidenceID, incidentID, fmt.Sprintf("Evidence %d", index))
		exec(`
INSERT INTO entity_mentions (
    source_record_id, entity_type, source_field_key, origin_kind, origin_locator,
    raw_text, normalized_text, resolution_status, ordinal, created_by_user_id
) VALUES ($1, 'host', 'timeline.host_refs', 'manual_entry', 'fixture', $2, $2, 'unresolved', 1, $3)
`, timelineID, fmt.Sprintf("host-%d", index), actorID)
		exec(`
INSERT INTO record_links (
    incident_id, src_record_id, dst_record_id, link_type, provenance,
    owner_user_id, created_by_user_id, decided_at
) VALUES ($1, $2, $3, 'attached_evidence', 'manual', $4, $4, now())
`, incidentID, timelineID, evidenceID, actorID)
		exec(`
INSERT INTO record_tags (incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id)
VALUES ($1, $2, 'Priority', 'priority', $3)
`, incidentID, timelineID, actorID)
		envelopetest.SeedRecordEnvelope(t, db, incidentID, actorID, partyID, "party")
		exec(`INSERT INTO parties (record_id, incident_id, display_name, party_kind) VALUES ($1, $2, $3, 'team')`,
			partyID, incidentID, fmt.Sprintf("Party %d", index))
		seeded[roundTripTimelineView] = append(seeded[roundTripTimelineView], timelineID)
		seeded[roundTripEvidenceView] = append(seeded[roundTripEvidenceView], evidenceID)
		seeded[roundTripPartyView] = append(seeded[roundTripPartyView], partyID)
	}
	return seeded
}
