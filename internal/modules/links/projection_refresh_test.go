package links_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	envelopetest "github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/testdeadline"
)

// recordingProjection records the records each write asks Projections to
// refresh.
type recordingProjection struct{ calls *[][]uuid.UUID }

func (p recordingProjection) RefreshLinkedRecordsTx(_ context.Context, _ pgx.Tx, _ uuid.UUID, ids []uuid.UUID) error {
	*p.calls = append(*p.calls, slices.Clone(ids))
	return nil
}

// testProjectionRefreshEndpoints shows that each link write refreshes the
// records its links join, each once and in canonical order, and that a write
// that changes no link refreshes nothing.
func testProjectionRefreshEndpoints(t *testing.T, db dbport.DB, incident, actor uuid.UUID) {
	ctx, cancel := testdeadline.Context(t)
	defer cancel()
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	var calls [][]uuid.UUID
	store, err := links.NewMutationStore(recordingProjection{calls: &calls}, hostidentity.NewSourceFacts())
	if err != nil {
		t.Fatal(err)
	}
	decisions := make([]uuid.UUID, 3)
	for index := range decisions {
		decisions[index] = uuid.New()
		envelopetest.SeedRecordEnvelope(t, db, incident, actor, decisions[index], "decision")
		if _, err := db.Exec(ctx, `INSERT INTO decisions(record_id,incident_id,summary,status,owner_user_id,decision_type,decided_at,rationale) VALUES($1,$2,'Refresh','approved',$3,'containment',$4,'Refresh rationale')`, decisions[index], incident, actor, now); err != nil {
			t.Fatal(err)
		}
	}
	a, b, c := decisions[0], decisions[1], decisions[2]
	source, x, y := uuid.New(), uuid.New(), uuid.New()
	entitytest.SeedHostRecord(t, db, incident, actor, source, "Refresh source", source.String(), "", "")
	for _, id := range []uuid.UUID{x, y} {
		envelopetest.SeedRecordEnvelope(t, db, incident, actor, id, "party")
		if _, err := db.Exec(ctx, `INSERT INTO parties(record_id,incident_id,display_name,party_kind) VALUES($1,$2,'Refresh target','organization')`, id, incident); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	expect := func(t *testing.T, write string, err error, want ...uuid.UUID) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", write, err)
		}
		got := calls
		calls = nil
		if len(want) == 0 {
			if len(got) != 0 {
				t.Fatalf("%s refreshed %v, want nothing", write, got)
			}
			return
		}
		slices.SortFunc(want, func(left, right uuid.UUID) int { return strings.Compare(left.String(), right.String()) })
		if len(got) != 1 || !slices.Equal(got[0], want) {
			t.Fatalf("%s refreshed %v, want one refresh of %v", write, got, want)
		}
	}
	upsert := links.UpsertLinkCommand{IncidentID: incident, SrcRecordID: a, DstRecordID: b, LinkType: vocabulary.LinkTypeReferencesRecord, Provenance: vocabulary.LinkProvenanceManual, OwnerUserID: actor, Now: now}
	_, err = store.UpsertLinkCommandTx(ctx, tx, upsert)
	expect(t, "upsert create", err, a, b)
	_, err = store.UpsertLinkCommandTx(ctx, tx, upsert)
	expect(t, "upsert no-op", err)
	_, _, err = store.TombstoneActiveLinkCommandTx(ctx, tx, links.TombstoneActiveLinkCommand{IncidentID: incident, SrcRecordID: a, DstRecordID: b, LinkType: vocabulary.LinkTypeReferencesRecord, ActorUserID: actor, Now: now})
	expect(t, "tombstone", err, a, b)
	_, found, err := store.TombstoneActiveLinkCommandTx(ctx, tx, links.TombstoneActiveLinkCommand{IncidentID: incident, SrcRecordID: a, DstRecordID: b, LinkType: vocabulary.LinkTypeReferencesRecord, ActorUserID: actor, Now: now})
	if found {
		t.Fatal("second tombstone found an active link")
	}
	expect(t, "tombstone of nothing", err)
	_, err = store.InsertSupersedesCommandTx(ctx, tx, links.InsertSupersedesCommand{IncidentID: incident, ReplacementRecordID: c, SupersededRecordID: a, OwnerUserID: actor, Now: now})
	expect(t, "supersedes", err, a, c)

	sync := func(target *uuid.UUID) error {
		_, err := store.SyncFieldReferenceTx(ctx, tx, links.SyncFieldReferenceCommand{IncidentID: incident, SrcRecordID: a, TargetID: target, FieldKey: "fixture.refresh_ref", LinkType: vocabulary.LinkTypeReferencesRecord, ActorUserID: actor, Now: now})
		return err
	}
	expect(t, "field reference set", sync(&b), a, b)
	expect(t, "field reference kept", sync(&b))
	expect(t, "field reference replaced", sync(&c), a, b, c)
	expect(t, "field reference cleared", sync(nil), a, c)
	expect(t, "field reference already clear", sync(nil))

	collection := func(actions ...links.ReferenceAction) error {
		_, err := store.ApplyReferenceCollectionTx(ctx, tx, links.ReferenceCollectionCommand{IncidentID: incident, SourceRecordID: source, ActorUserID: actor, FieldKey: "fixture.refresh_refs", LinkType: vocabulary.LinkTypeReferencesRecord, ExpectedTargetType: "party", Actions: actions, Now: now})
		return err
	}
	expect(t, "collection additions", collection(links.AddReference(y), links.AddReference(x), links.AddReference(y)), source, x, y)
	expect(t, "collection duplicate addition", collection(links.AddReference(x)))
	expect(t, "collection removal", collection(links.RemoveReference(y)), source, y)
	_, err = store.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{IncidentID: incident, RecordID: source, ActorUserID: actor, FieldKey: "fixture.refresh_tags", Actions: []links.TagAction{links.AddTag(links.TagText{RawText: "Refresh", NormalizedText: "refresh"})}, Now: now})
	expect(t, "tag collection", err)
}
