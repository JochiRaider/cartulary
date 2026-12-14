package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	artifactprojection "github.com/JochiRaider/cartulary/internal/modules/artifacts/workbookprojection"
)

// artifactProjectionRowsSQL writes a set of rows, each record at most once,
// with one statement. Its parameters are the columns of
// artifactProjectionRowArguments, one array each.
const artifactProjectionRowsSQL = `
INSERT INTO artifact_grid_projection (
    record_id, incident_id, row_version, artifact_type, title, body,
    timestamp_utc, updated_at, created_at, created_by_user_id, comm_id,
    comm_type, audience, channel_or_meeting, summary, next_report_at,
    privilege_tag, handoff_id, outgoing_owner_user_id,
    incoming_owner_user_id, current_state_summary, next_checks,
    acknowledged_at, status_review_id, review_owner_user_id,
    active_risks_summary, lesson_id, owner_user_id, closure_state,
    finding_statement, finding_kind, finding_state, finding_owner_user_id,
    finding_confidence_score, finding_closed_at, finding_updated_at,
    finding_confidence_band, investigative_query_query_id,
    investigative_query_platform, investigative_query_purpose,
    investigative_query_query_text, investigative_query_created_by_user_id,
    investigative_query_created_at, investigative_query_created_day,
    forensic_keyword_keyword_id, forensic_keyword_pattern,
    forensic_keyword_reason, forensic_keyword_match_mode,
    forensic_keyword_case_sensitive, forensic_keyword_created_at,
    forensic_keyword_created_day, timestamp_day, next_report_day, ack_state,
    linked_record_count
)
SELECT * FROM unnest(
    $1::uuid[], $2::uuid[], $3::bigint[], $4::text[], $5::text[],
    $6::text[], $7::timestamptz[], $8::timestamptz[], $9::timestamptz[],
    $10::uuid[], $11::text[], $12::text[], $13::text[], $14::text[],
    $15::text[], $16::timestamptz[], $17::text[], $18::text[], $19::uuid[],
    $20::uuid[], $21::text[], $22::text[], $23::timestamptz[], $24::text[],
    $25::uuid[], $26::text[], $27::text[], $28::uuid[], $29::text[],
    $30::text[], $31::text[], $32::text[], $33::uuid[], $34::integer[],
    $35::timestamptz[], $36::timestamptz[], $37::text[], $38::text[],
    $39::text[], $40::text[], $41::text[], $42::uuid[], $43::timestamptz[],
    $44::date[], $45::text[], $46::text[], $47::text[], $48::text[],
    $49::boolean[], $50::timestamptz[], $51::date[], $52::date[],
    $53::date[], $54::text[], $55::integer[]
)
ON CONFLICT (record_id) DO UPDATE
SET incident_id = EXCLUDED.incident_id,
    row_version = EXCLUDED.row_version,
    artifact_type = EXCLUDED.artifact_type,
    title = EXCLUDED.title,
    body = EXCLUDED.body,
    timestamp_utc = EXCLUDED.timestamp_utc,
    updated_at = EXCLUDED.updated_at,
    created_at = EXCLUDED.created_at,
    created_by_user_id = EXCLUDED.created_by_user_id,
    comm_id = EXCLUDED.comm_id,
    comm_type = EXCLUDED.comm_type,
    audience = EXCLUDED.audience,
    channel_or_meeting = EXCLUDED.channel_or_meeting,
    summary = EXCLUDED.summary,
    next_report_at = EXCLUDED.next_report_at,
    privilege_tag = EXCLUDED.privilege_tag,
    handoff_id = EXCLUDED.handoff_id,
    outgoing_owner_user_id = EXCLUDED.outgoing_owner_user_id,
    incoming_owner_user_id = EXCLUDED.incoming_owner_user_id,
    current_state_summary = EXCLUDED.current_state_summary,
    next_checks = EXCLUDED.next_checks,
    acknowledged_at = EXCLUDED.acknowledged_at,
    status_review_id = EXCLUDED.status_review_id,
    review_owner_user_id = EXCLUDED.review_owner_user_id,
    active_risks_summary = EXCLUDED.active_risks_summary,
    lesson_id = EXCLUDED.lesson_id,
    owner_user_id = EXCLUDED.owner_user_id,
    closure_state = EXCLUDED.closure_state,
    finding_statement = EXCLUDED.finding_statement,
    finding_kind = EXCLUDED.finding_kind,
    finding_state = EXCLUDED.finding_state,
    finding_owner_user_id = EXCLUDED.finding_owner_user_id,
    finding_confidence_score = EXCLUDED.finding_confidence_score,
    finding_closed_at = EXCLUDED.finding_closed_at,
    finding_updated_at = EXCLUDED.finding_updated_at,
    finding_confidence_band = EXCLUDED.finding_confidence_band,
    investigative_query_query_id = EXCLUDED.investigative_query_query_id,
    investigative_query_platform = EXCLUDED.investigative_query_platform,
    investigative_query_purpose = EXCLUDED.investigative_query_purpose,
    investigative_query_query_text = EXCLUDED.investigative_query_query_text,
    investigative_query_created_by_user_id = EXCLUDED.investigative_query_created_by_user_id,
    investigative_query_created_at = EXCLUDED.investigative_query_created_at,
    investigative_query_created_day = EXCLUDED.investigative_query_created_day,
    forensic_keyword_keyword_id = EXCLUDED.forensic_keyword_keyword_id,
    forensic_keyword_pattern = EXCLUDED.forensic_keyword_pattern,
    forensic_keyword_reason = EXCLUDED.forensic_keyword_reason,
    forensic_keyword_match_mode = EXCLUDED.forensic_keyword_match_mode,
    forensic_keyword_case_sensitive = EXCLUDED.forensic_keyword_case_sensitive,
    forensic_keyword_created_at = EXCLUDED.forensic_keyword_created_at,
    forensic_keyword_created_day = EXCLUDED.forensic_keyword_created_day,
    timestamp_day = EXCLUDED.timestamp_day,
    next_report_day = EXCLUDED.next_report_day,
    ack_state = EXCLUDED.ack_state,
    linked_record_count = EXCLUDED.linked_record_count
`

