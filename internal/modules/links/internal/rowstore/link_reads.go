package rowstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// associationColumns lists what the association reads return of a link, in
// the order scanAssociation reads them.
const associationColumns = `record_link_id, src_record_id, dst_record_id, link_type, created_at`

// Association is an active relationship (null-field) link as the
// association reads return it.
type Association struct {
	RecordLinkID uuid.UUID
	SrcRecordID  uuid.UUID
	DstRecordID  uuid.UUID
	LinkType     vocabulary.LinkType
	CreatedAt    time.Time
}

// AssociationWindow names one keyset window of the active relationship links
// of one type at a record: those it starts when Outgoing is set, those it
// ends when Incoming is set, newest first, and before the keyset position
// when BeforeTime is set.
type AssociationWindow struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	LinkType   vocabulary.LinkType
	Outgoing   bool
	Incoming   bool
	BeforeTime *time.Time
	BeforeID   uuid.UUID
	Limit      int
}

// ListAssociationsTx reads one association window. Each direction is its own
// branch of a UNION ALL, so that each can use its own bounded lookup index.
func ListAssociationsTx(ctx context.Context, tx pgx.Tx, window AssociationWindow) ([]Association, error) {
	rows, err := tx.Query(ctx, `
SELECT `+associationColumns+`
  FROM (
    SELECT `+associationColumns+`
      FROM record_links
     WHERE $4 AND incident_id = $1 AND src_record_id = $2 AND link_type = $3
       AND field_key IS NULL AND deleted_at IS NULL
    UNION ALL
    SELECT `+associationColumns+`
      FROM record_links
     WHERE $5 AND incident_id = $1 AND dst_record_id = $2 AND link_type = $3
       AND field_key IS NULL AND deleted_at IS NULL
  ) association
 WHERE ($6::timestamptz IS NULL OR (association.created_at, association.record_link_id) < ($6, $7::uuid))
 ORDER BY association.created_at DESC, association.record_link_id DESC
 LIMIT $8
`, window.IncidentID, window.RecordID, window.LinkType.String(), window.Outgoing, window.Incoming, window.BeforeTime, window.BeforeID, window.Limit)
	return collectRows(rows, err, scanAssociation, "list associations")
}

// LoadAssociationTx returns the incident's active relationship link with the
// ID.
func LoadAssociationTx(ctx context.Context, tx pgx.Tx, incidentID, recordLinkID uuid.UUID) (Association, error) {
	association, err := scanAssociation(tx.QueryRow(ctx, `
SELECT `+associationColumns+`
  FROM record_links
 WHERE incident_id = $1
   AND record_link_id = $2
   AND field_key IS NULL
   AND deleted_at IS NULL
`, incidentID, recordLinkID))
	return activeRow(association, err, "load association")
}

// scanAssociation reads one row of associationColumns.
func scanAssociation(row pgx.Row) (Association, error) {
	var (
		association Association
		linkType    string
	)
	if err := row.Scan(&association.RecordLinkID, &association.SrcRecordID, &association.DstRecordID, &linkType, &association.CreatedAt); err != nil {
		return Association{}, err
	}
	var err error
	if association.LinkType, err = vocabulary.ParseLinkType(linkType); err != nil {
		return Association{}, fmt.Errorf("scan association: %w", err)
	}
	return association, nil
}

// ReferenceWindow names one keyset window of the record-reference read: the
// active links of the listed types at a record, newest first, and before the
// keyset position when BeforeTime is set. Outgoing selects the relationship
// (null-field) links the record starts, and Incoming every link it ends.
type ReferenceWindow struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	LinkTypes  []vocabulary.LinkType
	Outgoing   bool
	Incoming   bool
	BeforeTime *time.Time
	BeforeID   uuid.UUID
	Limit      int
}

// Reference is one link of a reference window, seen from the window's record.
type Reference struct {
	RecordLinkID  uuid.UUID
	Incoming      bool
	LinkType      vocabulary.LinkType
	FieldKey      *string
	CounterpartID uuid.UUID
	CreatedAt     time.Time
}

