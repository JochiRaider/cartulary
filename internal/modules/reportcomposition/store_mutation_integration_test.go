package reportcomposition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// storeFixture is a user and two incidents seeded for store tests.
type storeFixture struct {
	now             time.Time
	userID          uuid.UUID
	incidentID      uuid.UUID
	otherIncidentID uuid.UUID
}

func seedStoreFixture(t testing.TB, ctx context.Context, db *pgtest.RollbackDB, key string) storeFixture {
	t.Helper()
	fixture := storeFixture{
		now:             time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC),
		userID:          uuid.New(),
		incidentID:      uuid.New(),
		otherIncidentID: uuid.New(),
	}
	if _, err := db.Exec(ctx, `
INSERT INTO users (id, email, display_name, password_hash, mfa_required, is_active, is_deployment_admin, created_at, updated_at)
VALUES ($1, $2, 'Deck Owner', 'hash', false, true, false, $3, $3)
`, fixture.userID, key+"@example.test", fixture.now); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	for _, incident := range []struct {
		id  uuid.UUID
		key string
	}{{fixture.incidentID, "IR-" + key}, {fixture.otherIncidentID, "IR-" + key + "-OTHER"}} {
		if _, err := db.Exec(ctx, `
INSERT INTO incidents (id, incident_key, incident_key_canonical, title, status, created_by_user_id, updated_by_user_id, created_at, updated_at)
VALUES ($1, $2, $2, $3, 'active', $4, $4, $5, $5)
`, incident.id, incident.key, incident.key+" title", fixture.userID, fixture.now); err != nil {
			t.Fatalf("seed incident %s: %v", incident.key, err)
		}
	}
	return fixture
}

// recordingIntents records the events a store announces.
type recordingIntents struct{ intents []ResourceIntent }

func (r *recordingIntents) AppendResourceIntentTx(_ context.Context, tx pgx.Tx, intent ResourceIntent) error {
	if tx == nil {
		return errors.New("an event outside the change's transaction")
	}
	r.intents = append(r.intents, intent)
	return nil
}

func (r *recordingIntents) reasons() []string {
	reasons := make([]string, 0, len(r.intents))
	for _, intent := range r.intents {
		var payload map[string]any
		if err := json.Unmarshal(intent.CanonicalPayload, &payload); err != nil {
			panic(err)
		}
		reasons = append(reasons, payload["change_kind"].(string)+"/"+payload["reason_code"].(string))
	}
	return reasons
}

func mustDecode[T any](t *testing.T, body string, decode func(requestBody) (T, error)) T {
	t.Helper()
	request, err := decodeBody(testMembers(body), decode)
	if err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	return request
}

