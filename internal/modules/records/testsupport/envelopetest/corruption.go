package envelopetest

import (
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// The helpers of this file break an envelope on purpose. No production command
// reaches these states; a test uses one to see a reader refuse it.

// CorruptRecordType gives an envelope a type its source row does not have.
func CorruptRecordType(t testing.TB, db any, recordID uuid.UUID, recordType string) {
	t.Helper()
	fixturesql.Change(t, db, "corrupt record type", sqlshape.Command(`
UPDATE records SET record_type = $2 WHERE record_id = $1
`), recordID, recordType)
}

// CorruptIncident moves an envelope to another incident and leaves its source
// row behind.
func CorruptIncident(t testing.TB, db any, recordID, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "corrupt record incident", sqlshape.Command(`
UPDATE records SET incident_id = $2 WHERE record_id = $1
`), recordID, incidentID)
}

// EraseEnvelope deletes an envelope outright; a production delete only marks it.
func EraseEnvelope(t testing.TB, db any, recordID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "erase record envelope", sqlshape.Command(`
DELETE FROM records WHERE record_id = $1
`), recordID)
}
