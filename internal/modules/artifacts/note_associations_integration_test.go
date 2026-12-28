package artifacts_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/workbookassembly"
	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

type associationEvidenceRows interface {
	LoadEvidenceTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error)
	RefreshEvidenceTx(context.Context, pgx.Tx, uuid.UUID) error
}

type associationTestRows struct {
	associationEvidenceRows
}

func (associationTestRows) LabelTx(_ context.Context, _ pgx.Tx, r recordenvelope.Envelope) (string, error) {
	return r.RecordType + " " + r.RecordID.String(), nil
}

// Receipt reads must use the admitted transaction. A second pool checkout can
// deadlock when concurrent callers hold all connections awaiting the same key.
type associationConnectionObserver struct {
	dbport.DB
	active  atomic.Int32
	escaped atomic.Int32
}

func (db *associationConnectionObserver) QueryRow(ctx context.Context, query string, args ...any) pgx.Row {
	if db.active.Load() > 0 {
		db.escaped.Add(1)
	}
	return db.DB.QueryRow(ctx, query, args...)
}
func (db *associationConnectionObserver) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	tx, err := db.DB.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	db.active.Add(1)
	return &associationObservedTx{Tx: tx, owner: db}, nil
}

type associationObservedTx struct {
	pgx.Tx
	owner   *associationConnectionObserver
	release sync.Once
}

func (tx *associationObservedTx) Commit(ctx context.Context) error {
	defer tx.release.Do(func() { tx.owner.active.Add(-1) })
	return tx.Tx.Commit(ctx)
}
func (tx *associationObservedTx) Rollback(ctx context.Context) error {
	defer tx.release.Do(func() { tx.owner.active.Add(-1) })
	return tx.Tx.Rollback(ctx)
}

