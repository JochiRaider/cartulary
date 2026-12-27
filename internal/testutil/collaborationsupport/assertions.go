package collaborationsupport

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type IntentSelector struct {
	PayloadReasonCode string
	PayloadChangeKind string
	IntentKey         string
	IncidentID        string
	EventFamily       string
	SourceIdentity    string
	SourceRecordID    string
	SourceChangeSetID string
	SourceRowVersion  *int64
	DispatchState     string
}

type IntentRecord struct {
	IntentKey        string
	IncidentID       uuid.UUID
	EventFamily      string
	SourceIdentity   string
	SourceRecordID   *uuid.UUID
	SourceChangeSet  *uuid.UUID
	SourceRowVersion *int64
	MutationOrdinal  int
	CanonicalPayload []byte
}

type rowScanner interface {
	Scan(...any) error
}

type postgresQueryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

type sqlQueryRower interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func CountIntents(t testing.TB, db any, selector IntentSelector) int {
	t.Helper()
	where, args := intentWhere(selector)
	var count int
	if err := queryRow(t, db, "SELECT count(*) FROM collaboration_event_intents"+where, args...).Scan(&count); err != nil {
		t.Fatalf("count Collaboration intents: %v", err)
	}
	return count
}

func RequireIntentCount(t testing.TB, db any, selector IntentSelector, want int) {
	t.Helper()
	if got := CountIntents(t, db, selector); got != want {
		t.Fatalf("Collaboration intent count = %d, want %d for %#v", got, want, selector)
	}
}

func OrderedRecordChangeIntentRecordIDs(t testing.TB, db any, changeSetID string) []string {
	t.Helper()
	var recordIDs []string
	if err := queryRow(t, db, `
SELECT array_agg(source_record_id::text ORDER BY mutation_ordinal)
  FROM collaboration_event_intents
 WHERE source_change_set_id::text = $1
   AND event_family = 'record_changed'
`, changeSetID).Scan(&recordIDs); err != nil {
		t.Fatalf("load ordered record-change intents: %v", err)
	}
	return recordIDs
}

func RequireSingleRecordChangedIntent(
	t testing.TB,
	db any,
	changeSetID string,
	recordID string,
	changeKind string,
) {
	t.Helper()
	selector := IntentSelector{
		EventFamily: "record_changed", SourceChangeSetID: changeSetID, SourceRecordID: recordID,
	}
	RequireIntentCount(t, db, selector, 1)
	var payload struct {
		AffectedViews []struct {
			ChangeKind string `json:"change_kind"`
		} `json:"affected_views"`
	}
	intent := LoadLatestIntent(t, db, selector)
	if err := json.Unmarshal(intent.CanonicalPayload, &payload); err != nil {
		t.Fatalf("decode record_changed intent: %v", err)
	}
	if len(payload.AffectedViews) == 0 || payload.AffectedViews[0].ChangeKind != changeKind {
		t.Fatalf("record_changed affected view kind = %#v, want %q", payload.AffectedViews, changeKind)
	}
}

// RecordChangedWant states one stored record_changed intent in full: its
// event identity, its order within the change set, the sorted set of changed
// public field keys, and its single affected view with that view's patch cells.
type RecordChangedWant struct {
	IncidentID       uuid.UUID
	RecordID         uuid.UUID
	ChangeSetID      uuid.UUID
	ActorUserID      uuid.UUID
	RowVersion       int64
	ClientTxnID      string
	MutationOrdinal  int
	ChangedFieldKeys []string
	ViewSchemaID     string
	// PatchCells holds the cells of a patch change by field key. Nil states an
	// invalidate change, which carries no cells.
	PatchCells map[string]any
}

