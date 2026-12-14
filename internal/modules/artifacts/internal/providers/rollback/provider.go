package rollback

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts/internal/providers/deleterestore"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

type Provider struct{}

var _ rollbackcontract.RowSourceProvider = Provider{}

func NewProvider() Provider { return Provider{} }

func (Provider) ValidateRollbackValue(value map[string]any) error {
	_, ok := extractRollbackSource(value)
	if !ok {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

func (Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, ok := extractRollbackSource(request.RetainedValue)
		if !ok {
			return rollbackcontract.ErrTargetNotReversible
		}
		sources[index] = source
		recordIDs[index] = request.RecordID
	}
	current, err := loadArtifactRowsTx(ctx, tx, recordIDs)
	if err != nil {
		return err
	}
	groups := make(map[string][][]any, len(artifactRestores))
	for index, request := range requests {
		source := sources[index]
		row, found := current[request.RecordID]
		if !found {
			return rollbackcontract.ErrTargetNotFound
		}
		if retainedType, present := source["artifact_type"]; present {
			text, valid := retainedType.(string)
			if !valid || text != row.artifactType {
				return rollbackcontract.ErrTargetNotReversible
			}
		}
		restore, ok := artifactRestores[row.artifactType]
		if !ok {
			return rollbackcontract.ErrTargetNotReversible
		}
		if restore.immutableKey != "" {
			if err := checkImmutableText(row, source, restore.immutableKey); err != nil {
				return err
			}
		}
		var values []any
		if restore.fields == nil {
			titleP, title := rawPair(source, "title")
			bodyP, body := rawPair(source, "body")
			values = []any{titleP, title, bodyP, body}
		} else {
			values, err = typedPairs(source, restore.fields)
			if err != nil {
				return rollbackcontract.ErrTargetNotReversible
			}
		}
		groups[row.artifactType] = append(groups[row.artifactType], append(append([]any{request.RecordID}, values...), request.Now.UTC()))
	}
	var childRecordIDs []uuid.UUID
	var childUpdatedAt []time.Time
	var childTypes []string
	for _, artifactType := range artifactRestoreOrder {
		rows := groups[artifactType]
		if len(rows) == 0 {
			continue
		}
		restore := artifactRestores[artifactType]
		columns, err := rollbackcontract.RestoreColumns(rows)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, sqlshape.CommandText(restore.statement), columns...)
		if err != nil {
			return err
		}
		if !restore.childTable {
			continue
		}
		if tag.RowsAffected() != int64(len(rows)) {
			return rollbackcontract.ErrTargetNotFound
		}
		for _, row := range rows {
			childRecordIDs = append(childRecordIDs, row[0].(uuid.UUID))
			childUpdatedAt = append(childUpdatedAt, row[len(row)-1].(time.Time))
			childTypes = append(childTypes, artifactType)
		}
	}
	if len(childRecordIDs) == 0 {
		return nil
	}
	_, err = tx.Exec(ctx, `
UPDATE artifacts a
   SET updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::timestamptz[], $3::text[]) AS v(record_id, updated_at, artifact_type)
 WHERE a.record_id = v.record_id AND a.artifact_type = v.artifact_type
`, childRecordIDs, childUpdatedAt, childTypes)
	return err
}

// artifactRestore is one artifact type's set restore: the retained fields it
// writes (nil for a note's raw title and body), the immutable identifier it
// checks, and its statement, which unnests the record, each field's presence
// flag and value in field order, and the update time. A child-table type
// writes its own row and then stamps the artifact row.
type artifactRestore struct {
	fields       []typedField
	immutableKey string
	childTable   bool
	statement    sqlshape.Statement
}

var artifactRestoreOrder = []string{"note", "comm_log", "handoff", "status_review", "lesson", "finding", "investigative_query", "forensic_keyword"}

