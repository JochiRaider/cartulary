package revisions_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"

	"github.com/google/uuid"
)

type historySeed struct {
	IncidentID  uuid.UUID
	ActorID     uuid.UUID
	RecordID    uuid.UUID
	ChangeSetID uuid.UUID
	CreatedAt   time.Time
	Source      string
	SequenceNo  int
	TargetKind  string
	Operation   string
	RowVersion  int64
}

func seedRecord(t testing.TB, db *sql.DB, server *appserver.Server, login authcookietest.AuthCookies, actorID uuid.UUID, incidentKey string) (uuid.UUID, uuid.UUID) {
	t.Helper()
	incident := appsupport.CreateIncident(t, server, login, map[string]any{
		"client_txn_id": "txn-" + strings.ToLower(strings.ReplaceAll(incidentKey, "-", "")),
		"incident_key":  incidentKey,
		"title":         "History " + incidentKey,
	})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	recordID := uuid.New()
	entitytest.SeedHostRecord(t, db, incidentID, actorID, recordID, "History Host", "history_revision-host", "", "")
	return incidentID, recordID
}

// advanceRecordFixture keeps the retained Host/Identity envelope mirror exact
// while synthetic revision fixtures advance an envelope outside the production
// writer. Migration 36 intentionally rejects a committed half-update.
func advanceRecordFixture(t testing.TB, db *sql.DB, recordID uuid.UUID, rowVersion int64) {
	t.Helper()
	advanceRecordFixtureWithAudit(t, db, recordID, rowVersion, nil, nil)
}