func artifactProjectionRowArguments(input artifactprojection.ProjectionInput) ([]any, error) {
	row, err := artifactPhysicalRowFromInput(input)
	if err != nil {
		return nil, err
	}
	return []any{
		row.RecordID, row.IncidentID, row.RowVersion, row.ArtifactType,
		row.Title, row.Body, row.TimestampUTC, row.UpdatedAt.UTC(),
		row.CreatedAt.UTC(), row.CreatedByUserID, row.CommID, row.CommType,
		row.Audience, row.ChannelOrMeeting, row.Summary, row.NextReportAt,
		row.PrivilegeTag, row.HandoffID, row.OutgoingOwnerUserID,
		row.IncomingOwnerUserID, row.CurrentStateSummary, row.NextChecks,
		row.AcknowledgedAt, row.StatusReviewID, row.ReviewOwnerUserID,
		row.ActiveRisksSummary, row.LessonID, row.OwnerUserID, row.ClosureState,
		row.FindingStatement, row.FindingKind, row.FindingState,
		row.FindingOwnerUserID, row.FindingConfidenceScore, row.FindingClosedAt,
		row.FindingUpdatedAt, row.FindingConfidenceBand,
		row.InvestigativeQueryQueryID, row.InvestigativeQueryPlatform,
		row.InvestigativeQueryPurpose, row.InvestigativeQueryQueryText,
		row.InvestigativeQueryCreatedBy, row.InvestigativeQueryCreatedAt,
		row.InvestigativeQueryCreatedDay, row.ForensicKeywordKeywordID,
		row.ForensicKeywordPattern, row.ForensicKeywordReason,
		row.ForensicKeywordMatchMode, row.ForensicKeywordCaseSensitive,
		row.ForensicKeywordCreatedAt, row.ForensicKeywordCreatedDay,
		row.TimestampDay, row.NextReportDay, row.AckState,
		row.LinkedRecordCount,
	}, nil
}

// UpsertArtifactRowsTx writes a set of rows with one statement.
func (store *Store) UpsertArtifactRowsTx(ctx context.Context, tx pgx.Tx, inputs []artifactprojection.ProjectionInput) error {
	parameters, err := projectionRowColumns(inputs, artifactProjectionRowArguments, "Artifact")
	if err != nil || parameters == nil {
		return err
	}
	tag, err := tx.Exec(ctx, artifactProjectionRowsSQL, parameters...)
	return projectionRowsWritten(tag, err, len(inputs), "Artifact")
}