// REQ-RC-033 and Core 01 REQ-01-704: receipts of save and retire are scoped
// by the deck, so the route incident must own the deck before a receipt is
// read. Through any other incident the same request finds no deck, learns
// nothing of the committed result and changes nothing. An exact replay
// returns the committed response before any current-state check and
// announces nothing (REQ-RC-140).
func TestCompositionReceiptsReplayOnlyThroughOwningIncident_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-receipt-incident")
	ctx := context.Background()
	fixture := seedStoreFixture(t, ctx, db, "DECK-RECEIPT")
	intents := &recordingIntents{}
	store := newCompositionStore(db, intents, nil)
	owning, other, actor, now := fixture.incidentID, fixture.otherIncidentID, fixture.userID, fixture.now

	create := mustDecode(t, `{"client_txn_id":"receipt-create","title":"Receipts"}`, decodeCreateRequest)
	created, err := store.createDeck(ctx, owning, actor, create, now)
	if err != nil || created.status != http.StatusCreated {
		t.Fatalf("create = %#v, %v", created, err)
	}
	compositionID := created.payload.(resourceView).CompositionID
	rename := mustDecode(t, `{"client_txn_id":"receipt-rename","base_draft_version":1,"title":"Renamed"}`, decodeSaveRequest)
	save := mustDecode(t, `{"client_txn_id":"receipt-save","base_draft_version":2,"document":`+testFullDeckJSON+`}`, decodeSaveRequest)
	changedSave := mustDecode(t, `{"client_txn_id":"receipt-save","base_draft_version":9,"title":"Other"}`, decodeSaveRequest)
	retire := mustDecode(t, `{"client_txn_id":"receipt-retire","base_draft_version":3}`, decodeRetireRequest)

	type operation struct {
		name string
		run  func(incidentID uuid.UUID) (mutationResult, error)
	}
	operations := []operation{
		{"rename", func(incidentID uuid.UUID) (mutationResult, error) {
			return store.saveDeck(ctx, incidentID, compositionID, actor, rename, now.Add(time.Minute))
		}},
		{"save", func(incidentID uuid.UUID) (mutationResult, error) {
			return store.saveDeck(ctx, incidentID, compositionID, actor, save, now.Add(2*time.Minute))
		}},
		{"retire", func(incidentID uuid.UUID) (mutationResult, error) {
			return store.retireDeck(ctx, incidentID, compositionID, actor, retire, now.Add(3*time.Minute))
		}},
	}
	// The database is shared with other units, so each count covers only
	// this test's actor and incidents.
	state := func() string {
		t.Helper()
		var snapshot string
		if err := db.QueryRow(ctx, `
SELECT jsonb_build_object(
    'receipts', (SELECT count(*) FROM route_idempotency WHERE actor_user_id = $2),
    'decks', (SELECT count(*) FROM report_compositions WHERE incident_id IN ($3, $4)),
    'resource', (SELECT to_jsonb(c) FROM report_compositions c WHERE composition_id = $1)
)::text`, compositionID, actor, owning, other).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot + " events=" + string(mustJSON(t, intents.reasons()))
	}
	encoded := func(result mutationResult) string {
		t.Helper()
		return string(routeEncoded(t, result.payload))
	}
	committed := map[string]mutationResult{}
	requireBound := func(op operation) {
		t.Helper()
		before := state()
		if _, err := op.run(other); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s through another incident: err = %v, want ErrNotFound", op.name, err)
		}
		if after := state(); after != before {
			t.Fatalf("%s through another incident changed state:\n%s\n%s", op.name, before, after)
		}
		replay, err := op.run(owning)
		if err != nil || replay.status != committed[op.name].status || encoded(replay) != encoded(committed[op.name]) {
			t.Fatalf("%s replay through the owning incident = %#v, %v", op.name, replay, err)
		}
		if after := state(); after != before {
			t.Fatalf("%s replay changed state:\n%s\n%s", op.name, before, after)
		}
	}
	for _, op := range operations {
		before := state()
		result, err := op.run(owning)
		if err != nil || state() == before {
			t.Fatalf("%s: %#v, %v", op.name, result, err)
		}
		committed[op.name] = result
		requireBound(op)
	}
	// Each change announced itself once, in order (REQ-RC-140).
	if got, want := intents.reasons(), []string{"invalidate/created", "invalidate/renamed", "invalidate/saved", "remove/soft_deleted"}; !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for index, intent := range intents.intents {
		if intent.IncidentID != owning || intent.SourceIdentity != ResourceKind+":"+compositionID.String() {
			t.Fatalf("event %d = %#v", index, intent)
		}
	}
	// Retirement does not end replay through the owning incident, nor open
	// it to another one.
	for _, op := range operations {
		requireBound(op)
	}
	// A changed request under a committed key is a conflict only where the
	// deck is visible; elsewhere it is the same not-found.
	if _, err := store.saveDeck(ctx, other, compositionID, actor, changedSave, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("changed save through another incident: %v", err)
	}
	if _, err := store.saveDeck(ctx, owning, compositionID, actor, changedSave, now); !errors.Is(err, authn.ErrClientTxnConflict) {
		t.Fatalf("changed save through the owning incident: %v", err)
	}
	// A fresh save of the retired deck is refused as retired, ahead of its
	// stale base (Table 6-A2).
	fresh := mustDecode(t, `{"client_txn_id":"receipt-after-retire","base_draft_version":1,"title":"Late"}`, decodeSaveRequest)
	if _, err := store.saveDeck(ctx, owning, compositionID, actor, fresh, now); !errors.Is(err, errResourceRetired) {
		t.Fatalf("save of a retired deck: %v", err)
	}
	// A committed create replays through its incident only: the create's
	// receipt is scoped by the incident.
	before := state()
	if replay, err := store.createDeck(ctx, owning, actor, create, now.Add(time.Hour)); err != nil || encoded(replay) != encoded(created) {
		t.Fatalf("create replay = %#v, %v", replay, err)
	}
	if after := state(); after != before {
		t.Fatalf("create replay changed state:\n%s\n%s", before, after)
	}
}

