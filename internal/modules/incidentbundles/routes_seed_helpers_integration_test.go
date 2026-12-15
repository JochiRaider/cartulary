package incidentbundles_test

// Seeding: the portable incident state the round-trip and failure tests
// export, written through routes and, where no route exists, through SQL.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/blobref"
	indicatortest "github.com/JochiRaider/cartulary/internal/modules/indicators/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/google/uuid"
)

type seededPortableEvidence struct {
	BlobBytes        []byte
	BlobSHA          string
	ObjectBlobID     string
	EvidenceRecordID string
}

type seededIncidentBundlePortableState struct {
	seededPortableEvidence
	HistoryHostRecordID      string
	PartyRecordID            string
	FindingArtifactRecordID  string
	QueryArtifactRecordID    string
	KeywordArtifactRecordID  string
	HandoffArtifactRecordID  string
	SavedViewID              string
	ReversibleChangeSetID    string
	NonReversibleChangeSetID string
}

func seedIncidentBundlePortableState(t testing.TB, harness *appsupport.ServerHarness, incidentID string, timelineRecordID string, actorUserID string) seededIncidentBundlePortableState {
	t.Helper()
	ctx := context.Background()
	incidentUUID := uuid.MustParse(incidentID)
	timelineUUID := uuid.MustParse(timelineRecordID)
	actorUUID := uuid.MustParse(actorUserID)
	if _, err := harness.DB.Exec(`
INSERT INTO record_tags (incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id)
VALUES ($1, $2, 'ExtensionProfile Portability', 'extensionprofile portability', $3)
`, incidentID, timelineRecordID, actorUserID); err != nil {
		t.Fatalf("seed record tag: %v", err)
	}

	historyHostID := uuid.New()
	insertHostRecord(t, harness.DB, incidentUUID, historyHostID, actorUUID, "portable host before", "portable-host")
	envelopeTx, err := harness.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin portable host envelope normalization: %v", err)
	}
	defer func() { _ = envelopeTx.Rollback() }()
	if _, err := envelopeTx.Exec(`
UPDATE records
   SET created_at = '2026-05-25T16:59:00Z',
       updated_at = '2026-05-25T16:59:00Z'
 WHERE record_id = $1
`, historyHostID); err != nil {
		t.Fatalf("normalize portable host envelope time: %v", err)
	}
	if _, err := envelopeTx.Exec(`
UPDATE hosts
   SET created_at = '2026-05-25T16:59:00Z',
       updated_at = '2026-05-25T16:59:00Z'
 WHERE record_id = $1
`, historyHostID); err != nil {
		t.Fatalf("normalize portable host source time: %v", err)
	}
	if err := envelopeTx.Commit(); err != nil {
		t.Fatalf("commit portable host envelope normalization: %v", err)
	}

	seedPortableCreationHistory(t, harness, historyHostID)

	identityID := uuid.New()
	if _, err := harness.DB.Exec(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'identity', $3, $3)
`, identityID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed identity envelope: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO identities (
    record_id, incident_id, display_name, upn, email, sam_account_name,
    entity_origin, identity_state, row_version, created_at, updated_at,
    created_by_user_id, updated_by_user_id
)
SELECT
    envelope.record_id, envelope.incident_id, 'Portable Identity', 'portable.identity@example.test',
    'portable.identity@example.test', 'portable.identity', 'entity_import',
    'canonical', envelope.row_version, envelope.created_at, envelope.updated_at,
    envelope.created_by_user_id, envelope.updated_by_user_id
  FROM records AS envelope
 WHERE envelope.record_id = $1
   AND envelope.incident_id = $2
`, identityID, incidentUUID); err != nil {
		t.Fatalf("seed identity row: %v", err)
	}
	assessmentID := uuid.New()
	if _, err := harness.DB.Exec(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'assessment', $3, $3)
