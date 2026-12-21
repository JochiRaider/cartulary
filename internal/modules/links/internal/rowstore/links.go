// Package rowstore owns the Links statements on record_links and record_tags,
// apart from the reads in facts and the source-state port. Boundary policy
// admits writes to the two tables only here and in sourcestate, and locks only
// here. Each table has one full-row scanner, and a full row is the codec's
// typed history value, so a stored row and a history side have one shape. The
// reads in link_reads.go return a narrow projection of a link instead.
//
// A write returns the rows it stored. A lookup or write that finds no row to
// act on returns ErrNotFound, except that a batch tombstone returns only the
// rows it deleted.
// Callers hold the locks and run the admission checks their commands need.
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
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// ErrNotFound reports that no row matched.
var ErrNotFound = errors.New("links: no matching row")

// linkColumns lists every record_links column, in the order scanLink reads
// them.
const linkColumns = `
    record_link_id, incident_id, src_record_id, dst_record_id, link_type,
    field_key, provenance, confidence, owner_user_id, created_by_user_id,
    decided_at, created_at, deleted_at, deleted_by_user_id`

// linkInsertColumns lists the columns a fresh link sets, in the order of
// freshLinkArguments. The table assigns the identity.
const linkInsertColumns = `
    incident_id, src_record_id, dst_record_id, link_type, field_key,
    provenance, confidence, owner_user_id, created_by_user_id, decided_at,
    created_at`

// LinkKey names an active link by its identity tuple. A nil field key names
// a relationship link, any other a field reference.
type LinkKey struct {
	IncidentID  uuid.UUID
	SrcRecordID uuid.UUID
	DstRecordID uuid.UUID
	LinkType    vocabulary.LinkType
	FieldKey    *string
}

// InsertLinkTx inserts a fresh link and returns the stored row.
func InsertLinkTx(ctx context.Context, tx pgx.Tx, link valuecodec.RecordLinkMutationValue) (valuecodec.RecordLinkMutationValue, error) {
	if err := requireFreshLink(link); err != nil {
		return valuecodec.RecordLinkMutationValue{}, err
	}
	stored, err := scanLink(tx.QueryRow(ctx, `
INSERT INTO record_links (`+linkInsertColumns+`
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING`+linkColumns, freshLinkArguments(link)...))
	if err != nil {
		return valuecodec.RecordLinkMutationValue{}, fmt.Errorf("insert record link: %w", err)
	}
	return stored, nil
}

// InsertFieldReferenceTx inserts a fresh field reference unless the same
// reference is active. It returns the active row, inserted or existing, and
// reports whether it inserted it. An existing row is locked.
func InsertFieldReferenceTx(ctx context.Context, tx pgx.Tx, link valuecodec.RecordLinkMutationValue) (valuecodec.RecordLinkMutationValue, bool, error) {
	if err := requireFreshLink(link); err != nil {
		return valuecodec.RecordLinkMutationValue{}, false, err
	}
	if link.FieldKey == nil {
		return valuecodec.RecordLinkMutationValue{}, false, errors.New("links: a field reference needs a field key")
	}
	stored, err := scanLink(tx.QueryRow(ctx, `
INSERT INTO record_links (`+linkInsertColumns+`
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (incident_id, src_record_id, dst_record_id, link_type, field_key)
WHERE deleted_at IS NULL AND field_key IS NOT NULL
DO NOTHING
RETURNING`+linkColumns, freshLinkArguments(link)...))
	if err == nil {
		return stored, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return valuecodec.RecordLinkMutationValue{}, false, fmt.Errorf("insert field reference: %w", err)
	}
	stored, err = LockActiveLinkTx(ctx, tx, LinkKey{
		IncidentID:  link.IncidentID,
		SrcRecordID: link.SrcRecordID,
		DstRecordID: link.DstRecordID,
		LinkType:    link.LinkType,
		FieldKey:    link.FieldKey,
	})
	return stored, false, err
}

// LockActiveLinkTx locks and returns the active link with the key. The active
// identity index admits at most one.
func LockActiveLinkTx(ctx context.Context, tx pgx.Tx, key LinkKey) (valuecodec.RecordLinkMutationValue, error) {
	var row pgx.Row
	if key.FieldKey == nil {
		row = tx.QueryRow(ctx, `
SELECT`+linkColumns+`
  FROM record_links
 WHERE incident_id = $1
   AND src_record_id = $2
   AND dst_record_id = $3
   AND link_type = $4
   AND field_key IS NULL
   AND deleted_at IS NULL
 FOR UPDATE
`, key.IncidentID, key.SrcRecordID, key.DstRecordID, key.LinkType.String())
	} else {
		row = tx.QueryRow(ctx, `
SELECT`+linkColumns+`
  FROM record_links
 WHERE incident_id = $1
   AND src_record_id = $2
   AND dst_record_id = $3
   AND link_type = $4
   AND field_key = $5
   AND deleted_at IS NULL
 FOR UPDATE
`, key.IncidentID, key.SrcRecordID, key.DstRecordID, key.LinkType.String(), *key.FieldKey)
	}
	link, err := scanLink(row)
	return activeRow(link, err, "get active record link")
}

