// Package envelopetest writes Records envelopes for tests: it seeds them, moves
// their version, clock and tombstone, and breaks one where a test needs a
// broken envelope. It bypasses every production command.
package envelopetest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

func RequireRowVersionStable(t testing.TB, before int64, after int64) {
	t.Helper()
	if after != before {
		t.Fatalf("expected row_version to remain stable, before=%d after=%d", before, after)
	}
}

func SeedRecordEnvelope(
	t testing.TB,
	db any,
	incidentID uuid.UUID,
	actorUserID uuid.UUID,
	recordID uuid.UUID,
	recordType string,
) {
	t.Helper()

	if _, err := fixturesql.Exec(db, sqlshape.Command(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, $3, $4, $4)
ON CONFLICT (record_id) DO NOTHING
`), recordID, incidentID, recordType, actorUserID); err != nil {
		t.Fatalf("seed record envelope: %v", err)
	}
}

// Envelope describes one Records row to insert. A zero member takes the
// column's default, except that UpdatedBy follows CreatedBy and UpdatedAt
// follows CreatedAt.
type Envelope struct {
	RecordID   uuid.UUID
	IncidentID uuid.UUID
	RecordType string
	CreatedBy  uuid.UUID
	UpdatedBy  uuid.UUID
	CreatedAt  time.Time
	UpdatedAt  time.Time
	RowVersion int64
}

var insertEnvelopeStatement = sqlshape.Command(`
INSERT INTO records (
    record_id, incident_id, record_type, created_by_user_id, updated_by_user_id,
    created_at, updated_at, row_version
)
VALUES (
    $1, $2, $3, $4, $5,
    COALESCE($6::timestamptz, now()), COALESCE($7::timestamptz, now()), $8
)
`)

// InsertEnvelope inserts one envelope and returns its identifier. Unlike
// SeedRecordEnvelope it fails when the record already exists.
func InsertEnvelope(t testing.TB, db any, envelope Envelope) uuid.UUID {
	t.Helper()
	if envelope.RecordID == uuid.Nil {
		envelope.RecordID = uuid.New()
	}
	if envelope.UpdatedBy == uuid.Nil {
		envelope.UpdatedBy = envelope.CreatedBy
	}
	if envelope.UpdatedAt.IsZero() {
		envelope.UpdatedAt = envelope.CreatedAt
	}
	if envelope.RowVersion == 0 {
		envelope.RowVersion = 1
	}
	fixturesql.Change(t, db, "insert record envelope", insertEnvelopeStatement,
		envelope.RecordID, envelope.IncidentID, envelope.RecordType, envelope.CreatedBy, envelope.UpdatedBy,
		orDefault(envelope.CreatedAt), orDefault(envelope.UpdatedAt), envelope.RowVersion)
	return envelope.RecordID
}

// InsertEnvelopes inserts count envelopes of one type in one statement and
// returns their identifiers.
func InsertEnvelopes(t testing.TB, db any, incidentID, actorUserID uuid.UUID, recordType string, count int) []uuid.UUID {
	t.Helper()
	recordIDs := make([]uuid.UUID, count)
	for index := range recordIDs {
		recordIDs[index] = uuid.New()
	}
	fixturesql.Change(t, db, "insert record envelopes", sqlshape.Command(`
INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id)
SELECT record_id, $2, $3, $4, $4
  FROM unnest($1::uuid[]) AS seeded (record_id)
`), recordIDs, incidentID, recordType, actorUserID)
	return recordIDs
}

func orDefault(instant time.Time) any {
	if instant.IsZero() {
		return nil
	}
	return instant
}