`, assessmentID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed assessment envelope: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO assessments (
    record_id, incident_id, subject_record_id, subject_type,
    assessment_state, confidence_score, assessor_user_id, rationale
)
VALUES ($1, $2, $3, 'host', 'suspected', 70, $4, 'Portable assessment')
`, assessmentID, incidentUUID, historyHostID, actorUUID); err != nil {
		t.Fatalf("seed assessment row: %v", err)
	}

	indicatorID := uuid.New()
	indicatorTimestamp := time.Now().UTC().Truncate(time.Microsecond)
	if _, err := harness.DB.Exec(`
INSERT INTO records (
    record_id, incident_id, record_type, created_at, created_by_user_id,
    updated_at, updated_by_user_id
)
VALUES ($1, $2, 'indicator', $3, $4, $3, $4)
`, indicatorID, incidentUUID, indicatorTimestamp, actorUUID); err != nil {
		t.Fatalf("seed indicator envelope: %v", err)
	}
	indicatortest.SeedSubtype(t, harness.DB, incidentUUID, indicatorID, "domain_name", "atomic", "portable.example.test")
	if _, err := harness.DB.Exec(`
INSERT INTO indicator_observations (
    incident_id, source_record_id, source_field_key, origin_kind, origin_locator,
    observed_text, parsed_indicator_type, normalized_candidate, resolution_status,
    resolved_indicator_record_id, row_version, created_by_user_id, resolved_by_user_id,
    resolved_at, resolution_method, deleted_at, deleted_by_user_id
)
VALUES ($1, $2, 'timeline.activity_synopsis_text', 'extraction', 'extension_profile', 'portable.example.test', 'domain_name', 'portable.example.test', 'resolved', $3, 2, $4, $4, now(), 'fixture', now(), $4)
`, incidentUUID, timelineUUID, indicatorID, actorUUID); err != nil {
		t.Fatalf("seed indicator observation: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO indicator_state_intervals (
    incident_id, indicator_record_id, lifecycle_state, valid_from, support_refs,
    row_version, created_by_user_id, deleted_at, deleted_by_user_id
)
VALUES ($1, $2, 'active', now(), '[]'::jsonb, 2, $3, now(), $3)
`, incidentUUID, indicatorID, actorUUID); err != nil {
		t.Fatalf("seed indicator lifecycle tombstone: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO entity_mentions (
    source_record_id, entity_type, source_field_key, origin_kind, origin_locator,
    raw_text, normalized_text, resolution_status, row_version, ordinal,
    created_by_user_id, resolved_record_id, resolved_by_user_id, resolved_at, resolution_method
)
VALUES ($1, 'host', 'timeline.activity_synopsis_text', 'manual_entry', 'extension_profile', 'portable host', 'portable host', 'resolved', 1, 1, $2, $3, $2, now(), 'fixture')
`, timelineUUID, actorUUID, historyHostID); err != nil {
		t.Fatalf("seed entity mention: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO record_links (
    incident_id, src_record_id, dst_record_id, link_type, field_key, provenance,
    owner_user_id, created_by_user_id, decided_at
)
VALUES ($1, $2, $3, 'observed_on_host', 'timeline.host_refs', 'manual', $4, $4, now())
`, incidentUUID, timelineUUID, historyHostID, actorUUID); err != nil {
		t.Fatalf("seed record link: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO timeline_time_conversion_profiles (
    incident_id, enabled, local_offset_minutes, local_label, updated_by_user_id
)
VALUES ($1, true, -300, 'America/New_York', $2)
`, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed timeline time conversion profile: %v", err)
	}
	partyRecordID := uuid.New()
	if _, err := harness.DB.Exec(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'party', $3, $3)
`, partyRecordID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed party envelope: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO parties (
    record_id, incident_id, display_name, party_kind, organization_name,
    role_title, primary_email, timezone_name, external_ref, notes
)
VALUES ($1, $2, 'Portable Party', 'person', 'Cartulary IR', 'Incident lead', 'portable-party@example.test', 'America/New_York', 'party-1', 'portable party note')
`, partyRecordID, incidentUUID); err != nil {
		t.Fatalf("seed party row: %v", err)
	}
	taskRequestID := uuid.New()
	if _, err := harness.DB.Exec(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'task_request', $3, $3)