// LockActiveFieldReferencesTx locks and returns the active bindings of a
// source record's reference field, in link ID order.
func LockActiveFieldReferencesTx(ctx context.Context, tx pgx.Tx, incidentID, srcRecordID uuid.UUID, fieldKey string, linkType vocabulary.LinkType) ([]valuecodec.RecordLinkMutationValue, error) {
	rows, err := tx.Query(ctx, `
SELECT`+linkColumns+`
  FROM record_links
 WHERE incident_id = $1
   AND src_record_id = $2
   AND field_key = $3
   AND link_type = $4
   AND deleted_at IS NULL
 ORDER BY record_link_id
 FOR UPDATE
`, incidentID, srcRecordID, fieldKey, linkType.String())
	return collectRows(rows, err, scanLink, "list active field references")
}

// LockActiveLinksOfRecordTx locks and returns the active links that start or
// end at the record, in identity order.
func LockActiveLinksOfRecordTx(ctx context.Context, tx pgx.Tx, incidentID, recordID uuid.UUID) ([]valuecodec.RecordLinkMutationValue, error) {
	rows, err := tx.Query(ctx, `
SELECT`+linkColumns+`
  FROM record_links
 WHERE incident_id = $1
   AND deleted_at IS NULL
   AND (src_record_id = $2 OR dst_record_id = $2)
 ORDER BY src_record_id ASC, dst_record_id ASC, link_type ASC, COALESCE(field_key, '') ASC, record_link_id ASC
 FOR UPDATE
`, incidentID, recordID)
	return collectRows(rows, err, scanLink, "lock active links of record")
}

// LoadLinksTx returns the stored rows of the named links, deleted ones
// included, by link ID. A link with no row is absent from the result.
func LoadLinksTx(ctx context.Context, tx pgx.Tx, recordLinkIDs []uuid.UUID) (map[uuid.UUID]valuecodec.RecordLinkMutationValue, error) {
	if len(recordLinkIDs) == 0 {
		return map[uuid.UUID]valuecodec.RecordLinkMutationValue{}, nil
	}
	rows, err := tx.Query(ctx, `
SELECT`+linkColumns+`
  FROM record_links
 WHERE record_link_id = ANY($1::uuid[])
`, recordLinkIDs)
	return collectLinksByID(rows, err, "load record links")
}

// UpdateLinkMetadataTx sets an active link's provenance, confidence, owner
// and decision time.
func UpdateLinkMetadataTx(ctx context.Context, tx pgx.Tx, recordLinkID uuid.UUID, provenance vocabulary.LinkProvenance, confidence *int, ownerUserID uuid.UUID, decidedAt time.Time) (valuecodec.RecordLinkMutationValue, error) {
	link, err := scanLink(tx.QueryRow(ctx, `
UPDATE record_links
   SET provenance = $2,
       confidence = $3,
       owner_user_id = $4,
       decided_at = $5
 WHERE record_link_id = $1
   AND deleted_at IS NULL
RETURNING`+linkColumns, recordLinkID, provenance.String(), confidence, ownerUserID, decidedAt.UTC()))
	return activeRow(link, err, "update record link metadata")
}

// TombstoneLinkTx deletes an active link.
func TombstoneLinkTx(ctx context.Context, tx pgx.Tx, recordLinkID, actorUserID uuid.UUID, deletedAt time.Time) (valuecodec.RecordLinkMutationValue, error) {
	link, err := scanLink(tx.QueryRow(ctx, `
UPDATE record_links
   SET deleted_at = $2,
       deleted_by_user_id = $3
 WHERE record_link_id = $1
   AND deleted_at IS NULL
RETURNING`+linkColumns, recordLinkID, deletedAt.UTC(), actorUserID))
	return activeRow(link, err, "tombstone record link")
}