// REQ-RC-042: a create or save acknowledges the document storage holds, not
// the bytes it computed. A trigger stands in for any storage-layer
// alteration of the persisted bytes, the digest or both; each one fails the
// request with composition_digest_mismatch and nothing is kept: no deck, no
// change, no receipt and no event. Storage refuses the first two itself, and
// refuses them from any other writer too.
func TestCompositionSaveVerifiesPersistedDocument_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-save-persisted")
	ctx := context.Background()
	fixture := seedStoreFixture(t, ctx, db, "DECK-PERSISTED")
	intents := &recordingIntents{}
	store := newCompositionStore(db, intents, nil)
	owning, actor, now := fixture.incidentID, fixture.userID, fixture.now

	existing, err := store.createDeck(ctx, owning, actor, mustDecode(t, `{"client_txn_id":"persisted-existing","document":`+testFullDeckJSON+`}`, decodeCreateRequest), now)
	if err != nil {
		t.Fatal(err)
	}
	compositionID := existing.payload.(resourceView).CompositionID
	state := func() string {
		t.Helper()
		var snapshot string
		if err := db.QueryRow(ctx, `
SELECT jsonb_build_object(
    'decks', (SELECT coalesce(jsonb_agg(to_jsonb(c) ORDER BY composition_id), '[]') FROM report_compositions c WHERE incident_id = $1),
    'receipts', (SELECT count(*) FROM route_idempotency WHERE actor_user_id = $2)
)::text`, owning, actor).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot + " events=" + string(mustJSON(t, intents.reasons()))
	}
	requests := []struct {
		name string
		run  func() (mutationResult, error)
	}{
		{"create", func() (mutationResult, error) {
			return store.createDeck(ctx, owning, actor, mustDecode(t, `{"client_txn_id":"persisted-create","title":"New"}`, decodeCreateRequest), now)
		}},
		{"document save", func() (mutationResult, error) {
			return store.saveDeck(ctx, owning, compositionID, actor, mustDecode(t, `{"client_txn_id":"persisted-save","base_draft_version":1,"document":{"schema_id":"cartulary.report_composition.v3","slides":[]}}`, decodeSaveRequest), now)
		}},
		// A rename writes no document bytes, and still acknowledges only the
		// document storage holds.
		{"rename", func() (mutationResult, error) {
			return store.saveDeck(ctx, owning, compositionID, actor, mustDecode(t, `{"client_txn_id":"persisted-rename","base_draft_version":1,"title":"Renamed"}`, decodeSaveRequest), now)
		}},
	}
	for _, alteration := range []struct{ name, assignment string }{
		{"persisted bytes", `NEW.document_bytes := NEW.document_bytes || '\x20'::bytea;`},
		{"persisted digest", `NEW.document_sha256 := repeat('0', 64);`},
		{"persisted bytes and digest", `NEW.document_bytes := NEW.document_bytes || '\x20'::bytea;
    NEW.document_sha256 := encode(sha256(NEW.document_bytes), 'hex');`},
	} {
		if _, err := db.Exec(ctx, `
CREATE FUNCTION alter_persisted_deck() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    `+alteration.assignment+`
    RETURN NEW;
END $$;
CREATE TRIGGER alter_persisted_deck BEFORE INSERT OR UPDATE ON report_compositions
    FOR EACH ROW EXECUTE FUNCTION alter_persisted_deck();`); err != nil {
			t.Fatal(err)
		}
		for _, request := range requests {
			before := state()
			_, err := request.run()
			if answer := answerOf(err); answer == nil || answer.Status != http.StatusConflict || answer.Code != "conflict" || answer.Details["code"] != "composition_digest_mismatch" {
				t.Fatalf("%s with altered %s: error = %v, want 409 conflict composition_digest_mismatch", request.name, alteration.name, err)
			}
			if after := state(); after != before {
				t.Fatalf("%s with altered %s kept state:\n%s\n%s", request.name, alteration.name, before, after)
			}
		}
		if _, err := db.Exec(ctx, `
DROP TRIGGER alter_persisted_deck ON report_compositions;
DROP FUNCTION alter_persisted_deck();`); err != nil {
			t.Fatal(err)
		}
	}
	// The failed attempts recorded no receipt, so the same requests now
	// succeed, and storage holds exactly what its digest covers.
	for _, request := range requests[:2] {
		if _, err := request.run(); err != nil {
			t.Fatalf("%s with unaltered storage: %v", request.name, err)
		}
	}
	var stored []byte
	var digest string
	if err := db.QueryRow(ctx, `SELECT document_bytes, document_sha256 FROM report_compositions WHERE composition_id = $1`, compositionID).Scan(&stored, &digest); err != nil {
		t.Fatal(err)
	}
	if string(stored) != `{"schema_id":"cartulary.report_composition.v3","slides":[]}` || digest != documentDigest(stored) {
		t.Fatalf("stored %s with digest %s", stored, digest)
	}
	for _, change := range []struct{ name, statement string }{
		{"bytes", `UPDATE report_compositions SET document_bytes = document_bytes || '\x20'::bytea WHERE composition_id = $1`},
		{"digest", `UPDATE report_compositions SET document_sha256 = repeat('0', 64) WHERE composition_id = $1`},
	} {
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, change.statement, compositionID)
		var refused *pgconn.PgError
		if !errors.As(err, &refused) || refused.Code != "23514" || refused.ConstraintName != "report_compositions_document_digest_ck" {
			t.Fatalf("changing the stored %s alone: error = %v, want report_compositions_document_digest_ck", change.name, err)
		}
		if err := tx.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
	}
}

