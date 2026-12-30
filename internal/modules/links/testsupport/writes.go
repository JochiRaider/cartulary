package testsupport

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Link describes one record link to insert. A zero member takes the column's
// default or stays NULL, except that Provenance is manual, OwnedBy follows
// CreatedBy and DecidedAt follows CreatedAt.
type Link struct {
	RecordLinkID uuid.UUID
	IncidentID   uuid.UUID
	SourceID     uuid.UUID
	TargetID     uuid.UUID
	LinkType     string
	FieldKey     string
	Provenance   string
	Confidence   *int
	CreatedBy    uuid.UUID
	OwnedBy      uuid.UUID
	CreatedAt    time.Time
	DecidedAt    time.Time
	DeletedAt    time.Time
	DeletedBy    uuid.UUID
}

// InsertLink inserts one record link and returns its identifier.
func InsertLink(t testing.TB, db any, link Link) uuid.UUID {
	t.Helper()
	if link.RecordLinkID == uuid.Nil {
		link.RecordLinkID = uuid.New()
	}
	if link.Provenance == "" {
		link.Provenance = "manual"
	}
	if link.OwnedBy == uuid.Nil {
		link.OwnedBy = link.CreatedBy
	}
	if link.DecidedAt.IsZero() {
		link.DecidedAt = link.CreatedAt
	}
	fixturesql.Change(t, db, "insert record link", sqlshape.Command(`
INSERT INTO record_links (
    record_link_id, incident_id, src_record_id, dst_record_id, link_type, field_key,
    provenance, confidence, created_by_user_id, owner_user_id,
    created_at, decided_at, deleted_at, deleted_by_user_id
)
VALUES (
    $1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10,
    COALESCE($11::timestamptz, now()), COALESCE($12::timestamptz, now()), $13, $14
)
`), link.RecordLinkID, link.IncidentID, link.SourceID, link.TargetID, link.LinkType, link.FieldKey,
		link.Provenance, link.Confidence, link.CreatedBy, link.OwnedBy,
		orNull(link.CreatedAt), orNull(link.DecidedAt), orNull(link.DeletedAt), orNullID(link.DeletedBy))
	return link.RecordLinkID
}

func SeedRecordLink(
	t testing.TB,
	db any,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	recordLinkID uuid.UUID,
	srcRecordID uuid.UUID,
	dstRecordID uuid.UUID,
	linkType string,
	provenance string,
	confidence *int,
) {
	t.Helper()
	InsertLink(t, db, Link{
		RecordLinkID: recordLinkID, IncidentID: incidentID, SourceID: srcRecordID, TargetID: dstRecordID,
		LinkType: linkType, Provenance: provenance, Confidence: confidence, CreatedBy: actorUserID,
	})
}

// DeleteLink marks one link deleted. A zero instant uses the database clock.
func DeleteLink(t testing.TB, db any, recordLinkID, deletedBy uuid.UUID, at time.Time) {
	t.Helper()
	fixturesql.Change(t, db, "delete record link fixture", sqlshape.Command(`
UPDATE record_links
   SET deleted_at = COALESCE($2::timestamptz, now()),
       deleted_by_user_id = $3
 WHERE record_link_id = $1
`), recordLinkID, orNull(at), deletedBy)
}

// RestoreLink clears a link's tombstone.
func RestoreLink(t testing.TB, db any, recordLinkID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "restore record link fixture", sqlshape.Command(`
UPDATE record_links
   SET deleted_at = NULL,
       deleted_by_user_id = NULL
 WHERE record_link_id = $1
`), recordLinkID)
}

// SetLinkClock sets when a link was created and when it was decided. A merge
// orders duplicate links by these instants.
func SetLinkClock(t testing.TB, db any, recordLinkID uuid.UUID, createdAt, decidedAt time.Time) {
	t.Helper()
	fixturesql.Change(t, db, "set record link fixture clock", sqlshape.Command(`
UPDATE record_links SET created_at = $2, decided_at = $3 WHERE record_link_id = $1
`), recordLinkID, createdAt, decidedAt)
}

