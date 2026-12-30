// Package streamtest writes the durable event intents and stream cursors of
// Collaboration for tests: work that is not due yet, and a stream that
// Collaboration has quarantined. It sequences and publishes nothing.
package streamtest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

const quarantineReason = "invalid_event_payload"

// ExhaustedIntent describes a pending intent whose attempts are used up.
type ExhaustedIntent struct {
	IntentKey      string
	IncidentID     uuid.UUID
	EventFamily    string
	Payload        []byte
	SourceIdentity string
	Attempts       int
	At             time.Time
}

// InsertQuarantinedIntent inserts an exhausted intent and the quarantined
// cursor that it leaves its incident's stream with.
func InsertQuarantinedIntent(t testing.TB, db any, intent ExhaustedIntent) {
	t.Helper()
	fixturesql.Change(t, db, "insert exhausted collaboration intent", sqlshape.Command(`
INSERT INTO collaboration_event_intents (
    intent_key, incident_id, event_family, canonical_payload, source_identity,
    mutation_ordinal, attempt_count, next_attempt_at, last_error_code,
    created_at, updated_at
)
VALUES ($1, $2, $3, $4::jsonb, $5, 0, $6, $7, $8, $7, $7)
`), intent.IntentKey, intent.IncidentID, intent.EventFamily, string(intent.Payload), intent.SourceIdentity,
		intent.Attempts, intent.At, quarantineReason)
	fixturesql.Change(t, db, "insert quarantined collaboration cursor", sqlshape.Command(`
INSERT INTO collaboration_incident_stream_cursors (
    incident_id, high_water_stream_seq, failure_count, quarantined_at, quarantine_reason, updated_at
)
VALUES ($1, 0, $2, $3, $4, $3)
`), intent.IncidentID, intent.Attempts, intent.At, quarantineReason)
}

// DeferPendingIntents lets no dispatcher take a pending intent, of any
// incident, for a while.
func DeferPendingIntents(t testing.TB, db any, wait time.Duration) {
	t.Helper()
	fixturesql.Change(t, db, "defer pending collaboration intents", sqlshape.Command(`
UPDATE collaboration_event_intents
   SET next_attempt_at = now() + $1::bigint * interval '1 microsecond'
 WHERE dispatch_state = 'pending'
`), wait.Microseconds())
}

// ReleasePendingIntents makes every pending intent due.
func ReleasePendingIntents(t testing.TB, db any) {
	t.Helper()
	DeferPendingIntents(t, db, 0)
}

// QuarantineStream quarantines the stream of one incident.
func QuarantineStream(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "quarantine collaboration stream", sqlshape.Command(`
UPDATE collaboration_incident_stream_cursors
   SET quarantined_at = now(),
       quarantine_reason = $2
 WHERE incident_id = $1
`), incidentID, quarantineReason)
}

// ReleaseQuarantinedStream ends the quarantine of one incident's stream.
func ReleaseQuarantinedStream(t testing.TB, db any, incidentID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "release quarantined collaboration stream", sqlshape.Command(`
UPDATE collaboration_incident_stream_cursors
   SET quarantined_at = NULL,
       quarantine_reason = NULL
 WHERE incident_id = $1
`), incidentID)
}