var artifactRestores = map[string]artifactRestore{
	"note": {statement: sqlshape.Command(`
UPDATE artifacts a
   SET title = CASE WHEN v.has_title THEN v.title ELSE a.title END,
       body = CASE WHEN v.has_body THEN v.body ELSE a.body END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::timestamptz[])
       AS v(record_id, has_title, title, has_body, body, updated_at)
 WHERE a.record_id = v.record_id AND a.artifact_type = 'note'
`)},
	"comm_log": {
		fields: []typedField{
			{"timestamp_utc", kindTime}, {"comm_type", kindText}, {"audience", kindText},
			{"channel_or_meeting", kindText}, {"summary", kindText}, {"next_report_at", kindTime},
			{"privilege_tag", kindText},
		},
		immutableKey: "comm_id",
		statement: sqlshape.Command(`
UPDATE artifacts a
   SET timestamp_utc = CASE WHEN v.has_timestamp_utc THEN v.timestamp_utc ELSE a.timestamp_utc END,
       comm_type = CASE WHEN v.has_comm_type THEN v.comm_type ELSE a.comm_type END,
       audience = CASE WHEN v.has_audience THEN v.audience ELSE a.audience END,
       channel_or_meeting = CASE WHEN v.has_channel_or_meeting THEN v.channel_or_meeting ELSE a.channel_or_meeting END,
       summary = CASE WHEN v.has_summary THEN v.summary ELSE a.summary END,
       next_report_at = CASE WHEN v.has_next_report_at THEN v.next_report_at ELSE a.next_report_at END,
       privilege_tag = CASE WHEN v.has_privilege_tag THEN v.privilege_tag ELSE a.privilege_tag END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::timestamptz[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::text[],
              $10::boolean[], $11::text[], $12::boolean[], $13::timestamptz[], $14::boolean[], $15::text[], $16::timestamptz[])
       AS v(record_id, has_timestamp_utc, timestamp_utc, has_comm_type, comm_type, has_audience, audience, has_channel_or_meeting, channel_or_meeting,
            has_summary, summary, has_next_report_at, next_report_at, has_privilege_tag, privilege_tag, updated_at)
 WHERE a.record_id = v.record_id AND a.artifact_type = 'comm_log'
`),
	},
	"handoff": {
		fields: []typedField{
			{"timestamp_utc", kindTime}, {"outgoing_owner_user_id", kindUUID}, {"incoming_owner_user_id", kindUUID},
			{"current_state_summary", kindText}, {"next_checks", kindText}, {"acknowledged_at", kindTime},
		},
		immutableKey: "handoff_id",
		statement: sqlshape.Command(`
UPDATE artifacts a
   SET timestamp_utc = CASE WHEN v.has_timestamp_utc THEN v.timestamp_utc ELSE a.timestamp_utc END,
       outgoing_owner_user_id = CASE WHEN v.has_outgoing_owner_user_id THEN v.outgoing_owner_user_id ELSE a.outgoing_owner_user_id END,
       incoming_owner_user_id = CASE WHEN v.has_incoming_owner_user_id THEN v.incoming_owner_user_id ELSE a.incoming_owner_user_id END,
       current_state_summary = CASE WHEN v.has_current_state_summary THEN v.current_state_summary ELSE a.current_state_summary END,
       next_checks = CASE WHEN v.has_next_checks THEN v.next_checks ELSE a.next_checks END,
       acknowledged_at = CASE WHEN v.has_acknowledged_at THEN v.acknowledged_at ELSE a.acknowledged_at END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::timestamptz[], $4::boolean[], $5::uuid[], $6::boolean[], $7::uuid[], $8::boolean[], $9::text[],
              $10::boolean[], $11::text[], $12::boolean[], $13::timestamptz[], $14::timestamptz[])
       AS v(record_id, has_timestamp_utc, timestamp_utc, has_outgoing_owner_user_id, outgoing_owner_user_id, has_incoming_owner_user_id, incoming_owner_user_id,
            has_current_state_summary, current_state_summary, has_next_checks, next_checks, has_acknowledged_at, acknowledged_at, updated_at)
 WHERE a.record_id = v.record_id AND a.artifact_type = 'handoff'
`),
	},
	"status_review": {
		fields: []typedField{
			{"timestamp_utc", kindTime}, {"review_owner_user_id", kindUUID}, {"current_state_summary", kindText},
			{"active_risks_summary", kindText}, {"next_report_at", kindTime},
		},
		immutableKey: "status_review_id",
		statement: sqlshape.Command(`
UPDATE artifacts a
   SET timestamp_utc = CASE WHEN v.has_timestamp_utc THEN v.timestamp_utc ELSE a.timestamp_utc END,
       review_owner_user_id = CASE WHEN v.has_review_owner_user_id THEN v.review_owner_user_id ELSE a.review_owner_user_id END,
       current_state_summary = CASE WHEN v.has_current_state_summary THEN v.current_state_summary ELSE a.current_state_summary END,
       active_risks_summary = CASE WHEN v.has_active_risks_summary THEN v.active_risks_summary ELSE a.active_risks_summary END,
       next_report_at = CASE WHEN v.has_next_report_at THEN v.next_report_at ELSE a.next_report_at END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::timestamptz[], $4::boolean[], $5::uuid[], $6::boolean[], $7::text[], $8::boolean[], $9::text[],
              $10::boolean[], $11::timestamptz[], $12::timestamptz[])
       AS v(record_id, has_timestamp_utc, timestamp_utc, has_review_owner_user_id, review_owner_user_id, has_current_state_summary, current_state_summary,
            has_active_risks_summary, active_risks_summary, has_next_report_at, next_report_at, updated_at)
 WHERE a.record_id = v.record_id AND a.artifact_type = 'status_review'
`),
	},
	"lesson": {
		fields: []typedField{
			{"timestamp_utc", kindTime}, {"summary", kindText}, {"owner_user_id", kindUUID}, {"closure_state", kindText},
		},
		immutableKey: "lesson_id",
		statement: sqlshape.Command(`
UPDATE artifacts a
   SET timestamp_utc = CASE WHEN v.has_timestamp_utc THEN v.timestamp_utc ELSE a.timestamp_utc END,
       summary = CASE WHEN v.has_summary THEN v.summary ELSE a.summary END,
       owner_user_id = CASE WHEN v.has_owner_user_id THEN v.owner_user_id ELSE a.owner_user_id END,
       closure_state = CASE WHEN v.has_closure_state THEN v.closure_state ELSE a.closure_state END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::timestamptz[], $4::boolean[], $5::text[], $6::boolean[], $7::uuid[], $8::boolean[], $9::text[], $10::timestamptz[])
       AS v(record_id, has_timestamp_utc, timestamp_utc, has_summary, summary, has_owner_user_id, owner_user_id, has_closure_state, closure_state, updated_at)
 WHERE a.record_id = v.record_id AND a.artifact_type = 'lesson'
`),
	},
	"finding": {
		fields: []typedField{
			{"kind", kindText}, {"statement", kindText}, {"state", kindText}, {"confidence_score", kindInteger},
			{"owner_user_id", kindUUID}, {"closed_at", kindTime},
		},
		childTable: true,
		statement: sqlshape.Command(`
UPDATE artifact_findings f
   SET kind = CASE WHEN v.has_kind THEN v.kind ELSE f.kind END,
       statement = CASE WHEN v.has_statement THEN v.statement ELSE f.statement END,
       state = CASE WHEN v.has_state THEN v.state ELSE f.state END,
       confidence_score = CASE WHEN v.has_confidence_score THEN v.confidence_score ELSE f.confidence_score END,
       owner_user_id = CASE WHEN v.has_owner_user_id THEN v.owner_user_id ELSE f.owner_user_id END,
       closed_at = CASE WHEN v.has_closed_at THEN v.closed_at ELSE f.closed_at END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::integer[],
              $10::boolean[], $11::uuid[], $12::boolean[], $13::timestamptz[], $14::timestamptz[])
       AS v(record_id, has_kind, kind, has_statement, statement, has_state, state, has_confidence_score, confidence_score,
            has_owner_user_id, owner_user_id, has_closed_at, closed_at, updated_at)
 WHERE f.record_id = v.record_id
`),
	},
	"investigative_query": {
		fields:       []typedField{{"platform", kindText}, {"purpose", kindText}, {"query_text", kindText}},
		immutableKey: "query_id",
		childTable:   true,
		statement: sqlshape.Command(`
UPDATE artifact_investigative_queries q
   SET platform = CASE WHEN v.has_platform THEN v.platform ELSE q.platform END,
       purpose = CASE WHEN v.has_purpose THEN v.purpose ELSE q.purpose END,
       query_text = CASE WHEN v.has_query_text THEN v.query_text ELSE q.query_text END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::timestamptz[])
       AS v(record_id, has_platform, platform, has_purpose, purpose, has_query_text, query_text, updated_at)
 WHERE q.record_id = v.record_id
`),
	},
	"forensic_keyword": {
		fields: []typedField{
			{"pattern", kindText}, {"reason", kindText}, {"match_mode", kindText}, {"case_sensitive", kindBool},
		},
		immutableKey: "keyword_id",
		childTable:   true,
		statement: sqlshape.Command(`
UPDATE artifact_forensic_keywords k
   SET pattern = CASE WHEN v.has_pattern THEN v.pattern ELSE k.pattern END,
       reason = CASE WHEN v.has_reason THEN v.reason ELSE k.reason END,
       match_mode = CASE WHEN v.has_match_mode THEN v.match_mode ELSE k.match_mode END,
       case_sensitive = CASE WHEN v.has_case_sensitive THEN v.case_sensitive ELSE k.case_sensitive END,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::boolean[], $3::text[], $4::boolean[], $5::text[], $6::boolean[], $7::text[], $8::boolean[], $9::boolean[], $10::timestamptz[])
       AS v(record_id, has_pattern, pattern, has_reason, reason, has_match_mode, match_mode, has_case_sensitive, case_sensitive, updated_at)
 WHERE k.record_id = v.record_id
`),
	},
}