// G-19: one list page is one statement. The rollback database is a single
// connection, so a page that queried per row while its result was open
// could not complete here. Decks list in REQ-RC-031a order, and a position
// continues after the last listed deck.
func TestCompositionListPageReadsOneConnection_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-list-page")
	ctx := context.Background()
	fixture := seedStoreFixture(t, ctx, db, "DECK-LIST")
	store := newCompositionStore(db, &recordingIntents{}, nil)
	created := func(name string, at time.Time) uuid.UUID {
		t.Helper()
		result, err := store.createDeck(ctx, fixture.incidentID, fixture.userID, mustDecode(t, `{"client_txn_id":"list-`+name+`","title":"`+name+`"}`, decodeCreateRequest), at)
		if err != nil {
			t.Fatal(err)
		}
		return result.payload.(resourceView).CompositionID
	}
	oldest := created("oldest", fixture.now)
	retired := created("retired", fixture.now.Add(time.Minute))
	tiedA := created("tied-a", fixture.now.Add(2*time.Minute))
	tiedB := created("tied-b", fixture.now.Add(2*time.Minute))
	newest := created("newest", fixture.now.Add(3*time.Minute))
	if _, err := store.retireDeck(ctx, fixture.incidentID, retired, fixture.userID, mustDecode(t, `{"client_txn_id":"list-retire","base_draft_version":1}`, decodeRetireRequest), fixture.now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if tiedB.String() < tiedA.String() {
		tiedA, tiedB = tiedB, tiedA
	}
	// Active decks first, newest first, ties by composition_id; the deck
	// retired last still follows every active deck.
	want := []uuid.UUID{newest, tiedA, tiedB, oldest, retired}
	views, positions, err := store.listResourcePage(ctx, fixture.incidentID, nil, 10)
	if err != nil {
		t.Fatalf("list page on one connection: %v", err)
	}
	if len(views) != len(want) || len(positions) != len(want) {
		t.Fatalf("listed %#v", views)
	}
	for index, view := range views {
		if view.CompositionID != want[index] {
			t.Fatalf("item %d = %s, want %s", index, view.CompositionID, want[index])
		}
	}
	for index := range want {
		rest, _, err := store.listResourcePage(ctx, fixture.incidentID, &positions[index], 10)
		if err != nil || len(rest) != len(want)-index-1 {
			t.Fatalf("page after position %d = %#v, %v", index, rest, err)
		}
		for offset, view := range rest {
			if view.CompositionID != want[index+1+offset] {
				t.Fatalf("page after position %d lists %s at %d", index, view.CompositionID, offset)
			}
		}
	}
	if other, _, err := store.listResourcePage(ctx, fixture.otherIncidentID, nil, 10); err != nil || len(other) != 0 {
		t.Fatalf("another incident lists %#v, %v", other, err)
	}
}

