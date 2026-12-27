package workbookprojection

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"
)

type ProjectionInput struct {
	RecordID            uuid.UUID
	IncidentID          uuid.UUID
	RowVersion          int64
	SubjectRef          uuid.UUID
	SubjectType         string
	AssessmentState     string
	ConfidenceScore     *int
	ConfidenceBand      string
	Rationale           string
	Assessor            uuid.UUID
	AssessedAt          time.Time
	SupportingLinkCount int
}

func (input ProjectionInput) Validate() error {
	switch {
	case input.RecordID == uuid.Nil:
		return errors.New("assessment projection input record_id is required")
	case input.IncidentID == uuid.Nil:
		return errors.New("assessment projection input incident_id is required")
	case input.RowVersion <= 0:
		return errors.New("assessment projection input row_version must be positive")
	case input.SubjectRef == uuid.Nil:
		return errors.New("assessment projection input subject_ref is required")
	case !assessmentpolicy.ValidSubjectType(input.SubjectType):
		return fmt.Errorf("assessment projection input subject_type %q is invalid", input.SubjectType)
	case input.Assessor == uuid.Nil:
		return errors.New("assessment projection input assessor is required")
	case input.AssessedAt.IsZero():
		return errors.New("assessment projection input assessed_at is required")
	case input.SupportingLinkCount < 0:
		return errors.New("assessment projection input supporting_link_count must be non-negative")
	}
	if !assessmentpolicy.ValidState(input.AssessmentState) {
		return fmt.Errorf(
			"assessment projection input assessment_state %q is invalid",
			input.AssessmentState,
		)
	}
	band, valid := assessmentpolicy.ConfidenceBand(input.ConfidenceScore)
	if !valid || input.ConfidenceBand != band {
		return errors.New("assessment projection input confidence_band is not canonical")
	}
	return nil
}

type ProjectionInputPage struct {
	Inputs       []ProjectionInput
	NextRecordID *uuid.UUID
}

type Envelope struct {
	IncidentID uuid.UUID
	RecordType string
	RowVersion int64
	DeletedAt  *time.Time
}

type SupportFacts struct {
	ActiveTargetCount int
}

// EnvelopeReader returns the envelope of each requested record that has one,
// with one read however many records are requested.
type EnvelopeReader interface {
	LoadAssessmentProjectionEnvelopesTx(context.Context, pgx.Tx, []uuid.UUID) (map[uuid.UUID]Envelope, error)
}

// SupportFactReader returns the support facts of every requested Assessment of
// one incident with a fixed number of reads.
type SupportFactReader interface {
	LoadAssessmentProjectionSupportFactsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]SupportFacts, error)
}
