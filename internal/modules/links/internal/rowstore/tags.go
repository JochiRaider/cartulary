package rowstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/valuecodec"
)

// tagColumns lists every record_tags column, in the order scanTag reads
// them.
const tagColumns = `
    record_tag_id, incident_id, record_id, tag_name, normalized_tag_name,
    created_by_user_id, created_at, updated_at, deleted_at, deleted_by_user_id`

// InsertTagTx inserts a fresh tag unless the record has an active tag with
// the same key. It reports whether it inserted the tag.
func InsertTagTx(ctx context.Context, tx pgx.Tx, tag valuecodec.RecordTagMutationValue) (valuecodec.RecordTagMutationValue, bool, error) {
	if tag.RecordTagID != uuid.Nil || tag.DeletedAt != nil || tag.DeletedByUserID != nil {
		return valuecodec.RecordTagMutationValue{}, false, errors.New("links: a fresh tag has no identity and no deletion")
	}
	stored, err := scanTag(tx.QueryRow(ctx, `
INSERT INTO record_tags (
    incident_id, record_id, tag_name, normalized_tag_name,
    created_by_user_id, created_at, updated_at
) VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (incident_id, record_id, normalized_tag_name)
WHERE deleted_at IS NULL
DO NOTHING
RETURNING`+tagColumns, tag.IncidentID, tag.RecordID, tag.TagName, tag.NormalizedTagName,
		tag.CreatedByUserID, tag.CreatedAt.UTC(), tag.UpdatedAt.UTC()))
	if errors.Is(err, pgx.ErrNoRows) {
		return valuecodec.RecordTagMutationValue{}, false, nil
	}
	if err != nil {
		return valuecodec.RecordTagMutationValue{}, false, fmt.Errorf("insert record tag: %w", err)
	}
	return stored, true, nil
}

// GetActiveTagTx locks and returns an active tag of the record.
func GetActiveTagTx(ctx context.Context, tx pgx.Tx, incidentID, recordID, recordTagID uuid.UUID) (valuecodec.RecordTagMutationValue, error) {
	tag, err := scanTag(tx.QueryRow(ctx, `
SELECT`+tagColumns+`
  FROM record_tags
 WHERE incident_id = $1
   AND record_id = $2
   AND record_tag_id = $3
   AND deleted_at IS NULL
 FOR UPDATE
`, incidentID, recordID, recordTagID))
	return activeRow(tag, err, "get active record tag")
}

// LockActiveTagsTx locks and returns the record's active tags, in key order.
func LockActiveTagsTx(ctx context.Context, tx pgx.Tx, incidentID, recordID uuid.UUID) ([]valuecodec.RecordTagMutationValue, error) {
	rows, err := tx.Query(ctx, `
SELECT`+tagColumns+`
  FROM record_tags
 WHERE incident_id = $1
   AND record_id = $2
   AND deleted_at IS NULL
 ORDER BY normalized_tag_name ASC, record_tag_id ASC
 FOR UPDATE
`, incidentID, recordID)
	return collectRows(rows, err, scanTag, "lock active record tags")
}

// ActiveTagExistsTx reports whether the record has an active tag with the
// key.
func ActiveTagExistsTx(ctx context.Context, tx pgx.Tx, incidentID, recordID uuid.UUID, normalizedTagName string) (bool, error) {
	var exists bool
	if err := tx.QueryRow(ctx, `
SELECT EXISTS (
    SELECT 1
      FROM record_tags
     WHERE incident_id = $1
       AND record_id = $2
       AND normalized_tag_name = $3
       AND deleted_at IS NULL
)
`, incidentID, recordID, normalizedTagName).Scan(&exists); err != nil {
		return false, fmt.Errorf("look up active record tag: %w", err)
	}
	return exists, nil
}

// LoadTagsTx returns the stored rows of the named tags, deleted ones
// included. A tag with no row is absent from the result.
func LoadTagsTx(ctx context.Context, tx pgx.Tx, recordTagIDs []uuid.UUID) (map[uuid.UUID]valuecodec.RecordTagMutationValue, error) {
	result := make(map[uuid.UUID]valuecodec.RecordTagMutationValue, len(recordTagIDs))
	if len(recordTagIDs) == 0 {
		return result, nil
	}
	rows, err := tx.Query(ctx, `
SELECT`+tagColumns+`
  FROM record_tags
 WHERE record_tag_id = ANY($1::uuid[])
`, recordTagIDs)
	tags, err := collectRows(rows, err, scanTag, "load record tags")
	if err != nil {
		return nil, err
	}
	for _, tag := range tags {
		result[tag.RecordTagID] = tag
	}
	return result, nil
}

// RepointTagTx moves an active tag to another record of its incident.
func RepointTagTx(ctx context.Context, tx pgx.Tx, recordTagID, recordID uuid.UUID, updatedAt time.Time) (valuecodec.RecordTagMutationValue, error) {
	tag, err := scanTag(tx.QueryRow(ctx, `
UPDATE record_tags
   SET record_id = $2,
       updated_at = $3
 WHERE record_tag_id = $1
   AND deleted_at IS NULL
RETURNING`+tagColumns, recordTagID, recordID, updatedAt.UTC()))
	return activeRow(tag, err, "repoint record tag")
}

