// Package facts is the read-only view of Links source facts that other owners
// consume: active links and tags, retained field references and supersession,
// party assignments, and the Timeline tag-label integrity check. Every read runs
// in the caller's transaction and writes nothing.
package facts

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// RecordLinkFact is one active link.
type RecordLinkFact struct {
	RecordLinkID    uuid.UUID
	SrcRecordID     uuid.UUID
	DstRecordID     uuid.UUID
	LinkType        vocabulary.LinkType
	FieldKey        *string
	Provenance      vocabulary.LinkProvenance
	Confidence      *int
	OwnerUserID     uuid.UUID
	CreatedByUserID uuid.UUID
	DecidedAt       time.Time
	CreatedAt       time.Time
}

// RecordTagFact is one active tag.
type RecordTagFact struct {
	RecordTagID       uuid.UUID
	RecordID          uuid.UUID
	TagName           string
	NormalizedTagName string
	CreatedByUserID   uuid.UUID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// ActiveFacts holds active links and tags.
type ActiveFacts struct {
	RecordLinks []RecordLinkFact
	RecordTags  []RecordTagFact
}

// FactReadError wraps a failed fact read. Its message is fixed; Unwrap returns
// the cause.
type FactReadError struct {
	err error
}

// Error returns the fixed message.
func (e *FactReadError) Error() string {
	return "links: fact read failed"
}

// Unwrap returns the cause.
func (e *FactReadError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

// FactReader reads Links source facts in the caller's transaction.
type FactReader struct{}

// LoadIncidentTx returns every active link and tag of the incident.
func (FactReader) LoadIncidentTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID) (ActiveFacts, error) {
	return loadActiveFactsTx(ctx, tx, incidentID, nil)
}

// LoadRecordTx returns the record's outgoing active links, the active
// supersedes links that point at it, and its active tags.
func (FactReader) LoadRecordTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	recordID uuid.UUID,
) (ActiveFacts, error) {
	return loadActiveFactsTx(ctx, tx, incidentID, []uuid.UUID{recordID})
}

// LoadRecordsTx returns, with one read for links and one for tags, the active
// links whose source is a requested record, the supersessions that replace a
// requested record and the tags on a requested record.
func (FactReader) LoadRecordsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	recordIDs []uuid.UUID,
) (ActiveFacts, error) {
	if len(recordIDs) == 0 {
		return ActiveFacts{RecordLinks: []RecordLinkFact{}, RecordTags: []RecordTagFact{}}, nil
	}
	return loadActiveFactsTx(ctx, tx, incidentID, recordIDs)
}

// loadActiveFactsTx reads the incident's active facts, limited to recordIDs
// when it is non-nil.
func loadActiveFactsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (ActiveFacts, error) {
	facts := ActiveFacts{
		RecordLinks: []RecordLinkFact{},
		RecordTags:  []RecordTagFact{},
	}
	linkQuery := `
SELECT
    record_link_id,
    src_record_id,
    dst_record_id,
    link_type,
    field_key,
    provenance,
    confidence,
    owner_user_id,
    created_by_user_id,
    decided_at,
    created_at
  FROM active_record_links_v1
 WHERE incident_id = $1
`
	linkArgs := []any{incidentID}
	if recordIDs != nil {
		linkQuery += `
   AND (src_record_id = ANY($2) OR (dst_record_id = ANY($2) AND link_type = 'supersedes'))
`
		linkArgs = append(linkArgs, recordIDs)
	}
	linkQuery += `
 ORDER BY src_record_id ASC, dst_record_id ASC, record_link_id ASC
`
	rows, err := tx.Query(ctx, linkQuery, linkArgs...)
	if err != nil {
		return ActiveFacts{}, &FactReadError{err: err}
	}
	for rows.Next() {
		var (
			fact       RecordLinkFact
			fieldKey   pgtype.Text
			linkType   string
			provenance string
			confidence pgtype.Int4
		)
		if err := rows.Scan(
			&fact.RecordLinkID,
			&fact.SrcRecordID,
			&fact.DstRecordID,
			&linkType,
			&fieldKey,
			&provenance,
			&confidence,
			&fact.OwnerUserID,
			&fact.CreatedByUserID,
			&fact.DecidedAt,
			&fact.CreatedAt,
		); err != nil {
			rows.Close()
			return ActiveFacts{}, &FactReadError{err: err}
		}
		parsedLinkType, err := vocabulary.ParseLinkType(linkType)
		if err != nil {
			rows.Close()
			return ActiveFacts{}, &FactReadError{err: err}
		}
		parsedProvenance, err := vocabulary.ParseLinkProvenance(provenance)
		if err != nil {
			rows.Close()
			return ActiveFacts{}, &FactReadError{err: err}
		}
		fact.LinkType = parsedLinkType
		fact.Provenance = parsedProvenance
		if fieldKey.Valid {
			value := fieldKey.String
			fact.FieldKey = &value
		}
		if confidence.Valid {
			value := int(confidence.Int32)
			fact.Confidence = &value
		}
		fact.DecidedAt = fact.DecidedAt.UTC()
		fact.CreatedAt = fact.CreatedAt.UTC()
		facts.RecordLinks = append(facts.RecordLinks, fact)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return ActiveFacts{}, &FactReadError{err: err}
	}
	rows.Close()

	tagQuery := `
SELECT
    record_tag_id,
    record_id,
    tag_name,
    normalized_tag_name,
    created_by_user_id,
    created_at,
    updated_at
  FROM active_record_tags_v1
 WHERE incident_id = $1
`
	tagArgs := []any{incidentID}
	if recordIDs != nil {
		tagQuery += `
   AND record_id = ANY($2)
`
		tagArgs = append(tagArgs, recordIDs)
	}
	tagQuery += `
 ORDER BY record_tag_id ASC
`
	tagRows, err := tx.Query(ctx, tagQuery, tagArgs...)
	if err != nil {
		return ActiveFacts{}, &FactReadError{err: err}
	}
	for tagRows.Next() {
		var fact RecordTagFact
		if err := tagRows.Scan(
			&fact.RecordTagID,
			&fact.RecordID,
			&fact.TagName,
			&fact.NormalizedTagName,
			&fact.CreatedByUserID,
			&fact.CreatedAt,
			&fact.UpdatedAt,
		); err != nil {
			tagRows.Close()
			return ActiveFacts{}, &FactReadError{err: err}
		}
		fact.CreatedAt = fact.CreatedAt.UTC()
		fact.UpdatedAt = fact.UpdatedAt.UTC()
		facts.RecordTags = append(facts.RecordTags, fact)
	}
	if err := tagRows.Err(); err != nil {
		tagRows.Close()
		return ActiveFacts{}, &FactReadError{err: err}
	}
	tagRows.Close()
	return facts, nil
}