func advanceRecordFixtureWithAudit(
	t testing.TB,
	db *sql.DB,
	recordID uuid.UUID,
	rowVersion int64,
	updatedAt *time.Time,
	updatedBy *uuid.UUID,
) {
	t.Helper()
	ctx := context.Background()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin record fixture advance: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `
UPDATE records
   SET row_version = GREATEST(row_version, $2),
       created_at = LEAST(created_at, COALESCE($3, created_at)),
       updated_at = COALESCE($3, updated_at),
       updated_by_user_id = COALESCE($4, updated_by_user_id)
 WHERE record_id = $1
`, recordID, rowVersion, updatedAt, updatedBy); err != nil {
		t.Fatalf("advance record fixture envelope: %v", err)
	}
	for _, table := range []string{"hosts", "identities"} {
		if _, err := tx.ExecContext(ctx, `
UPDATE `+table+` AS source
   SET row_version = envelope.row_version,
       created_at = envelope.created_at,
       updated_at = envelope.updated_at,
       created_by_user_id = envelope.created_by_user_id,
       updated_by_user_id = envelope.updated_by_user_id
  FROM records AS envelope
 WHERE source.record_id = envelope.record_id
   AND envelope.record_id = $1
`, recordID); err != nil {
			t.Fatalf("advance record fixture %s mirror: %v", table, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit record fixture advance: %v", err)
	}
}

func seedHistoryChangeSet(t testing.TB, db *sql.DB, seed historySeed) {
	t.Helper()
	seedChangeSet(t, db, seed)
	seedHistoryMutation(t, db, seed)
	if seed.RowVersion > 0 {
		beforePayload := canonicalRowSnapshot(
			seed.RecordID,
			seed.IncidentID,
			seed.ActorID,
			"host",
			"cartulary.revisions.snapshot.host.v1",
			seed.RowVersion-1,
			map[string]any{"display_name": "before-" + seed.Operation},
		)
		if seed.RowVersion == 1 {
			beforePayload = nil
		}
		afterPayload := canonicalRowSnapshot(
			seed.RecordID,
			seed.IncidentID,
			seed.ActorID,
			"host",
			"cartulary.revisions.snapshot.host.v1",
			seed.RowVersion,
			map[string]any{"display_name": "after-" + seed.Operation},
		)
		beforeJSON := jsonOrNil(t, beforePayload)
		afterJSON := jsonOrNil(t, afterPayload)
		if _, err := db.ExecContext(context.Background(), `
INSERT INTO record_revisions (change_set_id, record_id, row_version, before_json, after_json, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (record_id, row_version) DO NOTHING
`, seed.ChangeSetID, seed.RecordID, seed.RowVersion, beforeJSON, afterJSON, seed.CreatedAt); err != nil {
			t.Fatalf("seed record revision: %v", err)
		}
		advanceRecordFixture(t, db, seed.RecordID, seed.RowVersion)
	}
}

func seedChangeSet(t testing.TB, db *sql.DB, seed historySeed) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO change_sets (change_set_id, incident_id, actor_user_id, source, created_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (change_set_id) DO NOTHING
`, seed.ChangeSetID, seed.IncidentID, seed.ActorID, seed.Source, seed.CreatedAt); err != nil {
		t.Fatalf("seed change set: %v", err)
	}
}

func seedHistoryMutation(t testing.TB, db *sql.DB, seed historySeed) {
	t.Helper()
	seedChangeSet(t, db, seed)
	beforePayload := canonicalRowSnapshot(seed.RecordID, seed.IncidentID, seed.ActorID, "host", "cartulary.revisions.snapshot.host.v1", 1, map[string]any{"display_name": "before-" + seed.Operation})
	afterPayload := canonicalRowSnapshot(seed.RecordID, seed.IncidentID, seed.ActorID, "host", "cartulary.revisions.snapshot.host.v1", 2, map[string]any{"display_name": "after-" + seed.Operation})
	targetID := seed.RecordID.String()
	if seed.TargetKind == "entity_alias" {
		// A complete retained Entity Alias value, as its source owner requires.
		aliasID := uuid.NewSHA1(seed.ChangeSetID, []byte(strconv.Itoa(seed.SequenceNo)))
		targetID = "entity_alias:" + aliasID.String()
		beforePayload = nil
		afterPayload = map[string]any{
			"entity_alias_id": aliasID.String(), "incident_id": seed.IncidentID.String(), "record_id": seed.RecordID.String(),
			"entity_type": "host", "raw_text": "retained-alias", "normalized_text": "retained-alias", "classification": "suggestion_only",
			"created_by_user_id": seed.ActorID.String(), "created_at": seed.CreatedAt.UTC().Format(time.RFC3339Nano), "deleted_at": nil,
		}
	}

	if _, err := db.ExecContext(context.Background(), `
INSERT INTO change_set_mutations (
    change_set_id,
    sequence_no,
    target_kind,
    target_id,
    operation_kind,
    before_version_id,
    after_version_id,
    before_value,
    after_value,
    history_record_ids,
    history_entry_record_ids
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, ARRAY[$10::uuid], ARRAY[$10::uuid])
ON CONFLICT (change_set_id, sequence_no) DO NOTHING
`, seed.ChangeSetID, seed.SequenceNo, seed.TargetKind, targetID, seed.Operation, versionID(seed, "before"), versionID(seed, "after"), jsonOrNil(t, beforePayload), jsonOrNil(t, afterPayload), seed.RecordID); err != nil {
		t.Fatalf("seed change-set mutation: %v", err)
	}
}

func jsonOrNil(t testing.TB, value any) any {
	t.Helper()
	if value == nil {
		return nil
	}
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal history fixture json: %v", err)
	}
	return string(payload)
}

func canonicalRowSnapshot(recordID uuid.UUID, incidentID uuid.UUID, actorID uuid.UUID, recordType string, schemaID string, version int64, source map[string]any) map[string]any {
	clonedSource := make(map[string]any, len(source)+3)
	// These fixtures author complete canonical row facts, including nullable fields.
	// They are not a reader for previously persisted or schema-less history.
	fixtureFields := map[string]string{
		"host":           "display_name hostname aad_device_id fqdn entity_origin seed_entity_mention_id host_state merged_into_record_id location os_platform business_owner criticality containment_status",
		"party":          "display_name party_kind organization_name role_title primary_email timezone_name external_ref notes",
		"timeline_event": "date_entered_text analyst_text mitre_stage_text device_object_text ip_address_text activity_utc_text activity_local_text raw_activity_text activity_synopsis_text data_source_text activity_time_pair_state capture_state reviewed_at reviewed_by_user_id superseded_at superseded_by_user_id activity_utc_generated activity_local_generated",
		"evidence":       "title lifecycle_state requested_at received_at storage_ref blob_hash collector_party_text collector_party_id source_party_text source_party_id upload_state object_blob_id owner_user_id",
	}
	for _, key := range strings.Fields(fixtureFields[recordType]) {
		clonedSource[key] = nil
	}
	if recordType == "host" {
		clonedSource["host_state"] = "canonical"
		clonedSource["entity_origin"] = "entity_sheet"
	}
	if recordType == "timeline_event" {
		clonedSource["activity_utc_generated"] = false
		clonedSource["activity_local_generated"] = false
		clonedSource["activity_time_pair_state"] = "disabled"
	}

	for key, value := range source {
		clonedSource[key] = value
	}
	clonedSource["record_id"] = recordID.String()
	clonedSource["incident_id"] = incidentID.String()
	switch recordType {
	case "host", "timeline_event":
		clonedSource["row_version"] = version
		clonedSource["created_by_user_id"] = actorID.String()
		clonedSource["updated_by_user_id"] = actorID.String()
	}
	switch recordType {
	case "host", "evidence":
		clonedSource["created_at"] = "2000-01-01T00:00:00Z"
		clonedSource["updated_at"] = "2000-01-01T00:00:00Z"
	case "timeline_event":
		clonedSource["recorded_at"] = "2000-01-01T00:00:00Z"
		clonedSource["edited_at"] = "2000-01-01T00:00:00Z"
	}
	return map[string]any{
		"snapshot_schema_id": schemaID,
		"record": map[string]any{
			"record_id":          recordID.String(),
			"incident_id":        incidentID.String(),
			"record_type":        recordType,
			"row_version":        version,
			"created_at":         "2000-01-01T00:00:00Z",
			"created_by_user_id": actorID.String(),
			"updated_at":         "2000-01-01T00:00:00Z",
			"updated_by_user_id": actorID.String(),
			"deleted_at":         nil,
			"deleted_by_user_id": nil,
		},
		"source": clonedSource,
	}
}

func versionID(seed historySeed, suffix string) string {
	return seed.TargetKind + ":" + seed.RecordID.String() + ":" + suffix
}

func mustUUID(t testing.TB, value string) uuid.UUID {
	t.Helper()
	parsed, err := uuid.Parse(value)
	if err != nil {
		t.Fatalf("parse uuid %q: %v", value, err)
	}
	return parsed
}
