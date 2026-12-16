package reportcomposition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestResolveReleaseTupleTxReasonMatrix_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-release-tuple")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)

	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	resolved, err := ResolveReleaseTupleTx(ctx, tx, fixture.incidentID, "cartulary.report.default", "1", ReleaseTuple{
		CompositionID:      fixture.compositionID,
		CompositionVersion: "v2",
		CompositionSHA256:  fixture.digest,
	})
	if err != nil {
		t.Fatalf("resolve valid tuple: %v", err)
	}
	if string(resolved) != string(fixture.canonical) {
		t.Fatalf("resolved tuple = %s", resolved)
	}
	if digest, err := compositionDigest(resolved); err != nil || digest != fixture.digest {
		t.Fatal("release tuple and created composition disagree", digest, err)
	}
	// A stored version is read as every stored version is (Table 6-A2): one
	// its reader refuses fails with the reader's error and first code, as
	// freeze and preview answer it (G-39).
	refusedAs := func(t *testing.T, stored []byte, digest string, want ValidationCode) {
		t.Helper()
		store := func(stored []byte, digest string) {
			t.Helper()
			if _, err := tx.Exec(ctx, `UPDATE report_composition_versions SET canonical_composition_bytes=$1, composition_sha256=$2 WHERE composition_id=$3 AND composition_version=2`, stored, digest, fixture.compositionID); err != nil {
				t.Fatal(err)
			}
		}
		store(stored, digest)
		_, err := ResolveReleaseTupleTx(ctx, tx, fixture.incidentID, "cartulary.report.default", "1", ReleaseTuple{CompositionID: fixture.compositionID, CompositionVersion: "v2", CompositionSHA256: digest})
		// The fixture's version comes back before any verdict, so a failure
		// here leaves the later cases their version.
		store(fixture.canonical, fixture.digest)
		var refused *RenderSourceError
		if !errors.As(err, &refused) || refused.Code != want {
			t.Fatalf("stored version resolved as %v, want the reader's %s", err, want)
		}
	}
	t.Run("retained bytes are revalidated independently of the stored digest column", func(t *testing.T) {
		altered := bytes.Replace(fixture.canonical, []byte(`"template_version":"1"`), []byte(`"template_version":"2"`), 1)
		if bytes.Equal(altered, fixture.canonical) {
			t.Fatal("tamper fixture did not change bytes")
		}
		// The bytes now name another template and no longer match their
		// digest; the binding stage leads.
		refusedAs(t, altered, fixture.digest, CodeTemplateMismatch)
	})
	t.Run("a stored version its reader refuses keeps the reader's code", func(t *testing.T) {
		const (
			owned  = `{"decl_id":"owned","replaces_decl_id":null,"diagram_kind":"flowchart","diagram_source_kind":"graph","source_graph_view_id":"mermaid-view","selection_rule":{"schema_id":"diagram_selection_rule.v1","rule_id":"explicit_refs","vertex_refs":["vx_opaque-mermaid"],"edge_refs":[],"seed_vertex_refs":[],"depth":null,"edge_kind_filter":[],"timeline_record_ids":[],"overflow_policy":"fail"},"label_overrides":[],"layout_mode":"auto","layout":null}`
			insert = `{"op_id":"%s","op_kind":"insert_diagram_slide","on_unresolved":"fail","payload":{"diagram_anchor":{"anchor_kind":"diagram_anchor","decl_id":"owned"},"section_anchor":{"anchor_kind":"section_anchor","template_section_decl_id":"summary","expansion_key":null},"position":"after"}}`
		)
		decoded, err := decodeCanonical(fixture.canonical)
		if err != nil {
			t.Fatal(err)
		}
		document := decoded.(map[string]any)
		for member, items := range map[string]string{"deck_ops": `[` + fmt.Sprintf(insert, "first") + `,` + fmt.Sprintf(insert, "second") + `]`, "diagram_decls": `[` + owned + `]`} {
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
		refusedAs(t, defective, digest, CodeDuplicateDiagramInsert)
	})

	cases := []struct {
		name            string
		incidentID      uuid.UUID
		templateID      string
		templateVersion string
		tuple           ReleaseTuple
		wantField       string
		wantCode        ValidationCode
	}{
		{
			name:            "invalid version",
			incidentID:      fixture.incidentID,
			templateID:      "cartulary.report.default",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      fixture.compositionID,
				CompositionVersion: "2",
				CompositionSHA256:  fixture.digest,
			},
			wantField: "composition_version",
			wantCode:  CodeSchemaInvalid,
		},
		{
			name:            "missing resource",
			incidentID:      fixture.incidentID,
			templateID:      "cartulary.report.default",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      uuid.New(),
				CompositionVersion: "v2",
				CompositionSHA256:  fixture.digest,
			},
			wantField: "composition_id",
			wantCode:  CodeNotFound,
		},
		{
			name:            "cross incident hidden",
			incidentID:      fixture.otherIncidentID,
			templateID:      "cartulary.report.default",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      fixture.compositionID,
				CompositionVersion: "v2",
				CompositionSHA256:  fixture.digest,
			},
			wantField: "composition_id",
			wantCode:  CodeNotFound,
		},
		{
			name:            "template mismatch",
			incidentID:      fixture.incidentID,
			templateID:      "cartulary.report.other",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      fixture.compositionID,
				CompositionVersion: "v2",
				CompositionSHA256:  fixture.digest,
			},
			wantField: "composition_id",
			wantCode:  CodeTemplateMismatch,
		},
		{
			// A grammatical version beyond the representable range names no
			// version, as on every Composition route (G-39).
			name:            "version beyond 64 bits",
			incidentID:      fixture.incidentID,
			templateID:      "cartulary.report.default",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      fixture.compositionID,
				CompositionVersion: "v9223372036854775808",
				CompositionSHA256:  fixture.digest,
			},
			wantField: "composition_version",
			wantCode:  CodeVersionNotFound,
		},
		{
			name:            "missing version",
			incidentID:      fixture.incidentID,
			templateID:      "cartulary.report.default",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      fixture.compositionID,
				CompositionVersion: "v3",
				CompositionSHA256:  fixture.digest,
			},
			wantField: "composition_version",
			wantCode:  CodeVersionNotFound,
		},
		{
			name:            "digest mismatch",
			incidentID:      fixture.incidentID,
			templateID:      "cartulary.report.default",
			templateVersion: "1",
			tuple: ReleaseTuple{
				CompositionID:      fixture.compositionID,
				CompositionVersion: "v2",
				CompositionSHA256:  strings.Repeat("b", 64),
			},
			wantField: "composition_sha256",
			wantCode:  CodeDigestMismatch,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ResolveReleaseTupleTx(ctx, tx, tc.incidentID, tc.templateID, tc.templateVersion, tc.tuple)
			var tupleErr *ReleaseTupleError
			if !errors.As(err, &tupleErr) {
				t.Fatalf("resolve tuple err = %T %v", err, err)
			}
			if tupleErr.Field != tc.wantField || tupleErr.Code != tc.wantCode {
				t.Fatalf("tuple error = %#v want field %q code %s", tupleErr, tc.wantField, tc.wantCode)
			}
		})
	}
}