// RequireRecordChangedIntent fails unless exactly one record_changed intent is
// stored for the change set and record, and it equals want in every part.
func RequireRecordChangedIntent(t testing.TB, db any, want RecordChangedWant) {
	t.Helper()
	selector := IntentSelector{
		EventFamily: "record_changed", SourceChangeSetID: want.ChangeSetID.String(), SourceRecordID: want.RecordID.String(),
	}
	RequireIntentCount(t, db, selector, 1)
	intent := LoadLatestIntent(t, db, selector)
	sourceRowVersion := int64(0)
	if intent.SourceRowVersion != nil {
		sourceRowVersion = *intent.SourceRowVersion
	}
	if intent.IncidentID != want.IncidentID || sourceRowVersion != want.RowVersion || intent.MutationOrdinal != want.MutationOrdinal {
		t.Fatalf("record_changed intent source = incident %s row version %d ordinal %d, want incident %s row version %d ordinal %d",
			intent.IncidentID, sourceRowVersion, intent.MutationOrdinal, want.IncidentID, want.RowVersion, want.MutationOrdinal)
	}
	var payload struct {
		RecordID         string   `json:"record_id"`
		RowVersion       int64    `json:"row_version"`
		ChangeSetID      string   `json:"change_set_id"`
		ClientTxnID      string   `json:"client_txn_id"`
		ActorUserID      string   `json:"actor_user_id"`
		ChangedFieldKeys []string `json:"changed_field_keys"`
		AffectedViews    []struct {
			ViewSchemaID string `json:"view_schema_id"`
			ChangeKind   string `json:"change_kind"`
			PatchCells   *struct {
				RecordID   string         `json:"record_id"`
				RowVersion int64          `json:"row_version"`
				Cells      map[string]any `json:"cells"`
			} `json:"patch_cells"`
		} `json:"affected_views"`
	}
	if err := json.Unmarshal(intent.CanonicalPayload, &payload); err != nil {
		t.Fatalf("decode record_changed intent: %v", err)
	}
	if payload.RecordID != want.RecordID.String() || payload.RowVersion != want.RowVersion ||
		payload.ChangeSetID != want.ChangeSetID.String() || payload.ClientTxnID != want.ClientTxnID ||
		payload.ActorUserID != want.ActorUserID.String() {
		t.Fatalf("record_changed identity = record %s version %d change set %s client transaction %q actor %s, want %+v",
			payload.RecordID, payload.RowVersion, payload.ChangeSetID, payload.ClientTxnID, payload.ActorUserID, want)
	}
	if !slices.Equal(payload.ChangedFieldKeys, want.ChangedFieldKeys) {
		t.Fatalf("record_changed changed_field_keys = %q, want %q", payload.ChangedFieldKeys, want.ChangedFieldKeys)
	}
	if len(payload.AffectedViews) != 1 || payload.AffectedViews[0].ViewSchemaID != want.ViewSchemaID {
		t.Fatalf("record_changed affected views = %+v, want only %s", payload.AffectedViews, want.ViewSchemaID)
	}
	view := payload.AffectedViews[0]
	if want.PatchCells == nil {
		if view.ChangeKind != "invalidate" || view.PatchCells != nil {
			t.Fatalf("record_changed affected view = %s with cells %v, want invalidate without cells", view.ChangeKind, view.PatchCells != nil)
		}
		return
	}
	if view.ChangeKind != "patch" || view.PatchCells == nil {
		t.Fatalf("record_changed affected view change kind = %s, want patch with cells", view.ChangeKind)
	}
	if view.PatchCells.RecordID != want.RecordID.String() || view.PatchCells.RowVersion != want.RowVersion {
		t.Fatalf("record_changed patch identity = record %s version %d, want record %s version %d",
			view.PatchCells.RecordID, view.PatchCells.RowVersion, want.RecordID, want.RowVersion)
	}
	wantCells, err := json.Marshal(want.PatchCells)
	if err != nil {
		t.Fatalf("encode expected patch cells: %v", err)
	}
	gotCells, err := json.Marshal(view.PatchCells.Cells)
	if err != nil {
		t.Fatalf("encode stored patch cells: %v", err)
	}
	var wantValue, gotValue any
	if err := json.Unmarshal(wantCells, &wantValue); err != nil {
		t.Fatalf("decode expected patch cells: %v", err)
	}
	if err := json.Unmarshal(gotCells, &gotValue); err != nil {
		t.Fatalf("decode stored patch cells: %v", err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Fatalf("record_changed patch cells = %s, want %s", gotCells, wantCells)
	}
}

func LoadLatestIntent(t testing.TB, db any, selector IntentSelector) IntentRecord {
	t.Helper()
	where, args := intentWhere(selector)
	var record IntentRecord
	if err := queryRow(t, db, `
SELECT intent_key, incident_id, event_family, source_identity,
       source_record_id, source_change_set_id, source_row_version,
       mutation_ordinal, canonical_payload
  FROM collaboration_event_intents`+where+`
 ORDER BY created_at DESC, intent_key DESC
 LIMIT 1
`, args...).Scan(
		&record.IntentKey,
		&record.IncidentID,
		&record.EventFamily,
		&record.SourceIdentity,
		&record.SourceRecordID,
		&record.SourceChangeSet,
		&record.SourceRowVersion,
		&record.MutationOrdinal,
		&record.CanonicalPayload,
	); err != nil {
		t.Fatalf("load Collaboration intent: %v", err)
	}
	return record
}

func CountIntentsForChangeSetSources(t testing.TB, db any, incidentID string, sources ...string) int {
	t.Helper()
	if strings.TrimSpace(incidentID) == "" || len(sources) == 0 {
		t.Fatal("Collaboration intent source count requires an incident and at least one source")
	}
	args := make([]any, 0, len(sources)+1)
	args = append(args, incidentID)
	placeholders := make([]string, 0, len(sources))
	for _, source := range sources {
		args = append(args, source)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	var count int
	if err := queryRow(t, db, `
SELECT count(*)
  FROM collaboration_event_intents AS intent
  JOIN change_sets AS change_set
    ON change_set.change_set_id = intent.source_change_set_id
 WHERE change_set.incident_id::text = $1
   AND change_set.source IN (`+strings.Join(placeholders, ", ")+")", args...).Scan(&count); err != nil {
		t.Fatalf("count Collaboration intents for change-set sources: %v", err)
	}
	return count
}

func CountIntentsForChangeSet(
	t testing.TB,
	db any,
	incidentID string,
	source string,
	clientTxnID string,
	eventFamily string,
) int {
	t.Helper()
	var count int
	if err := queryRow(t, db, `
SELECT count(*)
  FROM collaboration_event_intents AS intent
  JOIN change_sets AS change_set
    ON change_set.change_set_id = intent.source_change_set_id
 WHERE change_set.incident_id::text = $1
   AND change_set.source = $2
   AND change_set.client_txn_id = $3
   AND intent.event_family = $4
`, incidentID, source, clientTxnID, eventFamily).Scan(&count); err != nil {
		t.Fatalf("count Collaboration intents for change set: %v", err)
	}
	return count
}

func CountImportApplyIntents(t testing.TB, db any, incidentID string, clientTxnID string) int {
	t.Helper()
	return CountIntentsForChangeSet(t, db, incidentID, "imports.apply", clientTxnID, "record_changed")
}

func RequireOneRecordChangeIntentPerRevision(t testing.TB, db any, changeSetID string) {
	t.Helper()
	var revisedRecords int
	if err := queryRow(t, db, `
SELECT count(DISTINCT record_id)
  FROM record_revisions
 WHERE change_set_id::text = $1
`, changeSetID).Scan(&revisedRecords); err != nil {
		t.Fatalf("count revised records for change set %s: %v", changeSetID, err)
	}
	if revisedRecords == 0 {
		t.Fatalf("change set %s has no revised records", changeSetID)
	}
	var mismatched int
	if err := queryRow(t, db, `
SELECT count(*)
  FROM (
        SELECT revised.record_id
          FROM (
                SELECT DISTINCT change_set_id, record_id
                  FROM record_revisions
                 WHERE change_set_id::text = $1
               ) AS revised
          LEFT JOIN collaboration_event_intents AS intent
            ON intent.source_change_set_id = revised.change_set_id
           AND intent.source_record_id = revised.record_id
           AND intent.event_family = 'record_changed'
         GROUP BY revised.record_id
        HAVING count(intent.intent_id) <> 1
       ) AS mismatched
`, changeSetID).Scan(&mismatched); err != nil {
		t.Fatalf("count record-change intents for change set %s: %v", changeSetID, err)
	}
	if mismatched != 0 {
		t.Fatalf("change set %s has %d revised records without exactly one record_changed intent", changeSetID, mismatched)
	}
}

func AwaitIncidentStreamIdle(t testing.TB, db any, incidentID string, timeout time.Duration) {
	t.Helper()
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	deadline := time.Now().Add(timeout)
	selector := IntentSelector{IncidentID: incidentID, DispatchState: "pending"}
	for {
		pending := CountIntents(t, db, selector)
		if pending == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("Collaboration stream for incident %s did not become idle; pending=%d", incidentID, pending)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func intentWhere(selector IntentSelector) (string, []any) {
	clauses := make([]string, 0, 8)
	args := make([]any, 0, 8)
	add := func(column string, value any) {
		args = append(args, value)
		clauses = append(clauses, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	if selector.PayloadReasonCode != "" {
		add("canonical_payload->>'reason_code'", selector.PayloadReasonCode)
	}
	if selector.PayloadChangeKind != "" {
		add("canonical_payload->>'change_kind'", selector.PayloadChangeKind)
	}
	if selector.IntentKey != "" {
		add("intent_key", selector.IntentKey)
	}
	if selector.IncidentID != "" {
		add("incident_id::text", selector.IncidentID)
	}
	if selector.EventFamily != "" {
		add("event_family", selector.EventFamily)
	}
	if selector.SourceIdentity != "" {
		add("source_identity", selector.SourceIdentity)
	}
	if selector.SourceRecordID != "" {
		add("source_record_id::text", selector.SourceRecordID)
	}
	if selector.SourceChangeSetID != "" {
		add("source_change_set_id::text", selector.SourceChangeSetID)
	}
	if selector.SourceRowVersion != nil {
		add("source_row_version", *selector.SourceRowVersion)
	}
	if selector.DispatchState != "" {
		add("dispatch_state", selector.DispatchState)
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

func queryRow(t testing.TB, db any, query string, args ...any) rowScanner {
	t.Helper()
	switch typed := db.(type) {
	case sqlQueryRower:
		return typed.QueryRowContext(context.Background(), query, args...)
	case postgresQueryRower:
		return typed.QueryRow(context.Background(), query, args...)
	default:
		t.Fatalf("unsupported Collaboration assertion database %T", db)
		return nil
	}
}

// SnapshotPublicationState captures complete incident-scoped durable publication
// content without exposing payloads in test diagnostics. Callers must quiesce the
// dispatcher before comparing snapshots; transactional intent writes remain live.
func SnapshotPublicationState(t testing.TB, db any, incidentID uuid.UUID) map[string][32]byte {
	t.Helper()
	result := map[string][32]byte{}
	for _, table := range []string{"collaboration_event_intents", "collaboration_replay_events", "collaboration_incident_stream_cursors"} {
		var data string
		if err := queryRow(t, db, `SELECT COALESCE(jsonb_agg(to_jsonb(x) ORDER BY to_jsonb(x)::text),'[]'::jsonb)::text FROM (SELECT * FROM `+table+` WHERE incident_id=$1) x`, incidentID).Scan(&data); err != nil {
			t.Fatalf("snapshot %s: %v", table, err)
		}
		result[table] = sha256.Sum256([]byte(data))
	}
	return result
}

// SnapshotIntentContent observes immutable publication identities and payloads.
// Dispatch attempts and sequencing timestamps may advance independently of a
// request and are deliberately excluded; new or rewritten intents are detected.
func SnapshotIntentContent(t testing.TB, db any, incidentID uuid.UUID) [32]byte {
	t.Helper()
	var content string
	if err := queryRow(t, db, `SELECT coalesce(jsonb_agg(to_jsonb(i) ORDER BY intent_id),'[]')::text FROM (
 SELECT intent_id,intent_key,incident_id,event_family,canonical_payload,source_change_set_id,source_record_id,source_row_version,source_identity,mutation_ordinal,created_at
 FROM collaboration_event_intents WHERE incident_id=$1) i`, incidentID).Scan(&content); err != nil {
		t.Fatalf("snapshot intent content: %v", err)
	}
	return sha256.Sum256([]byte(content))
}
