package facts

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// FieldReferenceFact is one materialized binding of a reference field.
type FieldReferenceFact struct {
	DestinationRecordID uuid.UUID
	LinkType            vocabulary.LinkType
}

// LoadFieldReferencesTx reads materialized bindings, including those whose
// endpoints are deleted. Only the binding's own tombstone removes it here.
func (FactReader) LoadFieldReferencesTx(ctx context.Context, tx pgx.Tx, incidentID, sourceID uuid.UUID, fieldKey string) ([]FieldReferenceFact, error) {
	rows, err := tx.Query(ctx, `
SELECT dst_record_id, link_type
  FROM record_links
 WHERE incident_id=$1 AND src_record_id=$2 AND field_key=$3 AND deleted_at IS NULL
 ORDER BY record_link_id
`, incidentID, sourceID, fieldKey)
	return collectFacts(rows, err, func(row pgx.CollectableRow) (FieldReferenceFact, error) {
		var fact FieldReferenceFact
		var linkType string
		if err := row.Scan(&fact.DestinationRecordID, &linkType); err != nil {
			return FieldReferenceFact{}, err
		}
		var err error
		if fact.LinkType, err = vocabulary.ParseLinkType(linkType); err != nil {
			return FieldReferenceFact{}, err
		}
		return fact, nil
	})
}