func TestBindReleaseTupleTxRecordsReleaseBoundVersion_Integration(t *testing.T) {
	db := pgtest.Start(t).BeginRollbackDBT(t, "reportcomposition-release-bind")
	ctx := context.Background()
	fixture := seedReleaseTupleFixture(t, ctx, db)
	releaseID := seedReportingReleaseForTuple(t, ctx, db, fixture)

	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tuple := ReleaseTuple{
		CompositionID:      fixture.compositionID,
		CompositionVersion: "v2",
		CompositionSHA256:  fixture.digest,
	}
	if ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, &tuple) == nil {
		t.Fatal("missing retained binding accepted")
	}
	if err := ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, nil); err != nil {
		t.Fatal("absent optional binding rejected", err)
	}
	// A version beyond 64 bits is grammatical but names no stored version:
	// the binding refuses it before it writes anything.
	beyond := tuple
	beyond.CompositionVersion = "v9223372036854775808"
	savepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var pgErr *pgconn.PgError
	if err := BindReleaseTupleTx(ctx, savepoint, releaseID, beyond, outputcontract.ReleaseScopeInternalDraft, fixture.now); err == nil || errors.As(err, &pgErr) {
		t.Fatalf("binding a version beyond 64 bits = %v, want a refusal before the insert", err)
	}
	if err := savepoint.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if err := BindReleaseTupleTx(ctx, tx, releaseID, tuple, outputcontract.ReleaseScopeInternalDraft, fixture.now); err != nil {
		t.Fatalf("bind release tuple: %v", err)
	}
	if err := ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, &tuple); err != nil {
		t.Fatal("valid retained binding rejected", err)
	}
	// Every member of the retained pin is compared: a tuple or scope that
	// differs in any one of them is refused.
	for name, differing := range map[string]struct {
		tuple ReleaseTuple
		scope string
	}{
		"another composition": {ReleaseTuple{CompositionID: uuid.New(), CompositionVersion: tuple.CompositionVersion, CompositionSHA256: tuple.CompositionSHA256}, outputcontract.ReleaseScopeInternalDraft},
		"another version":     {ReleaseTuple{CompositionID: tuple.CompositionID, CompositionVersion: "v1", CompositionSHA256: tuple.CompositionSHA256}, outputcontract.ReleaseScopeInternalDraft},
		"another digest":      {ReleaseTuple{CompositionID: tuple.CompositionID, CompositionVersion: tuple.CompositionVersion, CompositionSHA256: strings.Repeat("0", 64)}, outputcontract.ReleaseScopeInternalDraft},
		"another scope":       {tuple, "external_release"},
	} {
		if ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, differing.scope, &differing.tuple) == nil {
			t.Fatalf("a retained binding accepted %s", name)
		}
	}
	if ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, nil) == nil {
		t.Fatal("unclaimed retained binding accepted")
	}
	// G-35: the release is the binding's key. The database refuses a second
	// binding of one release, the same tuple included, and the first stays.
	changed := tuple
	changed.CompositionSHA256 = strings.Repeat("0", 64)
	for name, second := range map[string]struct {
		tuple ReleaseTuple
		scope string
	}{
		"the same tuple": {tuple, outputcontract.ReleaseScopeInternalDraft},
		"another scope":  {tuple, "external_release"},
		"another digest": {changed, outputcontract.ReleaseScopeInternalDraft},
	} {
		savepoint, err := tx.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		err = BindReleaseTupleTx(ctx, savepoint, releaseID, second.tuple, second.scope, fixture.now)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23505" || pgErr.ConstraintName != "report_composition_release_bindings_pkey" {
			t.Fatalf("a second binding of one release with %s = %v, want the release key to refuse it", name, err)
		}
		if err := savepoint.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, &tuple); err != nil {
		t.Fatal("refused rebinds changed the retained binding", err)
	}
	bound, err := releaseBoundVersions(ctx, tx, fixture.compositionID)
	if err != nil {
		t.Fatalf("load bound versions: %v", err)
	}
	if len(bound) != 1 || bound[0] != 2 {
		t.Fatalf("bound versions = %#v want [2]", bound)
	}
	// REQ-RC-027 (SP-17): retirement ends authoring and nothing else. A
	// release-bound composition retires, its response lists the bound
	// version, and neither the version nor its binding changes. A release
	// then resolves and binds a version of the retired resource, as one
	// admitted before the retirement does when its render completes. The
	// retirement reads no release state, so a failed release's binding, which
	// Reporting also records, is the same case.
	stored := func() string {
		t.Helper()
		var digest string
		var canonical []byte
		if err := tx.QueryRow(ctx, `SELECT composition_sha256, canonical_composition_bytes FROM report_composition_versions WHERE composition_id = $1 AND composition_version = 2`, fixture.compositionID).Scan(&digest, &canonical); err != nil {
			t.Fatal(err)
		}
		return digest + string(canonical)
	}
	before := stored()
	retire := draftVersionRequest{ClientTxnID: "retire-bound", BaseDraftVersion: 1, Normalized: []byte(`{"base_draft_version":1,"client_txn_id":"retire-bound"}`)}
	retired, err := newCompositionStore(db).retireResource(ctx, fixture.incidentID, fixture.compositionID, fixture.userID, retire, fixture.now.Add(time.Minute))
	if err != nil {
		t.Fatalf("retiring a release-bound resource: %v", err)
	}
	if view, ok := retired.payload.(resourceView); !ok || retired.status != http.StatusOK || view.RetiredAt == nil || len(view.ReleaseBoundVersions) != 1 || view.ReleaseBoundVersions[0] != "v2" {
		t.Fatalf("retirement of a release-bound resource answered %d %#v", retired.status, retired.payload)
	}
	if after := stored(); after != before {
		t.Fatal("retirement changed a release-bound version")
	}
	if err := ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, &tuple); err != nil {
		t.Fatal("retirement changed a release binding", err)
	}
	later := seedReportingReleaseForTuple(t, ctx, db, fixture)
	if _, err := ResolveReleaseTupleTx(ctx, tx, fixture.incidentID, "cartulary.report.default", "1", tuple); err != nil {
		t.Fatalf("resolving a version of a retired resource: %v", err)
	}
	if err := BindReleaseTupleTx(ctx, tx, later, tuple, outputcontract.ReleaseScopeInternalDraft, fixture.now.Add(2*time.Minute)); err != nil {
		t.Fatalf("binding a version of a retired resource: %v", err)
	}
	if err := ValidateRetainedReleaseBindingTx(ctx, tx, later, outputcontract.ReleaseScopeInternalDraft, &tuple); err != nil {
		t.Fatal("the later binding was not retained", err)
	}
	if after := stored(); after != before {
		t.Fatal("a later binding changed the version")
	}
}