`, taskRequestID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed task-request envelope: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO task_requests (
    record_id, incident_id, title, status, owner_user_id, priority,
    task_kind, workstream, requester_party_id
)
VALUES (
    $1, $2, 'Portable task request', 'open', $3, 'high',
    'request', 'portable', $4
)
`, taskRequestID, incidentUUID, actorUUID, partyRecordID); err != nil {
		t.Fatalf("seed task-request row: %v", err)
	}
	decisionID := uuid.New()
	if _, err := harness.DB.Exec(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'decision', $3, $3)
`, decisionID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed decision envelope: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO decisions (
    record_id, incident_id, summary, status, owner_user_id,
    decision_type, decided_at, rationale
)
VALUES (
    $1, $2, 'Portable decision', 'approved', $3,
    'containment', '2026-05-25T17:02:00Z', 'Portable rationale'
)
`, decisionID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed decision row: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO entity_preserved_identifiers (
    incident_id, record_id, entity_type, identifier_type, raw_value,
    normalized_value, classification, created_by_user_id
)
VALUES ($1, $2, 'host', 'hostname', 'Portable-Host', 'portable-host', 'exact_match_reuse', $3)
`, incidentUUID, historyHostID, actorUUID); err != nil {
		t.Fatalf("seed entity preserved identifier: %v", err)
	}
	findingArtifactID := uuid.New()
	queryArtifactID := uuid.New()
	keywordArtifactID := uuid.New()
	handoffArtifactID := uuid.New()
	seedPortableArtifactRecord(t, harness.DB, incidentUUID, findingArtifactID, actorUUID, "finding", "Portable finding")
	if _, err := harness.DB.Exec(`
INSERT INTO artifact_findings (
    record_id, incident_id, kind, statement, state, confidence_score, owner_user_id
)
VALUES ($1, $2, 'finding', 'Portable finding statement', 'open', 87, $3)
`, findingArtifactID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed artifact finding: %v", err)
	}
	seedPortableArtifactRecord(t, harness.DB, incidentUUID, queryArtifactID, actorUUID, "investigative_query", "Portable investigative query")
	if _, err := harness.DB.Exec(`
INSERT INTO artifact_investigative_queries (
    record_id, incident_id, query_id, platform, purpose, query_text, created_by_user_id
)
VALUES ($1, $2, 'portable-query-1', 'kusto', 'Find portable events', 'SecurityEvent | take 10', $3)
`, queryArtifactID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed artifact investigative query: %v", err)
	}
	seedPortableArtifactRecord(t, harness.DB, incidentUUID, keywordArtifactID, actorUUID, "forensic_keyword", "Portable forensic keyword")
	if _, err := harness.DB.Exec(`
INSERT INTO artifact_forensic_keywords (
    record_id, incident_id, keyword_id, pattern, reason, match_mode, case_sensitive
)
VALUES ($1, $2, 'portable-keyword-1', 'PortableKeyword', 'Portable keyword reason', 'literal', true)
`, keywordArtifactID, incidentUUID); err != nil {
		t.Fatalf("seed artifact forensic keyword: %v", err)
	}
	seedPortableArtifactRecord(t, harness.DB, incidentUUID, handoffArtifactID, actorUUID, "handoff", "Portable handoff")
	if _, err := harness.DB.Exec(`
UPDATE artifacts
   SET handoff_id = 'portable-handoff-1',
       outgoing_owner_user_id = $3,
       incoming_owner_user_id = $3,
       current_state_summary = 'Portable handoff state'
 WHERE record_id = $1
   AND incident_id = $2