// SetLinkFieldKey binds a link to another field. The empty key unbinds it.
func SetLinkFieldKey(t testing.TB, db any, recordLinkID uuid.UUID, fieldKey string) {
	t.Helper()
	fixturesql.Change(t, db, "set record link fixture field", sqlshape.Command(`
UPDATE record_links SET field_key = NULLIF($2, '') WHERE record_link_id = $1
`), recordLinkID, fieldKey)
}

// SetLinkTarget points a link at another record.
func SetLinkTarget(t testing.TB, db any, recordLinkID, targetID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "set record link fixture target", sqlshape.Command(`
UPDATE record_links SET dst_record_id = $2 WHERE record_link_id = $1
`), recordLinkID, targetID)
}

// SetLinkType gives a link another type.
func SetLinkType(t testing.TB, db any, recordLinkID uuid.UUID, linkType string) {
	t.Helper()
	fixturesql.Change(t, db, "set record link fixture type", sqlshape.Command(`
UPDATE record_links SET link_type = $2 WHERE record_link_id = $1
`), recordLinkID, linkType)
}

// SetLinkProvenance gives a link another provenance.
func SetLinkProvenance(t testing.TB, db any, recordLinkID uuid.UUID, provenance string) {
	t.Helper()
	fixturesql.Change(t, db, "set record link fixture provenance", sqlshape.Command(`
UPDATE record_links SET provenance = $2 WHERE record_link_id = $1
`), recordLinkID, provenance)
}

// SetLinkOwner gives a link another owner.
func SetLinkOwner(t testing.TB, db any, recordLinkID, ownerUserID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "set record link fixture owner", sqlshape.Command(`
UPDATE record_links SET owner_user_id = $2 WHERE record_link_id = $1
`), recordLinkID, ownerUserID)
}

// ActiveLinkID returns the one active link that leaves a record by a type and a
// field. The empty field selects a link bound to none.
func ActiveLinkID(t testing.TB, db any, sourceID uuid.UUID, linkType, fieldKey string) uuid.UUID {
	t.Helper()
	var recordLinkID string
	if err := fixturesql.QueryRow(db, sqlshape.Command(`
SELECT record_link_id::text
  FROM record_links
 WHERE src_record_id = $1
   AND link_type = $2
   AND field_key IS NOT DISTINCT FROM NULLIF($3, '')
   AND deleted_at IS NULL
`), []any{sourceID, linkType, fieldKey}, &recordLinkID); err != nil {
		t.Fatalf("find active record link: %v", err)
	}
	return uuid.MustParse(recordLinkID)
}

// Tag describes one record tag to insert. A zero member takes the column's
// default or stays NULL, except that NormalizedName follows Name and UpdatedAt
// follows CreatedAt.
type Tag struct {
	RecordTagID    uuid.UUID
	IncidentID     uuid.UUID
	RecordID       uuid.UUID
	Name           string
	NormalizedName string
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      time.Time
	DeletedBy      uuid.UUID
}

// InsertTag inserts one record tag and returns its identifier.
func InsertTag(t testing.TB, db any, tag Tag) uuid.UUID {
	t.Helper()
	if tag.RecordTagID == uuid.Nil {
		tag.RecordTagID = uuid.New()
	}
	if tag.NormalizedName == "" {
		tag.NormalizedName = tag.Name
	}
	if tag.UpdatedAt.IsZero() {
		tag.UpdatedAt = tag.CreatedAt
	}
	fixturesql.Change(t, db, "insert record tag", sqlshape.Command(`
INSERT INTO record_tags (
    record_tag_id, incident_id, record_id, tag_name, normalized_tag_name,
    created_by_user_id, created_at, updated_at, deleted_at, deleted_by_user_id
)
VALUES (
    $1, $2, $3, $4, $5, $6,
    COALESCE($7::timestamptz, now()), COALESCE($8::timestamptz, now()), $9, $10
)
`), tag.RecordTagID, tag.IncidentID, tag.RecordID, tag.Name, tag.NormalizedName,
		tag.CreatedBy, orNull(tag.CreatedAt), orNull(tag.UpdatedAt), orNull(tag.DeletedAt), orNullID(tag.DeletedBy))
	return tag.RecordTagID
}

