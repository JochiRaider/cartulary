package testsupport

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

const seededRationale = "Seeded test assessment rationale."

// Assessment describes one assessment source row to insert. A zero member
// takes the column's default or stays NULL, except that Rationale is a fixed
// text. A caller seeds the envelope through Records and the projection through
// Projections; SeedAssessment does all three.
type Assessment struct {
	RecordID    uuid.UUID
	IncidentID  uuid.UUID
	SubjectID   uuid.UUID
	SubjectType string
	State       string
	Confidence  *int
	Rationale   string
	AssessedBy  uuid.UUID
	AssessedAt  time.Time
}

// InsertAssessment inserts one assessment source row.
func InsertAssessment(t testing.TB, db any, assessment Assessment) {
	t.Helper()
	if assessment.Rationale == "" {
		assessment.Rationale = seededRationale
	}
	var assessedAt any
	if !assessment.AssessedAt.IsZero() {
		assessedAt = assessment.AssessedAt
	}
	fixturesql.Change(t, db, "insert assessment", sqlshape.Command(`
INSERT INTO assessments (
    record_id, incident_id, subject_record_id, subject_type, assessment_state,
    confidence_score, rationale, assessor_user_id, assessed_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, COALESCE($9::timestamptz, now()))
`), assessment.RecordID, assessment.IncidentID, assessment.SubjectID, assessment.SubjectType, assessment.State,
		assessment.Confidence, assessment.Rationale, assessment.AssessedBy, assessedAt)
}

// DeleteAssessmentSource marks the source row deleted and moves its assessment
// time on, and leaves the Records envelope to its owner.
func DeleteAssessmentSource(t testing.TB, db any, recordID, deletedBy uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "delete assessment source fixture", sqlshape.Command(`
UPDATE assessments
   SET deleted_at = now(),
       deleted_by_user_id = $2,
       assessed_at = assessed_at + interval '1 second'
 WHERE record_id = $1
`), recordID, deletedBy)
}