`, handoffArtifactID, incidentUUID, actorUUID); err != nil {
		t.Fatalf("seed artifact handoff facts: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO handoff_risk_refs (
    incident_id, handoff_record_id, risk_ref_text, created_by_user_id
)
VALUES ($1, $2, 'Portable Risk', $3)
`, incidentUUID, handoffArtifactID, actorUUID); err != nil {
		t.Fatalf("seed handoff risk ref: %v", err)
	}
	savedViewID := uuid.New()
	savedLayout, layoutErr := viewschema.DefaultLayout(timeline.TimelineViewSchemaID)
	if layoutErr != nil {
		t.Fatal(layoutErr)
	}
	var savedLayoutValue map[string]any
	if err := json.Unmarshal(savedLayout, &savedLayoutValue); err != nil {
		t.Fatal(err)
	}
	savedLayoutValue["frozen_through_field_key"] = "timeline.activity_synopsis_text"
	savedLayout, _ = json.Marshal(savedLayoutValue)
	if _, err := harness.DB.Exec(`
INSERT INTO saved_views (
    saved_view_id, incident_id, view_schema_id, scope, display_name,
    query_json, layout_json, owner_user_id
)
VALUES (
    $1,
    $2,
    $4,
    'private',
    'Portable saved view',
    '{"filters":[{"field_key":"timeline.tags","op":"contains_any","arg":{"values":["portable"]}}]}'::jsonb,
    $5::jsonb,
    $3
)
`, savedViewID, incidentUUID, actorUUID, timeline.TimelineViewSchemaID, savedLayout); err != nil {
		t.Fatalf("seed saved view: %v", err)
	}

	reversibleChangeSetID := uuid.New()
	seedPortableRollbackHostPatch(t, harness.DB, incidentUUID, historyHostID, actorUUID, reversibleChangeSetID, time.Date(2026, 5, 25, 17, 0, 0, 0, time.UTC), "portable host before", "portable host after")
	nonReversibleChangeSetID := uuid.New()
	seedPortableRecordTagCreateHistory(t, harness.DB, incidentUUID, historyHostID, actorUUID, nonReversibleChangeSetID, time.Date(2026, 5, 25, 17, 1, 0, 0, time.UTC))

	portableEvidence := seedPortableEvidence(t, harness, incidentID, actorUserID)
	seedPortableCreationHistory(t, harness, identityID, assessmentID, indicatorID, partyRecordID, taskRequestID, decisionID, findingArtifactID, queryArtifactID, keywordArtifactID, handoffArtifactID, uuid.MustParse(portableEvidence.EvidenceRecordID))
	return seededIncidentBundlePortableState{
		seededPortableEvidence:   portableEvidence,
		HistoryHostRecordID:      historyHostID.String(),
		PartyRecordID:            partyRecordID.String(),
		FindingArtifactRecordID:  findingArtifactID.String(),
		QueryArtifactRecordID:    queryArtifactID.String(),
		KeywordArtifactRecordID:  keywordArtifactID.String(),
		HandoffArtifactRecordID:  handoffArtifactID.String(),
		SavedViewID:              savedViewID.String(),
		ReversibleChangeSetID:    reversibleChangeSetID.String(),
		NonReversibleChangeSetID: nonReversibleChangeSetID.String(),
	}
}

