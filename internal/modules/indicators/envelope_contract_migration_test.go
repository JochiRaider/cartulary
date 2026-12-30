package indicators_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestIndicatorEnvelopeHeadSchemaContract_Integration(t *testing.T) {
	harness := pgtest.Start(t)
	db := harness.BeginRollbackDBT(t, "indicator-envelope-head-contract")
	ctx := context.Background()

	const (
		actorID     = "57000000-0000-4000-8000-000000000001"
		incidentID  = "57000000-0000-4000-8000-000000000002"
		indicatorID = "57000000-0000-4000-8000-000000000003"
		sourceID    = "57000000-0000-4000-8000-000000000004"
		otherIncID  = "57000000-0000-4000-8000-000000000007"
		otherSrcID  = "57000000-0000-4000-8000-000000000008"
		dedupeKey   = "domain_name:contract.example"
	)
	if _, err := db.Exec(ctx, `
INSERT INTO users (id, email, display_name, password_hash)
VALUES ($1, 'indicator-contract@example.test', 'Indicator Contract', 'not-used')
`, actorID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id
)
VALUES ($1, 'IR-IND-CONTRACT', 'ir-ind-contract', 'Indicator contract', 'active', $2, $2)
`, incidentID, actorID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id
)
VALUES ($1, 'IR-IND-CONTRACT-OTHER', 'ir-ind-contract-other', 'Other incident', 'active', $2, $2)
`, otherIncID, actorID); err != nil {
		t.Fatal(err)
	}
	envelopetest.InsertEnvelope(t, db, envelopetest.Envelope{
		RecordID: uuid.MustParse(indicatorID), IncidentID: uuid.MustParse(incidentID),
		RecordType: "indicator", CreatedBy: uuid.MustParse(actorID), RowVersion: 3,
	})
	envelopetest.InsertEnvelope(t, db, envelopetest.Envelope{
		RecordID: uuid.MustParse(sourceID), IncidentID: uuid.MustParse(incidentID),
		RecordType: "timeline_event", CreatedBy: uuid.MustParse(actorID), RowVersion: 2,
	})
	envelopetest.InsertEnvelope(t, db, envelopetest.Envelope{
		RecordID: uuid.MustParse(otherSrcID), IncidentID: uuid.MustParse(otherIncID),
		RecordType: "timeline_event", CreatedBy: uuid.MustParse(actorID),
	})
	if _, err := db.Exec(ctx, `
INSERT INTO indicators (
	record_id, incident_id, indicator_type, value_kind, display_value,
	normalized_value, dedupe_key
)
VALUES ($1, $2, 'domain_name', 'atomic', 'contract.example', 'contract.example', $3)
`, indicatorID, incidentID, dedupeKey); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO indicator_observations (
    indicator_observation_id, incident_id, source_record_id, source_field_key,
    origin_kind, origin_locator, observed_text, parsed_indicator_type,
    normalized_candidate, resolution_status, created_by_user_id
)
VALUES (
    '57000000-0000-4000-8000-000000000005', $1, $2, 'timeline.raw_activity_text',
    'manual_entry', 'record://source/field/0:16', 'contract.example', 'domain_name',
    'contract.example', 'unresolved', $3
)
`, incidentID, sourceID, actorID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO indicator_state_intervals (
    indicator_state_interval_id, incident_id, indicator_record_id,
    lifecycle_state, valid_from, support_refs, created_by_user_id
)
VALUES (
    '57000000-0000-4000-8000-000000000006', $1, $2,
    'active', now(), jsonb_build_array($3::text), $4
)
`, incidentID, indicatorID, sourceID, actorID); err != nil {
		t.Fatal(err)
	}

	expectRejection := func(want string, query string, args ...any) {
		t.Helper()
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := tx.Rollback(ctx); err != nil {
				t.Fatalf("roll back rejected Indicator statement: %v", err)
			}
		}()
		_, err = tx.Exec(ctx, query, args...)
		requireIndicatorContractRejection(t, err, want)
	}

	for _, text := range []any{nil, "", " \t", "retained"} {
		if _, err := db.Exec(ctx, `UPDATE indicators SET defanged_value=$2,stix_pattern=$2 WHERE record_id=$1`, indicatorID, text); err != nil {
			t.Fatalf("store optional presentation %#v: %v", text, err)
		}
		var exact bool
		if err := db.QueryRow(ctx, `SELECT defanged_value IS NOT DISTINCT FROM $2::text AND stix_pattern IS NOT DISTINCT FROM $2::text FROM indicators WHERE record_id=$1`, indicatorID, text).Scan(&exact); err != nil || !exact {
			t.Fatalf("stored optional presentation %#v exact=%v error=%v", text, exact, err)
		}
	}
	for _, text := range []any{nil, "", " \t", "retained"} {
		if _, err := db.Exec(ctx, `UPDATE indicator_state_intervals SET rationale=$2,assessor=$2 WHERE indicator_record_id=$1`, indicatorID, text); err != nil {
			t.Fatalf("store optional interval text %#v: %v", text, err)
		}
		var exact bool
		if err := db.QueryRow(ctx, `SELECT rationale IS NOT DISTINCT FROM $2::text AND assessor IS NOT DISTINCT FROM $2::text FROM indicator_state_intervals WHERE indicator_record_id=$1`, indicatorID, text).Scan(&exact); err != nil || !exact {
			t.Fatalf("stored optional interval text %#v exact=%v error=%v", text, exact, err)
		}
	}
	expectRejection("indicators_required_text_ck", `UPDATE indicators SET display_value='' WHERE record_id=$1`, indicatorID)
	expectRejection("indicators_required_text_ck", `UPDATE indicators SET normalized_value='',dedupe_key='domain_name:' WHERE record_id=$1`, indicatorID)
	expectRejection("indicators_required_text_ck", `UPDATE indicators SET hash_algorithm='',hash_value='a' WHERE record_id=$1`, indicatorID)

	if err := indicatorMirrorColumnsAbsent(db); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"row_version", "created_at", "updated_at", "created_by_user_id", "updated_by_user_id", "deleted_at", "deleted_by_user_id"} {
		t.Run("reject mirror "+column, func(t *testing.T) {
			tx, err := db.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := tx.Rollback(ctx); err != nil {
					t.Fatal(err)
				}
			}()
			if _, err := tx.Exec(ctx, "ALTER TABLE indicators ADD COLUMN "+pgx.Identifier{column}.Sanitize()+" text"); err != nil {
				t.Fatal(err)
			}
			if err := indicatorMirrorColumnsAbsent(tx); err == nil || !strings.Contains(err.Error(), "count 1") {
				t.Fatalf("single forbidden column %s must be rejected: %v", column, err)
			}
		})
	}
	if err := indicatorMirrorColumnsAbsent(db); err != nil {
		t.Fatal(err)
	}
	requireIndicatorContractConstraintsValidated(t, db)

	expectRejection("indicators_indicator_type_ck", `
INSERT INTO indicators (
    record_id, incident_id, indicator_type, value_kind, display_value, normalized_value, dedupe_key
) VALUES (
    '57000000-0000-4000-8000-000000000011', $1, 'legacy_domain', 'atomic',
    'invalid.example', 'invalid.example', 'legacy_domain:invalid.example'
)
`, incidentID)
	expectRejection("indicator_state_intervals_lifecycle_state_ck", `
INSERT INTO indicator_state_intervals (
    incident_id, indicator_record_id, lifecycle_state, valid_from,
    support_refs, created_by_user_id
) VALUES ($1, $2, 'unknown', now(), '[]'::jsonb, $3)
`, incidentID, indicatorID, actorID)
	expectRejection("indicator_observations_resolution_tuple_ck", `
INSERT INTO indicator_observations (
    incident_id, source_record_id, source_field_key, origin_kind,
    origin_locator, observed_text, resolution_status,
    resolved_indicator_record_id, created_by_user_id
) VALUES (
    $1, $2, 'timeline.raw_activity_text', 'manual_entry',
    'record://source/field/0:1', 'x', 'resolved', $3, $4
)
`, incidentID, sourceID, indicatorID, actorID)
	expectRejection("indicator lifecycle support reference is outside the incident", `
INSERT INTO indicator_state_intervals (
    incident_id, indicator_record_id, lifecycle_state, valid_from,
    support_refs, created_by_user_id
) VALUES ($1, $2, 'active', now(), jsonb_build_array($3::text), $4)
`, incidentID, indicatorID, otherSrcID, actorID)
	expectRejection("indicator_state_intervals_support_refs_ck", `
INSERT INTO indicator_state_intervals (
    incident_id, indicator_record_id, lifecycle_state, valid_from,
    support_refs, created_by_user_id
) VALUES ($1, $2, 'active', now(), 'null'::jsonb, $3)
`, incidentID, indicatorID, actorID)
}

