package workbookprojection

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

type assessmentContributionSource struct{ SourceReader }
type typedNilContributionSource struct{ SourceReader }

func TestNewContributionRequiresSource(t *testing.T) {
	t.Parallel()
	for _, source := range []SourceReader{nil, (*typedNilContributionSource)(nil)} {
		if contribution, err := NewContribution(source); err == nil || !contribution.ProjectionContribution().IsZero() {
			t.Fatalf("source-less Assessment projection contribution = %#v, %v", contribution, err)
		}
	}
}

func TestAssessmentProjectionContractOwnsTypedImmutableFacts(t *testing.T) {
	contribution, err := NewContribution(&assessmentContributionSource{})
	if err != nil {
		t.Fatalf("construct assessment projection contribution: %v", err)
	}
	descriptors := contribution.ProjectionContribution().Descriptors()
	if len(descriptors) != 1 {
		t.Fatalf("assessment descriptor count = %d", len(descriptors))
	}
	descriptor := descriptors[0]
	if descriptor.ProviderID != "assessment" ||
		descriptor.SourceOwnerModule != "assessments" ||
		descriptor.ProjectionStorageOwnerModule != "projections" ||
		len(descriptor.FacadePackages) != 1 ||
		descriptor.FacadePackages[0] != "internal/modules/assessments/workbookprojection" {
		t.Fatalf("unexpected assessment descriptor: %#v", descriptor)
	}

	descriptors[0].FacadePackages[0] = "mutated"
	intents := contribution.ProjectionContribution().SurfaceIntents()
	intents[0].FieldKeys[0] = "mutated"
	again := contribution.ProjectionContribution()
	if got := again.Descriptors()[0].FacadePackages[0]; got != "internal/modules/assessments/workbookprojection" {
		t.Fatalf("descriptor mutation escaped contribution: %q", got)
	}
	if got := again.SurfaceIntents()[0].FieldKeys[0]; got != "assessment.subject_ref" {
		t.Fatalf("intent mutation escaped contribution: %q", got)
	}
}

func TestAssessmentProjectionInputValidation(t *testing.T) {
	score, outOfRange := 85, 101
	valid := ProjectionInput{
		RecordID:            uuid.New(),
		IncidentID:          uuid.New(),
		RowVersion:          1,
		SubjectRef:          uuid.New(),
		SubjectType:         "host",
		AssessmentState:     "confirmed",
		ConfidenceScore:     &score,
		ConfidenceBand:      "high",
		Rationale:           "typed source DTO",
		Assessor:            uuid.New(),
		AssessedAt:          time.Now().UTC(),
		SupportingLinkCount: 2,
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("validate canonical input: %v", err)
	}
	unscored := valid
	unscored.ConfidenceScore, unscored.ConfidenceBand = nil, "unset"
	if err := unscored.Validate(); err != nil {
		t.Fatalf("validate canonical input without a score: %v", err)
	}
	for name, change := range map[string]func(*ProjectionInput){
		"record_id":                 func(input *ProjectionInput) { input.RecordID = uuid.Nil },
		"incident_id":               func(input *ProjectionInput) { input.IncidentID = uuid.Nil },
		"row_version":               func(input *ProjectionInput) { input.RowVersion = 0 },
		"subject_ref":               func(input *ProjectionInput) { input.SubjectRef = uuid.Nil },
		"subject_type":              func(input *ProjectionInput) { input.SubjectType = "party" },
		"assessment_state":          func(input *ProjectionInput) { input.AssessmentState = "probable" },
		"assessor":                  func(input *ProjectionInput) { input.Assessor = uuid.Nil },
		"assessed_at":               func(input *ProjectionInput) { input.AssessedAt = time.Time{} },
		"supporting_link_count":     func(input *ProjectionInput) { input.SupportingLinkCount = -1 },
		"confidence_band":           func(input *ProjectionInput) { input.ConfidenceBand = "medium" },
		"confidence_band unset":     func(input *ProjectionInput) { input.ConfidenceBand = "unset" },
		"confidence_score in range": func(input *ProjectionInput) { input.ConfidenceScore = &outOfRange },
	} {
		input := valid
		change(&input)
		if err := input.Validate(); err == nil {
			t.Fatalf("input with an invalid %s unexpectedly validated", name)
		}
	}
}