func SeedRecordTag(
	t testing.TB,
	db any,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	recordTagID uuid.UUID,
	recordID uuid.UUID,
	tagName string,
) {
	t.Helper()
	InsertTag(t, db, Tag{
		RecordTagID: recordTagID, IncidentID: incidentID, RecordID: recordID, Name: tagName, CreatedBy: actorUserID,
	})
}

// SetTagClock makes a tag created and last updated at one instant. A merge
// orders duplicate tags by it.
func SetTagClock(t testing.TB, db any, recordTagID uuid.UUID, at time.Time) {
	t.Helper()
	fixturesql.Change(t, db, "set record tag fixture clock", sqlshape.Command(`
UPDATE record_tags SET created_at = $2, updated_at = $2 WHERE record_tag_id = $1
`), recordTagID, at)
}

// SetTagCreator gives a tag another creator.
func SetTagCreator(t testing.TB, db any, recordTagID, createdBy uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "set record tag fixture creator", sqlshape.Command(`
UPDATE record_tags SET created_by_user_id = $2 WHERE record_tag_id = $1
`), recordTagID, createdBy)
}

func orNull(instant time.Time) any {
	if instant.IsZero() {
		return nil
	}
	return instant
}

func orNullID(id uuid.UUID) any {
	if id == uuid.Nil {
		return nil
	}
	return id
}

// OverwriteLink stores the members of a JSON object, named by column, over the
// stored link, whatever the write path would say of them. Every other column
// keeps its value, so the whole earlier row as JSON restores it.
func OverwriteLink(t testing.TB, db any, linkID uuid.UUID, members []byte) {
	t.Helper()
	fixturesql.Change(t, db, "overwrite record link", sqlshape.Command(`
UPDATE record_links AS link
   SET (incident_id, src_record_id, dst_record_id, link_type, provenance, confidence,
        owner_user_id, decided_at, created_at, deleted_at, deleted_by_user_id,
        created_by_user_id, field_key)
     = (SELECT incident_id, src_record_id, dst_record_id, link_type, provenance, confidence,
               owner_user_id, decided_at, created_at, deleted_at, deleted_by_user_id,
               created_by_user_id, field_key
          FROM jsonb_populate_record(link, $2::jsonb))
 WHERE link.record_link_id = $1
`), linkID, members)
}

// OverwriteTag does for a stored tag what OverwriteLink does for a link.
func OverwriteTag(t testing.TB, db any, tagID uuid.UUID, members []byte) {
	t.Helper()
	fixturesql.Change(t, db, "overwrite record tag", sqlshape.Command(`
UPDATE record_tags AS tag
   SET (incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id,
        created_at, updated_at, deleted_at, deleted_by_user_id)
     = (SELECT incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id,
               created_at, updated_at, deleted_at, deleted_by_user_id
          FROM jsonb_populate_record(tag, $2::jsonb))
 WHERE tag.record_tag_id = $1
`), tagID, members)
}

// EraseIncidentAssociations removes every link and tag of one incident, so that
// an import can write them again. An incident without any is left as it is.
func EraseIncidentAssociations(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	for _, statement := range []sqlshape.Statement{
		sqlshape.Command(`DELETE FROM record_links WHERE incident_id = $1`),
		sqlshape.Command(`DELETE FROM record_tags WHERE incident_id = $1`),
	} {
		if _, err := fixturesql.Exec(db, statement, incidentID); err != nil {
			t.Fatalf("erase incident link and tag fixtures: %v", err)
		}
	}
}
