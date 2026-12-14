package revisionprovider

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// loadRecordLinkValuesTx reads the current mutation value of each named
// record link with one statement. A link that does not exist is absent from
// the result.
func loadRecordLinkValuesTx(ctx context.Context, tx pgx.Tx, recordLinkIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	result := make(map[uuid.UUID]map[string]any, len(recordLinkIDs))
	if len(recordLinkIDs) == 0 {
		return result, nil
	}
	rows, err := tx.Query(ctx, `
SELECT
    record_link_id, incident_id, src_record_id, dst_record_id, link_type,
    field_key, provenance, confidence, owner_user_id, created_by_user_id,
    decided_at, created_at, deleted_at, deleted_by_user_id
  FROM record_links
 WHERE record_link_id = ANY($1::uuid[])
`, recordLinkIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			input           valuecodec.RecordLinkMutationInput
			linkType        string
			fieldKey        pgtype.Text
			provenance      string
			confidence      pgtype.Int4
			deletedAt       pgtype.Timestamptz
			deletedByUserID pgtype.UUID
		)
		if err := rows.Scan(
			&input.RecordLinkID,
			&input.IncidentID,
			&input.SrcRecordID,
			&input.DstRecordID,
			&linkType,
			&fieldKey,
			&provenance,
			&confidence,
			&input.OwnerUserID,
			&input.CreatedByUserID,
			&input.DecidedAt,
			&input.CreatedAt,
			&deletedAt,
			&deletedByUserID,
		); err != nil {
			return nil, err
		}
		parsedLinkType, err := vocabulary.ParseLinkType(linkType)
		if err != nil {
			return nil, fmt.Errorf("load record link mutation value: %w", err)
		}
		parsedProvenance, err := vocabulary.ParseLinkProvenance(provenance)
		if err != nil {
			return nil, fmt.Errorf("load record link mutation value: %w", err)
		}
		input.LinkType = parsedLinkType.String()
		input.Provenance = parsedProvenance.String()
		if fieldKey.Valid {
			input.FieldKey = &fieldKey.String
		}
		if confidence.Valid {
			value := int(confidence.Int32)
			input.Confidence = &value
		}
		if deletedAt.Valid {
			value := deletedAt.Time.UTC()
			input.DeletedAt = &value
		}
		if deletedByUserID.Valid {
			value := uuid.UUID(deletedByUserID.Bytes)
			input.DeletedByUserID = &value
		}
		result[input.RecordLinkID] = valuecodec.BuildRecordLinkMutationValue(input).Map()
	}
	return result, rows.Err()
}

// loadRecordTagValuesTx reads the current mutation value of each named record
// tag with one statement. A tag that does not exist is absent from the
// result.
func loadRecordTagValuesTx(ctx context.Context, tx pgx.Tx, recordTagIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	result := make(map[uuid.UUID]map[string]any, len(recordTagIDs))
	if len(recordTagIDs) == 0 {
		return result, nil
	}
	rows, err := tx.Query(ctx, `
SELECT
    record_tag_id, incident_id, record_id, tag_name, normalized_tag_name,
    created_by_user_id, created_at, updated_at, deleted_at, deleted_by_user_id
  FROM record_tags
 WHERE record_tag_id = ANY($1::uuid[])
`, recordTagIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			input           valuecodec.RecordTagMutationInput
			deletedAt       pgtype.Timestamptz
			deletedByUserID pgtype.UUID
		)
		if err := rows.Scan(
			&input.RecordTagID,
			&input.IncidentID,
			&input.RecordID,
			&input.TagName,
			&input.NormalizedTagName,
			&input.CreatedByUserID,
			&input.CreatedAt,
			&input.UpdatedAt,
			&deletedAt,
			&deletedByUserID,
		); err != nil {
			return nil, err
		}
		if deletedAt.Valid {
			value := deletedAt.Time.UTC()
			input.DeletedAt = &value
		}
		if deletedByUserID.Valid {
			value := uuid.UUID(deletedByUserID.Bytes)
			input.DeletedByUserID = &value
		}
		result[input.RecordTagID] = valuecodec.BuildRecordTagMutationValue(input).Map()
	}
	return result, rows.Err()
}