// referenceWindowSQL reads one reference window. UNION ALL lets each
// direction use its own endpoint index; endpoints are distinct by constraint,
// so a link appears in one branch only.
const referenceWindowSQL = `
SELECT l.record_link_id, l.direction, l.link_type, l.field_key, l.counterpart_id, l.created_at
FROM (
 SELECT record_link_id, 'outgoing' AS direction, link_type, field_key, dst_record_id AS counterpart_id, created_at
   FROM record_links
  WHERE $3 AND incident_id = $1 AND src_record_id = $2 AND field_key IS NULL
    AND link_type = ANY($5::text[]) AND deleted_at IS NULL
 UNION ALL
 SELECT record_link_id, 'incoming' AS direction, link_type, field_key, src_record_id AS counterpart_id, created_at
   FROM record_links
  WHERE $4 AND incident_id = $1 AND dst_record_id = $2
    AND link_type = ANY($5::text[]) AND deleted_at IS NULL
) l
WHERE ($6::timestamptz IS NULL OR (l.created_at, l.record_link_id) < ($6, $7::uuid))
ORDER BY l.created_at DESC, l.record_link_id DESC
LIMIT $8`

func referenceWindowArgs(window ReferenceWindow) []any {
	types := make([]string, 0, len(window.LinkTypes))
	for _, linkType := range window.LinkTypes {
		types = append(types, linkType.String())
	}
	return []any{window.IncidentID, window.RecordID, window.Outgoing, window.Incoming, types, window.BeforeTime, window.BeforeID, window.Limit}
}

// ListReferenceWindowTx reads one reference window. It decides neither
// authorization nor counterpart eligibility: the record-reference read does
// both, for every window.
func ListReferenceWindowTx(ctx context.Context, tx pgx.Tx, window ReferenceWindow) ([]Reference, error) {
	rows, err := tx.Query(ctx, referenceWindowSQL, referenceWindowArgs(window)...)
	return collectRows(rows, err, scanReference, "list record references")
}

// scanReference reads one row of the reference window.
func scanReference(row pgx.Row) (Reference, error) {
	var (
		reference           Reference
		direction, linkType string
	)
	if err := row.Scan(&reference.RecordLinkID, &direction, &linkType, &reference.FieldKey, &reference.CounterpartID, &reference.CreatedAt); err != nil {
		return Reference{}, err
	}
	switch direction {
	case "incoming":
		reference.Incoming = true
	case "outgoing":
	default:
		return Reference{}, fmt.Errorf("scan record reference: unknown direction %q", direction)
	}
	var err error
	if reference.LinkType, err = vocabulary.ParseLinkType(linkType); err != nil {
		return Reference{}, fmt.Errorf("scan record reference: %w", err)
	}
	return reference, nil
}

// ListLinkedRecordIDsTx returns, once each and in ID order, the records at the
// other end of the active links of the named records, with any field key.
func ListLinkedRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) ([]uuid.UUID, error) {
	rows, err := tx.Query(ctx, `
SELECT dst_record_id FROM record_links
 WHERE incident_id = $1 AND src_record_id = ANY($2::uuid[]) AND deleted_at IS NULL
UNION
SELECT src_record_id FROM record_links
 WHERE incident_id = $1 AND dst_record_id = ANY($2::uuid[]) AND deleted_at IS NULL
ORDER BY 1`, incidentID, recordIDs)
	return collectRows(rows, err, scanRecordID, "load relationship projection dependents")
}

// scanRecordID reads a row of one record ID.
func scanRecordID(row pgx.Row) (uuid.UUID, error) {
	var recordID uuid.UUID
	err := row.Scan(&recordID)
	return recordID, err
}

// LockActiveIncomingSupersedesTx reports whether an active supersedes link
// ends at the record, locking it. The active supersedes index admits at most
// one.
func LockActiveIncomingSupersedesTx(ctx context.Context, tx pgx.Tx, incidentID, recordID uuid.UUID) (bool, error) {
	var recordLinkID uuid.UUID
	err := tx.QueryRow(ctx, `
SELECT record_link_id
  FROM record_links
 WHERE incident_id = $1
   AND dst_record_id = $2
   AND link_type = 'supersedes'
   AND deleted_at IS NULL
 FOR UPDATE
`, incidentID, recordID).Scan(&recordLinkID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("query active incoming supersedes link: %w", err)
	}
	return true, nil
}
