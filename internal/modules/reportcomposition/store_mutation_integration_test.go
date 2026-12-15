package reportcomposition

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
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
	store := NewStore(db)
	owning, other, actor, now := fixture.incidentID, fixture.otherIncidentID, fixture.userID, fixture.now

	create, apiErr := DecodeCreateDraftRequest(testMembers(`{"client_txn_id":"receipt-create","template_id":"cartulary.report.default","template_version":"1"}`))
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	created, err := store.CreateDraft(ctx, owning, actor, create, now)
	if err != nil {
		t.Fatal(err)
	}
	compositionID := uuid.MustParse(created.Payload["composition_id"].(string))
	decode := func(body string) DraftVersionRequest {
		t.Helper()
		request, apiErr := DecodeDraftVersionRequest(testMembers(body))
		if apiErr != nil {
			t.Fatal(apiErr)
		}
		return request
	}
	update, apiErr := DecodeUpdateDraftRequest(testMembers(`{"client_txn_id":"receipt-update","base_draft_version":1,"authored_texts":[]}`))
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	changedUpdate, apiErr := DecodeUpdateDraftRequest(testMembers(`{"client_txn_id":"receipt-update","base_draft_version":9}`))
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	freeze, retire := decode(`{"client_txn_id":"receipt-freeze","base_draft_version":2}`), decode(`{"client_txn_id":"receipt-retire","base_draft_version":2}`)

	type operation struct {
		name string
		run  func(incidentID uuid.UUID) (MutationResult, error)
	}
	operations := []operation{
		{"update", func(incidentID uuid.UUID) (MutationResult, error) {
			return store.UpdateDraft(ctx, incidentID, compositionID, actor, update, now)
		}},
		{"freeze", func(incidentID uuid.UUID) (MutationResult, error) {
			return store.FreezeVersion(ctx, incidentID, compositionID, actor, freeze, now)
		}},
		{"retire", func(incidentID uuid.UUID) (MutationResult, error) {
			return store.RetireResource(ctx, incidentID, compositionID, actor, retire, now)
		}},
	}
	state := func() string {
		t.Helper()
		var snapshot string
		if err := db.QueryRow(ctx, `
SELECT jsonb_build_object(
    'receipts', (SELECT count(*) FROM route_idempotency),
    'versions', (SELECT count(*) FROM report_composition_versions WHERE composition_id = $1),
    'previews', (SELECT count(*) FROM report_composition_preview_attempts),
    'jobs', (SELECT count(*) FROM jobs),
    'resource', (SELECT to_jsonb(c) FROM report_compositions c WHERE composition_id = $1)
)::text`, compositionID).Scan(&snapshot); err != nil {
			t.Fatal(err)
		}
		return snapshot
	}
	encoded := func(result MutationResult) string {
		t.Helper()
		data, err := json.Marshal(result.Payload)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	committed := map[string]MutationResult{}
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
		if err != nil || !replay.Replayed || replay.StatusCode != committed[op.name].StatusCode || encoded(replay) != encoded(committed[op.name]) {
			t.Fatalf("%s replay through the owning incident = %#v, %v", op.name, replay, err)
		}
	}
	for _, op := range operations {
		result, err := op.run(owning)
		if err != nil || result.Replayed {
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
	if _, err := store.UpdateDraft(ctx, other, compositionID, actor, changedUpdate, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("changed update through another incident: %v", err)
	}
	if _, err := store.UpdateDraft(ctx, owning, compositionID, actor, changedUpdate, now); !errors.Is(err, authn.ErrClientTxnConflict) {
		t.Fatalf("changed update through the owning incident: %v", err)
	}

	// Preview: a committed acknowledgment replays without a second admission,
	// and another incident reaches neither the receipt nor Reporting.
	preview, apiErr := DecodePreviewRequest(testMembers(`{"client_txn_id":"receipt-preview","source_kind":"draft","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"` + fixture.digest + `","render_environment_profile_id":"local","output_kind":"slidev"}`))
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	acknowledgment := map[string]any{"preview_attempt_id": uuid.NewString(), "composition_id": compositionID.String()}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	previewKey := authn.RouteIdempotencyKey{RouteKey: "report_compositions.preview", ActorUserID: actor, ScopeKey: compositionID.String(), ClientTxnID: preview.ClientTxnID}
	if err := authn.InsertRouteIdempotencyPayload(ctx, tx, previewKey, nil, hashRequest(preview.Normalized), http.StatusAccepted, acknowledgment); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	port := refusingPreviewPort{t: t}
	before := state()
	if _, err := store.CreatePreviewAttempt(ctx, other, compositionID, actor, preview, port, now); !errors.Is(err, ErrNotFound) {
		t.Fatalf("preview through another incident: %v", err)
	}
	if after := state(); after != before {
		t.Fatalf("preview through another incident changed state:\n%s\n%s", before, after)
	}
	replayed, err := store.CreatePreviewAttempt(ctx, owning, compositionID, actor, preview, port, now)
	if err != nil || !replayed.Replayed || replayed.StatusCode != http.StatusAccepted || replayed.Payload["preview_attempt_id"] != acknowledgment["preview_attempt_id"] {
		t.Fatalf("preview replay through the owning incident = %#v, %v", replayed, err)
	}
}

// refusingPreviewPort fails a test that reaches Reporting admission.
type refusingPreviewPort struct{ t *testing.T }

func (p refusingPreviewPort) AdmitPreviewJob(context.Context, pgx.Tx, PreviewJobAdmission) (jobs.Resource, error) {
	p.t.Error("preview reached Reporting admission")
	return jobs.Resource{}, errors.New("refused")
}

func (p refusingPreviewPort) DispatchPreviewJob(string) error {
	p.t.Error("preview reached Reporting dispatch")
	return errors.New("refused")
}

// REQ-RC-042: freeze verifies the version storage holds, not the bytes it
// computed. A trigger stands in for any storage-layer alteration of the
// persisted bytes or digest; either one fails the freeze with nothing kept.
func TestCompositionFreezeVerifiesPersistedVersion_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-freeze-persisted")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)
	store := NewStore(db)
	owning, actor, now := fixture.incidentID, fixture.userID, fixture.now

	create, apiErr := DecodeCreateDraftRequest(testMembers(`{"client_txn_id":"persisted-create","template_id":"cartulary.report.default","template_version":"1"}`))
	if apiErr != nil {
		t.Fatal(apiErr)
	}
	created, err := store.CreateDraft(ctx, owning, actor, create, now)
	if err != nil {
		t.Fatal(err)
	}
	compositionID := uuid.MustParse(created.Payload["composition_id"].(string))
	freeze, apiErr := DecodeDraftVersionRequest(testMembers(`{"client_txn_id":"persisted-freeze","base_draft_version":1}`))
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
		_, err := store.FreezeVersion(ctx, owning, compositionID, actor, freeze, now)
		var invalid *validationStoreError
		if !errors.As(err, &invalid) || invalid.Status != http.StatusConflict || invalid.Code != "conflict" || invalid.ValidationCode.String() != "composition_digest_mismatch" {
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
	frozen, err := store.FreezeVersion(ctx, owning, compositionID, actor, freeze, now)
	if err != nil || frozen.Replayed || frozen.StatusCode != http.StatusCreated || frozen.Payload["composition_version"] != "v1" {
		t.Fatalf("freeze with unaltered storage = %#v, %v", frozen, err)
	}
	var stored []byte
	var storedDigest string
	if err := db.QueryRow(ctx, `SELECT canonical_composition_bytes, composition_sha256 FROM report_composition_versions WHERE composition_id = $1 AND composition_version = 1`, compositionID).Scan(&stored, &storedDigest); err != nil {
		t.Fatal(err)
	}
	if recomputed, err := CompositionDigest(stored); err != nil || recomputed != storedDigest || storedDigest != frozen.Payload["composition_sha256"] {
		t.Fatalf("stored version digest = %s, recomputed %s, %v", storedDigest, recomputed, err)
	}
}