// TombstoneFieldReferenceTx deletes an active field reference whose target
// is an active record of the expected type; an empty type admits any.
func TombstoneFieldReferenceTx(ctx context.Context, tx pgx.Tx, recordLinkID uuid.UUID, expectedTargetType string, actorUserID uuid.UUID, deletedAt time.Time) (valuecodec.RecordLinkMutationValue, error) {
	link, err := scanLink(tx.QueryRow(ctx, `
UPDATE record_links
   SET deleted_at = $3,
       deleted_by_user_id = $2
 WHERE record_link_id = $1
   AND deleted_at IS NULL
   AND field_key IS NOT NULL
   AND EXISTS (
       SELECT 1
         FROM records dst
        WHERE dst.incident_id = record_links.incident_id
          AND dst.record_id = record_links.dst_record_id
          AND dst.deleted_at IS NULL
          AND ($4::text = '' OR dst.record_type = $4)
   )
RETURNING`+linkColumns, recordLinkID, actorUserID, deletedAt.UTC(), expectedTargetType))
	return activeRow(link, err, "tombstone field reference")
}

// TombstoneLinksTx deletes the active links named by pairs of link and
// incident IDs, and returns the stored rows of those it deleted, by link ID.
func TombstoneLinksTx(ctx context.Context, tx pgx.Tx, recordLinkIDs, incidentIDs []uuid.UUID, actorUserID uuid.UUID, deletedAt time.Time) (map[uuid.UUID]valuecodec.RecordLinkMutationValue, error) {
	rows, err := tx.Query(ctx, `
UPDATE record_links l
   SET deleted_at = $3,
       deleted_by_user_id = $4
  FROM unnest($1::uuid[], $2::uuid[]) AS t(named_link_id, named_incident_id)
 WHERE l.record_link_id = t.named_link_id
   AND l.incident_id = t.named_incident_id
   AND l.deleted_at IS NULL
RETURNING`+linkColumns, recordLinkIDs, incidentIDs, deletedAt.UTC(), actorUserID)
	return collectLinksByID(rows, err, "tombstone record links")
}

// RestoreLinksTx writes each value over its stored row and returns the stored
// rows by link ID. It returns ErrNotFound when a value's row does not exist,
// since nothing deletes one.
func RestoreLinksTx(ctx context.Context, tx pgx.Tx, links []valuecodec.RecordLinkMutationValue) (map[uuid.UUID]valuecodec.RecordLinkMutationValue, error) {
	if len(links) == 0 {
		return map[uuid.UUID]valuecodec.RecordLinkMutationValue{}, nil
	}
	rows, err := tx.Query(ctx, `
UPDATE record_links l
   SET src_record_id = v.new_src_record_id,
       dst_record_id = v.new_dst_record_id,
       link_type = v.new_link_type,
       field_key = v.new_field_key,
       provenance = v.new_provenance,
       confidence = v.new_confidence,
       owner_user_id = v.new_owner_user_id,
       created_by_user_id = v.new_created_by_user_id,
       decided_at = v.new_decided_at,
       created_at = v.new_created_at,
       deleted_at = v.new_deleted_at,
       deleted_by_user_id = v.new_deleted_by_user_id
  FROM unnest($1::uuid[], $2::uuid[], $3::uuid[], $4::uuid[], $5::text[], $6::text[], $7::text[], $8::integer[],
              $9::uuid[], $10::uuid[], $11::timestamptz[], $12::timestamptz[], $13::timestamptz[], $14::uuid[])
       AS v(named_link_id, named_incident_id, new_src_record_id, new_dst_record_id, new_link_type, new_field_key,
            new_provenance, new_confidence, new_owner_user_id, new_created_by_user_id, new_decided_at, new_created_at,
            new_deleted_at, new_deleted_by_user_id)
 WHERE l.record_link_id = v.named_link_id
   AND l.incident_id = v.named_incident_id
RETURNING`+linkColumns, linkArrays(links)...)
	stored, err := collectLinksByID(rows, err, "restore record links")
	if err != nil {
		return nil, err
	}
	for _, link := range links {
		if _, ok := stored[link.RecordLinkID]; !ok {
			return nil, ErrNotFound
		}
	}
	return stored, nil
}

// requireFreshLink refuses a value that names a stored link or a deletion.
func requireFreshLink(link valuecodec.RecordLinkMutationValue) error {
	if link.RecordLinkID != uuid.Nil || link.DeletedAt != nil || link.DeletedByUserID != nil {
		return errors.New("links: a fresh link has no identity and no deletion")
	}
	return nil
}

func freshLinkArguments(link valuecodec.RecordLinkMutationValue) []any {
	return []any{
		link.IncidentID, link.SrcRecordID, link.DstRecordID, link.LinkType.String(), link.FieldKey,
		link.Provenance.String(), link.Confidence, link.OwnerUserID, link.CreatedByUserID,
		link.DecidedAt.UTC(), link.CreatedAt.UTC(),
	}
}