// TombstoneTagTx deletes an active tag.
func TombstoneTagTx(ctx context.Context, tx pgx.Tx, recordTagID, actorUserID uuid.UUID, deletedAt time.Time) (valuecodec.RecordTagMutationValue, error) {
	tag, err := scanTag(tx.QueryRow(ctx, `
UPDATE record_tags
   SET deleted_at = $3,
       deleted_by_user_id = $2,
       updated_at = $3
 WHERE record_tag_id = $1
   AND deleted_at IS NULL
RETURNING`+tagColumns, recordTagID, actorUserID, deletedAt.UTC()))
	return activeRow(tag, err, "tombstone record tag")
}

// TombstoneTagsTx deletes the named active tags and returns how many it
// deleted.
func TombstoneTagsTx(ctx context.Context, tx pgx.Tx, recordTagIDs []uuid.UUID, actorUserID uuid.UUID, deletedAt time.Time) (int64, error) {
	tag, err := tx.Exec(ctx, `
UPDATE record_tags
   SET deleted_at = $2,
       deleted_by_user_id = $3,
       updated_at = $2
 WHERE record_tag_id = ANY($1::uuid[])
   AND deleted_at IS NULL
`, recordTagIDs, deletedAt.UTC(), actorUserID)
	if err != nil {
		return 0, fmt.Errorf("tombstone record tags: %w", err)
	}
	return tag.RowsAffected(), nil
}

// RestoreTagsTx writes each value over its stored row. It returns
// ErrNotFound when a value's row does not exist, since nothing deletes one.
func RestoreTagsTx(ctx context.Context, tx pgx.Tx, tags []valuecodec.RecordTagMutationValue) error {
	if len(tags) == 0 {
		return nil
	}
	rows, err := tx.Query(ctx, `
UPDATE record_tags t
   SET record_id = v.record_id,
       tag_name = v.tag_name,
       normalized_tag_name = v.normalized_tag_name,
       created_by_user_id = v.created_by_user_id,
       created_at = v.created_at,
       updated_at = v.updated_at,
       deleted_at = v.deleted_at,
       deleted_by_user_id = v.deleted_by_user_id
  FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::text[], $5::text[], $6::uuid[], $7::timestamptz[], $8::timestamptz[],
              $9::timestamptz[], $10::uuid[])
       AS v(record_tag_id, incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id, created_at, updated_at,
            deleted_at, deleted_by_user_id)
 WHERE t.record_tag_id = v.record_tag_id
   AND t.incident_id = v.incident_id
RETURNING t.record_tag_id
`, tagArrays(tags)...)
	if err != nil {
		return fmt.Errorf("restore record tags: %w", err)
	}
	updated, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return fmt.Errorf("restore record tags: %w", err)
	}
	stored := make(map[uuid.UUID]bool, len(updated))
	for _, id := range updated {
		stored[id] = true
	}
	for _, tag := range tags {
		if !stored[tag.RecordTagID] {
			return ErrNotFound
		}
	}
	return nil
}

// tagArrays returns one array per record_tags column, in tagColumns order,
// for a statement that reads the values with unnest.
func tagArrays(tags []valuecodec.RecordTagMutationValue) []any {
	n := len(tags)
	ids, incidents, records, creators := make([]uuid.UUID, n), make([]uuid.UUID, n), make([]uuid.UUID, n), make([]uuid.UUID, n)
	names, normalized := make([]string, n), make([]string, n)
	created, updated, deleted, deletedBy := make([]time.Time, n), make([]time.Time, n), make([]*time.Time, n), make([]*uuid.UUID, n)
	for i, tag := range tags {
		ids[i], incidents[i], records[i], names[i], normalized[i] = tag.RecordTagID, tag.IncidentID, tag.RecordID, tag.TagName, tag.NormalizedTagName
		creators[i], created[i], updated[i], deleted[i], deletedBy[i] = tag.CreatedByUserID, tag.CreatedAt, tag.UpdatedAt, tag.DeletedAt, tag.DeletedByUserID
	}
	return []any{ids, incidents, records, names, normalized, creators, created, updated, deleted, deletedBy}
}

// scanTag reads one row of tagColumns.
func scanTag(row pgx.Row) (valuecodec.RecordTagMutationValue, error) {
	var (
		tag             valuecodec.RecordTagMutationValue
		deletedAt       pgtype.Timestamptz
		deletedByUserID pgtype.UUID
	)
	if err := row.Scan(
		&tag.RecordTagID,
		&tag.IncidentID,
		&tag.RecordID,
		&tag.TagName,
		&tag.NormalizedTagName,
		&tag.CreatedByUserID,
		&tag.CreatedAt,
		&tag.UpdatedAt,
		&deletedAt,
		&deletedByUserID,
	); err != nil {
		return valuecodec.RecordTagMutationValue{}, err
	}
	tag.CreatedAt = tag.CreatedAt.UTC()
	tag.UpdatedAt = tag.UpdatedAt.UTC()
	tag.DeletedAt = utcTimePointer(deletedAt)
	tag.DeletedByUserID = uuidPointer(deletedByUserID)
	return tag, nil
}