func seedPortableEvidence(t testing.TB, harness *appsupport.ServerHarness, incidentID, actorUserID string) seededPortableEvidence {
	t.Helper()
	blobBytes := []byte("extension_profile incident bundle blob\n")
	sum := sha256.Sum256(blobBytes)
	blobSHA := hex.EncodeToString(sum[:])
	objectBlobID := uuid.NewString()
	sourceStorageKey, keyErr := blobref.ObjectBlobStorageKey(uuid.MustParse(incidentID), uuid.MustParse(objectBlobID), uuid.New())
	if keyErr != nil {
		t.Fatal(keyErr)
	}
	if err := harness.ObjectStore.PutObject(t.Context(), sourceStorageKey, bytes.NewReader(blobBytes), int64(len(blobBytes)), "text/plain"); err != nil {
		t.Fatalf("seed source object bytes: %v", err)
	}

	if err := harness.DB.QueryRow(`
INSERT INTO object_blobs (
    object_blob_id, incident_id,
    created_by_user_id,
    storage_key,
    upload_state,
    byte_size,
    filename_hint,
    content_type_hint,
    expected_sha256_hex,
    observed_size,
    observed_content_type,
    observed_sha256_hex,
    target_expires_at,
    pending_expires_at,
    finalized_at
)
VALUES ($6, $1, $2, $3, 'available', $4, 'extension_profile.txt', 'text/plain', $5, $4, 'text/plain', $5, now() + interval '1 hour', now() + interval '24 hours', now())
RETURNING object_blob_id
`, incidentID, actorUserID, sourceStorageKey, len(blobBytes), blobSHA, objectBlobID).Scan(&objectBlobID); err != nil {
		t.Fatalf("seed object blob row: %v", err)
	}

	var evidenceRecordID string
	if err := harness.DB.QueryRow(`
INSERT INTO records (incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, 'evidence', $2, $2)
RETURNING record_id
`, incidentID, actorUserID).Scan(&evidenceRecordID); err != nil {
		t.Fatalf("seed evidence record envelope: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO evidence (
    record_id,
    incident_id,
    title,
    lifecycle_state,
    requested_at,
    received_at,
    storage_ref,
    blob_hash,
    upload_state,
    object_blob_id,
    owner_user_id
)
VALUES ($1, $2, 'Portable evidence', 'received', now(), now(), $3, $4, 'available', $5, $6)
`, evidenceRecordID, incidentID, sourceStorageKey, blobSHA, objectBlobID, actorUserID); err != nil {
		t.Fatalf("seed evidence row: %v", err)
	}
	if _, err := harness.DB.Exec(`
INSERT INTO evidence_custody_events (
    incident_id,
    evidence_record_id,
    custody_event_type,
    actor_user_id,
    location_text,
    note
)
VALUES ($1, $2, 'made_available', $3, 'source deployment', 'seeded portable custody event')
`, incidentID, evidenceRecordID, actorUserID); err != nil {
		t.Fatalf("seed evidence custody event: %v", err)
	}

	return seededPortableEvidence{BlobBytes: blobBytes, BlobSHA: blobSHA, ObjectBlobID: objectBlobID, EvidenceRecordID: evidenceRecordID}
}

func seedPortableArtifactRecord(t testing.TB, db *sql.DB, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, artifactType string, title string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'artifact', $3, $3)
`, recordID, incidentID, actorID); err != nil {
		t.Fatalf("seed artifact envelope: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO artifacts (
    record_id, incident_id, artifact_type, title, body, timestamp_utc, created_by_user_id
)
VALUES ($1, $2, $3, $4, 'portable artifact body', $5, $6)
`, recordID, incidentID, artifactType, title, time.Date(2026, 5, 25, 16, 30, 0, 0, time.UTC), actorID); err != nil {
		t.Fatalf("seed artifact row: %v", err)
	}
}

func insertHostRecord(t testing.TB, db *sql.DB, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, displayName string, hostname string) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, 'host', $3, $3)
`, recordID, incidentID, actorID); err != nil {
		t.Fatalf("seed host record envelope: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO hosts (
    record_id, incident_id, display_name, hostname, host_state,
    row_version, created_at, updated_at, created_by_user_id, updated_by_user_id
)
SELECT envelope.record_id, envelope.incident_id, $3, $4, 'canonical',
       envelope.row_version, envelope.created_at, envelope.updated_at,
       envelope.created_by_user_id, envelope.updated_by_user_id
  FROM records AS envelope
 WHERE envelope.record_id = $1
   AND envelope.incident_id = $2
`, recordID, incidentID, displayName, hostname); err != nil {
		t.Fatalf("seed host row: %v", err)
	}
}

func seedPortableRollbackHostPatch(t testing.TB, db *sql.DB, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, changeSetID uuid.UUID, createdAt time.Time, beforeName string, afterName string) {
	t.Helper()
	ctx := context.Background()
	beforeRecord := map[string]any{"record_id": recordID.String(), "incident_id": incidentID.String(), "record_type": "host", "row_version": 1}
	afterRecord := map[string]any{"record_id": recordID.String(), "incident_id": incidentID.String(), "record_type": "host", "row_version": 2}
	beforeSource := map[string]any{"record_id": recordID.String(), "incident_id": incidentID.String(), "display_name": beforeName, "hostname": "portable-host", "host_state": "canonical", "row_version": 1}
	afterSource := map[string]any{"record_id": recordID.String(), "incident_id": incidentID.String(), "display_name": afterName, "hostname": "portable-host", "host_state": "canonical", "row_version": 2}
	// These complete expected snapshots describe the fixture's independently
	// seeded transition. Required clocks, actors and explicit nulls are history,
	// not optional metadata inferred by the import implementation.
	for index, record := range []map[string]any{beforeRecord, afterRecord} {
		record["created_at"] = "2026-05-25T16:59:00+00:00"
		record["updated_at"] = "2026-05-25T16:59:00+00:00"
		if index == 1 {
			record["updated_at"] = strings.TrimSuffix(createdAt.UTC().Format(time.RFC3339Nano), "Z") + "+00:00"
		}
		record["created_by_user_id"], record["updated_by_user_id"] = actorID.String(), actorID.String()
		record["deleted_at"], record["deleted_by_user_id"] = nil, nil
	}
	for index, source := range []map[string]any{beforeSource, afterSource} {
		for _, member := range []string{"aad_device_id", "fqdn", "seed_entity_mention_id", "merged_into_record_id", "location", "os_platform", "business_owner", "criticality", "containment_status"} {
			source[member] = nil
		}
		source["entity_origin"] = "entity_sheet"
		source["created_at"] = "2026-05-25T16:59:00+00:00"
		source["updated_at"] = "2026-05-25T16:59:00+00:00"
		if index == 1 {
			source["updated_at"] = strings.TrimSuffix(createdAt.UTC().Format(time.RFC3339Nano), "Z") + "+00:00"
		}
		source["created_by_user_id"], source["updated_by_user_id"] = actorID.String(), actorID.String()
	}
	beforeValue := map[string]any{"snapshot_schema_id": "cartulary.revisions.snapshot.host.v1", "record": beforeRecord, "source": beforeSource}
	afterValue := map[string]any{"snapshot_schema_id": "cartulary.revisions.snapshot.host.v1", "record": afterRecord, "source": afterSource}
	envelopeTx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin portable rollback host transition: %v", err)
	}
	defer func() { _ = envelopeTx.Rollback() }()
	requireSeededSnapshot := func(expected map[string]any) {
		t.Helper()
		var raw []byte
		if err := envelopeTx.QueryRowContext(ctx, `
SELECT jsonb_build_object('snapshot_schema_id','cartulary.revisions.snapshot.host.v1',
                          'record',to_jsonb(r),'source',to_jsonb(h))
 FROM records r JOIN hosts h USING (record_id,incident_id)
 WHERE r.record_id=$1 AND r.incident_id=$2`, recordID, incidentID).Scan(&raw); err != nil {
			t.Fatalf("read independently seeded portable Host snapshot: %v", err)
		}
		var actual map[string]any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if err := decoder.Decode(&actual); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(jsonRaw(t, actual), jsonRaw(t, expected)) {
			t.Fatalf("portable Host fixture snapshot = %#v; want %#v", actual, expected)
		}
	}
	requireSeededSnapshot(beforeValue)
	if _, err := envelopeTx.ExecContext(ctx, `
UPDATE records
   SET row_version = 2,
       updated_at = $4,
       updated_by_user_id = $3
 WHERE record_id = $1
   AND incident_id = $2
`, recordID, incidentID, actorID, createdAt); err != nil {
		t.Fatalf("advance portable rollback host envelope: %v", err)
	}
	if _, err := envelopeTx.ExecContext(ctx, `
UPDATE hosts
   SET display_name = $3,
       row_version = 2,
       updated_at = $4,
       updated_by_user_id = $5
 WHERE record_id = $1
   AND incident_id = $2
	`, recordID, incidentID, afterName, createdAt, actorID); err != nil {
		t.Fatalf("advance portable rollback host source: %v", err)
	}
	requireSeededSnapshot(afterValue)
	if err := envelopeTx.Commit(); err != nil {
		t.Fatalf("commit portable rollback host transition: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO change_sets (change_set_id, incident_id, actor_user_id, source, reason, client_txn_id, request_id, created_at)
VALUES ($1, $2, $3, 'workbook.records.patch', 'portable rollback seed', 'txn-portable-host-patch', 'req-portable-host-patch', $4)
`, changeSetID, incidentID, actorID, createdAt); err != nil {
		t.Fatalf("seed portable rollback change set: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO change_set_mutations (
    change_set_id, sequence_no, target_kind, target_id, operation_kind,
    before_version_id, after_version_id, before_value, after_value,
    history_record_ids, history_entry_record_ids
)
VALUES ($1, 1, 'host', $2::text, 'field_update', $3, $4, $5, $6, ARRAY[$2::uuid], ARRAY[$2::uuid])
`, changeSetID, recordID.String(), "host:"+recordID.String()+":1", "host:"+recordID.String()+":2", jsonRaw(t, beforeValue), jsonRaw(t, afterValue)); err != nil {
		t.Fatalf("seed portable rollback mutation: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO record_revisions (change_set_id, record_id, row_version, before_json, after_json, created_at)
VALUES ($1, $2, 2, $3, $4, $5)
`, changeSetID, recordID, jsonRaw(t, beforeValue), jsonRaw(t, afterValue), createdAt); err != nil {
		t.Fatalf("seed portable rollback revision: %v", err)
	}
}

