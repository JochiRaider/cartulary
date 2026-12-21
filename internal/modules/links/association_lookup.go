package links

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// ErrAssociationNotFound reports that the incident has no active null-field
// link with the ID.
var ErrAssociationNotFound = errors.New("links: association not found")

// AssociationLookup is a bounded keyset read of explicit-route (null-field)
// links. The source owner decides which relationship semantics to expose.
type AssociationLookup struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	LinkType   vocabulary.LinkType
	Incoming   bool
	Outgoing   bool
	Limit      int
	BeforeTime *time.Time
	BeforeID   uuid.UUID
}

// AssociationLink is one active null-field link. ListAssociationsTx sets
// CounterpartID to the endpoint other than the addressed record.
type AssociationLink struct {
	ID            uuid.UUID
	SourceID      uuid.UUID
	TargetID      uuid.UUID
	CounterpartID uuid.UUID
	CreatedAt     time.Time
}

// ListAssociationsTx returns one keyset window of the active null-field links
// of one type at the addressed record, newest first. It refuses a limit outside
// 1 to 501, a lookup with no direction and the invalid link type.
func (s *Store) ListAssociationsTx(ctx context.Context, tx pgx.Tx, q AssociationLookup) ([]AssociationLink, error) {
	if q.Limit < 1 || q.Limit > 501 || (!q.Incoming && !q.Outgoing) || q.LinkType == vocabulary.LinkTypeInvalid {
		return nil, fmt.Errorf("links: invalid association window")
	}
	// UNION ALL allows each direction to use its own bounded lookup index.
	rows, err := tx.Query(ctx, `
SELECT l.record_link_id, l.src_record_id, l.dst_record_id, CASE WHEN l.src_record_id=$2 THEN l.dst_record_id ELSE l.src_record_id END, l.created_at
FROM (
 SELECT * FROM record_links WHERE $4 AND incident_id=$1 AND src_record_id=$2 AND link_type=$3
   AND field_key IS NULL AND deleted_at IS NULL
 UNION ALL
 SELECT * FROM record_links WHERE $5 AND incident_id=$1 AND dst_record_id=$2 AND link_type=$3
   AND field_key IS NULL AND deleted_at IS NULL
) l
WHERE ($6::timestamptz IS NULL OR (l.created_at,l.record_link_id)<($6,$7::uuid))
ORDER BY l.created_at DESC,l.record_link_id DESC LIMIT $8`, q.IncidentID, q.RecordID, q.LinkType.String(), q.Outgoing, q.Incoming, q.BeforeTime, q.BeforeID, q.Limit)
	if err != nil {
		return nil, fmt.Errorf("list associations: %w", err)
	}
	result, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (AssociationLink, error) {
		var link AssociationLink
		err := row.Scan(&link.ID, &link.SourceID, &link.TargetID, &link.CounterpartID, &link.CreatedAt)
		return link, err
	})
	if err != nil {
		return nil, fmt.Errorf("list associations: %w", err)
	}
	return result, nil
}

// LoadAssociationTx loads one active null-field link of the incident and its
// type. It returns ErrAssociationNotFound when there is none.
func (s *Store) LoadAssociationTx(ctx context.Context, tx pgx.Tx, incidentID, linkID uuid.UUID) (AssociationLink, vocabulary.LinkType, error) {
	var link AssociationLink
	var kind string
	err := tx.QueryRow(ctx, `SELECT record_link_id,src_record_id,dst_record_id,created_at,link_type FROM record_links
WHERE incident_id=$1 AND record_link_id=$2 AND field_key IS NULL AND deleted_at IS NULL`, incidentID, linkID).Scan(&link.ID, &link.SourceID, &link.TargetID, &link.CreatedAt, &kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return AssociationLink{}, vocabulary.LinkTypeInvalid, ErrAssociationNotFound
	}
	if err != nil {
		return AssociationLink{}, vocabulary.LinkTypeInvalid, fmt.Errorf("load association: %w", err)
	}
	linkType, err := vocabulary.ParseLinkType(kind)
	if err != nil {
		return AssociationLink{}, vocabulary.LinkTypeInvalid, fmt.Errorf("load association: %w", err)
	}
	return link, linkType, nil
}

// EnsureAssociationTx deliberately preserves an existing link's provenance.
// Callers hold endpoint locks in deterministic order for the entire operation.
func (s *Store) EnsureAssociationTx(ctx context.Context, tx pgx.Tx, command UpsertLinkCommand) (RecordLinkCommandResult, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT record_link_id FROM record_links WHERE incident_id=$1 AND src_record_id=$2
AND dst_record_id=$3 AND link_type=$4 AND field_key IS NULL AND deleted_at IS NULL`, command.IncidentID, command.SrcRecordID, command.DstRecordID, command.LinkType.String()).Scan(&id)
	if err == nil {
		return RecordLinkCommandResult{RecordLinkID: id, SrcRecordID: command.SrcRecordID, DstRecordID: command.DstRecordID, LinkType: command.LinkType}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return RecordLinkCommandResult{}, fmt.Errorf("look up association: %w", err)
	}
	return s.UpsertLinkCommandTx(ctx, tx, command)
}