// artifactPhysicalRow is private Projections-owned binding state. Its order
// mirrors the unchanged physical table and never crosses the owner boundary.
type artifactPhysicalRow struct {
	RecordID                     uuid.UUID
	IncidentID                   uuid.UUID
	RowVersion                   int64
	ArtifactType                 string
	Title                        *string
	Body                         *string
	TimestampUTC                 *time.Time
	UpdatedAt                    time.Time
	CreatedAt                    time.Time
	CreatedByUserID              *uuid.UUID
	CommID                       *string
	CommType                     *string
	Audience                     *string
	ChannelOrMeeting             *string
	Summary                      *string
	NextReportAt                 *time.Time
	PrivilegeTag                 *string
	HandoffID                    *string
	OutgoingOwnerUserID          *uuid.UUID
	IncomingOwnerUserID          *uuid.UUID
	CurrentStateSummary          *string
	NextChecks                   *string
	AcknowledgedAt               *time.Time
	StatusReviewID               *string
	ReviewOwnerUserID            *uuid.UUID
	ActiveRisksSummary           *string
	LessonID                     *string
	OwnerUserID                  *uuid.UUID
	ClosureState                 *string
	FindingStatement             *string
	FindingKind                  *string
	FindingState                 *string
	FindingOwnerUserID           *uuid.UUID
	FindingConfidenceScore       *int
	FindingClosedAt              *time.Time
	FindingUpdatedAt             *time.Time
	FindingConfidenceBand        *string
	InvestigativeQueryQueryID    *string
	InvestigativeQueryPlatform   *string
	InvestigativeQueryPurpose    *string
	InvestigativeQueryQueryText  *string
	InvestigativeQueryCreatedBy  *uuid.UUID
	InvestigativeQueryCreatedAt  *time.Time
	InvestigativeQueryCreatedDay *string
	ForensicKeywordKeywordID     *string
	ForensicKeywordPattern       *string
	ForensicKeywordReason        *string
	ForensicKeywordMatchMode     *string
	ForensicKeywordCaseSensitive *bool
	ForensicKeywordCreatedAt     *time.Time
	ForensicKeywordCreatedDay    *string
	TimestampDay                 *string
	NextReportDay                *string
	AckState                     string
	LinkedRecordCount            int
}