// linkArrays returns one array per record_links column, in linkColumns
// order, for a statement that reads the values with unnest.
func linkArrays(links []valuecodec.RecordLinkMutationValue) []any {
	n := len(links)
	ids, incidents, sources, destinations := make([]uuid.UUID, n), make([]uuid.UUID, n), make([]uuid.UUID, n), make([]uuid.UUID, n)
	linkTypes, fieldKeys, provenances, confidences := make([]string, n), make([]*string, n), make([]string, n), make([]*int, n)
	owners, creators, decided, created := make([]uuid.UUID, n), make([]uuid.UUID, n), make([]time.Time, n), make([]time.Time, n)
	deleted, deletedBy := make([]*time.Time, n), make([]*uuid.UUID, n)
	for i, link := range links {
		ids[i], incidents[i], sources[i], destinations[i] = link.RecordLinkID, link.IncidentID, link.SrcRecordID, link.DstRecordID
		linkTypes[i], fieldKeys[i], provenances[i], confidences[i] = link.LinkType.String(), link.FieldKey, link.Provenance.String(), link.Confidence
		owners[i], creators[i], decided[i], created[i] = link.OwnerUserID, link.CreatedByUserID, link.DecidedAt, link.CreatedAt
		deleted[i], deletedBy[i] = link.DeletedAt, link.DeletedByUserID
	}
	return []any{ids, incidents, sources, destinations, linkTypes, fieldKeys, provenances, confidences, owners, creators, decided, created, deleted, deletedBy}
}

// activeRow maps a missing row to ErrNotFound and names the operation in
// any other failure.
func activeRow[T any](row T, err error, operation string) (T, error) {
	var zero T
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, ErrNotFound
	}
	if err != nil {
		return zero, fmt.Errorf("%s: %w", operation, err)
	}
	return row, nil
}

// collectRows scans every row of a query and names the operation in any
// failure.
func collectRows[T any](rows pgx.Rows, err error, scan func(pgx.Row) (T, error), operation string) ([]T, error) {
	if err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	values, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (T, error) {
		return scan(row)
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return values, nil
}

func collectLinksByID(rows pgx.Rows, err error, operation string) (map[uuid.UUID]valuecodec.RecordLinkMutationValue, error) {
	links, err := collectRows(rows, err, scanLink, operation)
	if err != nil {
		return nil, err
	}
	byID := make(map[uuid.UUID]valuecodec.RecordLinkMutationValue, len(links))
	for _, link := range links {
		byID[link.RecordLinkID] = link
	}
	return byID, nil
}

// scanLink reads one row of linkColumns.
func scanLink(row pgx.Row) (valuecodec.RecordLinkMutationValue, error) {
	var (
		link            valuecodec.RecordLinkMutationValue
		linkType        string
		fieldKey        pgtype.Text
		provenance      string
		confidence      pgtype.Int4
		deletedAt       pgtype.Timestamptz
		deletedByUserID pgtype.UUID
	)
	if err := row.Scan(
		&link.RecordLinkID,
		&link.IncidentID,
		&link.SrcRecordID,
		&link.DstRecordID,
		&linkType,
		&fieldKey,
		&provenance,
		&confidence,
		&link.OwnerUserID,
		&link.CreatedByUserID,
		&link.DecidedAt,
		&link.CreatedAt,
		&deletedAt,
		&deletedByUserID,
	); err != nil {
		return valuecodec.RecordLinkMutationValue{}, err
	}
	var err error
	if link.LinkType, err = vocabulary.ParseLinkType(linkType); err != nil {
		return valuecodec.RecordLinkMutationValue{}, fmt.Errorf("scan record link: %w", err)
	}
	if link.Provenance, err = vocabulary.ParseLinkProvenance(provenance); err != nil {
		return valuecodec.RecordLinkMutationValue{}, fmt.Errorf("scan record link: %w", err)
	}
	if fieldKey.Valid {
		link.FieldKey = &fieldKey.String
	}
	if confidence.Valid {
		value := int(confidence.Int32)
		link.Confidence = &value
	}
	link.DecidedAt = link.DecidedAt.UTC()
	link.CreatedAt = link.CreatedAt.UTC()
	link.DeletedAt = utcTimePointer(deletedAt)
	link.DeletedByUserID = uuidPointer(deletedByUserID)
	return link, nil
}

func utcTimePointer(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	at := value.Time.UTC()
	return &at
}

func uuidPointer(value pgtype.UUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}
	id := uuid.UUID(value.Bytes)
	return &id
}
