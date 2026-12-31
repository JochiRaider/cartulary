package rollback

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// Provider restores retained Artifact source rows. A retained value is
// restored whole or refused.
type Provider struct {
	admit rollbackcontract.SnapshotAdmission
}

var _ rollbackcontract.RowSourceProvider = Provider{}

// NewProvider restores what admit accepts, which is the admission that
// captures an Artifact snapshot.
func NewProvider(admit rollbackcontract.SnapshotAdmission) Provider { return Provider{admit: admit} }

func (p Provider) ValidateRollbackValue(value map[string]any) error {
	_, err := p.retainedSource(value)
	return err
}

func (p Provider) RestoreRowsTx(ctx context.Context, tx pgx.Tx, requests []rollbackcontract.RestoreRequest) error {
	sources := make([]map[string]any, len(requests))
	recordIDs := make([]uuid.UUID, len(requests))
	for index, request := range requests {
		source, err := p.retainedSource(request.RetainedValue)
		if err != nil {
			return err
		}
		if source["record_id"] != request.RecordID.String() {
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
		if source["artifact_type"] != row.artifactType {
			return rollbackcontract.ErrTargetNotReversible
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
		values, err := typedValues(source, restore.fields)
		if err != nil {
			return err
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
// writes, the immutable identifier it checks, and its statement, which unnests
// the record, each field's value in field order, null included, and the update
// time. A child-table type writes its own row and then stamps the artifact row.
type artifactRestore struct {
	fields       []typedField
	immutableKey string
	childTable   bool
	statement    sqlshape.Statement
}

var artifactRestoreOrder = []string{"note", "comm_log", "handoff", "status_review", "lesson", "finding", "investigative_query", "forensic_keyword"}

var artifactRestores = map[string]artifactRestore{
	"note": {
		fields: []typedField{{"title", kindText}, {"body", kindText}},
		statement: sqlshape.Command(`
UPDATE artifacts a
   SET title = v.title,
       body = v.body,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::timestamptz[])
       AS v(record_id, title, body, updated_at)
 WHERE a.record_id = v.record_id AND a.artifact_type = 'note'
`),
	},
	"comm_log": {
		fields: []typedField{
			{"timestamp_utc", kindTime}, {"comm_type", kindText}, {"audience", kindText},
			{"channel_or_meeting", kindText}, {"summary", kindText}, {"next_report_at", kindTime},
			{"privilege_tag", kindText},
		},
		immutableKey: "comm_id",
		statement: sqlshape.Command(`
UPDATE artifacts a
   SET timestamp_utc = v.timestamp_utc,
       comm_type = v.comm_type,
       audience = v.audience,
       channel_or_meeting = v.channel_or_meeting,
       summary = v.summary,
       next_report_at = v.next_report_at,
       privilege_tag = v.privilege_tag,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::timestamptz[], $3::text[], $4::text[], $5::text[], $6::text[], $7::timestamptz[], $8::text[], $9::timestamptz[])
       AS v(record_id, timestamp_utc, comm_type, audience, channel_or_meeting, summary, next_report_at, privilege_tag, updated_at)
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
   SET timestamp_utc = v.timestamp_utc,
       outgoing_owner_user_id = v.outgoing_owner_user_id,
       incoming_owner_user_id = v.incoming_owner_user_id,
       current_state_summary = v.current_state_summary,
       next_checks = v.next_checks,
       acknowledged_at = v.acknowledged_at,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::timestamptz[], $3::uuid[], $4::uuid[], $5::text[], $6::text[], $7::timestamptz[], $8::timestamptz[])
       AS v(record_id, timestamp_utc, outgoing_owner_user_id, incoming_owner_user_id, current_state_summary, next_checks, acknowledged_at, updated_at)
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
   SET timestamp_utc = v.timestamp_utc,
       review_owner_user_id = v.review_owner_user_id,
       current_state_summary = v.current_state_summary,
       active_risks_summary = v.active_risks_summary,
       next_report_at = v.next_report_at,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::timestamptz[], $3::uuid[], $4::text[], $5::text[], $6::timestamptz[], $7::timestamptz[])
       AS v(record_id, timestamp_utc, review_owner_user_id, current_state_summary, active_risks_summary, next_report_at, updated_at)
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
   SET timestamp_utc = v.timestamp_utc,
       summary = v.summary,
       owner_user_id = v.owner_user_id,
       closure_state = v.closure_state,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::timestamptz[], $3::text[], $4::uuid[], $5::text[], $6::timestamptz[])
       AS v(record_id, timestamp_utc, summary, owner_user_id, closure_state, updated_at)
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
   SET kind = v.kind,
       statement = v.statement,
       state = v.state,
       confidence_score = v.confidence_score,
       owner_user_id = v.owner_user_id,
       closed_at = v.closed_at,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::integer[], $6::uuid[], $7::timestamptz[], $8::timestamptz[])
       AS v(record_id, kind, statement, state, confidence_score, owner_user_id, closed_at, updated_at)
 WHERE f.record_id = v.record_id
`),
	},
	"investigative_query": {
		fields:       []typedField{{"platform", kindText}, {"purpose", kindText}, {"query_text", kindText}},
		immutableKey: "query_id",
		childTable:   true,
		statement: sqlshape.Command(`
UPDATE artifact_investigative_queries q
   SET platform = v.platform,
       purpose = v.purpose,
       query_text = v.query_text,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::timestamptz[])
       AS v(record_id, platform, purpose, query_text, updated_at)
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
   SET pattern = v.pattern,
       reason = v.reason,
       match_mode = v.match_mode,
       case_sensitive = v.case_sensitive,
       updated_at = v.updated_at
  FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::boolean[], $6::timestamptz[])
       AS v(record_id, pattern, reason, match_mode, case_sensitive, updated_at)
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

// checkImmutableText holds a retained immutable identifier to the artifact's
// current identifier.
func checkImmutableText(row artifactRow, source map[string]any, key string) error {
	retainedText, valid := source[key].(string)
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

// typedValues returns the value of every field of an admitted source, null
// included. Admission settles which members a source has and of which type,
// so a member that is missing or of another type refuses the value.
func typedValues(source map[string]any, fields []typedField) ([]any, error) {
	values := make([]any, 0, len(fields))
	for _, field := range fields {
		raw, present := source[field.key]
		if !present {
			return nil, rollbackcontract.ErrTargetNotReversible
		}
		if raw != nil {
			typed, ok := typedValue(raw, field.kind)
			if !ok {
				return nil, rollbackcontract.ErrTargetNotReversible
			}
			raw = typed
		}
		values = append(values, raw)
	}
	return values, nil
}

func typedValue(raw any, kind valueKind) (any, bool) {
	if kind == kindInteger {
		number, ok := raw.(json.Number)
		if !ok {
			return nil, false
		}
		value, err := number.Int64()
		return value, err == nil
	}
	if kind == kindBool {
		value, ok := raw.(bool)
		return value, ok
	}
	text, ok := raw.(string)
	if !ok || kind == kindText {
		return text, ok
	}
	if kind == kindUUID {
		value, err := uuid.Parse(text)
		return value, err == nil
	}
	value, err := time.Parse(time.RFC3339Nano, text)
	return value.UTC(), err == nil
}

// retainedSource returns the source row that a retained value restores: the
// artifact's own row, or the row of its subtype for a child-table type.
func (p Provider) retainedSource(value map[string]any) (map[string]any, error) {
	source, err := p.admit.RetainedSource(value)
	if err != nil {
		return nil, err
	}
	if len(value) != 3 || value["snapshot_schema_id"] != "cartulary.revisions.snapshot.artifact.v2" {
		return nil, rollbackcontract.ErrTargetNotReversible
	}
	artifactType, _ := source["artifact_type"].(string)
	switch artifactType {
	case "finding", "investigative_query", "forensic_keyword":
		// The mutable subtype belongs to its own row. This temporary command
		// view never replaces or rewrites the complete retained snapshot.
		child, nested := source[artifactType].(map[string]any)
		if !nested {
			return nil, rollbackcontract.ErrTargetNotReversible
		}
		child = maps.Clone(child)
		child["artifact_type"] = artifactType
		return child, nil
	default:
		return source, nil
	}
}