func artifactPhysicalRowFromInput(input artifactprojection.ProjectionInput) (artifactPhysicalRow, error) {
	envelope := input.Envelope()
	row := artifactPhysicalRow{
		RecordID: envelope.RecordID(), IncidentID: envelope.IncidentID(), RowVersion: envelope.RowVersion(),
		ArtifactType: input.ArtifactType(), Title: envelope.Title(), Body: envelope.Body(),
		TimestampUTC: envelope.TimestampUTC(), UpdatedAt: envelope.UpdatedAt(), CreatedAt: envelope.CreatedAt(),
		CreatedByUserID: envelope.CreatedByUserID(), TimestampDay: envelope.TimestampDay(),
		FindingUpdatedAt:      storageTimeValuePointer(envelope.UpdatedAt()),
		FindingConfidenceBand: storageStringPointer("unset"), AckState: "pending",
		LinkedRecordCount: envelope.LinkedRecordCount(),
	}
	if row.RecordID == uuid.Nil || row.IncidentID == uuid.Nil || row.RowVersion < 1 || row.ArtifactType == "" {
		return artifactPhysicalRow{}, fmt.Errorf("bind Artifact projection row: invalid input")
	}
	switch variant := input.Variant().(type) {
	case artifactprojection.NoteVariant:
	case artifactprojection.CommunicationLogVariant:
		row.CommID = storageStringPointer(variant.CommID)
		row.CommType = storageStringPointer(variant.CommType)
		row.Audience = storageStringPointer(variant.Audience)
		row.ChannelOrMeeting = storageStringPointer(variant.ChannelOrMeeting)
		row.Summary = storageStringPointer(variant.Summary)
		row.NextReportAt = storageTimePointer(variant.NextReportAt)
		row.PrivilegeTag = storageStringPointerFrom(variant.PrivilegeTag)
		row.NextReportDay = storageStringPointerFrom(variant.NextReportDay)
	case artifactprojection.HandoffVariant:
		row.HandoffID = storageStringPointer(variant.HandoffID)
		row.OutgoingOwnerUserID = storageUUIDPointer(variant.OutgoingOwnerUserID)
		row.IncomingOwnerUserID = storageUUIDPointer(variant.IncomingOwnerUserID)
		row.CurrentStateSummary = storageStringPointer(variant.CurrentStateSummary)
		row.NextChecks = storageStringPointerFrom(variant.NextChecks)
		row.AcknowledgedAt = storageTimePointer(variant.AcknowledgedAt)
		row.AckState = variant.AckState
	case artifactprojection.StatusReviewVariant:
		row.StatusReviewID = storageStringPointer(variant.StatusReviewID)
		row.ReviewOwnerUserID = storageUUIDPointer(variant.ReviewOwnerUserID)
		row.CurrentStateSummary = storageStringPointer(variant.CurrentStateSummary)
		row.ActiveRisksSummary = storageStringPointerFrom(variant.ActiveRisksSummary)
		row.NextReportAt = storageTimePointer(variant.NextReportAt)
		row.NextReportDay = storageStringPointerFrom(variant.NextReportDay)
	case artifactprojection.LessonVariant:
		row.LessonID = storageStringPointer(variant.LessonID)
		row.Summary = storageStringPointer(variant.Summary)
		row.OwnerUserID = storageUUIDPointer(variant.OwnerUserID)
		row.ClosureState = storageStringPointer(variant.ClosureState)
	case artifactprojection.FindingVariant:
		row.FindingStatement = storageStringPointer(variant.Statement)
		row.FindingKind = storageStringPointer(variant.Kind)
		row.FindingState = storageStringPointer(variant.State)
		row.FindingOwnerUserID = storageUUIDPointer(variant.OwnerUserID)
		row.FindingConfidenceScore = storageIntPointer(variant.ConfidenceScore)
		row.FindingClosedAt = storageTimePointer(variant.ClosedAt)
		row.FindingUpdatedAt = storageTimeValuePointer(variant.UpdatedAt)
		row.FindingConfidenceBand = storageStringPointer(variant.ConfidenceBand)
	case artifactprojection.InvestigativeQueryVariant:
		row.InvestigativeQueryQueryID = storageStringPointer(variant.QueryID)
		row.InvestigativeQueryPlatform = storageStringPointer(variant.Platform)
		row.InvestigativeQueryPurpose = storageStringPointer(variant.Purpose)
		row.InvestigativeQueryQueryText = storageStringPointer(variant.QueryText)
		row.InvestigativeQueryCreatedBy = storageUUIDPointer(variant.CreatedByUserID)
		row.InvestigativeQueryCreatedAt = storageTimeValuePointer(variant.CreatedAt)
		row.InvestigativeQueryCreatedDay = storageStringPointer(variant.CreatedDay)
	case artifactprojection.ForensicKeywordVariant:
		row.ForensicKeywordKeywordID = storageStringPointer(variant.KeywordID)
		row.ForensicKeywordPattern = storageStringPointer(variant.Pattern)
		row.ForensicKeywordReason = storageStringPointer(variant.Reason)
		row.ForensicKeywordMatchMode = storageStringPointer(variant.MatchMode)
		row.ForensicKeywordCaseSensitive = storageBoolPointer(variant.CaseSensitive)
		row.ForensicKeywordCreatedAt = storageTimeValuePointer(variant.CreatedAt)
		row.ForensicKeywordCreatedDay = storageStringPointer(variant.CreatedDay)
	default:
		return artifactPhysicalRow{}, fmt.Errorf("bind Artifact projection row: unknown variant")
	}
	return row, nil
}

func storageStringPointer(value string) *string { return &value }

func storageStringPointerFrom(value *string) *string {
	if value == nil {
		return nil
	}
	return storageStringPointer(*value)
}

func storageUUIDPointer(value uuid.UUID) *uuid.UUID { return &value }

func storageTimeValuePointer(value time.Time) *time.Time {
	result := value.UTC()
	return &result
}

func storageTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	return storageTimeValuePointer(*value)
}

func storageIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	result := *value
	return &result
}

func storageBoolPointer(value bool) *bool { return &value }

// DeleteArtifactRowsTx removes the rows of a set of records.
func (store *Store) DeleteArtifactRowsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) error {
	if len(recordIDs) == 0 {
		return nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM artifact_grid_projection WHERE record_id = ANY($1::uuid[])`, recordIDs); err != nil {
		return fmt.Errorf("delete Artifact projection rows: %w", err)
	}
	return nil
}

func (store *Store) DeleteArtifactIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) error {
	if _, err := tx.Exec(ctx, `DELETE FROM artifact_grid_projection WHERE incident_id = $1`, incidentID); err != nil {
		return fmt.Errorf("clear Artifact projection rows: %w", err)
	}
	return nil
}