func indicatorMirrorColumnsAbsent(db interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) error {
	var count int
	if err := db.QueryRow(context.Background(), `
SELECT count(*)
  FROM information_schema.columns
 WHERE table_schema = 'public'
   AND table_name = 'indicators'
   AND column_name = ANY($1::text[])
`, []string{
		"row_version", "created_at", "updated_at", "created_by_user_id",
		"updated_by_user_id", "deleted_at", "deleted_by_user_id",
	}).Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("forbidden Indicator mirror columns: count %d, want 0", count)
	}
	return nil
}

func requireIndicatorContractConstraintsValidated(t testing.TB, db dbport.DB) {
	t.Helper()
	var invalidCount int
	if err := db.QueryRow(context.Background(), `
SELECT count(*)
  FROM pg_constraint
 WHERE connamespace = 'public'::regnamespace
   AND conname = ANY($1::text[])
   AND NOT convalidated
`, []string{
		"indicator_active_identities_indicator_fkey",
		"indicator_active_identities_record_envelope_fkey",
		"indicators_indicator_type_ck",
		"indicator_observations_resolution_tuple_ck",
		"indicator_state_intervals_lifecycle_state_ck",
		"indicator_state_intervals_support_refs_ck",
	}).Scan(&invalidCount); err != nil {
		t.Fatal(err)
	}
	if invalidCount != 0 {
		t.Fatalf("unvalidated Indicator contract constraints = %d", invalidCount)
	}
}

func expectIndicatorContractRejection(t testing.TB, db *sql.DB, want string, query string, args ...any) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), query, args...)
	requireIndicatorContractRejection(t, err, want)
}

func requireIndicatorContractRejection(t testing.TB, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatal("invalid Indicator contract row unexpectedly succeeded")
	} else {
		var postgresError *pgconn.PgError
		constraint := ""
		if errors.As(err, &postgresError) {
			constraint = postgresError.ConstraintName
		}
		if !strings.Contains(err.Error(), want) && constraint != want {
			t.Fatalf("contract rejection = %v, constraint = %q, want %q", err, constraint, want)
		}
	}
}