func seedPortableRecordTagCreateHistory(t testing.TB, db *sql.DB, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, changeSetID uuid.UUID, createdAt time.Time) {
	t.Helper()
	recordTagID := uuid.New()
	afterValue := map[string]any{
		"record_tag_id": recordTagID.String(), "incident_id": incidentID.String(),
		"record_id": recordID.String(), "tag_name": "ExtensionProfile History",
		"normalized_tag_name": "extensionprofile history", "created_by_user_id": actorID.String(),
		"created_at": createdAt.UTC().Format(time.RFC3339Nano), "updated_at": createdAt.UTC().Format(time.RFC3339Nano),
		"deleted_at": nil, "deleted_by_user_id": nil,
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO record_tags (record_tag_id, incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id, created_at, updated_at)
VALUES ($1, $2, $3, 'ExtensionProfile History', 'extensionprofile history', $4, $5, $5)
`, recordTagID, incidentID, recordID, actorID, createdAt); err != nil {
		t.Fatalf("seed portable history record tag: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO change_sets (change_set_id, incident_id, actor_user_id, source, reason, client_txn_id, request_id, created_at)
VALUES ($1, $2, $3, 'records.tags.create', 'portable tag seed', 'txn-portable-tag-create', 'req-portable-tag-create', $4)
`, changeSetID, incidentID, actorID, createdAt); err != nil {
		t.Fatalf("seed portable record-tag change set: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO change_set_mutations (
    change_set_id, sequence_no, target_kind, target_id, operation_kind,
    before_value, after_value, history_record_ids, history_entry_record_ids
)
VALUES ($1, 1, 'record_tag', $2, 'create', NULL, $3, ARRAY[$4::uuid], ARRAY[$4::uuid])
`, changeSetID, "record_tag:"+recordID.String()+":"+recordTagID.String(), jsonRaw(t, afterValue), recordID); err != nil {
		t.Fatalf("seed portable record-tag mutation: %v", err)
	}
}

func seedMissingIncidentBundleBlob(t testing.TB, harness *appsupport.ServerHarness, incidentID string, actorUserID string) {
	t.Helper()
	missingBytes := []byte("incident-bundle missing blob fixture")
	sha := hashHexBytes(missingBytes)
	if _, err := harness.DB.Exec(`
INSERT INTO object_blobs (
    incident_id,
    created_by_user_id,
    storage_key,
    upload_state,
    byte_size,
    filename_hint,
    content_type_hint,
    expected_sha256_hex,
    observed_size,
    observed_content_type,
    observed_sha256_hex,
    target_expires_at,
    pending_expires_at,
    finalized_at
)
VALUES ($1, $2, $3, 'available', $4, 'missing.txt', 'text/plain', $5, $4, 'text/plain', $5, now() + interval '1 hour', now() + interval '24 hours', now())
`, incidentID, actorUserID, "extension_profile/missing/"+incidentID+"/"+sha, len(missingBytes), sha); err != nil {
		t.Fatalf("seed missing object blob row: %v", err)
	}
}