// artifactRow is an artifact's type and the immutable identifiers a restore
// compares with its retained value; a child identifier is absent when the
// artifact has no row in that child table.
type artifactRow struct {
	artifactType string
	identifiers  map[string]*string
}

// loadArtifactRowsTx reads the type and immutable identifiers of every
// requested artifact with one statement; a record without an artifact row is
// absent.
func loadArtifactRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]artifactRow, error) {
	rows, err := tx.Query(ctx, `
SELECT a.record_id, a.artifact_type, a.comm_id, a.handoff_id, a.status_review_id, a.lesson_id,
       q.record_id IS NOT NULL, q.query_id, k.record_id IS NOT NULL, k.keyword_id
  FROM artifacts a
  LEFT JOIN artifact_investigative_queries q ON q.record_id = a.record_id
  LEFT JOIN artifact_forensic_keywords k ON k.record_id = a.record_id
 WHERE a.record_id = ANY($1::uuid[])
`, recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	current := make(map[uuid.UUID]artifactRow, len(recordIDs))
	for rows.Next() {
		var recordID uuid.UUID
		var artifactType string
		var commID, handoffID, statusReviewID, lessonID, queryID, keywordID *string
		var hasQuery, hasKeyword bool
		if err := rows.Scan(&recordID, &artifactType, &commID, &handoffID, &statusReviewID, &lessonID, &hasQuery, &queryID, &hasKeyword, &keywordID); err != nil {
			return nil, err
		}
		identifiers := map[string]*string{"comm_id": commID, "handoff_id": handoffID, "status_review_id": statusReviewID, "lesson_id": lessonID}
		if hasQuery {
			identifiers["query_id"] = queryID
		}
		if hasKeyword {
			identifiers["keyword_id"] = keywordID
		}
		current[recordID] = artifactRow{artifactType: artifactType, identifiers: identifiers}
	}
	return current, rows.Err()
}

// checkImmutableText holds a retained immutable identifier, when the value
// carries one, to the artifact's current identifier.
func checkImmutableText(row artifactRow, source map[string]any, key string) error {
	retained, present := source[key]
	if !present {
		return nil
	}
	retainedText, valid := retained.(string)
	if !valid || strings.TrimSpace(retainedText) == "" {
		return rollbackcontract.ErrTargetNotReversible
	}
	current, found := row.identifiers[key]
	if !found {
		return rollbackcontract.ErrTargetNotFound
	}
	if current == nil {
		return errors.New("artifact rollback: immutable identifier " + key + " is null")
	}
	if *current != retainedText {
		return rollbackcontract.ErrTargetNotReversible
	}
	return nil
}

type valueKind int

const (
	kindText valueKind = iota
	kindUUID
	kindTime
	kindInteger
	kindBool
)

type typedField struct {
	key  string
	kind valueKind
}

func typedPairs(source map[string]any, fields []typedField) ([]any, error) {
	values := make([]any, 0, len(fields)*2)
	for _, field := range fields {
		raw, present := source[field.key]
		var err error
		if present && raw != nil {
			switch field.kind {
			case kindText:
				if _, valid := raw.(string); !valid {
					err = errors.New("invalid text")
				}
			case kindUUID:
				text, valid := raw.(string)
				if !valid || strings.TrimSpace(text) == "" {
					err = errors.New("invalid uuid")
				} else {
					parsed, parseErr := uuid.Parse(text)
					raw, err = parsed, parseErr
				}
			case kindTime:
				switch typed := raw.(type) {
				case time.Time:
					raw = typed.UTC()
				case string:
					var parsed time.Time
					parsed, err = time.Parse(time.RFC3339Nano, typed)
					raw = parsed.UTC()
				default:
					err = errors.New("invalid timestamp")
				}
			case kindInteger:
				var valid bool
				raw, valid = integerValue(raw)
				if !valid {
					err = errors.New("invalid integer")
				}
			case kindBool:
				if _, valid := raw.(bool); !valid {
					err = errors.New("invalid bool")
				}
			}
		}
		if err != nil {
			return nil, err
		}
		values = append(values, present, raw)
	}
	return values, nil
}

func rawPair(source map[string]any, key string) (bool, any) {
	value, present := source[key]
	return present, value
}

func integerValue(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		return int(typed), true
	case json.Number:
		parsed, err := typed.Int64()
		return int(parsed), err == nil && int64(int(parsed)) == parsed
	case float64:
		return int(typed), math.Trunc(typed) == typed
	default:
		return 0, false
	}
}

func extractRollbackSource(value map[string]any) (map[string]any, bool) {
	source, ok := objectMap(value, "source")
	record, recordOK := objectMap(value, "record")
	if !ok || !recordOK || len(value) != 3 || value["snapshot_schema_id"] != "cartulary.revisions.snapshot.artifact.v2" ||
		deleterestore.ValidateSnapshotSource(record, source) != nil {
		return nil, false
	}
	artifactType := source["artifact_type"].(string)
	switch artifactType {
	case "finding", "investigative_query", "forensic_keyword":
		// The mutable subtype belongs to its own row. This temporary command
		// view never replaces or rewrites the complete retained snapshot.
		child := maps.Clone(source[artifactType].(map[string]any))
		child["artifact_type"] = artifactType
		return child, true
	default:
		return source, true
	}
}

func objectMap(value map[string]any, key string) (map[string]any, bool) {
	raw, ok := value[key]
	if !ok || raw == nil {
		return nil, false
	}
	typed, ok := raw.(map[string]any)
	return typed, ok
}
