package reportcomposition

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// REQ-RC-033 and Core 01 REQ-01-704: receipts of update, retire, freeze and
// preview are scoped by the composition, so the route incident must own the
// composition before a receipt is read. Through any other incident the same
// request finds no composition, learns nothing of the committed result and
// changes nothing.
func TestCompositionReceiptsReplayOnlyThroughOwningIncident_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-receipt-incident")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)
	store := newCompositionStore(db)
	owning, other, actor, now := fixture.incidentID, fixture.otherIncidentID, fixture.userID, fixture.now

	create, apiErr := decodeBody(testMembers(`{"client_txn_id":"receipt-create","template_id":"cartulary.report.default","template_version":"1"}`), decodeCreateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	created, err := store.createDraft(ctx, owning, actor, create, now)
	if err != nil {
		t.Fatal(err)
	}
	compositionID := created.payload.(resourceView).CompositionID
	decode := func(body string) draftVersionRequest {
		t.Helper()
		request, apiErr := decodeBody(testMembers(body), decodeDraftVersionRequest)
		if apiErr != nil {
			t.Fatal(apiErr)
		}
		return request
	}
	update, apiErr := decodeBody(testMembers(`{"client_txn_id":"receipt-update","base_draft_version":1,"authored_texts":[]}`), decodeUpdateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	changedUpdate, apiErr := decodeBody(testMembers(`{"client_txn_id":"receipt-update","base_draft_version":9}`), decodeUpdateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	freeze, retire := decode(`{"client_txn_id":"receipt-freeze","base_draft_version":2}`), decode(`{"client_txn_id":"receipt-retire","base_draft_version":2}`)

	type operation struct {
		name string
		run  func(incidentID uuid.UUID) (mutationResult, error)
	}
	operations := []operation{
		{"update", func(incidentID uuid.UUID) (mutationResult, error) {
			return store.updateDraft(ctx, incidentID, compositionID, actor, update, now)
		}},
		{"freeze", func(incidentID uuid.UUID) (mutationResult, error) {
			return store.freezeVersion(ctx, incidentID, compositionID, actor, freeze, now)
		}},
		{"retire", func(incidentID uuid.UUID) (mutationResult, error) {
			return store.retireResource(ctx, incidentID, compositionID, actor, retire, now)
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
    'versions', (SELECT count(*) FROM report_composition_versions WHERE composition_id = $1),
    'previews', (SELECT count(*) FROM report_composition_preview_attempts WHERE incident_id IN ($3, $4)),
    'jobs', (SELECT count(*) FROM jobs WHERE incident_id IN ($3, $4)),
    'resource', (SELECT to_jsonb(c) FROM report_compositions c WHERE composition_id = $1)
)::text`, compositionID, actor, owning, other).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	encoded := func(result mutationResult) string {
		t.Helper()
		data, err := json.Marshal(result.payload)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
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
	// Retirement does not end replay through the owning incident, nor open
	// it to another one.
	for _, op := range operations {
		requireBound(op)
	}
	// A changed request under a committed key is a conflict only where the
	// composition is visible; elsewhere it is the same not-found.
	if _, err := store.updateDraft(ctx, other, compositionID, actor, changedUpdate, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("changed update through another incident: %v", err)
	}
	if _, err := store.updateDraft(ctx, owning, compositionID, actor, changedUpdate, now); !errors.Is(err, authn.ErrClientTxnConflict) {
		t.Fatalf("changed update through the owning incident: %v", err)
	}

	// Preview: a committed acknowledgment replays without a second admission,
	// and another incident reaches neither the receipt nor Reporting.
	preview, apiErr := decodeBody(testMembers(`{"client_txn_id":"receipt-preview","source_kind":"draft","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"`+fixture.digest+`","render_environment_profile_id":"local","output_kind":"slidev"}`), decodePreviewRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	acknowledgment := map[string]any{"preview_attempt_id": uuid.NewString(), "composition_id": compositionID.String()}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	previewKey := authn.RouteIdempotencyKey{RouteKey: "report_compositions.preview", ActorUserID: actor, ScopeKey: compositionID.String(), ClientTxnID: preview.ClientTxnID}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, previewKey, nil, sha256Sum(preview.Normalized), http.StatusAccepted, acknowledgment); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	port := refusingPreviewPort{t: t}
	before := state()
	if _, _, err := store.createPreviewAttempt(ctx, other, compositionID, actor, preview, port, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("preview through another incident: %v", err)
	}
	if after := state(); after != before {
		t.Fatalf("preview through another incident changed state:\n%s\n%s", before, after)
	}
	replayed, admitted, err := store.createPreviewAttempt(ctx, owning, compositionID, actor, preview, port, now)
	if err != nil || admitted != uuid.Nil || replayed.status != http.StatusAccepted || replayed.payload.(map[string]any)["preview_attempt_id"] != acknowledgment["preview_attempt_id"] {
		t.Fatalf("preview replay through the owning incident = %#v, %v", replayed, err)
	}
	if after := state(); after != before {
		t.Fatalf("preview replay changed state:\n%s\n%s", before, after)
	}

	// Table 6-A2: an exact replay precedes fresh validation, so a committed
	// create replays even when the current validator rejects its draft (G-29).
	stale, err := decodeBody(testMembers(`{"client_txn_id":"receipt-stale-create","template_id":"cartulary.report.default","template_version":"1","deck_ops":[{"op_id":"stale"}]}`), decodeCreateDraftRequest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.createDraft(ctx, owning, actor, stale, now); answerOf(err) == nil || answerOf(err).Status != http.StatusBadRequest {
		t.Fatalf("the current validator accepted the stale draft: %v", err)
	}
	staleReceipt := map[string]any{"composition_id": uuid.NewString()}
	tx, err = db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	staleKey := authn.RouteIdempotencyKey{RouteKey: routeKeyCreate, ActorUserID: actor, ScopeKey: owning.String(), ClientTxnID: stale.ClientTxnID}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, staleKey, nil, sha256Sum(stale.Normalized), http.StatusCreated, staleReceipt); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	beforeCreate := state()
	created, err = store.createDraft(ctx, owning, actor, stale, now)
	if err != nil || created.status != http.StatusCreated || created.payload.(map[string]any)["composition_id"] != staleReceipt["composition_id"] {
		t.Fatalf("committed create replay = %#v, %v", created, err)
	}
	if after := state(); after != beforeCreate {
		t.Fatalf("committed create replay changed state:\n%s\n%s", beforeCreate, after)
	}
}

// refusingPreviewPort fails a test that reaches Reporting admission.
type refusingPreviewPort struct{ t *testing.T }

func (p refusingPreviewPort) AdmitPreviewJob(context.Context, pgx.Tx, PreviewJobAdmission) (uuid.UUID, error) {
	p.t.Error("preview reached Reporting admission")
	return uuid.Nil, errors.New("refused")
}

func (p refusingPreviewPort) DispatchPreviewJob(uuid.UUID) {
	p.t.Error("preview reached Reporting dispatch")
}

// REQ-RC-042: freeze verifies the version storage holds, not the bytes it
// computed. A trigger stands in for any storage-layer alteration of the
// persisted bytes or digest; either one fails the freeze with nothing kept.
func TestCompositionFreezeVerifiesPersistedVersion_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-freeze-persisted")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)
	store := newCompositionStore(db)
	owning, actor, now := fixture.incidentID, fixture.userID, fixture.now

	create, apiErr := decodeBody(testMembers(`{"client_txn_id":"persisted-create","template_id":"cartulary.report.default","template_version":"1"}`), decodeCreateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	created, err := store.createDraft(ctx, owning, actor, create, now)
	if err != nil {
		t.Fatal(err)
	}
	compositionID := created.payload.(resourceView).CompositionID
	freeze, apiErr := decodeBody(testMembers(`{"client_txn_id":"persisted-freeze","base_draft_version":1}`), decodeDraftVersionRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	state := func() string {
		t.Helper()
		var snapshot string
		if err := db.QueryRow(ctx, `
SELECT jsonb_build_object(
    'versions', (SELECT count(*) FROM report_composition_versions WHERE composition_id = $1),
    'resource', (SELECT to_jsonb(c) FROM report_compositions c WHERE composition_id = $1),
    'receipts', (SELECT count(*) FROM route_idempotency WHERE route_key = 'report_compositions.freeze' AND scope_key = $2)
)::text`, compositionID, compositionID.String()).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	for _, alteration := range []struct{ name, assignment string }{
		{"persisted bytes", `NEW.canonical_composition_bytes := convert_to(replace(convert_from(NEW.canonical_composition_bytes, 'UTF8'), '"template_version":"1"', '"template_version":"2"'), 'UTF8');`},
		{"persisted digest", `NEW.composition_sha256 := repeat('0', 64);`},
	} {
		if _, err := db.Exec(ctx, `
CREATE FUNCTION alter_persisted_composition_version() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    `+alteration.assignment+`
    RETURN NEW;
END $$;
CREATE TRIGGER alter_persisted_composition_version BEFORE INSERT ON report_composition_versions
    FOR EACH ROW EXECUTE FUNCTION alter_persisted_composition_version();`); err != nil {
			t.Fatal(err)
		}
		before := state()
		_, err := store.freezeVersion(ctx, owning, compositionID, actor, freeze, now)
		if answer := answerOf(err); answer == nil || answer.Status != http.StatusConflict || answer.Code != "conflict" || answer.Details["validation_code"] != "composition_digest_mismatch" {
			t.Fatalf("%s: freeze error = %v, want 409 conflict composition_digest_mismatch", alteration.name, err)
		}
		if after := state(); after != before {
			t.Fatalf("%s: a failed freeze kept state:\n%s\n%s", alteration.name, before, after)
		}
		if _, err := db.Exec(ctx, `
DROP TRIGGER alter_persisted_composition_version ON report_composition_versions;
DROP FUNCTION alter_persisted_composition_version();`); err != nil {
			t.Fatal(err)
		}
	}
	// The failed attempts recorded no receipt, so the same request now
	// creates v1, and storage holds exactly what its digest covers.
	frozen, err := store.freezeVersion(ctx, owning, compositionID, actor, freeze, now)
	if err != nil || frozen.status != http.StatusCreated || frozen.payload.(versionView).CompositionVersion != "v1" {
		t.Fatalf("freeze with unaltered storage = %#v, %v", frozen, err)
	}
	var stored []byte
	var storedDigest string
	if err := db.QueryRow(ctx, `SELECT canonical_composition_bytes, composition_sha256 FROM report_composition_versions WHERE composition_id = $1 AND composition_version = 1`, compositionID).Scan(&stored, &storedDigest); err != nil {
		t.Fatal(err)
	}
	if recomputed, err := compositionDigest(stored); err != nil || recomputed != storedDigest || storedDigest != frozen.payload.(versionView).CompositionSHA256 {
		t.Fatalf("stored version digest = %s, recomputed %s, %v", storedDigest, recomputed, err)
	}
}

// G-16: freeze and preview acknowledge only a source their readers accept.
// A draft stored outside the route's validation, such as one a later
// validator rejects, is refused with its first validation code before any
// version, preview attempt, Reporting admission or receipt.
func TestCompositionWritersAdmitOnlyReadableSources_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-readable-writers")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)
	store := newCompositionStore(db)
	owning, actor, now := fixture.incidentID, fixture.userID, fixture.now

	create, apiErr := decodeBody(testMembers(`{"client_txn_id":"readable-create","template_id":"cartulary.report.default","template_version":"1"}`), decodeCreateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	created, err := store.createDraft(ctx, owning, actor, create, now)
	if err != nil {
		t.Fatal(err)
	}
	compositionID := created.payload.(resourceView).CompositionID
	freeze, apiErr := decodeBody(testMembers(`{"client_txn_id":"readable-freeze","base_draft_version":1}`), decodeDraftVersionRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	preview, apiErr := decodeBody(testMembers(`{"client_txn_id":"readable-preview","source_kind":"draft","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"`+fixture.digest+`","render_environment_profile_id":"local","output_kind":"slidev"}`), decodePreviewRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	state := func() string {
		t.Helper()
		var snapshot string
		if err := db.QueryRow(ctx, `
SELECT jsonb_build_object(
    'versions', (SELECT count(*) FROM report_composition_versions WHERE composition_id = $1),
    'previews', (SELECT count(*) FROM report_composition_preview_attempts WHERE composition_id = $1),
    'resource', (SELECT to_jsonb(c) FROM report_compositions c WHERE composition_id = $1),
    'receipts', (SELECT count(*) FROM route_idempotency WHERE route_key IN ('report_compositions.freeze', 'report_compositions.preview') AND scope_key = $2)
)::text`, compositionID, compositionID.String()).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	const ownedDiagram = `{"decl_id":"owned","replaces_decl_id":null,"label_overrides":[],"layout_mode":"auto","layout":null,"diagram_kind":"flowchart","diagram_source_kind":"graph","source_graph_view_id":"mermaid-view","selection_rule":{"schema_id":"diagram_selection_rule.v1","rule_id":"explicit_refs","vertex_refs":["vx_opaque-mermaid"],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":[],"overflow_policy":"fail"}}`
	const insertOwned = `{"op_id":"%s","op_kind":"insert_diagram_slide","on_unresolved":"fail","payload":{"diagram_anchor":{"anchor_kind":"diagram_anchor","decl_id":"owned"},"section_anchor":{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null},"position":"after"}}`
	empty := []byte(storedDraft(`[]`, `[]`, `[]`))
	for _, stored := range []struct {
		name, snapshot string
		draft          []byte
		code           string
	}{
		{"snapshot outside the identifier grammar", "a/b", empty, "composition_schema_invalid"},
		{"second insert of one diagram", "", []byte(storedDraft(`[`+fmt.Sprintf(insertOwned, "first")+`,`+fmt.Sprintf(insertOwned, "second")+`]`, `[`+ownedDiagram+`]`, `[]`)), "composition_duplicate_diagram_insert"},
		{"a draft without its arrays", "", []byte(`{"deck_ops":[]}`), "composition_schema_invalid"},
		{"a draft with another member", "", []byte(`{"authored_texts":[],"deck_ops":[],"diagram_decls":[],"other":[]}`), "composition_schema_invalid"},
		{"bytes that are not JSON", "", []byte(`{"authored_texts":[]`), "composition_schema_invalid"},
	} {
		if _, err := db.Exec(ctx, `UPDATE report_compositions SET authored_against_snapshot_id = NULLIF($2, ''), canonical_draft_bytes = $3 WHERE composition_id = $1`, compositionID, stored.snapshot, stored.draft); err != nil {
			t.Fatalf("%s: %v", stored.name, err)
		}
		before := state()
		refused := func(route string, err error) {
			t.Helper()
			if answer := answerOf(err); answer == nil || answer.Status != http.StatusConflict || answer.Code != "conflict" || answer.Details["validation_code"] != stored.code {
				t.Fatalf("%s: %s error = %v, want 409 conflict %s", stored.name, route, err, stored.code)
			}
		}
		_, err := store.freezeVersion(ctx, owning, compositionID, actor, freeze, now)
		refused("freeze", err)
		_, admitted, err := store.createPreviewAttempt(ctx, owning, compositionID, actor, preview, refusingPreviewPort{t: t}, now)
		refused("preview", err)
		if admitted != uuid.Nil {
			t.Fatalf("%s: preview admitted %s", stored.name, admitted)
		}
		if after := state(); after != before {
			t.Fatalf("%s: a refused write kept state:\n%s\n%s", stored.name, before, after)
		}
		if _, err := db.Exec(ctx, `UPDATE report_compositions SET authored_against_snapshot_id = NULL, canonical_draft_bytes = $2 WHERE composition_id = $1`, compositionID, empty); err != nil {
			t.Fatal(err)
		}
	}
	// No receipt was kept, so the same freeze now creates v1.
	frozen, err := store.freezeVersion(ctx, owning, compositionID, actor, freeze, now)
	if err != nil || frozen.status != http.StatusCreated || frozen.payload.(versionView).CompositionVersion != "v1" {
		t.Fatalf("freeze of the conforming draft = %#v, %v", frozen, err)
	}
	// A preview of a stored version its reader refuses is refused the same
	// way (Table 6-A2), even though the version's digest still matches it.
	var versionBytes []byte
	if err := db.QueryRow(ctx, `SELECT canonical_composition_bytes FROM report_composition_versions WHERE composition_id = $1 AND composition_version = 1`, compositionID).Scan(&versionBytes); err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeCanonical(versionBytes)
	if err != nil {
		t.Fatal(err)
	}
	document := decoded.(map[string]any)
	for member, items := range map[string]string{
		"deck_ops":      `[` + fmt.Sprintf(insertOwned, "first") + `,` + fmt.Sprintf(insertOwned, "second") + `]`,
		"diagram_decls": `[` + ownedDiagram + `]`,
	} {
		if document[member], err = decodeCanonical([]byte(items)); err != nil {
			t.Fatal(err)
		}
	}
	unsealed, err := canonicalJSON(document)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := compositionDigest(unsealed)
	if err != nil {
		t.Fatal(err)
	}
	document["composition_sha256"] = digest
	defective, err := canonicalJSON(document)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE report_composition_versions SET canonical_composition_bytes = $2, composition_sha256 = $3 WHERE composition_id = $1 AND composition_version = 1`, compositionID, defective, digest); err != nil {
		t.Fatal(err)
	}
	versionPreview, apiErr := decodeBody(testMembers(`{"client_txn_id":"readable-version-preview","source_kind":"version","composition_version":"v1","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"`+fixture.digest+`","render_environment_profile_id":"local","output_kind":"slidev"}`), decodePreviewRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	before := state()
	_, admitted, err := store.createPreviewAttempt(ctx, owning, compositionID, actor, versionPreview, refusingPreviewPort{t: t}, now)
	if answer := answerOf(err); answer == nil || answer.Status != http.StatusConflict || answer.Code != "conflict" || answer.Details["validation_code"] != "composition_duplicate_diagram_insert" || admitted != uuid.Nil {
		t.Fatalf("version preview of a refused stored version = %v, %s", err, admitted)
	}
	if after := state(); after != before {
		t.Fatalf("a refused version preview kept state:\n%s\n%s", before, after)
	}
}

// G-19: one list page is one statement. The rollback database is a single
// connection, so a page that queried release bindings per row while its
// result was open could not complete here. Release-bound versions come back
// aggregated, and a position continues after the last listed resource.
func TestCompositionListPageReadsOneConnection_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-list-page")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)
	releaseID := seedReportingReleaseForTuple(t, ctx, db, fixture)
	tuple := ReleaseTuple{CompositionID: fixture.compositionID, CompositionVersion: "v2", CompositionSHA256: fixture.digest}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := BindReleaseTupleTx(ctx, tx, releaseID, tuple, outputcontract.ReleaseScopeInternalDraft, fixture.now); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	store := newCompositionStore(db)
	create, apiErr := decodeBody(testMembers(`{"client_txn_id":"list-page-create","template_id":"cartulary.report.default","template_version":"2"}`), decodeCreateDraftRequest)
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	created, err := store.createDraft(ctx, fixture.incidentID, fixture.userID, create, fixture.now)
	if err != nil {
		t.Fatal(err)
	}
	second := created.payload.(resourceView).CompositionID
	views, positions, err := store.listResourcePage(ctx, fixture.incidentID, nil, 10)
	if err != nil {
		t.Fatalf("list page on one connection: %v", err)
	}
	if len(views) != 2 || views[0].CompositionID != fixture.compositionID || views[1].CompositionID != second || len(positions) != 2 {
		t.Fatalf("listed %#v", views)
	}
	if bound := views[0].ReleaseBoundVersions; len(bound) != 1 || bound[0] != "v2" || len(views[1].ReleaseBoundVersions) != 0 {
		t.Fatalf("release-bound versions %v and %v", bound, views[1].ReleaseBoundVersions)
	}
	// G-43 (d): the resource read takes the row and its release-bound versions
	// in one statement with the same aggregate, so both come from one
	// snapshot.
	for id, want := range map[uuid.UUID][]string{fixture.compositionID: {"v2"}, second: {}} {
		if view, err := store.readResourceView(ctx, fixture.incidentID, id); err != nil || !slices.Equal(view.ReleaseBoundVersions, want) {
			t.Fatalf("resource view of %s = %v, %v; want release-bound versions %v", id, view.ReleaseBoundVersions, err, want)
		}
	}
	rest, _, err := store.listResourcePage(ctx, fixture.incidentID, &positions[0], 10)
	if err != nil || len(rest) != 1 || rest[0].CompositionID != second {
		t.Fatalf("page after the first position = %#v, %v", rest, err)
	}
	if empty, _, err := store.listResourcePage(ctx, fixture.incidentID, &positions[1], 10); err != nil || len(empty) != 0 {
		t.Fatalf("page after the last position = %#v, %v", empty, err)
	}
}