type releaseTupleFixture struct {
	now             time.Time
	userID          uuid.UUID
	incidentID      uuid.UUID
	otherIncidentID uuid.UUID
	compositionID   uuid.UUID
	digest          string
	canonical       json.RawMessage
}

func seedReleaseTupleFixture(t testing.TB, ctx context.Context, db *pgtest.RollbackDB) releaseTupleFixture {
	t.Helper()
	now := time.Date(2026, 7, 7, 12, 0, 0, 0, time.UTC)
	userID := uuid.New()
	incidentID := uuid.New()
	otherIncidentID := uuid.New()
	compositionID := uuid.New()
	canonical, digest, err := canonicalComposition(resourceRecord{
		CompositionID: compositionID, IncidentID: incidentID,
		TemplateID: "cartulary.report.default", TemplateVersion: "1",
		Draft: storedDraft(`[]`, `[]`, "[{\"authored_text_id\":\"text\",\"text_role\":\"authored_text\",\"body\":\"R&D <review>\u2028\u2029\",\"disclosure_partition_ref\":\"internal_only\"}]"),
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO users (id, email, display_name, password_hash, mfa_required, is_active, is_deployment_admin, created_at, updated_at)
VALUES ($1, 'tuple-owner@example.test', 'Tuple Owner', 'hash', false, true, false, $2, $2)
`, userID, now); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	for _, incident := range []struct {
		id  uuid.UUID
		key string
	}{
		{id: incidentID, key: "IR-TUPLE"},
		{id: otherIncidentID, key: "IR-TUPLE-OTHER"},
	} {
		if _, err := db.Exec(ctx, `
INSERT INTO incidents (id, incident_key, incident_key_canonical, title, status, created_by_user_id, updated_by_user_id, created_at, updated_at)
VALUES ($1, $2, $2, $3, 'active', $4, $4, $5, $5)
`, incident.id, incident.key, incident.key+" title", userID, now); err != nil {
			t.Fatalf("seed incident %s: %v", incident.key, err)
		}
	}
	if _, err := db.Exec(ctx, `
INSERT INTO report_compositions (
    composition_id, incident_id, created_by_user_id, template_id, template_version,
    draft_version, canonical_draft_bytes, latest_composition_version, created_at, updated_at
)
VALUES ($1, $2, $3, 'cartulary.report.default', '1', 1, $5, 2, $4, $4)
`, compositionID, incidentID, userID, now, []byte(storedDraft(`[]`, `[]`, `[]`))); err != nil {
		t.Fatalf("seed composition: %v", err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO report_composition_versions (
    composition_id, composition_version, composition_sha256, canonical_composition_bytes, created_by_user_id, created_at
)
VALUES ($1, 2, $2, $3, $4, $5)
`, compositionID, digest, []byte(canonical), userID, now); err != nil {
		t.Fatalf("seed composition version: %v", err)
	}
	return releaseTupleFixture{
		now:             now,
		userID:          userID,
		incidentID:      incidentID,
		otherIncidentID: otherIncidentID,
		compositionID:   compositionID,
		digest:          digest,
		canonical:       canonical,
	}
}

func seedReportingReleaseForTuple(t testing.TB, ctx context.Context, db *pgtest.RollbackDB, fixture releaseTupleFixture) uuid.UUID {
	t.Helper()
	// Minimal relational fixture for the Composition binding facade. It is
	// not a rendered release or evidence of Reporting artifact conformance.
	// Each call seeds another snapshot and release.
	jobID := uuid.New()
	snapshotID := uuid.New()
	releaseID := uuid.New()
	if _, err := db.Exec(ctx, `
INSERT INTO jobs (
    job_id, scope_kind, incident_id, status, cancelable, submitted_by_user_id, submitted_at, updated_at, progress_completed, auth_policy, handler_name, job_kind, progress_unit_id
)
VALUES ($1, 'incident', $2, 'queued', true, $3, $4, $4, 0, 'incident_membership', 'snapshot_reporting.job_worker_v2', 'snapshot_reporting.snapshot_create_v4', 'snapshot_reporting.snapshot_create.materialization.v1')
`, jobID, fixture.incidentID, fixture.userID, fixture.now); err != nil {
		t.Fatalf("seed job: %v", err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO reporting_snapshots (
    snapshot_id, incident_id, created_by_user_id, client_txn_id, snapshot_at, source_change_set_high_watermark,
    source_boundary_json, derivation_version, source_capture_sha256, create_job_id, created_at
)
VALUES ($1, $2, $3, $7, $4, 'cartulary.source_boundary.v1:test',
        '{}'::jsonb, 'cartulary.reporting_derivation_profile.v2', $5, $6, $4)
`, snapshotID, fixture.incidentID, fixture.userID, fixture.now, strings.Repeat("c", 64), jobID, "txn-snapshot-"+snapshotID.String()); err != nil {
		t.Fatalf("seed snapshot: %v", err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO reporting_releases (
    release_id, incident_id, snapshot_id, created_by_user_id, client_txn_id, release_scope, release_state,
    snapshot_at, source_change_set_high_watermark, derivation_version, export_model_sha256,
    template_id, template_version, redaction_profile_id, redaction_profile_version, redaction_profile_sha256,
    output_kind, output_media_type, output_sha256, redaction_manifest_sha256, redaction_manifest_json,
    create_job_id, recipient_partition_refs, output_options, graph_projection_refs,
    render_admitted_at, created_at, updated_at
)
VALUES ($1, $2, $3, $4, $11, 'internal_draft', 'approved',
        $5, 'cartulary.source_boundary.v1:test', 'cartulary.reporting_derivation_profile.v2', $6,
        'cartulary.report.default', '1', 'cartulary.redaction.internal', '1', $7,
        'slidev', 'text/html', $8, $9, '{"schema_id":"cartulary.redaction_manifest.v5","container_decisions":[]}'::jsonb,
        $10, '[]'::jsonb, '{}'::jsonb, '[]'::jsonb,
        $5, $5, $5)
`, releaseID, fixture.incidentID, snapshotID, fixture.userID, fixture.now, strings.Repeat("c", 64), strings.Repeat("d", 64), strings.Repeat("e", 64), strings.Repeat("f", 64), jobID, "txn-release-"+releaseID.String()); err != nil {
		t.Fatalf("seed release: %v", err)
	}
	return releaseID
}
