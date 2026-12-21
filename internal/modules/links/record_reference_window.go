package links

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// recordReferenceWindow is one bounded keyset window of the read. It is
// private: a window holds links whose counterparts are not yet checked, so
// only RecordReferences.List, which re-derives authorization and eligibility
// for every page, reads one.
type recordReferenceWindow struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	Incoming   bool
	Outgoing   bool
	Limit      int
	BeforeTime *time.Time
	BeforeID   uuid.UUID
}

// recordReferenceWindowSQL reads one keyset window. UNION ALL lets each
// direction use its own endpoint index; endpoints are distinct by constraint,
// so a link appears in one branch only.
const recordReferenceWindowSQL = `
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

func recordReferenceWindowArgs(w recordReferenceWindow) []any {
	types := make([]string, 0, len(recordReferenceLinkTypes))
	for _, linkType := range recordReferenceLinkTypes {
		types = append(types, linkType.String())
	}
	return []any{w.IncidentID, w.RecordID, w.Outgoing, w.Incoming, types, w.BeforeTime, w.BeforeID, w.Limit}
}

// listRecordReferenceWindowTx reads one window of member links in link
// creation time descending, then link identity descending. It decides neither
// authorization nor counterpart eligibility: RecordReferences.List does both.
func listRecordReferenceWindowTx(ctx context.Context, tx pgx.Tx, w recordReferenceWindow) ([]RecordReferenceFact, error) {
	if w.Limit < 1 || w.Limit > 501 || (!w.Incoming && !w.Outgoing) {
		return nil, fmt.Errorf("links: invalid record reference window")
	}
	rows, err := tx.Query(ctx, recordReferenceWindowSQL, recordReferenceWindowArgs(w)...)
	if err != nil {
		return nil, fmt.Errorf("list record references: %w", err)
	}
	facts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RecordReferenceFact, error) {
		var fact RecordReferenceFact
		var direction, linkType string
		if err := row.Scan(&fact.ID, &direction, &linkType, &fact.FieldKey, &fact.CounterpartID, &fact.CreatedAt); err != nil {
			return RecordReferenceFact{}, err
		}
		fact.Direction = RecordReferenceDirection(direction)
		var err error
		fact.LinkType, err = vocabulary.ParseLinkType(linkType)
		return fact, err
	})
	if err != nil {
		return nil, fmt.Errorf("list record references: %w", err)
	}
	return facts, nil
}
