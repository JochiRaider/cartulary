// Package rowtest makes projection rows stale or missing for tests that rebuild
// or refresh them. A test that needs a row in line with its source refreshes
// it through the projection runtime instead.
package rowtest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// DeleteHostRows removes the Host rows of one incident.
func DeleteHostRows(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete host projection rows", sqlshape.Command(`
DELETE FROM host_grid_projection WHERE incident_id = $1
`), incidentID)
}

// DeleteIdentityRows removes the Identity rows of one incident.
func DeleteIdentityRows(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete identity projection rows", sqlshape.Command(`
DELETE FROM identity_grid_projection WHERE incident_id = $1
`), incidentID)
}

// DeleteTimelineRows removes the Timeline rows of one incident.
func DeleteTimelineRows(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete timeline projection rows", sqlshape.Command(`
DELETE FROM timeline_grid_projection WHERE incident_id = $1
`), incidentID)
}

// DeleteIndicatorRows removes the Indicator rows of one incident.
func DeleteIndicatorRows(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete indicator projection rows", sqlshape.Command(`
DELETE FROM indicator_grid_projection WHERE incident_id = $1
`), incidentID)
}

// DeletePartyRow removes one Party row.
func DeletePartyRow(t testing.TB, db any, recordID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete party projection row", sqlshape.Command(`
DELETE FROM party_grid_projection WHERE record_id = $1
`), recordID)
}

// DeleteEvidenceRow removes one Evidence row.
func DeleteEvidenceRow(t testing.TB, db any, recordID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete evidence projection row", sqlshape.Command(`
DELETE FROM evidence_grid_projection WHERE record_id = $1
`), recordID)
}

// DeleteArtifactRow removes one Artifact row.
func DeleteArtifactRow(t testing.TB, db any, recordID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete artifact projection row", sqlshape.Command(`
DELETE FROM artifact_grid_projection WHERE record_id = $1
`), recordID)
}

// SetHostLinkedEventCount stores a linked-event count that need not match the links.
func SetHostLinkedEventCount(t testing.TB, db any, recordID uuid.UUID, count int) {
	t.Helper()
	fixturesql.Change(t, db, "set host projection linked events", sqlshape.Command(`
UPDATE host_grid_projection
   SET linked_event_count = $2
 WHERE record_id = $1
`), recordID, count)
}

// SetHostEvidenceCount stores an evidence count that need not match the links.
func SetHostEvidenceCount(t testing.TB, db any, recordID uuid.UUID, count int) {
	t.Helper()
	fixturesql.Change(t, db, "set host projection evidence count", sqlshape.Command(`
UPDATE host_grid_projection
   SET evidence_count = $2
 WHERE record_id = $1
`), recordID, count)
}

// SetIdentityEvidenceCount stores an evidence count that need not match the links.
func SetIdentityEvidenceCount(t testing.TB, db any, recordID uuid.UUID, count int) {
	t.Helper()
	fixturesql.Change(t, db, "set identity projection evidence count", sqlshape.Command(`
UPDATE identity_grid_projection
   SET evidence_count = $2
 WHERE record_id = $1
`), recordID, count)
}

// SetTimelineEvidenceCount stores an evidence count that need not match the links, and
// whether the row says that it has evidence.
func SetTimelineEvidenceCount(t testing.TB, db any, recordID uuid.UUID, count int, hasEvidence bool) {
	t.Helper()
	fixturesql.Change(t, db, "set timeline projection evidence count", sqlshape.Command(`
UPDATE timeline_grid_projection
   SET evidence_count = $2,
       has_evidence = $3
 WHERE record_id = $1
`), recordID, count, hasEvidence)
}

// SetHostLocation stores a location that the host source does not hold. A nil
// location is NULL.
func SetHostLocation(t testing.TB, db any, recordID uuid.UUID, location *string) {
	t.Helper()
	fixturesql.Change(t, db, "set host projection location", sqlshape.Command(`
UPDATE host_grid_projection
   SET location = $2
 WHERE record_id = $1
`), recordID, location)
}

// ClearTaskOwner removes the owner that the task source still names.
func ClearTaskOwner(t testing.TB, db any, recordID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "clear task projection owner", sqlshape.Command(`
UPDATE task_request_grid_projection
   SET owner_user_id = NULL
 WHERE record_id = $1
`), recordID)
}

// SetPartyDisplayName stores a name that the party source does not hold.
func SetPartyDisplayName(t testing.TB, db any, recordID uuid.UUID, name *string) {
	t.Helper()
	fixturesql.Change(t, db, "set party projection name", sqlshape.Command(`
UPDATE party_grid_projection
   SET display_name = $2
 WHERE record_id = $1
`), recordID, name)
}
