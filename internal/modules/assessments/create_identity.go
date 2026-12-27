package assessments

import (
	"crypto/sha256"
	"encoding/json"
	"slices"
	"time"

	"github.com/google/uuid"
)

const createRouteKey = "assessments.rows.create"

func createIdempotencyKey(command CreateCommand) CreateIdempotencyKey {
	return CreateIdempotencyKey{
		RouteKey:    createRouteKey,
		ActorUserID: command.ActorUserID,
		ScopeKey:    command.IncidentID.String() + ":" + AssessmentsViewSchemaID,
		ClientTxnID: command.Input.ClientTxnID,
	}
}

func createRequestHash(input CreateInput, actorID uuid.UUID, defaultAssessedAt time.Time) []byte {
	assessor := actorID
	if input.Assessor != nil {
		assessor = *input.Assessor
	}
	assessedAt := defaultAssessedAt
	if input.AssessedAt != nil {
		assessedAt = *input.AssessedAt
	}
	payload := map[string]any{
		"assessment.subject_ref":      input.SubjectRef.String(),
		"assessment.subject_type":     input.SubjectType,
		"assessment.assessment_state": input.AssessmentState,
		"assessment.rationale":        input.Rationale,
		"assessment.assessor":         assessor.String(),
		// PostgreSQL stores timestamptz at microsecond precision.
		"assessment.assessed_at": assessedAt.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano),
	}
	if input.ConfidenceScore != nil {
		payload["assessment.confidence_score"] = *input.ConfidenceScore
	}
	if len(input.SupportRefs) > 0 {
		refs := make([]string, 0, len(input.SupportRefs))
		for _, ref := range uniqueUUIDs(input.SupportRefs) {
			refs = append(refs, ref.String())
		}
		slices.Sort(refs)
		payload["assessment.support_refs"] = refs
	}
	data, _ := json.Marshal(payload)
	sum := sha256.Sum256(data)
	return append([]byte(nil), sum[:]...)
}