// The Phase 3 exit and RC-FIX-101: each shared test deck saves, by create
// and by save, and reads back with the same document bytes and digest.
func TestCompositionSharedTestDecksRoundTrip_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-shared-decks")
	ctx := context.Background()
	fixture := seedStoreFixture(t, ctx, db, "DECK-SHARED")
	store := newCompositionStore(db, &recordingIntents{}, nil)
	readBack := func(name string, compositionID uuid.UUID, want []byte) {
		t.Helper()
		var stored []byte
		var digest string
		if err := db.QueryRow(ctx, `SELECT document_bytes, document_sha256 FROM report_compositions WHERE composition_id = $1`, compositionID).Scan(&stored, &digest); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(stored, want) || digest != documentDigest(want) {
			t.Errorf("%s: stored bytes differ from the deck's canonical form", name)
		}
		view, err := store.readResourceView(ctx, fixture.incidentID, compositionID)
		if err != nil {
			t.Fatal(err)
		}
		document, err := canonicalJSONOf(view.Document)
		if err != nil || !bytes.Equal(document, want) || view.DocumentSHA256 != documentDigest(want) {
			t.Errorf("%s: read back as other bytes (%v)", name, err)
		}
	}
	for index, deck := range readSharedDecks(t) {
		create := mustDecode(t, `{"client_txn_id":"shared-create-`+deck.name+`","title":"`+deck.name+`","document":`+string(deck.file)+`}`, decodeCreateRequest)
		created, err := store.createDeck(ctx, fixture.incidentID, fixture.userID, create, fixture.now.Add(time.Duration(index)*time.Minute))
		if err != nil {
			t.Fatalf("%s: create: %v", deck.name, err)
		}
		readBack(deck.name+" created", created.payload.(resourceView).CompositionID, deck.canonical)

		empty, err := store.createDeck(ctx, fixture.incidentID, fixture.userID, mustDecode(t, `{"client_txn_id":"shared-empty-`+deck.name+`"}`, decodeCreateRequest), fixture.now)
		if err != nil {
			t.Fatal(err)
		}
		emptyID := empty.payload.(resourceView).CompositionID
		save := mustDecode(t, `{"client_txn_id":"shared-save-`+deck.name+`","base_draft_version":1,"document":`+string(deck.file)+`}`, decodeSaveRequest)
		if _, err := store.saveDeck(ctx, fixture.incidentID, emptyID, fixture.userID, save, fixture.now.Add(time.Hour)); err != nil {
			t.Fatalf("%s: save: %v", deck.name, err)
		}
		readBack(deck.name+" saved", emptyID, deck.canonical)
	}
}
