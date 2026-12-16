package reportcomposition

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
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
	t.Run("retained bytes are revalidated independently of the stored digest column", func(t *testing.T) {
		altered := bytes.Replace(fixture.canonical, []byte(`"template_version":"1"`), []byte(`"template_version":"2"`), 1)
		if bytes.Equal(altered, fixture.canonical) {
			t.Fatal("tamper fixture did not change bytes")
		}
		if _, err := tx.Exec(ctx, `UPDATE report_composition_versions SET canonical_composition_bytes=$1 WHERE composition_id=$2 AND composition_version=2`, altered, fixture.compositionID); err != nil {
			t.Fatal(err)
		}
		_, err := ResolveReleaseTupleTx(ctx, tx, fixture.incidentID, "cartulary.report.default", "1", ReleaseTuple{CompositionID: fixture.compositionID, CompositionVersion: "v2", CompositionSHA256: fixture.digest})
		var invalid *ReleaseTupleError
		if !errors.As(err, &invalid) || invalid.Code != CodeDigestMismatch {
			t.Fatalf("tampered retained source admitted: %v", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE report_composition_versions SET canonical_composition_bytes=$1 WHERE composition_id=$2 AND composition_version=2`, fixture.canonical, fixture.compositionID); err != nil {
			t.Fatal(err)
		}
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
	if err := BindReleaseTupleTx(ctx, tx, releaseID, tuple, outputcontract.ReleaseScopeInternalDraft, fixture.now); err != nil {
		t.Fatalf("bind release tuple: %v", err)
	}
	if err := ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, outputcontract.ReleaseScopeInternalDraft, &tuple); err != nil {
		t.Fatal("valid retained binding rejected", err)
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
	// REQ-RC-026/027: a resource with a release-bound version cannot be
	// retired; the route reports composition_version_bound.
	retire := draftVersionRequest{ClientTxnID: "retire-bound", BaseDraftVersion: 1, Normalized: []byte(`{"base_draft_version":1,"client_txn_id":"retire-bound"}`)}
	if _, err := newCompositionStore(db).retireResource(ctx, fixture.incidentID, fixture.compositionID, fixture.userID, retire, fixture.now.Add(time.Minute)); !errors.Is(err, errVersionBound) {
		t.Fatalf("retiring a release-bound resource = %v, want errVersionBound", err)
	}
	var retired bool
	if err := tx.QueryRow(ctx, `SELECT retired_at IS NOT NULL FROM report_compositions WHERE composition_id = $1`, fixture.compositionID).Scan(&retired); err != nil || retired {
		t.Fatalf("rejected retirement changed the resource: retired=%v err=%v", retired, err)
	}
	recorder := httptest.NewRecorder()
	httpapi.WriteAPIError(recorder, httptest.NewRequest(http.MethodDelete, "/", nil), failure(errVersionBound))
	var envelope struct {
		Error struct {
			Code    string
			Details map[string]any
		}
	}
	if recorder.Code != http.StatusConflict || json.Unmarshal(recorder.Body.Bytes(), &envelope) != nil || envelope.Error.Code != "conflict" || envelope.Error.Details["validation_code"] != "composition_version_bound" {
		t.Fatalf("version-bound response = %d %s", recorder.Code, recorder.Body.String())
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
VALUES ($1, $2, $3, 'txn-snapshot', $4, 'cartulary.source_boundary.v1:test',
        '{}'::jsonb, 'cartulary.reporting_derivation_profile.v2', $5, $6, $4)
`, snapshotID, fixture.incidentID, fixture.userID, fixture.now, strings.Repeat("c", 64), jobID); err != nil {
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
VALUES ($1, $2, $3, $4, 'txn-release', 'internal_draft', 'approved',
        $5, 'cartulary.source_boundary.v1:test', 'cartulary.reporting_derivation_profile.v2', $6,
        'cartulary.report.default', '1', 'cartulary.redaction.internal', '1', $7,
        'slidev', 'text/html', $8, $9, '{"schema_id":"cartulary.redaction_manifest.v5","container_decisions":[]}'::jsonb,
        $10, '[]'::jsonb, '{}'::jsonb, '[]'::jsonb,
        $5, $5, $5)
`, releaseID, fixture.incidentID, snapshotID, fixture.userID, fixture.now, strings.Repeat("c", 64), strings.Repeat("d", 64), strings.Repeat("e", 64), strings.Repeat("f", 64), jobID); err != nil {
		t.Fatalf("seed release: %v", err)
	}
	return releaseID
}
