// Package eventtest writes Timeline event source rows for tests. It bypasses
// every production command, and it writes no Records envelope and no
// projection: a caller seeds those through their owners.
package eventtest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Event describes one Timeline event to insert. A zero member takes the
// column's default or stays NULL, except that CaptureState is rough, UpdatedBy
// follows CreatedBy, EditedAt follows RecordedAt, and a reviewed event is
// reviewed by its creator now.
type Event struct {
	RecordID      uuid.UUID
	IncidentID    uuid.UUID
	Synopsis      string
	RawActivity   string
	DataSource    string
	ActivityUTC   string
	ActivityLocal string
	PairState     string
	CaptureState  string
	RowVersion    int64
	CreatedBy     uuid.UUID
	UpdatedBy     uuid.UUID
	RecordedAt    time.Time
	EditedAt      time.Time
}

// InsertEvent inserts one event.
func InsertEvent(t testing.TB, db any, event Event) {
	t.Helper()
	if event.CaptureState == "" {
		event.CaptureState = "rough"
	}
	if event.PairState == "" {
		event.PairState = "disabled"
	}
	if event.RowVersion == 0 {
		event.RowVersion = 1
	}
	if event.UpdatedBy == uuid.Nil {
		event.UpdatedBy = event.CreatedBy
	}
	if event.EditedAt.IsZero() {
		event.EditedAt = event.RecordedAt
	}
	fixturesql.Change(t, db, "insert timeline event", sqlshape.Command(`
INSERT INTO timeline_events (
    record_id, incident_id, activity_synopsis_text, raw_activity_text, data_source_text,
    activity_utc_text, activity_local_text, activity_time_pair_state,
    capture_state, row_version, created_by_user_id, updated_by_user_id,
    recorded_at, edited_at, reviewed_by_user_id, reviewed_at
)
VALUES (
    $1, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''),
    NULLIF($6, ''), NULLIF($7, ''), $8,
    $9, $10, $11, $12,
    COALESCE($13::timestamptz, now()), COALESCE($14::timestamptz, now()),
    CASE WHEN $9 = 'reviewed' THEN $11::uuid END, CASE WHEN $9 = 'reviewed' THEN now() END
)
`), event.RecordID, event.IncidentID, event.Synopsis, event.RawActivity, event.DataSource,
		event.ActivityUTC, event.ActivityLocal, event.PairState,
		event.CaptureState, event.RowVersion, event.CreatedBy, event.UpdatedBy,
		orNull(event.RecordedAt), orNull(event.EditedAt))
}

// SupersedeEvent marks one event superseded, without the link and the
// successor that a production supersede writes.
func SupersedeEvent(t testing.TB, db any, recordID, supersededBy uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "supersede timeline event fixture", sqlshape.Command(`
UPDATE timeline_events
   SET capture_state = 'superseded',
       superseded_by_user_id = $2,
       superseded_at = now()
 WHERE record_id = $1
`), recordID, supersededBy)
}

// SetActivityTexts replaces an event's three time texts and nothing else, so
// they need not agree with each other or with the pair state.
func SetActivityTexts(t testing.TB, db any, recordID uuid.UUID, activityUTC, activityLocal, dateEntered string) {
	t.Helper()
	fixturesql.Change(t, db, "set timeline event fixture times", sqlshape.Command(`
UPDATE timeline_events
   SET activity_utc_text = $2,
       activity_local_text = $3,
       date_entered_text = $4
 WHERE record_id = $1
`), recordID, activityUTC, activityLocal, dateEntered)
}

func orNull(instant time.Time) any {
	if instant.IsZero() {
		return nil
	}
	return instant
}