func TestNoteAssociationResource(t *testing.T) {
	t.Run("contextual source deletion admission", exerciseContextualNoteSourceLock)
	t.Run("contextual writers share source", exerciseContextualNoteWriterOverlap)
	ctx := context.Background()
	h := storesupport.StartStore(t, "note-association-resource")
	actor := authstoretest.SeedActor(t, h.DB, authstoretest.ActorAttributes{Email: "note-association@example.test", DisplayName: "Notes owner"})
	incident := storesupport.CreateIncidentInStore(t, h.DB, actor, "association-incident", "IR-NOTE-ASSOCIATION", "Associations")
	observedDB := &associationConnectionObserver{DB: h.DB}
	t.Cleanup(func() {
		if escaped := observedDB.escaped.Load(); escaped != 0 {
			t.Errorf("%d pool reads escaped an open mutation transaction", escaped)
		}
	})
	f, err := workbookassembly.NewArtifactMutationContribution(observedDB, conflicttest.NewCodec("associations"), revisionsupport.MustAppender(t), revisionsupport.MustConflictFieldResolver(t), workbooksupport.ArtifactProjectionRows(h.DB), workbooksupport.LinkProjectionRows(h.DB), collaborationsupport.NewRecordChangedAppender())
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
	now := time.Now().UTC()
	source := seedLinkedNoteSource(t, h, incident.ID, actor.ID, "host", now)
	note, err := f.CreateContextualNote(ctx, artifacts.ContextualNoteCreateCommand{ActorUserID: actor.ID, SourceRecordID: source, Admission: mustArtifactContextualNoteAdmission(t, "association-note", map[string]any{"note.title": "Associated note"}, nil), RequestID: "create-note", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	list := func(kind artifacts.NoteAssociationKind, noteID uuid.UUID, limit int, before *time.Time, id uuid.UUID) artifacts.NoteAssociationPage {
		t.Helper()
		p, err := o.List(ctx, artifacts.NoteAssociationRead{ActorUserID: actor.ID, IncidentID: incident.ID, NoteID: noteID, Kind: kind, Limit: limit, BeforeTime: before, BeforeID: id})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	command := func(kind artifacts.NoteAssociationKind, version int64, txn string, actions ...map[string]any) artifacts.NoteAssociationCommand {
		t.Helper()
		data, _ := json.Marshal(map[string]any{"kind": kind, "base_row_version": version, "client_txn_id": txn, "actions": actions})
		a, err := artifacts.AdmitNoteAssociations(testMembers(string(data)))
		if err != nil {
			t.Fatal(err)
		}
		return artifacts.NoteAssociationCommand{ActorUserID: actor.ID, IncidentID: incident.ID, NoteID: note.RecordID, Admission: a, RequestID: txn, Now: now.Add(time.Minute)}
	}
	add := func(id uuid.UUID) map[string]any {
		return map[string]any{"op": "add", "counterpart_record_id": id.String()}
	}
	remove := func(ref string) map[string]any { return map[string]any{"op": "remove", "item_ref": ref} }
	page := list(artifacts.NoteAssociationSource, note.RecordID, 100, nil, uuid.Nil)
	if len(page.Items) != 1 || page.Items[0].CounterpartID != source || page.Items[0].Direction != "incoming" {
		t.Fatalf("existing contextual source missing: %#v", page)
	}
	originalRef := page.Items[0].ItemRef
	noop := command(artifacts.NoteAssociationSource, 1, "duplicate-source", add(source))
	result, err := o.Apply(ctx, noop)
	if err != nil {
		t.Fatal(err)
	}
	if result.ChangeSetID != nil || result.RowVersion != 1 {
		t.Fatalf("duplicate add changed record: %#v", result)
	}
	for i := 0; i < 2; i++ {
		sourceID := seedLinkedNoteSource(t, h, incident.ID, actor.ID, "identity", now)
		result, err = o.Apply(ctx, command(artifacts.NoteAssociationSource, result.RowVersion, fmt.Sprintf("add-source-%d", i), add(sourceID)))
		if err != nil {
			t.Fatal(err)
		}
	}
	replay, err := o.Apply(ctx, noop)
	if err != nil || replay.Outcome != artifacts.MutationOutcomeReplayed || replay.RowVersion != 1 {
		t.Fatalf("no-op replay lost original receipt: %#v %v", replay, err)
	}
	page = list(artifacts.NoteAssociationSource, note.RecordID, 1, nil, uuid.Nil)
	seen := map[string]bool{}
	for {
		for _, item := range page.Items {
			if seen[item.ItemRef] {
				t.Fatal("duplicate pagination item")
			}
			seen[item.ItemRef] = true
		}
		if !page.HasMore {
			break
		}
		stamp := page.LastTime
		page = list(artifacts.NoteAssociationSource, note.RecordID, 1, &stamp, page.LastID)
	}
	if len(seen) != 3 {
		t.Fatalf("paged %d associations", len(seen))
	}
	before := result.RowVersion
	unknownLink := uuid.New()
	// A removal whose association is missing, when the actions are checked
	// or when the second of two removals runs, is invalid input rather than
	// a failed read.
	for name, actions := range map[string][]map[string]any{
		"unknown association": {remove(base64.RawURLEncoding.EncodeToString(unknownLink[:]))},
		"duplicate removal":   {remove(originalRef), remove(originalRef)},
	} {
		var invalid *artifacts.ValidationError
		if _, err = o.Apply(ctx, command(artifacts.NoteAssociationSource, before, "atomic-invalid", actions...)); !errors.As(err, &invalid) || invalid.Field != "actions" {
			t.Fatalf("%s error = %v, want an actions validation error", name, err)
		}
	}
	page = list(artifacts.NoteAssociationSource, note.RecordID, 100, nil, uuid.Nil)
	if page.RowVersion != before || len(page.Items) != 3 {
		t.Fatal("rejected request partially committed")
	}
	if _, err = o.Apply(ctx, command(artifacts.NoteAssociationSource, before, "self-link", add(note.RecordID))); err == nil {
		t.Fatal("self link accepted")
	}
	evidence := seedLinkedNoteSource(t, h, incident.ID, actor.ID, "evidence", now)
	if _, err := h.DB.Exec(ctx, `INSERT INTO evidence(record_id,incident_id,title) VALUES($1,$2,'Associated evidence')`, evidence, incident.ID); err != nil {
		t.Fatal(err)
	}
	evidenceTx, err := h.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = evidenceTx.Rollback(ctx) }()
	if err := workbooksupport.EvidenceProjectionRows(h.DB).RefreshEvidenceTx(ctx, evidenceTx, evidence); err != nil {
		t.Fatal(err)
	}
	if err := evidenceTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	result, err = o.Apply(ctx, command(artifacts.NoteAssociationEvidence, before, "attach-evidence", add(evidence)))
	if err != nil {
		t.Fatal(err)
	}
	page = list(artifacts.NoteAssociationEvidence, note.RecordID, 100, nil, uuid.Nil)
	if len(page.Items) != 1 || page.Items[0].Direction != "outgoing" {
		t.Fatal("missing outgoing evidence")
	}
	second, err := f.CreateContextualNote(ctx, artifacts.ContextualNoteCreateCommand{ActorUserID: actor.ID, SourceRecordID: source, Admission: mustArtifactContextualNoteAdmission(t, "association-second-note", map[string]any{"note.title": "Second note"}, nil), RequestID: "create-second", Now: now})
	if err != nil {
		t.Fatal(err)
	}
	result, err = o.Apply(ctx, command(artifacts.NoteAssociationRelatedNote, result.RowVersion, "related-note", add(second.RecordID)))
	if err != nil {
		t.Fatal(err)
	}
	outgoing := list(artifacts.NoteAssociationRelatedNote, note.RecordID, 100, nil, uuid.Nil)
	if len(outgoing.Items) != 1 || outgoing.Items[0].Direction != "outgoing" || outgoing.Items[0].CounterpartID != second.RecordID {
		t.Fatalf("outgoing related Note: %#v", outgoing)
	}
	// Core 01 REQ-01-675: a related-note read lists the Note's outgoing
	// references only; the record-reference read lists the citing Note.
	cited := list(artifacts.NoteAssociationRelatedNote, second.RecordID, 100, nil, uuid.Nil)
	if len(cited.Items) != 0 || cited.HasMore {
		t.Fatalf("cited Note listed an incoming reference: %#v", cited)
	}
	c := command(artifacts.NoteAssociationRelatedNote, cited.RowVersion, "incoming-remove", remove(outgoing.Items[0].ItemRef))
	c.NoteID = second.RecordID
	if _, err = o.Apply(ctx, c); err == nil {
		t.Fatal("incoming reference mutated from target Note")
	}
	if _, err = o.Apply(ctx, command(artifacts.NoteAssociationSource, 1, "stale-edit", add(source))); err == nil {
		t.Fatal("stale version accepted")
	}

	foreignIncident := storesupport.CreateIncidentInStore(t, h.DB, actor, "association-foreign", "IR-NOTE-FOREIGN", "Foreign")
	foreign := seedLinkedNoteSource(t, h, foreignIncident.ID, actor.ID, "host", now)
	deleted := seedLinkedNoteSource(t, h, incident.ID, actor.ID, "host", now)
	if _, err := h.DB.Exec(ctx, `UPDATE records SET deleted_at=$2,deleted_by_user_id=$3 WHERE record_id=$1`, deleted, now, actor.ID); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []struct {
		kind artifacts.NoteAssociationKind
		id   uuid.UUID
	}{{artifacts.NoteAssociationSource, foreign}, {artifacts.NoteAssociationSource, deleted}, {artifacts.NoteAssociationEvidence, source}, {artifacts.NoteAssociationRelatedNote, source}, {artifacts.NoteAssociationSource, uuid.New()}} {
		if _, err := o.Apply(ctx, command(invalid.kind, result.RowVersion, "invalid-"+invalid.id.String(), add(invalid.id))); err == nil {
			t.Fatalf("invalid counterpart accepted: %#v", invalid)
		}
	}
	if _, err := o.Apply(ctx, command(artifacts.NoteAssociationSource, result.RowVersion, "duplicate-source", add(source))); !errors.Is(err, artifacts.ErrClientTxnConflict) {
		t.Fatalf("divergent replay: %v", err)
	}
	workbooksupport.RequireLinksPortableRoundTrip(t, h.DB, incident.ID, actor.ID)
	projectionTx, err := h.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = projectionTx.Rollback(ctx) }()
	if err := workbooksupport.ArtifactProjectionRows(h.DB).RefreshArtifactTx(ctx, projectionTx, note.RecordID); err != nil {
		t.Fatal(err)
	}
	rebuilt, err := workbooksupport.ArtifactProjectionRows(h.DB).LoadArtifactTx(ctx, projectionTx, artifacts.NotesViewSchemaID, note.RecordID)
	if err != nil {
		t.Fatal(err)
	}
	expectedJSON, _ := json.Marshal(result.Row)
	rebuiltJSON, _ := json.Marshal(rebuilt)
	if !bytes.Equal(expectedJSON, rebuiltJSON) {
		t.Fatalf("projection rebuild changed Note: %s -> %s", expectedJSON, rebuiltJSON)
	}
	if err := projectionTx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	concurrent := command(artifacts.NoteAssociationSource, result.RowVersion, "concurrent-replay", add(source))
	type outcome struct {
		result artifacts.MutationResult
		err    error
	}
	outcomes := make(chan outcome, 2)
	for i := 0; i < 2; i++ {
		go func() { r, e := o.Apply(ctx, concurrent); outcomes <- outcome{r, e} }()
	}
	first, secondResult := <-outcomes, <-outcomes
	if first.err != nil || secondResult.err != nil || first.result.RowVersion != secondResult.result.RowVersion || first.result.Outcome == secondResult.result.Outcome {
		t.Fatalf("concurrent exact replay: %#v %#v", first, secondResult)
	}
	// Core 01: a duplicate add is a successful no-op that preserves the
	// existing provenance, which an add itself never sets. A counterpart that
	// is deleted since is refused before any link command runs, and an absent
	// association is created as a manual link with one history entry.
	t.Run("an add keeps an existing association", func(t *testing.T) {
		host := seedLinkedNoteSource(t, h, incident.ID, actor.ID, "host", now)
		kept, err := f.CreateContextualNote(ctx, artifacts.ContextualNoteCreateCommand{ActorUserID: actor.ID, SourceRecordID: host, Admission: mustArtifactContextualNoteAdmission(t, "association-kept-note", map[string]any{"note.title": "Kept associations"}, nil), RequestID: "create-kept-note", Now: now})
		if err != nil {
			t.Fatal(err)
		}
		imported, fresh := seedLinkedNoteSource(t, h, incident.ID, actor.ID, "identity", now), seedLinkedNoteSource(t, h, incident.ID, actor.ID, "host", now)
		importedLink := uuid.New()
		linktest.SeedRecordLink(t, h.DB, incident.ID, actor.ID, importedLink, imported, kept.RecordID, vocabulary.LinkTypeReferencesArtifact.String(), vocabulary.LinkProvenanceImport.String(), nil)
		state := func() string {
			t.Helper()
			var linkRows, history string
			if err := h.DB.QueryRow(ctx, `SELECT coalesce(jsonb_agg(to_jsonb(l) ORDER BY record_link_id),'[]')::text FROM record_links l WHERE dst_record_id=$1`, kept.RecordID).Scan(&linkRows); err != nil {
				t.Fatal(err)
			}
			if err := h.DB.QueryRow(ctx, `SELECT count(*)::text FROM change_set_mutations m JOIN change_sets c USING (change_set_id) WHERE c.incident_id=$1`, incident.ID).Scan(&history); err != nil {
				t.Fatal(err)
			}
			return linkRows + history
		}
		apply := func(txn string, version int64, counterpart uuid.UUID) (artifacts.MutationResult, error) {
			c := command(artifacts.NoteAssociationSource, version, txn, add(counterpart))
			c.NoteID = kept.RecordID
			return o.Apply(ctx, c)
		}
		before := state()
		unchanged, err := apply("keep-imported", 1, imported)
		if err != nil || unchanged.ChangeSetID != nil || unchanged.RowVersion != 1 {
			t.Fatalf("add of an existing association = %#v, %v; want a no-op", unchanged, err)
		}
		if state() != before {
			t.Fatal("add of an existing association changed its link or wrote history")
		}
		if _, err := h.DB.Exec(ctx, `UPDATE records SET deleted_at=$2,deleted_by_user_id=$3 WHERE record_id=$1`, imported, now, actor.ID); err != nil {
			t.Fatal(err)
		}
		var invalid *artifacts.ValidationError
		if _, err := apply("keep-deleted", 1, imported); !errors.As(err, &invalid) || invalid.Field != "actions" || invalid.ReasonCode != mutationreason.InvalidValue {
			t.Fatalf("add naming a deleted counterpart = %v, want an actions validation error", err)
		}
		if state() != before {
			t.Fatal("refused add changed an association")
		}
		created, err := apply("keep-fresh", 1, fresh)
		if err != nil || created.ChangeSetID == nil || created.RowVersion != 2 {
			t.Fatalf("add of an absent association = %#v, %v", created, err)
		}
		var provenance, owner string
		var entries int
		if err := h.DB.QueryRow(ctx, `SELECT l.provenance, l.owner_user_id::text, (SELECT count(*) FROM change_set_mutations m WHERE m.change_set_id=$3 AND m.target_kind='record_link' AND m.target_id=l.record_link_id::text AND m.operation_kind='create') FROM record_links l WHERE l.src_record_id=$1 AND l.dst_record_id=$2 AND l.field_key IS NULL AND l.deleted_at IS NULL`, fresh, kept.RecordID, *created.ChangeSetID).Scan(&provenance, &owner, &entries); err != nil {
			t.Fatal(err)
		}
		if provenance != vocabulary.LinkProvenanceManual.String() || owner != actor.ID.String() || entries != 1 {
			t.Fatalf("created association provenance=%s owner=%s create entries=%d", provenance, owner, entries)
		}
	})
	if _, err := h.DB.Exec(ctx, `UPDATE incident_memberships SET role='viewer' WHERE incident_id=$1 AND user_id=$2`, incident.ID, actor.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := o.Apply(ctx, command(artifacts.NoteAssociationSource, result.RowVersion, "viewer-edit", add(source))); !admission.IsDenied(err, admission.DenialInsufficientRole) {
		t.Fatalf("viewer mutation: %v", err)
	}
	if len(list(artifacts.NoteAssociationSource, note.RecordID, 100, nil, uuid.Nil).Items) != 3 {
		t.Fatal("read-only role lost associations")
	}
	if _, err := h.DB.Exec(ctx, `UPDATE incident_memberships SET role='admin' WHERE incident_id=$1 AND user_id=$2`, incident.ID, actor.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = h.DB.Exec(ctx, `UPDATE incidents SET status='closed',closed_at=now() WHERE id=$1`, incident.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = o.Apply(ctx, command(artifacts.NoteAssociationSource, result.RowVersion, "closed-edit", add(source))); !admission.IsDenied(err, admission.DenialIncidentClosed) {
		t.Fatalf("closed incident mutation: %v", err)
	}
	if len(list(artifacts.NoteAssociationSource, note.RecordID, 100, nil, uuid.Nil).Items) != 3 {
		t.Fatal("closed incident lost readable associations")
	}
	if replay, err := o.Apply(ctx, noop); err != nil || replay.Outcome != artifacts.MutationOutcomeReplayed || replay.RowVersion != 1 {
		t.Fatalf("closed incident exact receipt replay: %#v %v", replay, err)
	}
	if _, err := h.DB.Exec(ctx, `DELETE FROM incident_memberships WHERE incident_id=$1 AND user_id=$2`, incident.ID, actor.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := o.List(ctx, artifacts.NoteAssociationRead{ActorUserID: actor.ID, IncidentID: incident.ID, NoteID: note.RecordID, Kind: artifacts.NoteAssociationSource, Limit: 1}); !admission.IsDenied(err, admission.DenialNotVisible) {
		t.Fatalf("revoked page read: %v", err)
	}
	t.Run("paging counts only eligible counterparts", func(t *testing.T) {
		pagingIncident := storesupport.CreateIncidentInStore(t, h.DB, actor, "association-paging", "IR-NOTE-PAGING", "Paging")
		createArtifact := func(view, txn string, fields map[string]any) uuid.UUID {
			t.Helper()
			created, err := f.Create(ctx, artifacts.CreateCommand{ActorUserID: actor.ID, IncidentID: pagingIncident.ID, Admission: mustArtifactCreateAdmission(t, view, txn, fields, nil), RequestID: txn, Now: now})
			if err != nil {
				t.Fatal(err)
			}
			return created.RecordID
		}
		current := createArtifact(artifacts.NotesViewSchemaID, "paging-note", artifactTextValues("note.title", "Paging note"))
		related := createArtifact(artifacts.NotesViewSchemaID, "paging-related", artifactTextValues("note.title", "Related note"))
		lesson := createArtifact(artifacts.LessonViewSchemaID, "paging-lesson", artifactTextValues("lesson.summary", "Wrong subtype"))
		type linkFixture struct {
			recordID uuid.UUID
			linkID   uuid.UUID
			stamp    time.Time
			deleted  bool
		}
		fixtures := []linkFixture{{recordID: related}, {recordID: lesson}}
		for _, entry := range []struct {
			kind    string
			deleted bool
		}{{"task_request", false}, {"identity", false}, {"host", true}, {"host", false}, {"task_request", false}, {"host", true}} {
			fixtures = append(fixtures, linkFixture{recordID: seedLinkedNoteSource(t, h, pagingIncident.ID, actor.ID, entry.kind, now), deleted: entry.deleted})
		}
		for index := range fixtures {
			fixture := &fixtures[index]
			fixture.stamp = now.Truncate(time.Microsecond).Add(time.Duration(index) * time.Minute)
			tx, err := h.DB.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			// The two Artifact fixtures are related-note candidates, which the
			// Note holds as outgoing references; the rest cite the Note as sources.
			src, dst := fixture.recordID, current
			if index < 2 {
				src, dst = current, fixture.recordID
			}
			linked, err := linkStore.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{IncidentID: pagingIncident.ID, SrcRecordID: src, DstRecordID: dst, LinkType: vocabulary.LinkTypeReferencesArtifact, Provenance: vocabulary.LinkProvenanceManual, OwnerUserID: actor.ID, Now: fixture.stamp})
			if err != nil {
				t.Fatal(err)
			}
			fixture.linkID = linked.RecordLinkID
			if fixture.deleted {
				if _, err := tx.Exec(ctx, `UPDATE records SET deleted_at=$2,deleted_by_user_id=$3 WHERE record_id=$1`, fixture.recordID, now, actor.ID); err != nil {
					t.Fatal(err)
				}
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
		}
		read := artifacts.NoteAssociationRead{ActorUserID: actor.ID, IncidentID: pagingIncident.ID, NoteID: current, Kind: artifacts.NoteAssociationSource, Limit: 1}
		for index, want := range []linkFixture{fixtures[5], fixtures[3]} {
			page, err := o.List(ctx, read)
			if err != nil {
				t.Fatal(err)
			}
			if page.NoteID != current || page.RowVersion != 1 || len(page.Items) != 1 || page.Items[0].CounterpartID != want.recordID || page.Items[0].Direction != "incoming" || page.HasMore != (index == 0) || page.LastID != want.linkID || !page.LastTime.Equal(want.stamp) {
				t.Fatalf("eligible page %d: %#v, want counterpart %s and position %s", index, page, want.recordID, want.linkID)
			}
			stamp := page.LastTime
			read.BeforeTime, read.BeforeID = &stamp, page.LastID
		}
		read.BeforeTime, read.BeforeID, read.Kind = nil, uuid.Nil, artifacts.NoteAssociationRelatedNote
		page, err := o.List(ctx, read)
		if err != nil || len(page.Items) != 1 || page.Items[0].CounterpartID != related || page.HasMore || page.LastID != fixtures[0].linkID {
			t.Fatalf("related Note subtype page: %#v, %v", page, err)
		}
		for _, index := range []int{3, 5} {
			if _, err := h.DB.Exec(ctx, `UPDATE records SET deleted_at=$2,deleted_by_user_id=$3 WHERE record_id=$1`, fixtures[index].recordID, now, actor.ID); err != nil {
				t.Fatal(err)
			}
		}
		read.Kind = artifacts.NoteAssociationSource
		page, err = o.List(ctx, read)
		if err != nil || len(page.Items) != 0 || page.HasMore || page.LastID != uuid.Nil || !page.LastTime.IsZero() {
			t.Fatalf("all-excluded page must be empty and terminal: %#v, %v", page, err)
		}
	})
}
